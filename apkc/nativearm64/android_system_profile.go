package nativearm64

import (
	"bytes"
	"debug/elf"
	"fmt"
	"io/fs"
	"sort"
)

// AndroidABIArm64V8A names the only Android ABI executed by this Go runner.
const AndroidABIArm64V8A = "arm64-v8a"

// AndroidGuestSystemProfile stores the Android system ELF files selected for one guest API/ABI.
// It is separate from an application's private filesystem and owns every byte it receives.
type AndroidGuestSystemProfile struct {
	apiLevel  int
	abi       string
	libraries map[string][]byte
}

// NewAndroidGuestSystemProfile validates and copies system libraries for a specific Android
// guest. The ARM64 Go runner currently accepts only arm64-v8a libraries and platform SONAMEs.
func NewAndroidGuestSystemProfile(apiLevel int, abi string, libraries map[string][]byte) (*AndroidGuestSystemProfile, error) {
	if apiLevel < 21 || apiLevel > 100 {
		return nil, fmt.Errorf("Android system profile API level %d is outside the supported range 21..100", apiLevel)
	}
	if abi != AndroidABIArm64V8A {
		return nil, fmt.Errorf("Android system profile ABI %q is unsupported; want %q", abi, AndroidABIArm64V8A)
	}
	if len(libraries) == 0 {
		return nil, fmt.Errorf("Android system profile has no ELF libraries")
	}
	if len(libraries) > processMaxLibraries {
		return nil, fmt.Errorf("Android system profile contains %d libraries; limit is %d", len(libraries), processMaxLibraries)
	}
	owned := make(map[string][]byte, len(libraries))
	var profileBytes uint64
	for soname, data := range libraries {
		if !isGuestSystemLibrary(soname) {
			return nil, fmt.Errorf("%q is not an allowed Android system library SONAME", soname)
		}
		if len(data) == 0 || uint64(len(data)) > MaxProcessFileBytes {
			return nil, fmt.Errorf("Android system library %s is empty or exceeds %d bytes", soname, MaxProcessFileBytes)
		}
		if uint64(len(data)) > processMaxMappedBytes-profileBytes {
			return nil, fmt.Errorf("Android system profile exceeds %d aggregate bytes", processMaxMappedBytes)
		}
		profileBytes += uint64(len(data))
		file, err := elf.NewFile(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("read Android system library %s: %w", soname, err)
		}
		if file.Class != elf.ELFCLASS64 || file.Data != elf.ELFDATA2LSB || file.Machine != elf.EM_AARCH64 || file.Type != elf.ET_DYN {
			return nil, fmt.Errorf("Android system library %s has unsupported ELF identity: class=%v data=%v machine=%v type=%v",
				soname, file.Class, file.Data, file.Machine, file.Type)
		}
		actualSONAME, err := file.DynString(elf.DT_SONAME)
		if err != nil || len(actualSONAME) != 1 || actualSONAME[0] != soname {
			return nil, fmt.Errorf("Android system library %s has SONAME %v (error %v)", soname, actualSONAME, err)
		}
		owned[soname] = append([]byte(nil), data...)
	}
	return &AndroidGuestSystemProfile{apiLevel: apiLevel, abi: abi, libraries: owned}, nil
}

// APILevel reports the Android release represented by this library set.
func (profile *AndroidGuestSystemProfile) APILevel() int {
	if profile == nil {
		return 0
	}
	return profile.apiLevel
}

// ABI reports the guest ABI represented by this library set.
func (profile *AndroidGuestSystemProfile) ABI() string {
	if profile == nil {
		return ""
	}
	return profile.abi
}

// Identity returns a stable label for diagnostics and process records.
func (profile *AndroidGuestSystemProfile) Identity() string {
	if profile == nil {
		return ""
	}
	return fmt.Sprintf("android-api%d-%s", profile.apiLevel, profile.abi)
}

// HasLibrary reports whether the profile contains an exact system SONAME.
func (profile *AndroidGuestSystemProfile) HasLibrary(soname string) bool {
	if profile == nil {
		return false
	}
	_, ok := profile.libraries[soname]
	return ok
}

// OpenLibrary returns owned bytes for a platform SONAME without consulting the host or app ROM.
func (profile *AndroidGuestSystemProfile) OpenLibrary(soname string) ([]byte, error) {
	if profile == nil {
		return nil, fmt.Errorf("Android system profile is unavailable: %w", fs.ErrNotExist)
	}
	if !isGuestSystemLibrary(soname) {
		return nil, fmt.Errorf("%q is not an Android system library SONAME", soname)
	}
	data, ok := profile.libraries[soname]
	if !ok {
		return nil, fmt.Errorf("Android system profile %s has no %s: %w", profile.Identity(), soname, fs.ErrNotExist)
	}
	return append([]byte(nil), data...), nil
}

// LibraryNames returns the system SONAMEs in sorted order.
func (profile *AndroidGuestSystemProfile) LibraryNames() []string {
	if profile == nil {
		return nil
	}
	names := make([]string, 0, len(profile.libraries))
	for name := range profile.libraries {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
