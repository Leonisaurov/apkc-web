package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcessLinkerAcceptsFilenameOnlyGuestLibrarySONAME(t *testing.T) {
	if err := validateProcessDependencySONAME("libandroid-support.so", ""); err != nil {
		t.Fatalf("filename-resolved Android support DSO without DT_SONAME was rejected: %v", err)
	}
	if err := validateProcessDependencySONAME("libc.so", "libm.so"); err == nil ||
		!strings.Contains(err.Error(), `dependency libc.so resolved to ELF SONAME "libm.so"`) {
		t.Fatalf("conflicting guest library SONAME error=%v", err)
	}
}

func TestProcessPreloadRequestsUseGuestPathsAndOrigin(t *testing.T) {
	requests, err := processPreloadRequests([]string{
		"PATH=/guest/bin", "LD_PRELOAD=${ORIGIN}/../lib/one.so:/vendor/lib/two.so bare.so",
	}, "/guest/work", "/guest/bin/probe")
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 3 {
		t.Fatalf("LD_PRELOAD requests=%+v; want three guest entries", requests)
	}
	want := []struct {
		needed string
		run    []string
	}{
		{"one.so", []string{"/guest/lib"}},
		{"two.so", []string{"/vendor/lib"}},
		{"bare.so", nil},
	}
	for index, request := range requests {
		if request.Needed != want[index].needed || !equalStrings(request.RunPath, want[index].run) ||
			request.ExecutablePath != "/guest/bin/probe" {
			t.Fatalf("LD_PRELOAD request[%d]=%+v; want %q in %v", index, request, want[index].needed, want[index].run)
		}
	}
	tooMany := make([]string, processMaxPreloadLibraries+1)
	for index := range tooMany {
		tooMany[index] = "lib.so"
	}
	if _, err := processPreloadRequests([]string{"LD_PRELOAD=" + strings.Join(tooMany, ":")}, "/", "/bin/probe"); err == nil {
		t.Fatal("accepted more than the bounded LD_PRELOAD count")
	}
}

func TestRunDynamicallyLinkedPIEPreloadsGuestSymbolInterposer(t *testing.T) {
	main := minimalDynamicPIEWithBuiltinImport()
	// Preserve the preloaded function's return value so the process exit proves which provider won.
	binary.LittleEndian.PutUint32(main[0x100+3*4:], 0xd503201f) // nop instead of movz x0,#0
	preload := minimalDynamicPIEWithBuiltinImport()
	symbol := preload[0x2e0+24 : 0x2e0+48]
	binary.LittleEndian.PutUint16(symbol[6:], 1) // define guest_log in this DSO
	binary.LittleEndian.PutUint64(symbol[8:], 0x180)
	binary.LittleEndian.PutUint64(symbol[16:], 8)
	binary.LittleEndian.PutUint32(preload[0x180:], 0xd28000e0) // movz x0,#7
	binary.LittleEndian.PutUint32(preload[0x184:], 0xd65f03c0) // ret

	filesystem := testVirtualFiles{"/guest/lib/libpreload.so": preload}
	options := NewGuestProcessLinkOptions(filesystem, "/guest/work", "/guest/bin/probe")
	var builtinCalls int
	const trampoline = uint64(0x30000000)
	options.Builtins = append(options.Builtins, ProcessBuiltinLibrary{
		SONAME: "libgo.so",
		Exports: map[SymbolVersion]DynamicSymbol{
			{Name: "guest_log"}: {Address: trampoline, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT},
		},
		Functions: map[uint64]ImportFunc{trampoline: func(cpu *CPU) error {
			builtinCalls++
			cpu.X[0] = 0
			return nil
		}},
	})
	linked, err := LinkDynamicProcess(main, []string{"/guest/bin/probe"},
		[]string{"LD_PRELOAD=/guest/lib/libpreload.so"}, options)
	if err != nil {
		t.Fatalf("link dynamic PIE with guest LD_PRELOAD: %v", err)
	}
	if len(linked.Libraries) == 0 || linked.Libraries[0].SONAME != "libpreload.so" {
		t.Fatalf("loaded guest libraries=%v; want LD_PRELOAD before dependencies", imageSONames(linked.Libraries))
	}
	if !equalStrings(linked.preloadSONAMEs, []string{"libpreload.so"}) ||
		len(linked.scopeSONAMEs) == 0 || linked.scopeSONAMEs[0] != "libpreload.so" {
		t.Fatalf("linked lookup scope preloads=%v SONAMEs=%v; want preload first", linked.preloadSONAMEs, linked.scopeSONAMEs)
	}
	result, err := RunLinkedProcess(linked)
	if err != nil {
		t.Fatalf("run dynamic PIE with guest LD_PRELOAD: %v", err)
	}
	if result.ExitCode != 7 || builtinCalls != 0 {
		t.Fatalf("preload result exit=%d builtin calls=%d; want the guest interposer to return 7", result.ExitCode, builtinCalls)
	}
}

func TestInitializeProcessThreadTLSConnectsBionicPerThreadState(t *testing.T) {
	if processTLSBase-processThreadBase != 0x98 ||
		processTLSBase+9*8 != processThreadBase+0xe0 {
		t.Fatalf("API 26 Bionic TLS layout uses TPIDR offset %#x; want slots at +0x98..+0xd8 and key_data at +0xe0",
			processTLSBase-processThreadBase)
	}
	memory := NewMemory()
	if err := initializeProcessThreadTLS(memory, 4321); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		address uint64
		want    uint64
	}{
		{address: processTLSBase, want: processTLSBase},
		{address: processTLSBase + 8, want: processThreadBase},
		{address: processThreadBase + processThreadTIDOffset, want: 4321},
		{address: processThreadBase + processThreadCachedPID, want: 4321},
		{address: processThreadBase + processThreadAltSignalStack, want: processAltSignalStackBase},
		{address: processThreadBase + processThreadBionicTLS, want: processBionicTLSBase},
	} {
		width := 8
		if test.address == processThreadBase+processThreadTIDOffset ||
			test.address == processThreadBase+processThreadCachedPID {
			width = 4
		}
		got, err := memory.ReadUint(test.address, width)
		if err != nil || got != test.want {
			t.Fatalf("TLS pointer at %#x=%#x error=%v; want %#x", test.address, got, err, test.want)
		}
	}
	if err := memory.WriteUint(processBionicTLSBase+0x2718, 1, 0x5a); err != nil {
		t.Fatalf("Bionic per-thread libc state does not cover passwd lookup slot: %v", err)
	}
	if memory.Covers(processAltSignalStackBase, processAltSignalStackGuard) ||
		!memory.Covers(processAltSignalStackBase+processAltSignalStackGuard,
			processAltSignalStackSize-processAltSignalStackGuard) {
		t.Fatalf("Bionic alternate signal stack mapping does not preserve guard and usable ranges")
	}
	if got, err := memory.ReadUint(processTLSBase+40, 8); err != nil || got != 0 {
		t.Fatalf("TLS_SLOT_STACK_GUARD=%#x err=%v before AT_RANDOM setup; want it left unset", got, err)
	}
}

func TestForkedProcessThreadIdentityDoesNotMutateParent(t *testing.T) {
	parentMemory := NewMemory()
	if err := initializeProcessThreadTLS(parentMemory, 1000); err != nil {
		t.Fatal(err)
	}
	childMemory, err := parentMemory.Clone()
	if err != nil {
		t.Fatal(err)
	}
	threadBase, err := childMemory.ReadUint(processTLSBase+8, 8)
	if err != nil || threadBase != processThreadBase {
		t.Fatalf("cloned TLS thread pointer=%#x err=%v; want %#x", threadBase, err, processThreadBase)
	}
	if err := updateProcessThreadIdentity(childMemory, threadBase, 1001); err != nil {
		t.Fatalf("update child thread identity: %v", err)
	}
	for _, check := range []struct {
		memory *Memory
		want   uint64
		name   string
	}{{parentMemory, 1000, "parent"}, {childMemory, 1001, "child"}} {
		for _, offset := range []uint64{processThreadTIDOffset, processThreadCachedPID} {
			got, readErr := check.memory.ReadUint(processThreadBase+offset, 4)
			if readErr != nil || got != check.want {
				t.Fatalf("%s thread identity at +%#x=%d err=%v; want %d",
					check.name, offset, got, readErr, check.want)
			}
		}
	}
}

func TestInitializeProcessThreadStackGuardCopiesATRandomIntoTLS(t *testing.T) {
	memory := NewMemory()
	if err := initializeProcessThreadTLS(memory, 1000); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(processStackBase, make([]byte, processStackSize)); err != nil {
		t.Fatal(err)
	}
	stackPointer, err := buildInitialProcessStack(memory, processStackBase, processStackSize,
		[]string{"guest"}, nil, initialProcessAuxv(&ExecutableInfo{}, processImageBase, 10000, 10000))
	if err != nil {
		t.Fatal(err)
	}
	randomAddress, err := readInitialProcessAuxvValue(memory, stackPointer, linuxATRandom)
	if err != nil {
		t.Fatal(err)
	}
	want, err := memory.ReadUint(randomAddress, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeProcessThreadStackGuard(memory, processTLSBase, stackPointer); err != nil {
		t.Fatal(err)
	}
	got, err := memory.ReadUint(processTLSBase+40, 8)
	if err != nil || got != want {
		t.Fatalf("TLS_SLOT_STACK_GUARD=%#x err=%v; want AT_RANDOM word %#x", got, err, want)
	}
}

func TestInitializeProcessEnvironmentPointsBionicAtInitialStackVector(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 0x100)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x3000, make([]byte, 8)); err != nil {
		t.Fatal(err)
	}
	libc := &Image{SONAME: "libc.so", DynamicSymbols: map[SymbolVersion]DynamicSymbol{
		{Name: "environ"}: {Address: 0x3000, Type: elf.STT_OBJECT},
	}}
	if err := initializeProcessEnvironment(memory, []*Image{libc}, 0x1000, 2); err != nil {
		t.Fatal(err)
	}
	got, err := memory.ReadUint(0x3000, 8)
	if err != nil || got != 0x1020 {
		t.Fatalf("libc environ=%#x error=%v; want initial envp vector %#x", got, err, uint64(0x1020))
	}
}

