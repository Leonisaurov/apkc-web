package nativearm64

import (
	"debug/elf"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// NewGuestProcessLinkOptions builds a dynamic-link configuration that reads dependencies through
// the guest filesystem only. It searches the executable's directory, the working directory, and
// absolute or working-directory-relative RUNPATH/RPATH entries. Android system libraries that are
// not stored in the app ROM must be supplied by the Android guest profile's library opener.
func NewGuestProcessLinkOptions(filesystem VirtualFileSystem, workingDirectory, executable string) ProcessLinkOptions {
	return NewGuestProcessLinkOptionsWithSystemProfile(filesystem, workingDirectory, executable, nil)
}

// NewGuestProcessLinkOptionsWithSystemProfile keeps APK libraries in the app ROM and resolves
// Android platform SONAMEs from the selected in-memory system profile.
func NewGuestProcessLinkOptionsWithSystemProfile(filesystem VirtualFileSystem, workingDirectory, executable string,
	profile *AndroidGuestSystemProfile) ProcessLinkOptions {
	workingDirectory = cleanGuestWorkingDirectory(workingDirectory)
	executable = cleanGuestExecutablePath(workingDirectory, executable)
	builtins := []ProcessBuiltinLibrary{}
	var guestLogs *guestSystemLogStore
	if profile == nil || !profile.HasLibrary("libdl.so") {
		builtins = append(builtins, androidGuestLibdl())
	}
	if profile == nil || !profile.HasLibrary("liblog.so") {
		guestLogs = &guestSystemLogStore{}
		builtins = append(builtins, androidGuestLiblog(guestLogs))
	}
	return ProcessLinkOptions{
		OpenLibrary: func(request ProcessLibraryRequest) ([]byte, error) {
			if filesystem == nil {
				return nil, fmt.Errorf("guest filesystem is unavailable")
			}
			if request.Needed == "" || strings.ContainsAny(request.Needed, "/\\\x00") ||
				request.Needed == "." || request.Needed == ".." {
				return nil, fmt.Errorf("invalid guest library name %q", request.Needed)
			}
			candidates := make([]string, 0, len(request.RunPath)+len(request.RPath)+4)
			seen := make(map[string]bool)
			add := func(directory string) {
				if directory == "" || strings.ContainsAny(directory, "\x00*") || strings.Contains(directory, "$ORIGIN") || strings.Contains(directory, "${ORIGIN}") {
					return
				}
				if !path.IsAbs(directory) {
					directory = path.Join(workingDirectory, directory)
				}
				candidate := path.Clean(path.Join(directory, request.Needed))
				if len(candidate) > processMaxPathBytes || seen[candidate] || len(candidates) >= 32 {
					return
				}
				seen[candidate] = true
				candidates = append(candidates, candidate)
			}
			for _, directory := range request.RunPath {
				add(directory)
			}
			for _, directory := range request.RPath {
				add(directory)
			}
			mainExecutable := request.ExecutablePath
			if mainExecutable == "" {
				mainExecutable = executable
			} else {
				mainExecutable = cleanGuestExecutablePath(workingDirectory, mainExecutable)
			}
			add(path.Dir(mainExecutable))
			add(path.Join(workingDirectory, "lib"))
			add(workingDirectory)

			var lastErr error
			for _, candidate := range candidates {
				contents, err := readGuestProcessFile(filesystem, candidate)
				if err == nil {
					return contents, nil
				}
				lastErr = err
				if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
					return nil, fmt.Errorf("read %s: %w", candidate, err)
				}
			}
			if lastErr != nil {
				return nil, fmt.Errorf("%s not found in bounded guest library paths %v (last error: %w)",
					request.Needed, candidates, lastErr)
			}
			return nil, fmt.Errorf("%s has no bounded guest library search paths", request.Needed)
		},
		Builtins:         builtins,
		Overrides:        androidGuestTimeOverrides(),
		guestLogs:        guestLogs,
		SystemProfile:    profile,
		Filesystem:       filesystem,
		WorkingDirectory: workingDirectory,
	}
}

func cleanGuestWorkingDirectory(workingDirectory string) string {
	if workingDirectory == "" {
		return "/"
	}
	if !path.IsAbs(workingDirectory) {
		workingDirectory = "/" + workingDirectory
	}
	return path.Clean(workingDirectory)
}

func cleanGuestExecutablePath(workingDirectory, executable string) string {
	if executable == "" {
		return workingDirectory
	}
	if !path.IsAbs(executable) {
		executable = path.Join(workingDirectory, executable)
	}
	return path.Clean(executable)
}

func readGuestProcessFile(filesystem VirtualFileSystem, guestPath string) ([]byte, error) {
	var contents []byte
	var err error
	if processFiles, ok := filesystem.(VirtualProcessFileSystem); ok {
		contents, err = processFiles.ReadProcessFile(guestPath)
	} else {
		contents, err = filesystem.ReadFile(guestPath)
	}
	if err != nil {
		return nil, err
	}
	if uint64(len(contents)) > MaxProcessFileBytes {
		return nil, fmt.Errorf("guest process file exceeds %d bytes: %w", MaxProcessFileBytes,
			ErrVirtualShellSourceTooLarge)
	}
	return contents, nil
}

func androidGuestLibdl() ProcessBuiltinLibrary {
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
	for index, item := range names {
		address := uint64(0x30000000 + index*16)
		builtin.Exports[SymbolVersion{Name: item.name, Version: item.version}] = DynamicSymbol{
			Address: address, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
		}
		name := item.name
		builtin.Functions[address] = func(*CPU) error {
			return fmt.Errorf("guest libdl.%s requires dynamic loader and constructor support", name)
		}
	}
	return builtin
}
