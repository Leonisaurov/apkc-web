package nativearm64

import (
	"fmt"
	"io/fs"
)

// SetAndroidSystemProfile makes Android system DSOs available to later JNI loads. The current
// Bionic thread layout is API 26; profiles for other API levels are rejected until their TLS ABI
// and startup blocks have dedicated implementations.
func (r *Guest) SetAndroidSystemProfile(profile *AndroidGuestSystemProfile) error {
	if r == nil {
		return fmt.Errorf("JNI guest is nil")
	}
	if len(r.loaded) != 0 || r.imageBytes != 0 {
		return fmt.Errorf("Android system profile must be selected before loading JNI libraries")
	}
	if profile == nil {
		r.systemProfile = nil
		return nil
	}
	if profile.ABI() != AndroidABIArm64V8A {
		return fmt.Errorf("JNI system profile ABI %q is unsupported", profile.ABI())
	}
	if profile.APILevel() != 26 {
		return fmt.Errorf("JNI Bionic system profile API %d is unsupported; the current thread/TLS layout is API 26", profile.APILevel())
	}
	r.systemProfile = profile
	r.api = profile.APILevel()
	r.targetSDK = uint32(profile.APILevel())
	if err := r.initializeBionicGuestState(); err != nil {
		r.systemProfile = nil
		return err
	}
	return nil
}

// SetTargetSDKVersion selects the APK target version returned by Bionic's libdl API.
func (r *Guest) SetTargetSDKVersion(version uint32) {
	if r != nil {
		r.targetSDK = version
	}
}

func (r *Guest) resolveLibraryData(name string) ([]byte, error) {
	if isGuestSystemLibrary(name) {
		if r.systemProfile != nil && r.systemProfile.HasLibrary(name) {
			return r.systemProfile.libraries[name], nil
		}
		return nil, fmt.Errorf("Android system profile has no %s: %w", name, fs.ErrNotExist)
	}
	if r.libraryResolver == nil {
		return nil, fmt.Errorf("no APK library resolver is available for %s: %w", name, fs.ErrNotExist)
	}
	return r.libraryResolver(name)
}

func (r *Guest) initializeBionicGuestState() error {
	if r.bionicStackPointer != 0 {
		return nil
	}
	if err := initializeProcessThreadTLS(r.memory, 1000); err != nil {
		return fmt.Errorf("initialize API 26 Bionic JNI thread: %w", err)
	}
	if err := r.memory.Map(processStackBase, make([]byte, processStackSize)); err != nil {
		return fmt.Errorf("map API 26 Bionic JNI stack: %w", err)
	}
	stackPointer, err := buildInitialProcessStack(r.memory, processStackBase, processStackSize,
		[]string{"apkc-jni"}, []string{fmt.Sprintf("ANDROID_API_LEVEL=%d", r.api)},
		initialProcessAuxv(&ExecutableInfo{}, processImageBase, 10000, 10000))
	if err != nil {
		return fmt.Errorf("build API 26 Bionic JNI stack: %w", err)
	}
	if err := initializeProcessKernelArgumentBlock(r.memory, processTLSBase, stackPointer); err != nil {
		return fmt.Errorf("initialize API 26 Bionic JNI kernel arguments: %w", err)
	}
	if err := initializeProcessThreadStackGuard(r.memory, processTLSBase, stackPointer); err != nil {
		return fmt.Errorf("initialize API 26 Bionic JNI stack guard: %w", err)
	}
	r.cpu.TLS = processTLSBase
	// API 26 __errno returns TPIDR_EL0 + 0x10 (slot 2). The old
	// probe offset aliases pthread key_data in the real Bionic layout.
	r.errnoAddress = processTLSBase + processTLSErrnoOffset
	r.bionicStackPointer = stackPointer
	process := &LinkedProcess{Memory: r.memory, StackPointer: stackPointer, TLS: processTLSBase,
		GuestUID: 10000, GuestGID: 10000, GuestPID: 1000, GuestPPID: 1,
		WorkingDirectory: "/", linkOptions: ProcessLinkOptions{WorkingDirectory: "/"}}
	cwd := r.guestProcessState.WorkingDirectory
	if cwd == "" {
		cwd = "/"
	}
	r.guestProcessState = ProcessResult{WorkingDirectory: cwd, GuestUID: 10000, GuestGID: 10000,
		GuestPID: 1000, GuestPPID: 1, clearTIDAddress: processThreadBase + processThreadTIDOffset,
		signalStack: processSignalStack{sp: processAltSignalStackBase + processAltSignalStackGuard,
			size: processAltSignalStackSize - processAltSignalStackGuard}}
	result := &r.guestProcessState
	ids := &guestProcessIDAllocator{next: 1001, count: 1}
	r.cpu.linkedProcess = process
	r.cpu.syscallHandler = func(cpu *CPU, immediate uint16) (bool, error) {
		if handled, err := r.threadSyscall(cpu, immediate); handled {
			return false, err
		}
		binderMmapFD := uint64(uint32(cpu.X[4]))
		binderMmapFile := result.openFiles[binderMmapFD]
		traceBinderMmap := cpu.X[8] == linuxSysMmap && binderMmapFile != nil && binderMmapFile.binder != nil
		binderMmapLength, binderMmapProt, binderMmapFlags := cpu.X[1], cpu.X[2], cpu.X[3]
		stop, err := runLinkedProcessSyscall(process, cpu, result, ids, 0, immediate)
		if traceBinderMmap {
			r.recordGuestDiagnostic(fmt.Sprintf("binder mmap fd=%d length=%d prot=%#x flags=%#x result=%#x",
				binderMmapFD, binderMmapLength, binderMmapProt, binderMmapFlags, cpu.X[0]))
		}
		if err != nil {
			return false, fmt.Errorf("API 26 Bionic JNI syscall %d: %w", cpu.X[8], err)
		}
		if stop || result.blocked {
			return false, fmt.Errorf("API 26 Bionic JNI initialization attempted to stop or block")
		}
		return false, nil
	}
	return nil
}