func TestRunLinkedProcessExecutesELFInitializersBeforeEntryInDependencyOrder(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(processImageBase, []byte{
		0x40, 0x00, 0x00, 0x94, // bl main DT_INIT_ARRAY callback from the Bionic CRT handoff
		0xa8, 0x0b, 0x80, 0xd2, // movz x8, #93 (exit)
		0x00, 0x00, 0x80, 0xd2, // movz x0, #0
		0x01, 0x00, 0x00, 0xd4, // svc #0
	}); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(0x2000, make([]byte, 0x100)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(processStackBase, make([]byte, processStackSize)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(processThreadBase, make([]byte, processTLSSize)); err != nil {
		t.Fatal(err)
	}
	if err := memory.WriteUint(processTLSBase+24, 8, processKernelArgsBase); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(processKernelArgsBase, make([]byte, processKernelArgsSize)); err != nil {
		t.Fatal(err)
	}
	const (
		preinitFunction = uint64(0x30000000)
		depInit         = uint64(0x30000010)
		depArray        = uint64(0x30000020)
		mainInit        = uint64(0x30000030)
		mainArray       = processImageBase + 0x100
	)
	for index, function := range []uint64{preinitFunction, depArray, mainArray} {
		if err := memory.WriteUint(0x2000+uint64(index*8), 8, function); err != nil {
			t.Fatal(err)
		}
	}
	var order []string
	imports := make(map[uint64]ImportFunc)
	for address, name := range map[uint64]string{
		preinitFunction: "preinit", depInit: "dependency DT_INIT", depArray: "dependency DT_INIT_ARRAY",
		mainInit: "main DT_INIT", mainArray: "main DT_INIT_ARRAY",
	} {
		functionName := name
		imports[address] = func(*CPU) error {
			order = append(order, functionName)
			return nil
		}
	}
	process := &LinkedProcess{
		Main:   &Image{Base: processImageBase, MinVAddr: 0, MaxVAddr: 0x1000},
		Memory: memory, Entry: processImageBase, StackPointer: processStackBase + processStackSize - 0x100,
		TLS: processTLSBase, Imports: imports, GuestPID: 1000, GuestPPID: 1,
		preinit: processELFInitializers{SONAME: "<main>", InitArray: 0x2000, InitArraySize: 8},
		initOrder: []processELFInitializers{
			{SONAME: "libdependency.so", Init: depInit, InitArray: 0x2008, InitArraySize: 8},
			{SONAME: "<main>", Main: true, Init: mainInit, InitArray: 0x2010, InitArraySize: 8},
		},
	}
	result, err := RunLinkedProcess(process)
	if err != nil {
		t.Fatalf("run linked process and its constructors: %v", err)
	}
	want := []string{"preinit", "dependency DT_INIT", "dependency DT_INIT_ARRAY", "main DT_INIT", "main DT_INIT_ARRAY"}
	if !equalStrings(order, want) || result.ExitCode != 0 {
		t.Fatalf("initializer order=%v exit=%d; want %v and exit 0", order, result.ExitCode, want)
	}
}

func TestProcessELFInitializerPlanMarksMainArrayForBionicCRTHandoff(t *testing.T) {
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if libcPath == "" {
		t.Skip("set APKC_ANDROID_BIONIC_LIBC_FIXTURE to inspect the real Bionic init array")
	}
	data, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	image := &Image{Base: processImageBase, MaxVAddr: 0x100000, SONAME: "libc.so"}
	mainNode := &processLinkNode{soname: "<main>", data: data}
	preinit, order, err := processELFInitializerOrder(withoutELFSectionHeaders(data), image,
		mainNode, nil, nil)
	if err != nil {
		t.Fatalf("plan main image initializers from PT_DYNAMIC: %v", err)
	}
	if preinit.InitArraySize != 0 || len(order) != 1 || !order[0].Main ||
		order[0].InitArraySize == 0 || order[0].InitArray == 0 {
		t.Fatalf("Bionic main initializer plan preinit=%+v order=%+v; expected the main array to be marked for CRT handoff",
			preinit, order)
	}
}

func TestGuestProcessLibdlResolvesPreloadedObjectsAndTracksErrors(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(memory, 0x1000, "libc.so"); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(memory, 0x1100, "answer"); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(memory, 0x1200, "missing_symbol"); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(memory, 0x1300, "libnot-preloaded.so"); err != nil {
		t.Fatal(err)
	}
	const expectedSymbol = uint64(0x50001234)
	libc := &Image{Base: 0x50000000, SONAME: "libc.so", DynamicSymbols: map[SymbolVersion]DynamicSymbol{
		{Name: "answer", Version: "LIBC", Index: 2}: {
			Address: expectedSymbol, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
		},
	}}
	process := &LinkedProcess{
		Main: &Image{Base: processImageBase, SONAME: ""}, Libraries: []*Image{libc},
		BuiltinLibraries: []ProcessBuiltinLibrary{testBionicLibdlProvider()}, Memory: memory,
		linkOptions: ProcessLinkOptions{TargetSDKVersion: 34},
	}
	cpu := NewCPU(memory)
	cpu.linkedProcess = process
	if err := initializeProcessLibdl(process, cpu); err != nil {
		t.Fatal(err)
	}
	call := func(name string, args ...uint64) uint64 {
		t.Helper()
		for _, builtin := range process.BuiltinLibraries {
			for symbol, definition := range builtin.Exports {
				if symbol.Name != name {
					continue
				}
				value, err := cpu.Call(definition.Address, 0xdeadbeef, 0x1800, args, nil)
				if err != nil {
					t.Fatalf("libdl.%s%v: %v", name, args, err)
				}
				return value
			}
		}
		t.Fatalf("libdl export %q missing", name)
		return 0
	}
	if handle := call("dlopen", 0x1000, 2); handle != libc.Base {
		t.Fatalf("dlopen preloaded libc=%#x; want handle %#x", handle, libc.Base)
	}
	if handle := call("dlopen", 0x1300, 2); handle != 0 {
		t.Fatalf("dlopen absent DSO=%#x; want NULL", handle)
	}
	dlopenError := call("dlerror")
	dlopenMessage, err := readGuestCString(memory, dlopenError, processLibdlErrorLimit)
	if err != nil || !strings.Contains(dlopenMessage, "libnot-preloaded.so") {
		t.Fatalf("dlopen error=%q at %#x err=%v", dlopenMessage, dlopenError, err)
	}
	if address := call("dlsym", libc.Base, 0x1100); address != expectedSymbol {
		t.Fatalf("dlsym libc.answer=%#x; want %#x", address, expectedSymbol)
	}
	if address := call("dlsym", processRTLDDefault, 0x1100); address != expectedSymbol {
		t.Fatalf("dlsym(RTLD_DEFAULT, answer)=%#x; want %#x", address, expectedSymbol)
	}
	if address := call("dlsym", libc.Base, 0x1200); address != 0 {
		t.Fatalf("dlsym missing_symbol=%#x; want NULL", address)
	}
	errorAddress := call("dlerror")
	message, err := readGuestCString(memory, errorAddress, processLibdlErrorLimit)
	if err != nil || !strings.Contains(message, `symbol "missing_symbol"`) {
		t.Fatalf("dlerror=%q at %#x err=%v", message, errorAddress, err)
	}
	if again := call("dlerror"); again != 0 {
		t.Fatalf("second dlerror=%#x; want cleared NULL", again)
	}
	if result := call("dlclose", libc.Base); result != 0 {
		t.Fatalf("dlclose preloaded libc=%#x; want 0", result)
	}
	if target := call("android_get_application_target_sdk_version"); target != 34 {
		t.Fatalf("application target SDK=%d; want configured 34", target)
	}
}

func TestGuestProcessLibdlUsesPreloadScopeAndAllBuiltinLibraries(t *testing.T) {
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(memory, 0x1000, "answer"); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(memory, 0x1100, "native_answer"); err != nil {
		t.Fatal(err)
	}
	const (
		mainAnswer    = processImageBase + 0x100
		preloadAnswer = uint64(0x50000100)
		depAnswer     = uint64(0x50002100)
		libcAnswer    = uint64(0x50004100)
		builtinAnswer = uint64(0x30010000)
	)
	imageWithAnswer := func(base uint64, soname string, answer uint64) *Image {
		return &Image{Base: base, MinVAddr: 0, MaxVAddr: 0x1000, SONAME: soname,
			DynamicSymbols: map[SymbolVersion]DynamicSymbol{
				{Name: "answer"}: {Address: answer, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT},
			}}
	}
	builtin := ProcessBuiltinLibrary{SONAME: "libandroid.so", Exports: map[SymbolVersion]DynamicSymbol{
		{Name: "answer", Version: "LIBANDROID"}: {
			Address: builtinAnswer + 0x10, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
		},
		{Name: "native_answer", Version: "LIBANDROID"}: {
			Address: builtinAnswer, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
		},
	}}
	process := &LinkedProcess{
		Main: imageWithAnswer(processImageBase, "<main>", mainAnswer),
		Libraries: []*Image{
			imageWithAnswer(0x50000000, "libpreload.so", preloadAnswer),
			imageWithAnswer(0x50002000, "libdependency.so", depAnswer),
			imageWithAnswer(0x50004000, "libc.so", libcAnswer),
		},
		preloadSONAMEs:   []string{"libpreload.so"},
		scopeSONAMEs:     []string{"libandroid.so", "libdependency.so", "libc.so"},
		BuiltinLibraries: []ProcessBuiltinLibrary{testBionicLibdlProvider(), builtin},
		Memory:           memory,
	}
	runtime := &processLibdlRuntime{process: process}
	cpu := NewCPU(memory)
	call := func(handle, caller, symbolAddress uint64) uint64 {
		t.Helper()
		cpu.X[0], cpu.X[1], cpu.X[30] = handle, symbolAddress, caller
		if err := runtime.dlsym(cpu); err != nil {
			t.Fatalf("dlsym(%#x, %#x): %v", handle, symbolAddress, err)
		}
		return cpu.X[0]
	}
	if got := call(processRTLDDefault, 0, 0x1000); got != preloadAnswer {
		t.Fatalf("dlsym(RTLD_DEFAULT, answer)=%#x; want LD_PRELOAD symbol %#x", got, preloadAnswer)
	}
	if got := call(processRTLDNext, 0x50000080, 0x1000); got != mainAnswer {
		t.Fatalf("dlsym(RTLD_NEXT, answer) from preload=%#x; want main image symbol %#x", got, mainAnswer)
	}
	if got := call(processRTLDNext, processImageBase+0x80, 0x1000); got != builtinAnswer+0x10 {
		t.Fatalf("dlsym(RTLD_NEXT, answer) from main=%#x; want first dependency-scope builtin %#x",
			got, builtinAnswer+0x10)
	}
	if got := call(processBuiltinLibraryHandle(&builtin), 0, 0x1100); got != builtinAnswer {
		t.Fatalf("dlsym(libandroid handle, native_answer)=%#x; want %#x", got, builtinAnswer)
	}
}

func TestGuestProcessLibdlLoadsNewDSOAndRunsConstructors(t *testing.T) {
	const (
		libraryNameAddress = uint64(0x1000)
		symbolNameAddress  = uint64(0x1100)
		brokenNameAddress  = uint64(0x1200)
		cycleNameAddress   = uint64(0x1300)
		depSymbolNameAddr  = uint64(0x1400)
		markerAddress      = uint64(0x5f0)
	)
	memory := NewMemory()
	if err := memory.Map(0x1000, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(processImageBase, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	for address, value := range map[uint64]string{
		libraryNameAddress: "libdynamic.so",
		symbolNameAddress:  "dso_answer",
		brokenNameAddress:  "libbroken.so",
		cycleNameAddress:   "libcycle-a.so",
		depSymbolNameAddr:  "dependency_answer",
	} {
		if err := writeCString(memory, address, value); err != nil {
			t.Fatal(err)
		}
	}
	dso := minimalDlopenSharedObject("libdynamic.so", "libdependency.so", 42, 99)
	dependency := minimalDlopenSharedObject("libdependency.so", "", 7, 77)
	broken := minimalDlopenSharedObject("libbroken.so", "libmissing.so", 1, 2)
	cycleA := minimalDlopenSharedObject("libcycle-a.so", "libcycle-b.so", 3, 4)
	cycleB := minimalDlopenSharedObject("libcycle-b.so", "libcycle-a.so", 5, 6)
	var openCalls int
	process := &LinkedProcess{
		Main:   &Image{Base: processImageBase, MinVAddr: 0, MaxVAddr: 0x1000, SONAME: "<main>"},
		Memory: memory, BuiltinLibraries: []ProcessBuiltinLibrary{testBionicLibdlProvider()},
		scopeSONAMEs: []string{"libdl.so"}, scopeSONAMEsInitialized: true,
		linkOptions: ProcessLinkOptions{OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
			openCalls++
			switch request.Needed {
			case "libdynamic.so":
				return dso, nil
			case "libdependency.so":
				return dependency, nil
			case "libbroken.so":
				return broken, nil
			case "libcycle-a.so":
				return cycleA, nil
			case "libcycle-b.so":
				return cycleB, nil
			case "libmissing.so":
				return nil, fmt.Errorf("fixture has no guest library %s", request.Needed)
			default:
				return nil, fmt.Errorf("unexpected guest library request %+v", request)
			}
		}},
	}
	cpu := NewCPU(memory)
	if err := initializeProcessLibdl(process, cpu); err != nil {
		t.Fatal(err)
	}
	callLibdl := func(name string, args ...uint64) uint64 {
		t.Helper()
		for symbol, definition := range process.BuiltinLibraries[0].Exports {
			if symbol.Name != name {
				continue
			}
			result, err := cpu.Call(definition.Address, 0xdeadbeef, 0x8000, args, nil)
			if err != nil {
				t.Fatalf("libdl.%s%v: %v", name, args, err)
			}
			return result
		}
		t.Fatalf("libdl export %q missing", name)
		return 0
	}

	handle := callLibdl("dlopen", libraryNameAddress, 2) // RTLD_NOW, which defaults to RTLD_LOCAL.
	if handle == 0 || openCalls != 2 || len(process.Libraries) != 2 || process.Libraries[0].SONAME != "libdynamic.so" ||
		process.Libraries[1].SONAME != "libdependency.so" {
		errorPointer := callLibdl("dlerror")
		message, _ := readGuestCString(memory, errorPointer, processLibdlErrorLimit)
		t.Fatalf("dlopen handle=%#x opener calls=%d libraries=%v dlerror=%q", handle, openCalls,
			imageSONames(process.Libraries), message)
	}
	marker, err := memory.ReadUint(handle+markerAddress, 8)
	if err != nil || marker != 99 {
		t.Fatalf("DT_INIT marker=%d err=%v; constructor should have written %d", marker, err, 99)
	}
	dependencyMarker, err := memory.ReadUint(process.Libraries[1].Base+markerAddress, 8)
	if err != nil || dependencyMarker != 77 {
		t.Fatalf("dependency DT_INIT marker=%d err=%v; dependency constructor should have run", dependencyMarker, err)
	}
	if got := callLibdl("dlsym", handle, symbolNameAddress); got != handle+0x100 {
		t.Fatalf("dlsym(handle, dso_answer)=%#x; want %#x", got, handle+0x100)
	}
	dependencySymbol := process.Libraries[1].Base + 0x140
	if got := callLibdl("dlsym", handle, depSymbolNameAddr); got != dependencySymbol {
		t.Fatalf("dlsym(handle, dependency_answer)=%#x; want dependency export %#x", got, dependencySymbol)
	}
	if got, err := cpu.Call(dependencySymbol, 0xdeadbeef, 0x8000, nil, nil); err != nil || got != 7 {
		t.Fatalf("execute loaded dependency symbol=%d err=%v; want 7", got, err)
	}
	if got := callLibdl("dlsym", processRTLDDefault, symbolNameAddress); got != 0 {
		t.Fatalf("RTLD_LOCAL DSO appeared in RTLD_DEFAULT at %#x", got)
	}
	if callLibdl("dlerror") == 0 {
		t.Fatal("RTLD_DEFAULT lookup failure did not leave dlerror state")
	}
	if got := callLibdl("dlopen", brokenNameAddress, 2); got != 0 || openCalls != 4 || len(process.Libraries) != 2 {
		t.Fatalf("failed dependency graph returned %#x, made %d opener calls, retained libraries=%v",
			got, openCalls, imageSONames(process.Libraries))
	}
	dlopenError, err := readGuestCString(memory, callLibdl("dlerror"), processLibdlErrorLimit)
	if err != nil || !strings.Contains(dlopenError, "libmissing.so") {
		t.Fatalf("missing dependency dlerror=%q err=%v", dlopenError, err)
	}
	if got := callLibdl("dlopen", libraryNameAddress, 2|processRTLDNoLoad|processRTLDGlobal); got != handle || openCalls != 4 {
		t.Fatalf("promoting RTLD_NOLOAD returned %#x opener calls=%d; want %#x and no reopen", got, openCalls, handle)
	}
	if !equalStrings(process.scopeSONAMEs, []string{"libdl.so", "libdynamic.so", "libdependency.so"}) {
		t.Fatalf("RTLD_GLOBAL did not promote the whole dependency group in load order: %v", process.scopeSONAMEs)
	}
	if got := callLibdl("dlsym", processRTLDDefault, symbolNameAddress); got != handle+0x100 {
		t.Fatalf("promoted DSO is absent from RTLD_DEFAULT: %#x", got)
	}
	if got := callLibdl("dlclose", handle); got != 0 || !memory.Covers(handle, 0x400) {
		t.Fatalf("dlclose=%#x and loaded mapping=%v; this runtime pins mapped objects", got, memory.Covers(handle, 0x400))
	}
	if cycleHandle := callLibdl("dlopen", cycleNameAddress, 2); cycleHandle == 0 || openCalls != 6 || len(process.Libraries) != 4 {
		t.Fatalf("cyclic dependency graph handle=%#x opener calls=%d libraries=%v",
			cycleHandle, openCalls, imageSONames(process.Libraries))
	}
}

func minimalDlopenSharedObject(soname, needed string, answer, initMarker uint16) []byte {
	const (
		fileSize    = 0x600
		programOff  = 64
		programSize = 56
		dynamicOff  = 0x300
		hashOff     = 0x200
		symtabOff   = 0x220
		strtabOff   = 0x280
		relaOff     = 0x400
		markerOff   = 0x5f0
	)
	data := make([]byte, fileSize)
	copy(data, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(data[16:], uint16(elf.ET_DYN))
	binary.LittleEndian.PutUint16(data[18:], uint16(elf.EM_AARCH64))
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint64(data[24:], 0x100)
	binary.LittleEndian.PutUint64(data[32:], programOff)
	binary.LittleEndian.PutUint16(data[52:], 64)
	binary.LittleEndian.PutUint16(data[54:], programSize)
	binary.LittleEndian.PutUint16(data[56:], 2)
	putProgram := func(index int, kind elf.ProgType, flags elf.ProgFlag, offset, address, size, align uint64) {
		row := data[programOff+index*programSize : programOff+(index+1)*programSize]
		binary.LittleEndian.PutUint32(row, uint32(kind))
		binary.LittleEndian.PutUint32(row[4:], uint32(flags))
		binary.LittleEndian.PutUint64(row[8:], offset)
		binary.LittleEndian.PutUint64(row[16:], address)
		binary.LittleEndian.PutUint64(row[24:], address)
		binary.LittleEndian.PutUint64(row[32:], size)
		binary.LittleEndian.PutUint64(row[40:], size)
		binary.LittleEndian.PutUint64(row[48:], align)
	}
	putProgram(0, elf.PT_LOAD, elf.PF_R|elf.PF_W|elf.PF_X, 0, 0, fileSize, 0x1000)
	stringTable := []byte{0}
	sonameOffset := uint64(len(stringTable))
	stringTable = append(stringTable, soname...)
	stringTable = append(stringTable, 0)
	var neededOffset uint64
	if needed != "" {
		neededOffset = uint64(len(stringTable))
		stringTable = append(stringTable, needed...)
		stringTable = append(stringTable, 0)
	}
	symbolNameOffset := uint32(len(stringTable))
	stringTable = append(stringTable, "dso_answer"...)
	stringTable = append(stringTable, 0)
	var dependencySymbolNameOffset uint32
	if soname == "libdependency.so" {
		dependencySymbolNameOffset = uint32(len(stringTable))
		stringTable = append(stringTable, "dependency_answer"...)
		stringTable = append(stringTable, 0)
	}
	strings := stringTable
	copy(data[strtabOff:], strings)
	binary.LittleEndian.PutUint32(data[hashOff:], 1)
	symbolCount := uint32(1)
	if dependencySymbolNameOffset != 0 {
		symbolCount++
	}
	binary.LittleEndian.PutUint32(data[hashOff+4:], symbolCount+1)
	binary.LittleEndian.PutUint32(data[hashOff+8:], 1)
	if symbolCount > 1 {
		binary.LittleEndian.PutUint32(data[hashOff+16:], 2)
	}
	symbol := data[symtabOff+24 : symtabOff+48]
	binary.LittleEndian.PutUint32(symbol, symbolNameOffset)
	symbol[4] = 0x12 // STB_GLOBAL | STT_FUNC
	binary.LittleEndian.PutUint16(symbol[6:], 1)
	binary.LittleEndian.PutUint64(symbol[8:], 0x100)
	binary.LittleEndian.PutUint64(symbol[16:], 8)
	if symbolCount > 1 {
		dependencySymbol := data[symtabOff+48 : symtabOff+72]
		binary.LittleEndian.PutUint32(dependencySymbol, dependencySymbolNameOffset)
		dependencySymbol[4] = 0x12 // STB_GLOBAL | STT_FUNC
		binary.LittleEndian.PutUint16(dependencySymbol[6:], 1)
		binary.LittleEndian.PutUint64(dependencySymbol[8:], 0x140)
		binary.LittleEndian.PutUint64(dependencySymbol[16:], 8)
	}
	for index, word := range []uint32{
		0xd2800000 | uint32(answer)<<5,     // dso_answer: movz x0, #answer
		0xd65f03c0,                         // ret
		0xd2800000 | uint32(initMarker)<<5, // DT_INIT: movz x0, #initMarker
		0x58000061,                         // ldr x1, literal at 0x118
		0xf9000020,                         // str x0, [x1]
		0xd65f03c0,                         // ret
	} {
		binary.LittleEndian.PutUint32(data[0x100+index*4:], word)
	}
	if symbolCount > 1 {
		binary.LittleEndian.PutUint32(data[0x140:], 0xd2800000|uint32(answer)<<5)
		binary.LittleEndian.PutUint32(data[0x144:], 0xd65f03c0)
	}
	entries := [][2]uint64{
		{uint64(elf.DT_HASH), hashOff},
		{uint64(elf.DT_SYMTAB), symtabOff},
		{uint64(elf.DT_SYMENT), 24},
		{uint64(elf.DT_STRTAB), strtabOff},
		{uint64(elf.DT_STRSZ), uint64(len(strings))},
		{uint64(elf.DT_SONAME), sonameOffset},
		{uint64(elf.DT_INIT), 0x108},
		{uint64(elf.DT_RELA), relaOff},
		{uint64(elf.DT_RELASZ), 24},
		{uint64(elf.DT_RELAENT), 24},
	}
	if needed != "" {
		entries = append(entries, [2]uint64{uint64(elf.DT_NEEDED), neededOffset})
	}
	entries = append(entries, [2]uint64{uint64(elf.DT_NULL), 0})
	putProgram(1, elf.PT_DYNAMIC, elf.PF_R|elf.PF_W, dynamicOff, dynamicOff, uint64(len(entries)*16), 8)
	for index, entry := range entries {
		binary.LittleEndian.PutUint64(data[dynamicOff+index*16:], entry[0])
		binary.LittleEndian.PutUint64(data[dynamicOff+index*16+8:], entry[1])
	}
	binary.LittleEndian.PutUint64(data[relaOff:], 0x118)
	binary.LittleEndian.PutUint64(data[relaOff+8:], 1027) // R_AARCH64_RELATIVE
	binary.LittleEndian.PutUint64(data[relaOff+16:], markerOff)
	return data
}

func minimalDlopenSharedObjectWithFini(soname, needed string, answer, initMarker uint16) []byte {
	data := minimalDlopenSharedObject(soname, needed, answer, initMarker)
	const (
		programOff  = 64
		programSize = 56
		dynamicOff  = 0x300
		finiAddress = 0x180
		finiMarker  = 0x5e8
		arrayAddr   = 0x560
		arrayMarker = 0x5d8
	)
	dynamicHeader := data[programOff+programSize : programOff+2*programSize]
	entryCount := int(binary.LittleEndian.Uint64(dynamicHeader[32:]) / 16)
	for index := 0; index < entryCount; index++ {
		entry := data[dynamicOff+index*16 : dynamicOff+(index+1)*16]
		if elf.DynTag(binary.LittleEndian.Uint64(entry)) != elf.DT_NULL {
			continue
		}
		binary.LittleEndian.PutUint64(entry, uint64(elf.DT_FINI))
		binary.LittleEndian.PutUint64(entry[8:], finiAddress)
		finiArrayEntry := data[dynamicOff+(index+1)*16 : dynamicOff+(index+2)*16]
		binary.LittleEndian.PutUint64(finiArrayEntry, uint64(elf.DT_FINI_ARRAY))
		binary.LittleEndian.PutUint64(finiArrayEntry[8:], arrayAddr)
		finiArraySizeEntry := data[dynamicOff+(index+2)*16 : dynamicOff+(index+3)*16]
		binary.LittleEndian.PutUint64(finiArraySizeEntry, uint64(elf.DT_FINI_ARRAYSZ))
		binary.LittleEndian.PutUint64(finiArraySizeEntry[8:], 16)
		nullEntry := data[dynamicOff+(index+3)*16 : dynamicOff+(index+4)*16]
		binary.LittleEndian.PutUint64(nullEntry, uint64(elf.DT_NULL))
		binary.LittleEndian.PutUint64(dynamicHeader[32:], uint64((index+4)*16))
		binary.LittleEndian.PutUint64(dynamicHeader[40:], uint64((index+4)*16))
		binary.LittleEndian.PutUint64(data[arrayAddr:], 0x1a0)
		binary.LittleEndian.PutUint64(data[arrayAddr+8:], 0x1c0)
		for _, relocation := range []struct {
			target uint64
			addend uint64
		}{{arrayAddr, 0x1a0}, {arrayAddr + 8, 0x1c0}} {
			rela := data[0x418+((relocation.target-arrayAddr)/8)*24:]
			binary.LittleEndian.PutUint64(rela, relocation.target)
			binary.LittleEndian.PutUint64(rela[8:], 1027) // R_AARCH64_RELATIVE
			binary.LittleEndian.PutUint64(rela[16:], relocation.addend)
		}
		for dynamicIndex := 0; dynamicIndex < (index + 4); dynamicIndex++ {
			dynamicEntry := data[dynamicOff+dynamicIndex*16 : dynamicOff+(dynamicIndex+1)*16]
			if elf.DynTag(binary.LittleEndian.Uint64(dynamicEntry)) == elf.DT_RELASZ {
				binary.LittleEndian.PutUint64(dynamicEntry[8:], 72)
				break
			}
		}
		writeMarkerFunction := func(functionAddress uint64, value uint32) {
			adrDelta := uint32(arrayMarker - functionAddress)
			adr := uint32(0x10000001) | (adrDelta&3)<<29 | ((adrDelta>>2)&0x7ffff)<<5
			for instruction, word := range []uint32{
				adr,                   // adr x1, shared fini-array marker
				0xd2800000 | value<<5, // movz x0, #value
				0xf9000020,            // str x0, [x1]
				0xd65f03c0,            // ret
			} {
				binary.LittleEndian.PutUint32(data[functionAddress+uint64(instruction*4):], word)
			}
		}
		writeMarkerFunction(0x1a0, 1)
		writeMarkerFunction(0x1c0, 2)
		adrDelta := uint32(finiMarker - finiAddress)
		adr := uint32(0x10000001) | (adrDelta&3)<<29 | ((adrDelta>>2)&0x7ffff)<<5
		for index, word := range []uint32{
			adr,                        // adr x1, DT_FINI marker
			0xd2800000 | uint32(22)<<5, // movz x0, #22
			0xf9000020,                 // str x0, [x1]
			0xd65f03c0,                 // ret
		} {
			binary.LittleEndian.PutUint32(data[finiAddress+uint64(index*4):], word)
		}
		return data
	}
	panic("minimal DSO has no DT_NULL terminator")
}

func TestGuestProcessLibdlLoadsRealAndroidXDSO(t *testing.T) {
	dsoPath := os.Getenv("APKC_LIBDL_REAL_DSO_FIXTURE")
	termuxPath := os.Getenv("APKC_LIBDL_TERMUX_PROCESS_FIXTURE")
	libcPath := os.Getenv("APKC_LIBDL_BIONIC_LIBC_FIXTURE")
	if dsoPath == "" || termuxPath == "" || libcPath == "" {
		t.Skip("set APKC_LIBDL_REAL_DSO_FIXTURE, APKC_LIBDL_TERMUX_PROCESS_FIXTURE and APKC_LIBDL_BIONIC_LIBC_FIXTURE to load a real Android ARM64 DSO")
	}
	libmPath := filepath.Join(filepath.Dir(libcPath), "libm.so")
	dso, err := os.ReadFile(dsoPath)
	if err != nil {
		t.Fatal(err)
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	libm, err := os.ReadFile(libmPath)
	if err != nil {
		t.Fatalf("read matching Android Bionic libm fixture at %s: %v", libmPath, err)
	}
	const (
		libraryNameAddress = uint64(0x20000000)
		symbolNameAddress  = uint64(0x20000100)
	)
	linked, err := LinkDynamicProcess(withoutELFSectionHeaders(termux), []string{"update-alternatives", "--help"}, nil,
		ProcessLinkOptions{
			OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
				if request.Needed == "libc.so" {
					return libc, nil
				}
				return nil, fmt.Errorf("unexpected startup library request %+v", request)
			},
			Builtins: []ProcessBuiltinLibrary{testBionicLibdlProvider()},
		})
	if err != nil {
		t.Fatalf("link Termux process to provide initialized Bionic process state: %v", err)
	}
	var requests []ProcessLibraryRequest
	linked.linkOptions.OpenLibrary = func(request ProcessLibraryRequest) ([]byte, error) {
		requests = append(requests, request)
		switch request.Needed {
		case "libandroidx.graphics.path.so":
			return dso, nil
		case "libm.so":
			return libm, nil
		case "libc.so":
			return libc, nil
		default:
			return nil, fmt.Errorf("fixture has no guest library %s", request.Needed)
		}
	}
	if err := linked.Memory.Map(libraryNameAddress, make([]byte, 0x1000)); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(linked.Memory, libraryNameAddress, "libandroidx.graphics.path.so"); err != nil {
		t.Fatal(err)
	}
	if err := writeCString(linked.Memory, symbolNameAddress, "JNI_OnLoad"); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(linked.Memory)
	cpu.Imports = linked.Imports
	cpu.TLS = linked.TLS
	cpu.linkedProcess = linked
	if err := initializeProcessLibdl(linked, cpu); err != nil {
		t.Fatal(err)
	}
	callLibdl := func(name string, args ...uint64) uint64 {
		t.Helper()
		for index := range linked.BuiltinLibraries {
			builtin := &linked.BuiltinLibraries[index]
			if builtin.SONAME != "libdl.so" {
				continue
			}
			for symbol, definition := range builtin.Exports {
				if symbol.Name != name {
					continue
				}
				result, err := cpu.Call(definition.Address, 0xdeadbeef, 0x8000, args, nil)
				if err != nil {
					t.Fatalf("libdl.%s%v: %v", name, args, err)
				}
				return result
			}
		}
		t.Fatalf("Go libdl export %q missing", name)
		return 0
	}
	handle := callLibdl("dlopen", libraryNameAddress, 2)
	if handle == 0 {
		message, _ := readGuestCString(linked.Memory, callLibdl("dlerror"), processLibdlErrorLimit)
		t.Fatalf("dlopen real AndroidX DSO failed: %s", message)
	}
	var androidX, loadedLibm *Image
	for _, image := range linked.Libraries {
		switch image.SONAME {
		case "libandroidx.graphics.path.so":
			androidX = image
		case "libm.so":
			loadedLibm = image
		}
	}
	if androidX == nil || loadedLibm == nil || androidX.Relocations.Relative != 48 ||
		androidX.Relocations.JumpSlot != 7 || len(androidX.ImportRequirements) != 7 {
		t.Fatalf("loaded AndroidX DSO=%+v libm=%+v request graph=%+v", androidX, loadedLibm, requests)
	}
	if len(requests) != 2 || requests[0].Needed != "libandroidx.graphics.path.so" || requests[1].Needed != "libm.so" {
		t.Fatalf("real DSO dependency requests=%+v; want AndroidX and its newly loaded Bionic libm", requests)
	}
	if got := callLibdl("dlsym", handle, symbolNameAddress); got != handle+0x16c8 {
		t.Fatalf("dlsym(handle, JNI_OnLoad)=%#x; want real AndroidX export %#x", got, handle+0x16c8)
	}
	t.Logf("loaded real AndroidX ARM64 DSO with Bionic libm/libc and Go libdl: %d RELATIVE, %d JUMP_SLOT relocations; resolved JNI_OnLoad at %#x",
		androidX.Relocations.Relative, androidX.Relocations.JumpSlot, handle+0x16c8)
}

func TestLinkRealTermuxPIEThroughBionicDependencyGraph(t *testing.T) {
	termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if termuxPath == "" || libcPath == "" {
		t.Skip("set APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE and APKC_ANDROID_BIONIC_LIBC_FIXTURE to link real Android ARM64 ELF files")
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	libcSectionless := withoutELFSectionHeaders(libc)
	var requests []ProcessLibraryRequest
	linked, err := LinkDynamicProcess(withoutELFSectionHeaders(termux),
		[]string{"/data/data/com.termux/files/usr/bin/update-alternatives", "--help"},
		[]string{"HOME=/data/data/com.termux/files/home"}, ProcessLinkOptions{
			OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
				requests = append(requests, request)
				if request.Needed != "libc.so" {
					return nil, fmt.Errorf("fixture has no guest library %s", request.Needed)
				}
				return libcSectionless, nil
			},
			Builtins: []ProcessBuiltinLibrary{testBionicLibdlProvider()},
		})
	if err != nil {
		t.Fatalf("link real Termux PIE through Bionic dependency graph: %v", err)
	}
	if linked.Interpreter != "/system/bin/linker64" || linked.Info.Interpreter != linked.Interpreter ||
		linked.Entry != linked.Main.Base+linked.Info.Entry || linked.StackPointer%16 != 0 {
		t.Fatalf("linked process metadata: interpreter=%q entry=%#x main=%#x stack=%#x info=%+v",
			linked.Interpreter, linked.Entry, linked.Main.Base, linked.StackPointer, linked.Info)
	}
	if len(requests) != 1 || requests[0].RequesterSONAME != "" || requests[0].Needed != "libc.so" ||
		!equalStrings(requests[0].RunPath, []string{"/data/data/com.termux/files/usr/lib"}) {
		t.Fatalf("guest library requests=%+v", requests)
	}
	if len(linked.Libraries) != 1 || linked.Libraries[0].SONAME != "libc.so" ||
		len(linked.BuiltinLibraries) != 1 || linked.BuiltinLibraries[0].SONAME != "libdl.so" ||
		len(linked.Imports) != 5 {
		t.Fatalf("linked graph: ELF libraries=%v Go libraries=%v import handlers=%d",
			imageSONames(linked.Libraries), builtinSONames(linked.BuiltinLibraries), len(linked.Imports))
	}
	if len(linked.initOrder) != 1 || linked.initOrder[0].SONAME != "libc.so" ||
		linked.initOrder[0].InitArraySize != 24 || linked.initOrder[0].InitArray == 0 {
		t.Fatalf("real Termux initializer plan=%+v; want libc.so's three-entry DT_INIT_ARRAY", linked.initOrder)
	}
	if len(linked.Main.ImportRequirements) != 64 || linked.Main.Relocations.Relative != 20 ||
		linked.Main.Relocations.GlobDat != 4 || linked.Main.Relocations.JumpSlot != 60 {
		t.Fatalf("Termux image imports=%d relocations=%+v", len(linked.Main.ImportRequirements), linked.Main.Relocations)
	}
	if len(linked.Libraries[0].ImportRequirements) != 5 || len(linked.Imports) != 5 {
		t.Fatalf("Bionic libc libdl imports=%d Go handlers=%d; want five exact Go providers",
			len(linked.Libraries[0].ImportRequirements), len(linked.Imports))
	}
	goLibdl := builtinProviderImage(&linked.BuiltinLibraries[0])
	for _, requirement := range linked.Libraries[0].ImportRequirements {
		if requirement.Library != "libdl.so" {
			t.Fatalf("Bionic libc import requests unexpected library: %+v", requirement)
		}
		definition, ok := ResolveDynamicImport(requirement, goLibdl)
		if !ok || linked.Imports[definition.Address] == nil {
			t.Fatalf("Go libdl provider does not implement exact import %+v: definition=%+v", requirement, definition)
		}
	}
	for _, requirement := range linked.Main.ImportRequirements {
		if requirement.Library != "libc.so" || requirement.Version != "LIBC" {
			t.Fatalf("Termux import has unexpected provider/version: %+v", requirement)
		}
		if _, ok := ResolveDynamicImport(requirement, linked.Libraries[0]); !ok {
			t.Fatalf("linked libc does not provide Termux import %+v", requirement)
		}
	}
	if argc, err := linked.Memory.ReadUint(linked.StackPointer, 8); err != nil || argc != 2 {
		t.Fatalf("initial process argc=%d, err=%v; want 2", argc, err)
	}
	argv0, err := linked.Memory.ReadUint(linked.StackPointer+8, 8)
	if err != nil || readStackString(t, linked.Memory, argv0) != "/data/data/com.termux/files/usr/bin/update-alternatives" {
		t.Fatalf("initial process argv[0]=%#x, err=%v", argv0, err)
	}
	var entryInstruction [4]byte
	if err := linked.Memory.Read(linked.Entry, entryInstruction[:]); err != nil {
		t.Fatalf("mapped main entry: %v", err)
	}
	t.Logf("linked real PT_INTERP PIE at %#x with %d libc imports, %d RELA relocations, libc.so and Go libdl.so; entry not executed",
		linked.Entry, len(linked.Main.ImportRequirements), linked.Main.Relocations.Relative+linked.Main.Relocations.GlobDat+linked.Main.Relocations.JumpSlot)
}

func TestRunRealTermuxUpdateAlternativesHelp(t *testing.T) {
	termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if termuxPath == "" || libcPath == "" {
		t.Skip("set APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE and APKC_ANDROID_BIONIC_LIBC_FIXTURE to run the real Termux ARM64 process")
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	linked, err := LinkDynamicProcess(withoutELFSectionHeaders(termux),
		[]string{"update-alternatives", "--help"}, nil, ProcessLinkOptions{
			OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
				if request.Needed != "libc.so" {
					return nil, fmt.Errorf("fixture has no guest library %s", request.Needed)
				}
				return libc, nil
			},
			Builtins: []ProcessBuiltinLibrary{testBionicLibdlProvider()},
		})
	if err != nil {
		t.Fatalf("link real Termux update-alternatives: %v", err)
	}
	if linked.TLS != processTLSBase || linked.Memory == nil {
		t.Fatalf("linked process TLS=%#x memory=%p", linked.TLS, linked.Memory)
	}
	if thread, err := linked.Memory.ReadUint(linked.TLS+8, 8); err != nil || thread != processThreadBase {
		t.Fatalf("Bionic TLS thread slot=%#x error=%v", thread, err)
	}
	result, err := RunLinkedProcess(linked)
	if err != nil {
		t.Fatalf("execute real Termux update-alternatives --help: %v", err)
	}
	output := string(result.Stdout)
	if result.ExitCode != 0 || !strings.Contains(output, "Usage: update-alternatives") ||
		!strings.Contains(output, "Options:") || len(result.Stderr) != 0 || result.Steps < 12_000 {
		t.Fatalf("real Termux process result: exit=%d steps=%d stdout=%q stderr=%q",
			result.ExitCode, result.Steps, output, string(result.Stderr))
	}
	t.Logf("executed real Termux update-alternatives --help: exit=%d, %d ARM64 instructions, %d bytes of usage output",
		result.ExitCode, result.Steps, len(result.Stdout))
}

func TestBionicMallocFreeAfterLibcInitArrayOnLinkedProcessMemory(t *testing.T) {
	termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if termuxPath == "" || libcPath == "" {
		t.Skip("set Termux ARM64 process and Bionic libc fixtures to isolate guest malloc/free")
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	linked, err := LinkDynamicProcess(withoutELFSectionHeaders(termux),
		[]string{"update-alternatives"}, nil, ProcessLinkOptions{
			OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
				if request.Needed != "libc.so" {
					return nil, fmt.Errorf("fixture has no guest library %s", request.Needed)
				}
				return libc, nil
			},
			Builtins: []ProcessBuiltinLibrary{testBionicLibdlProvider()}, GuestUID: 10000, GuestPID: 4321,
		})
	if err != nil {
		t.Fatalf("link Termux process with Bionic libc: %v", err)
	}
	var bionic *Image
	for _, library := range linked.Libraries {
		if library.SONAME == "libc.so" {
			bionic = library
			break
		}
	}
	if bionic == nil || bionic.ExportedSymbols["malloc"] == 0 || bionic.ExportedSymbols["free"] == 0 {
		t.Fatalf("Bionic malloc/free exports missing: libc=%v", bionic != nil)
	}
	cpu := NewCPU(linked.Memory)
	cpu.Imports, cpu.TLS = linked.Imports, linked.TLS
	const returnAddress = uint64(0xdeadbeef)
	stackTop := linked.StackPointer
	for _, builtin := range linked.BuiltinLibraries {
		if builtin.SONAME != "libdl.so" {
			continue
		}
		definition := builtin.Exports[SymbolVersion{Name: "dlopen", Version: "LIBC"}]
		if definition.Address == 0 {
			t.Fatal("Bionic libdl provider has no dlopen export")
		}
		cpu.Imports[definition.Address] = func(cpu *CPU) error {
			name, err := readGuestCString(cpu.Memory, cpu.X[0], processMaxPathBytes)
			if err != nil {
				return fmt.Errorf("read Bionic dlopen name: %w", err)
			}
			if name != "libnetd_client.so" || cpu.X[1] != 2 {
				return fmt.Errorf("unexpected Bionic dlopen(%q, %#x)", name, cpu.X[1])
			}
			cpu.X[0] = 0 // Android's optional netd client DSO is absent from this API 26 fixture.
			return nil
		}
	}
	result := &ProcessResult{GuestUID: 10000, GuestGID: 10000, GuestPID: 4321, GuestPPID: 1,
		WorkingDirectory: "/data/data/com.termux/files/usr"}
	cpu.syscallHandler = func(cpu *CPU, immediate uint16) (bool, error) {
		if immediate != 0 {
			return false, fmt.Errorf("unsupported SVC immediate %#x", immediate)
		}
		return handleProcessSyscallWithFilesystem(cpu, result, linked.Filesystem, linked.WorkingDirectory)
	}
	argc, err := linked.Memory.ReadUint(linked.StackPointer, 8)
	if err != nil || argc > processMaxArgs {
		t.Fatalf("read Bionic startup argc=%d err=%v", argc, err)
	}
	argv := linked.StackPointer + 8
	envp := argv + (argc+1)*8
	envpStart := envp
	foundEnvEnd := false
	for index := 0; index < processMaxEnv; index++ {
		entry, readErr := linked.Memory.ReadUint(envp+uint64(index)*8, 8)
		if readErr != nil {
			t.Fatalf("read Bionic startup envp[%d]: %v", index, readErr)
		}
		if entry == 0 {
			envp += uint64(index+1) * 8
			foundEnvEnd = true
			break
		}
	}
	if !foundEnvEnd {
		t.Fatal("Bionic startup envp has no terminator")
	}
	kernelArguments, err := linked.Memory.ReadUint(linked.TLS+24, 8)
	if err != nil || kernelArguments != processKernelArgsBase {
		t.Fatalf("TLS_SLOT_BIONIC_PREINIT=%#x err=%v; want KAB at %#x", kernelArguments, err, processKernelArgsBase)
	}
	for _, field := range []struct {
		offset uint64
		width  int
		want   uint64
	}{{0, 4, argc}, {8, 8, argv}, {16, 8, envpStart}, {24, 8, envp}, {32, 8, 0}} {
		got, readErr := linked.Memory.ReadUint(kernelArguments+field.offset, field.width)
		if readErr != nil || got != field.want {
			t.Fatalf("Bionic KAB +%#x=%#x err=%v; want %#x",
				field.offset, got, readErr, field.want)
		}
	}
	var randomAddress uint64
	for offset := uint64(0); offset < 64*16; offset += 16 {
		tag, readErr := linked.Memory.ReadUint(envp+offset, 8)
		if readErr != nil {
			t.Fatalf("read Bionic auxv tag at %#x: %v", envp+offset, readErr)
		}
		value, readErr := linked.Memory.ReadUint(envp+offset+8, 8)
		if readErr != nil {
			t.Fatalf("read Bionic auxv value at %#x: %v", envp+offset+8, readErr)
		}
		if tag == linuxATRandom {
			randomAddress = value
			break
		}
		if tag == linuxATNull {
			break
		}
	}
	if randomAddress == 0 || !linked.Memory.Covers(randomAddress, 16) {
		t.Fatalf("Bionic startup AT_RANDOM pointer=%#x is not a mapped 16-byte block", randomAddress)
	}
	stackGuard, err := linked.Memory.ReadUint(linked.TLS+40, 8)
	if err != nil {
		t.Fatalf("read Bionic TLS stack guard: %v", err)
	}
	stackGuardRandom, err := linked.Memory.ReadUint(randomAddress, 8)
	if err != nil || stackGuard != stackGuardRandom {
		t.Fatalf("Bionic TLS stack guard=%#x err=%v; want AT_RANDOM word %#x", stackGuard, err, stackGuardRandom)
	}
	pthreadSelf := bionic.ExportedSymbols["pthread_self"]
	if pthreadSelf == 0 {
		t.Fatal("Bionic pthread_self export is missing")
	}
	thread, err := cpu.Call(pthreadSelf, returnAddress, stackTop, nil, nil)
	if err != nil || thread != processThreadBase {
		t.Fatalf("real Bionic pthread_self()=%#x err=%v; want pthread_internal_t %#x",
			thread, err, processThreadBase)
	}
	t.Logf("real Bionic pthread_self resolves TLS to pthread_internal_t %#x", thread)
	libcELF, err := elf.NewFile(bytes.NewReader(libc))
	if err != nil {
		t.Fatal(err)
	}
	initArray, err := libcELF.DynValue(elf.DT_INIT_ARRAY)
	if err != nil || len(initArray) == 0 {
		t.Fatalf("Bionic libc init array=%v err=%v", initArray, err)
	}
	initArraySize, err := libcELF.DynValue(elf.DT_INIT_ARRAYSZ)
	if err != nil || len(initArraySize) == 0 {
		t.Fatalf("Bionic libc init array size=%v err=%v", initArraySize, err)
	}
	for offset := uint64(0); offset+8 <= initArraySize[0]; offset += 8 {
		initializer, readErr := linked.Memory.ReadUint(bionic.Base+initArray[0]+offset, 8)
		if readErr != nil {
			t.Fatalf("read Bionic initializer at offset %#x: %v", offset, readErr)
		}
		if initializer == 0 || initializer == ^uint64(0) {
			continue
		}
		if _, callErr := cpu.Call(initializer, returnAddress, stackTop, nil, nil); callErr != nil {
			t.Fatalf("Bionic libc initializer %#x: %v; KAB=%#x auxv=%#x x0=%#x x1=%#x x2=%#x callers=%s",
				initializer, callErr, kernelArguments, envp, cpu.X[0], cpu.X[1], cpu.X[2], linkedProcessBacktrace(linked, cpu))
		}
		t.Logf("ran Bionic libc initializer %#x", initializer)
	}
	for _, size := range []uint64{1, 16, 128, 128, 1024, 4096, 65536} {
		pointer, callErr := cpu.Call(bionic.ExportedSymbols["malloc"], returnAddress, stackTop, []uint64{size}, nil)
		if callErr != nil || pointer == 0 || !linked.Memory.Covers(pointer, size) {
			t.Fatalf("Bionic malloc(%d)=%#x mapped=%v err=%v", size, pointer,
				linked.Memory.Covers(pointer, size), callErr)
		}
		if writeErr := linked.Memory.WriteUint(pointer+size-1, 1, 0x5a); writeErr != nil {
			t.Fatalf("touch Bionic malloc(%d) payload at %#x: %v", size, pointer+size-1, writeErr)
		}
		if _, callErr := cpu.Call(bionic.ExportedSymbols["free"], returnAddress, stackTop, []uint64{pointer}, nil); callErr != nil {
			t.Fatalf("Bionic free(%#x) after malloc(%d): %v; pc=%s lr=%s sp=%#x x0=%#x x10=%#x callers=%s",
				pointer, size, callErr, linkedProcessAddress(linked, cpu.PC-4),
				linkedProcessAddress(linked, cpu.X[30]), cpu.SP, cpu.X[0], cpu.X[10],
				linkedProcessBacktrace(linked, cpu))
		}
	}
	largeAllocation, err := cpu.Call(bionic.ExportedSymbols["malloc"], returnAddress, stackTop, []uint64{1 << 20}, nil)
	if err != nil || largeAllocation == 0 || !linked.Memory.Covers(largeAllocation, 1<<20) {
		t.Fatalf("Bionic malloc(1048576)=%#x mapped=%v err=%v", largeAllocation,
			linked.Memory.Covers(largeAllocation, 1<<20), err)
	}
	if writeErr := linked.Memory.WriteUint(largeAllocation+(1<<20)-1, 1, 0x5a); writeErr != nil {
		t.Fatalf("touch large Bionic allocation at %#x: %v", largeAllocation+(1<<20)-1, writeErr)
	}
	if _, err := cpu.Call(bionic.ExportedSymbols["free"], returnAddress, stackTop, []uint64{largeAllocation}, nil); err != nil {
		t.Fatalf("Bionic free(1 MiB pointer %#x): %v; pc=%s callers=%s",
			largeAllocation, err, linkedProcessAddress(linked, cpu.PC-4), linkedProcessBacktrace(linked, cpu))
	}
	t.Log("Bionic malloc/free sizes 1..65536 and 1 MiB pass after libc initialization")
}

func TestRunVirtualShellDispatchesRealTermuxELFThroughGuestLinker(t *testing.T) {
	termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if termuxPath == "" || libcPath == "" {
		t.Skip("set Termux ARM64 process and Bionic libc fixtures to run the shell-to-ELF integration")
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := NewAndroidGuestSystemProfileFromArchive(androidGuestSystemProfileArchiveForTest(t,
		26, AndroidABIArm64V8A, map[string][]byte{"libc.so": libc}))
	if err != nil {
		t.Fatalf("create Android Bionic system profile: %v", err)
	}
	libc[0] = 0
	profileBytes, err := profile.OpenLibrary("libc.so")
	if err != nil || !bytes.HasPrefix(profileBytes, []byte{0x7f, 'E', 'L', 'F'}) {
		t.Fatalf("system profile did not keep its owned ELF bytes: prefix=%x err=%v", profileBytes[:min(4, len(profileBytes))], err)
	}
	profileBytes[0] = 0
	profileBytes, err = profile.OpenLibrary("libc.so")
	if err != nil || !bytes.HasPrefix(profileBytes, []byte{0x7f, 'E', 'L', 'F'}) {
		t.Fatalf("system profile exposed mutable library bytes: prefix=%x err=%v", profileBytes[:min(4, len(profileBytes))], err)
	}
	const prefix = "/data/data/com.termux/files/usr"
	const script = prefix + "/tmp/run-update-alternatives.sh"
	const binary = prefix + "/bin/update-alternatives"
	files := &testWritableProcessFiles{
		files: map[string][]byte{
			script:                  []byte("#!/system/bin/bash\nupdate-alternatives --help\n"),
			binary:                  termux,
			prefix + "/lib/libc.so": []byte("application ROM must not replace system libc"),
		},
		modes: map[string]uint32{binary: 0o755},
		directories: map[string]bool{"/data": true, "/data/data": true, "/data/data/com.termux": true,
			"/data/data/com.termux/files": true, prefix: true, prefix + "/bin": true, prefix + "/tmp": true},
	}
	request := VirtualSubprocessRequest{
		Executable: "/system/bin/bash", Arguments: []string{"bash", script},
		WorkingDirectory: prefix,
		Environment:      []string{"HOME=" + prefix + "/home", "PREFIX=" + prefix, "PATH=" + prefix + "/bin"},
		Filesystem:       files,
	}
	linkOptions := NewGuestProcessLinkOptionsWithSystemProfile(files, prefix, binary, profile)
	request.ProcessLinkOptions = &linkOptions
	result := RunVirtualProcess(request)
	if result.ExitCode != 0 || !strings.Contains(string(result.Stdout), "Usage: update-alternatives") ||
		!strings.Contains(string(result.Stdout), "Options:") || len(result.Stderr) != 0 || result.Steps < 12_000 {
		t.Fatalf("shell-to-ELF process result: exit=%d steps=%d stdout=%q stderr=%q",
			result.ExitCode, result.Steps, string(result.Stdout), string(result.Stderr))
	}
	if len(result.GuestELFAttempts) != 1 ||
		result.GuestELFAttempts[0].Executable != prefix+"/bin/update-alternatives" ||
		result.GuestELFAttempts[0].ExitCode != 0 || result.GuestELFAttempts[0].Steps < 12_000 {
		t.Fatalf("shell-to-ELF attempt trace=%+v; want one successful Termux ELF run", result.GuestELFAttempts)
	}
	if linkOptions.SystemProfile != profile || profile.Identity() != "android-api26-arm64-v8a" ||
		!equalStrings(profile.LibraryNames(), []string{"libc.so"}) ||
		string(files.files[prefix+"/lib/libc.so"]) != "application ROM must not replace system libc" {
		t.Fatalf("Android system profile resolution changed app ROM state: profile=%q libraries=%v",
			profile.Identity(), profile.LibraryNames())
	}
	t.Logf("shell dispatched real Termux ELF through %s without consuming app ROM libc: exit=%d, %d ARM64 instructions (%d in ELF), %d output bytes",
		profile.Identity(), result.ExitCode, result.Steps, result.GuestELFAttempts[0].Steps, len(result.Stdout))
}

func TestAndroidGuestSystemProfileRejectsInvalidIdentityAndNonPlatformSONAME(t *testing.T) {
	if _, err := NewAndroidGuestSystemProfile(20, AndroidABIArm64V8A, map[string][]byte{"libc.so": []byte{1}}); err == nil ||
		!strings.Contains(err.Error(), "API level") {
		t.Fatalf("API 20 profile error=%v; want unsupported API level", err)
	}
	if _, err := NewAndroidGuestSystemProfile(26, "x86_64", map[string][]byte{"libc.so": []byte{1}}); err == nil ||
		!strings.Contains(err.Error(), "ABI") {
		t.Fatalf("x86_64 profile error=%v; want unsupported ABI", err)
	}
	if _, err := NewAndroidGuestSystemProfile(26, AndroidABIArm64V8A, map[string][]byte{"../libc.so": []byte{1}}); err == nil ||
		!strings.Contains(err.Error(), "allowed Android system library SONAME") {
		t.Fatalf("path-like system SONAME error=%v; want rejection", err)
	}
}

func TestRunRealTermuxUpdateAlternativesInstallPersistsGuestState(t *testing.T) {
	termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if termuxPath == "" || libcPath == "" {
		t.Skip("set APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE and APKC_ANDROID_BIONIC_LIBC_FIXTURE to run the real Termux ARM64 process")
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "/data/data/com.termux/files/usr"
	nano := prefix + "/bin/nano"
	files := &testWritableProcessFiles{
		files: map[string][]byte{nano: []byte("#!/system/bin/sh\n")},
		modes: map[string]uint32{nano: 0o755},
		directories: map[string]bool{
			"/data": true, "/data/data": true, "/data/data/com.termux": true,
			"/data/data/com.termux/files": true, prefix: true, prefix + "/bin": true,
			prefix + "/etc": true, prefix + "/etc/alternatives": true,
			prefix + "/var": true, prefix + "/var/lib": true, prefix + "/var/lib/dpkg": true,
			prefix + "/var/lib/dpkg/alternatives": true,
		},
	}
	argv := []string{"update-alternatives", "--install", prefix + "/bin/editor", "editor", nano, "20"}
	linked, err := LinkDynamicProcess(withoutELFSectionHeaders(termux), argv,
		[]string{"HOME=/data/data/com.termux/files/home", "PREFIX=" + prefix, "PATH=" + prefix + "/bin"}, ProcessLinkOptions{
			OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
				if request.Needed != "libc.so" {
					return nil, fmt.Errorf("fixture has no guest library %s", request.Needed)
				}
				return libc, nil
			},
			Builtins:         []ProcessBuiltinLibrary{testBionicLibdlProvider()},
			Filesystem:       files,
			WorkingDirectory: prefix,
		})
	if err != nil {
		t.Fatalf("link real Termux update-alternatives --install: %v", err)
	}
	argc, err := linked.Memory.ReadUint(linked.StackPointer, 8)
	if err != nil || argc != uint64(len(argv)) {
		t.Fatalf("guest argc=%d, err=%v; want %d", argc, err, len(argv))
	}
	for index, want := range argv {
		address, err := linked.Memory.ReadUint(linked.StackPointer+8+uint64(index)*8, 8)
		if err != nil {
			t.Fatal(err)
		}
		if got := readStackString(t, linked.Memory, address); got != want {
			t.Fatalf("guest argv[%d]=%q; want %q", index, got, want)
		}
	}
	result, err := RunLinkedProcess(linked)
	if err != nil {
		t.Fatalf("execute real Termux update-alternatives --install: %v", err)
	}
	wantOutput := "update-alternatives: using " + nano + " to provide " + prefix + "/bin/editor (editor) in auto mode\n"
	if result.ExitCode != 0 || string(result.Stdout) != wantOutput || len(result.Stderr) != 0 || result.Steps < 100_000 {
		t.Fatalf("unexpected --install result: exit=%d steps=%d stdout=%q stderr=%q",
			result.ExitCode, result.Steps, string(result.Stdout), string(result.Stderr))
	}
	statePath := prefix + "/var/lib/dpkg/alternatives/editor"
	logPath := prefix + "/var/log/alternatives.log"
	if string(files.files[nano]) != "#!/system/bin/sh\n" || len(files.files[statePath]) == 0 || len(files.files[logPath]) == 0 {
		t.Fatalf("--install did not persist all expected guest files: %v", files.files)
	}
	wantLinks := map[string]string{
		prefix + "/etc/alternatives/editor": prefix + "/bin/nano",
		prefix + "/bin/editor":              prefix + "/etc/alternatives/editor",
	}
	if len(files.links) != len(wantLinks) {
		t.Fatalf("guest alternatives links=%v; want %v", files.links, wantLinks)
	}
	for path, target := range wantLinks {
		if files.links[path] != target {
			t.Fatalf("guest link %q points to %q; want %q", path, files.links[path], target)
		}
	}
	wantMissingPaths := []string{
		"/dev/urandom",
		"/proc/sys/vm/overcommit_memory",
		"/sys/devices/system/cpu/online",
		"/dev/__properties__",
		"/dev/__properties__",
		prefix + "/var/lib/dpkg/alternatives/editor",
		prefix + "/etc/alternatives/editor",
		prefix + "/etc/alternatives/editor",
		prefix + "/etc/alternatives/editor",
		prefix + "/bin/editor",
		prefix + "/bin/editor",
	}
	if !equalStrings(result.MissingPaths, wantMissingPaths) {
		t.Fatalf("--install queried unexpected missing guest paths: %v", result.MissingPaths)
	}
	t.Logf("executed real Termux --install to completion: exit=%d, %d ARM64 instructions, %d state bytes, %d log bytes, %d guest symlinks",
		result.ExitCode, result.Steps, len(files.files[statePath]), len(files.files[logPath]), len(files.links))
}

func TestLinkDynamicProcessRejectsUnavailableVersionedSymbol(t *testing.T) {
	termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE")
	libcPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if termuxPath == "" || libcPath == "" {
		t.Skip("set Termux PIE and Bionic libc fixtures to test versioned dependency diagnostics")
	}
	termux, err := os.ReadFile(termuxPath)
	if err != nil {
		t.Fatal(err)
	}
	libc, err := os.ReadFile(libcPath)
	if err != nil {
		t.Fatal(err)
	}
	libdl := testBionicLibdlProvider()
	for version := range libdl.Exports {
		if version.Name == "dlsym" {
			delete(libdl.Exports, version)
		}
	}
	_, err = LinkDynamicProcess(withoutELFSectionHeaders(termux), []string{"update-alternatives"}, nil, ProcessLinkOptions{
		OpenLibrary: func(ProcessLibraryRequest) ([]byte, error) { return libc, nil },
		Builtins:    []ProcessBuiltinLibrary{libdl},
	})
	if err == nil || !strings.Contains(err.Error(), `unresolved ELF import "dlsym" version "LIBC" from "libdl.so"`) {
		t.Fatalf("missing versioned libdl symbol error=%v", err)
	}
}

func TestLinkDynamicProcessReportsUnavailableDependencies(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE"))
	if err != nil {
		t.Skip("set APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE to test dynamic process dependency diagnostics")
	}
	_, err = LinkDynamicProcess(withoutELFSectionHeaders(data), []string{"update-alternatives"}, nil, ProcessLinkOptions{})
	if err == nil || !strings.Contains(err.Error(), "needs libc.so, but no guest library opener is configured") {
		t.Fatalf("missing libc error=%v", err)
	}
}

func TestNewGuestProcessLinkOptionsResolvesOnlyNamedGuestLibraries(t *testing.T) {
	const prefix = "/data/data/com.example.app/files/usr"
	guestLib := []byte("guest ELF bytes")
	nearExecutableLib := []byte("main executable directory library")
	files := &testWritableProcessFiles{files: map[string][]byte{
		prefix + "/lib/libexample.so": guestLib,
		prefix + "/bin/libnear.so":    nearExecutableLib,
	}}
	options := NewGuestProcessLinkOptions(files, prefix, prefix+"/bin/probe")
	if options.Filesystem != files || options.WorkingDirectory != prefix || options.OpenLibrary == nil ||
		len(options.Builtins) != 2 || options.Builtins[0].SONAME != "libdl.so" ||
		options.Builtins[1].SONAME != "liblog.so" || options.guestLogs == nil {
		t.Fatalf("guest link options do not carry bounded filesystem, libdl and Go liblog providers: %+v", options)
	}
	contents, err := options.OpenLibrary(ProcessLibraryRequest{
		Needed: "libexample.so", RunPath: []string{prefix + "/lib"},
	})
	if err != nil || !bytes.Equal(contents, guestLib) {
		t.Fatalf("open guest RUNPATH library = %q, %v; want exact guest bytes", contents, err)
	}
	contents, err = options.OpenLibrary(ProcessLibraryRequest{
		ExecutablePath: prefix + "/bin/probe", Needed: "libnear.so",
	})
	if err != nil || !bytes.Equal(contents, nearExecutableLib) {
		t.Fatalf("open library next to the actual guest executable = %q, %v", contents, err)
	}
	if _, err := options.OpenLibrary(ProcessLibraryRequest{Needed: "../libc.so", RunPath: []string{prefix + "/lib"}}); err == nil ||
		!strings.Contains(err.Error(), "invalid guest library name") {
		t.Fatalf("traversing SONAME error = %v; want rejected guest library name", err)
	}
	if _, err := options.OpenLibrary(ProcessLibraryRequest{Needed: "libhost.so", RunPath: []string{"/system/lib64"}}); err == nil ||
		!strings.Contains(err.Error(), "bounded guest library paths") {
		t.Fatalf("unavailable system library error = %v; want bounded guest-path failure", err)
	}
}

func TestAndroidGuestLiblogBuffersWritesInGo(t *testing.T) {
	logs := &guestSystemLogStore{}
	builtin := androidGuestLiblog(logs)
	writeSymbol := builtin.Exports[SymbolVersion{Name: "__android_log_buf_write"}]
	write := builtin.Functions[writeSymbol.Address]
	if write == nil || writeSymbol.Address == 0 {
		t.Fatal("Go liblog provider did not export __android_log_buf_write")
	}
	memory := NewMemory()
	if err := memory.Map(0x1000, []byte("Termux\x00tty attached\x00")); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(memory)
	cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3] = 3, 4, 0x1000, 0x1007
	if err := write(cpu); err != nil {
		t.Fatalf("Go liblog write callback: %v", err)
	}
	entries := logs.snapshot()
	if cpu.X[0] != 1 || len(entries) != 1 || entries[0] != (GuestSystemLogEntry{
		Function: "__android_log_buf_write", Buffer: 3, Priority: 4, Tag: "Termux", Message: "tty attached",
	}) {
		t.Fatalf("Go liblog result: return=%d entries=%+v", cpu.X[0], entries)
	}
}

func TestLinkDynamicProcessRejectsUnrelatedInterpreter(t *testing.T) {
	data := minimalStaticPIEWithInterpreter()
	path := []byte("/system/bin/evil\x00")
	program := data[64+56 : 64+2*56]
	copy(data[0x180:], path)
	// Keep the interpreter segment bounded to the replacement path.
	put64(program[32:], uint64(len(path)))
	put64(program[40:], uint64(len(path)))
	if _, err := LinkDynamicProcess(data, []string{"guest"}, nil, ProcessLinkOptions{}); err == nil ||
		!strings.Contains(err.Error(), "unsupported process interpreter") {
		t.Fatalf("unrelated PT_INTERP error=%v", err)
	}
}

func TestRunDynamicallyLinkedPIEThroughGoImportHandler(t *testing.T) {
	var calls int
	const trampoline = uint64(0x30000000)
	builtin := ProcessBuiltinLibrary{
		SONAME: "libgo.so",
		Exports: map[SymbolVersion]DynamicSymbol{
			{Name: "guest_log"}: {Address: trampoline, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT},
		},
		Functions: map[uint64]ImportFunc{
			trampoline: func(cpu *CPU) error {
				if cpu.X[0] != 42 {
					return fmt.Errorf("guest_log received %#x, want 42", cpu.X[0])
				}
				calls++
				cpu.X[0] = 0
				return nil
			},
		},
	}
	linked, err := LinkDynamicProcess(minimalDynamicPIEWithBuiltinImport(),
		[]string{"/data/local/tmp/dynamic-probe"}, []string{"ANDROID_ROOT=/system"},
		ProcessLinkOptions{Builtins: []ProcessBuiltinLibrary{builtin}})
	if err != nil {
		t.Fatalf("link synthetic dynamic PIE: %v", err)
	}
	if linked.clearTIDAddress != processThreadBase+processThreadTIDOffset {
		t.Fatalf("initial clear-TID address=%#x; want main pthread tid at %#x",
			linked.clearTIDAddress, processThreadBase+processThreadTIDOffset)
	}
	result, err := RunLinkedProcess(linked)
	if err != nil {
		t.Fatalf("execute synthetic dynamic PIE: %v", err)
	}
	if calls != 1 || result.ExitCode != 0 || result.Steps != 7 || len(result.Stdout) != 0 || len(result.Stderr) != 0 {
		t.Fatalf("dynamic PIE run: calls=%d result=%+v; want one import call, exit 0, seven guest steps", calls, result)
	}
	if tid, readErr := linked.Memory.ReadUint(linked.clearTIDAddress, 4); readErr != nil || tid != 0 {
		t.Fatalf("main Bionic TID after process exit=%d err=%v; want kernel-style clear to zero", tid, readErr)
	}
	t.Logf("Go linked and executed a PT_INTERP PIE entry, dispatched one Go export, and exited in %d ARM64 instructions",
		result.Steps)
}

func TestRunDynamicallyLinkedPIEReadsAttachedGuestFilesystem(t *testing.T) {
	data := minimalDynamicPIEWithBuiltinImport()
	const (
		entry      = 0x100
		pathOffset = 0x180
		buffer     = 0x1c0
	)
	program := []uint32{
		0x58000510, // ldr x16, [literal GOT slot]
		0xd2800540, // movz x0, #42
		0xd63f0200, // blr x16
		0x92800c60, // movn x0, #99 (AT_FDCWD)
		0xd2803001, // movz x1, #pathOffset
		0xf2a80001, // movk x1, #0x4000, lsl #16
		0xd2800002, // movz x2, #0 (O_RDONLY)
		0xd2800708, // movz x8, #56 (openat)
		0xd4000001, // svc #0
		0xaa0003f3, // mov x19, x0 (save fd)
		0xd2803801, // movz x1, #buffer
		0xf2a80001, // movk x1, #0x4000, lsl #16
		0xd2800162, // movz x2, #11
		0xd28007e8, // movz x8, #63 (read)
		0xd4000001, // svc #0
		0xaa0003e2, // mov x2, x0 (bytes read)
		0xd2800020, // movz x0, #1 (stdout)
		0xd2800808, // movz x8, #64 (write)
		0xd4000001, // svc #0
		0xaa1303e0, // mov x0, x19
		0xd2800728, // movz x8, #57 (close)
		0xd4000001, // svc #0
		0xd2800000, // movz x0, #0
		0xd2800ba8, // movz x8, #93 (exit)
		0xd4000001, // svc #0
	}
	for i, word := range program {
		binary.LittleEndian.PutUint32(data[entry+i*4:], word)
	}
	copy(data[pathOffset:], "/data/app/files/notes.txt\x00")
	filesystem := testVirtualFiles{"/data/app/files/notes.txt": []byte("hello guest")}
	linked, err := LinkDynamicProcess(data, []string{"/data/app/bin/probe"}, nil, ProcessLinkOptions{
		Filesystem: filesystem, WorkingDirectory: "/data/app/files",
		Builtins: []ProcessBuiltinLibrary{{
			SONAME: "libgo.so",
			Exports: map[SymbolVersion]DynamicSymbol{
				{Name: "guest_log"}: {Address: 0x30000000, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT},
			},
			Functions: map[uint64]ImportFunc{0x30000000: func(cpu *CPU) error {
				if cpu.X[0] != 42 {
					return fmt.Errorf("guest_log received %#x, want 42", cpu.X[0])
				}
				cpu.X[0] = 0
				return nil
			}},
		}},
	})
	if err != nil {
		t.Fatalf("link dynamic PIE with guest filesystem: %v", err)
	}
	result, err := RunLinkedProcess(linked)
	if err != nil {
		t.Fatalf("run dynamic PIE with guest filesystem: %v", err)
	}
	if result.ExitCode != 0 || string(result.Stdout) != "hello guest" || len(result.Stderr) != 0 || len(result.MissingPaths) != 0 {
		t.Fatalf("dynamic PIE guest file result: exit=%d stdout=%q stderr=%q missing=%q",
			result.ExitCode, result.Stdout, result.Stderr, result.MissingPaths)
	}
}

func TestRunDynamicallyLinkedPIEWritesAttachedGuestFilesystem(t *testing.T) {
	data := minimalDynamicPIEWithBuiltinImport()
	const (
		entry      = 0x100
		pathOffset = 0x180
		buffer     = 0x1c0
	)
	program := []uint32{
		0x58000510, // ldr x16, [literal GOT slot]
		0xd2800540, // movz x0, #42
		0xd63f0200, // blr x16
		0x92800c60, // movn x0, #99 (AT_FDCWD)
		0xd2803001, // movz x1, #pathOffset
		0xf2a80001, // movk x1, #0x4000, lsl #16
		0xd2804822, // movz x2, #0x241 (O_WRONLY|O_CREAT|O_TRUNC)
		0xd2803003, // movz x3, #0600
		0xd2800708, // movz x8, #56 (openat)
		0xd4000001, // svc #0
		0xaa0003f3, // mov x19, x0 (save fd)
		0xd2803801, // movz x1, #buffer
		0xf2a80001, // movk x1, #0x4000, lsl #16
		0xd2800162, // movz x2, #11
		0xd2800808, // movz x8, #64 (write)
		0xd4000001, // svc #0
		0xaa1303e0, // mov x0, x19
		0xd2800728, // movz x8, #57 (close)
		0xd4000001, // svc #0
		0xd2800000, // movz x0, #0
		0xd2800ba8, // movz x8, #93 (exit)
		0xd4000001, // svc #0
	}
	for i, word := range program {
		binary.LittleEndian.PutUint32(data[entry+i*4:], word)
	}
	copy(data[pathOffset:], "/data/app/files/written.txt\x00")
	copy(data[buffer:], "hello write")
	filesystem := &testWritableProcessFiles{
		files: make(map[string][]byte), modes: make(map[string]uint32),
	}
	linked, err := LinkDynamicProcess(data, []string{"/data/app/bin/probe"}, nil, ProcessLinkOptions{
		Filesystem: filesystem, WorkingDirectory: "/data/app/files",
		Builtins: []ProcessBuiltinLibrary{{
			SONAME: "libgo.so",
			Exports: map[SymbolVersion]DynamicSymbol{
				{Name: "guest_log"}: {Address: 0x30000000, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT},
			},
			Functions: map[uint64]ImportFunc{0x30000000: func(cpu *CPU) error {
				if cpu.X[0] != 42 {
					return fmt.Errorf("guest_log received %#x, want 42", cpu.X[0])
				}
				cpu.X[0] = 0
				return nil
			}},
		}},
	})
	if err != nil {
		t.Fatalf("link dynamic PIE with writable guest filesystem: %v", err)
	}
	result, err := RunLinkedProcess(linked)
	if err != nil {
		t.Fatalf("run dynamic PIE with writable guest filesystem: %v", err)
	}
	if result.ExitCode != 0 || len(result.Stderr) != 0 || len(result.MissingPaths) != 0 {
		t.Fatalf("dynamic PIE guest write result: exit=%d stderr=%q missing=%q",
			result.ExitCode, result.Stderr, result.MissingPaths)
	}
	if got := string(filesystem.files["/data/app/files/written.txt"]); got != "hello write" {
		t.Fatalf("dynamic PIE wrote %q, want hello write", got)
	}
	if got := filesystem.modes["/data/app/files/written.txt"]; got != 0o600 {
		t.Fatalf("dynamic PIE file mode=%#o, want 0600", got)
	}
	t.Logf("Go linked and executed a PT_INTERP PIE that created, wrote, and closed a private guest file in %d ARM64 instructions",
		result.Steps)
}

func minimalDynamicPIEWithBuiltinImport() []byte {
	const (
		fileSize     = 0x400
		programOff   = 64
		programSize  = 56
		dynamicOff   = 0x200
		dynamicCount = 10
		strtabOff    = 0x2c0
		symtabOff    = 0x2e0
		relaOff      = 0x340
		interpOff    = 0x380
		entry        = 0x100
		gotSlot      = 0x1a0
	)
	data := make([]byte, fileSize)
	copy(data, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(data[16:], uint16(elf.ET_DYN))
	binary.LittleEndian.PutUint16(data[18:], uint16(elf.EM_AARCH64))
	binary.LittleEndian.PutUint32(data[20:], 1)
	binary.LittleEndian.PutUint64(data[24:], entry)
	binary.LittleEndian.PutUint64(data[32:], programOff)
	binary.LittleEndian.PutUint16(data[52:], 64)
	binary.LittleEndian.PutUint16(data[54:], programSize)
	binary.LittleEndian.PutUint16(data[56:], 3)
	putProgram := func(index int, kind elf.ProgType, flags elf.ProgFlag, offset, address, size, align uint64) {
		row := data[programOff+index*programSize : programOff+(index+1)*programSize]
		binary.LittleEndian.PutUint32(row, uint32(kind))
		binary.LittleEndian.PutUint32(row[4:], uint32(flags))
		binary.LittleEndian.PutUint64(row[8:], offset)
		binary.LittleEndian.PutUint64(row[16:], address)
		binary.LittleEndian.PutUint64(row[24:], address)
		binary.LittleEndian.PutUint64(row[32:], size)
		binary.LittleEndian.PutUint64(row[40:], size)
		binary.LittleEndian.PutUint64(row[48:], align)
	}
	putProgram(0, elf.PT_LOAD, elf.PF_R|elf.PF_W|elf.PF_X, 0, 0, fileSize, 0x1000)
	putProgram(1, elf.PT_DYNAMIC, elf.PF_R|elf.PF_W, dynamicOff, dynamicOff, dynamicCount*16, 8)
	interpreter := []byte("/system/bin/linker64\x00")
	putProgram(2, elf.PT_INTERP, elf.PF_R, interpOff, interpOff, uint64(len(interpreter)), 1)
	copy(data[interpOff:], interpreter)

	strings := []byte("\x00libgo.so\x00guest_log\x00")
	copy(data[strtabOff:], strings)
	// SysV DT_HASH: one bucket and two symbols (the null symbol plus guest_log).
	binary.LittleEndian.PutUint32(data[0x2a0:], 1)
	binary.LittleEndian.PutUint32(data[0x2a4:], 2)
	binary.LittleEndian.PutUint32(data[0x2a8:], 1)
	// DT_SYMTAB entry 1 is a global function import named guest_log.
	symbol := data[symtabOff+24 : symtabOff+48]
	binary.LittleEndian.PutUint32(symbol, uint32(len("\x00libgo.so\x00")))
	symbol[4] = 0x12 // STB_GLOBAL | STT_FUNC
	// R_AARCH64_JUMP_SLOT writes the Go trampoline into the guest GOT slot.
	binary.LittleEndian.PutUint64(data[relaOff:], gotSlot)
	binary.LittleEndian.PutUint64(data[relaOff+8:], uint64(1)<<32|1026)

	entries := [][2]uint64{
		{uint64(elf.DT_HASH), 0x2a0},
		{uint64(elf.DT_SYMTAB), symtabOff},
		{uint64(elf.DT_SYMENT), 24},
		{uint64(elf.DT_STRTAB), strtabOff},
		{uint64(elf.DT_STRSZ), uint64(len(strings))},
		{uint64(elf.DT_NEEDED), 1},
		{uint64(elf.DT_JMPREL), relaOff},
		{uint64(elf.DT_PLTRELSZ), 24},
		{uint64(elf.DT_PLTREL), uint64(elf.DT_RELA)},
		{uint64(elf.DT_NULL), 0},
	}
	for i, item := range entries {
		binary.LittleEndian.PutUint64(data[dynamicOff+i*16:], item[0])
		binary.LittleEndian.PutUint64(data[dynamicOff+i*16+8:], item[1])
	}
	words := []uint32{
		0x58000510, // ldr x16, [literal GOT slot]
		0xd2800540, // movz x0, #42
		0xd63f0200, // blr x16
		0xd2800000, // movz x0, #0
		0xd2800ba8, // movz x8, #93 (exit)
		0xd4000001, // svc #0
	}
	for i, word := range words {
		binary.LittleEndian.PutUint32(data[entry+i*4:], word)
	}
	return data
}

func testBionicLibdlProvider() ProcessBuiltinLibrary {
	type versionedName struct{ name, version string }
	names := []versionedName{
		{"dlerror", "LIBC"},
		{"dlopen", "LIBC"},
		{"dlsym", "LIBC"},
		{"dlclose", "LIBC"},
		{"android_get_application_target_sdk_version", "LIBC_PLATFORM"},
	}
	builtin := ProcessBuiltinLibrary{
		SONAME: "libdl.so", Exports: make(map[SymbolVersion]DynamicSymbol, len(names)),
		Functions: make(map[uint64]ImportFunc, len(names)),
	}
	for i, item := range names {
		address := uint64(0x30000000 + i*16)
		builtin.Exports[SymbolVersion{Name: item.name, Version: item.version}] = DynamicSymbol{
			Address: address, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
		}
		name := item.name
		builtin.Functions[address] = func(*CPU) error {
			return fmt.Errorf("Go libdl.%s semantics are not implemented", name)
		}
	}
	return builtin
}

func imageSONames(images []*Image) []string {
	names := make([]string, len(images))
	for i, image := range images {
		names[i] = image.SONAME
	}
	return names
}

func builtinSONames(builtins []ProcessBuiltinLibrary) []string {
	names := make([]string, len(builtins))
	for i, builtin := range builtins {
		names[i] = builtin.SONAME
	}
	return names
}

func put64(dst []byte, value uint64) {
	dst[0] = byte(value)
	dst[1] = byte(value >> 8)
	dst[2] = byte(value >> 16)
	dst[3] = byte(value >> 24)
	dst[4] = byte(value >> 32)
	dst[5] = byte(value >> 40)
	dst[6] = byte(value >> 48)
	dst[7] = byte(value >> 56)
}
