package nativearm64

import (
	"archive/zip"
	"bytes"
	"debug/elf"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
)

// AndroidABIArm64V8A names the only Android ABI executed by this Go runner.
const AndroidABIArm64V8A = "arm64-v8a"

// MaxAndroidGuestSystemProfileArchiveBytes bounds the compressed ZIP read by the preview runtime.
const MaxAndroidGuestSystemProfileArchiveBytes = processMaxMappedBytes + (1 << 20)

const androidGuestSystemProfileManifestBytes = 64 << 10

type androidGuestSystemProfileArchiveManifest struct {
	Version   int      `json:"version"`
	APILevel  int      `json:"apiLevel"`
	ABI       string   `json:"abi"`
	Libraries []string `json:"libraries"`
}

// NewAndroidGuestSystemProfileFromArchive reads the versioned ZIP package used by `apkc preview
// --perfil-sistema`. The archive contains profile.json and one lib/<SONAME> entry per declared
// Android platform library. It rejects undeclared files and size/path ambiguity before accepting
// any ELF bytes.
func NewAndroidGuestSystemProfileFromArchive(data []byte) (*AndroidGuestSystemProfile, error) {
	if err := validateAndroidSystemProfileArchiveSize(uint64(len(data))); err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("read Android system profile ZIP: %w", err)
	}
	if len(reader.File) == 0 || len(reader.File) > processMaxLibraries+1 {
		return nil, fmt.Errorf("Android system profile archive has %d entries; limit is %d",
			len(reader.File), processMaxLibraries+1)
	}
	entries := make(map[string]*zip.File, len(reader.File))
	for _, entry := range reader.File {
		if entry == nil || entry.Name == "" || strings.ContainsAny(entry.Name, "\\\x00") ||
			strings.HasPrefix(entry.Name, "/") || strings.Contains(entry.Name, "../") || entry.FileInfo().IsDir() {
			return nil, fmt.Errorf("Android system profile archive has unsafe entry %q", entry.Name)
		}
		if _, exists := entries[entry.Name]; exists {
			return nil, fmt.Errorf("Android system profile archive repeats entry %q", entry.Name)
		}
		entries[entry.Name] = entry
	}
	manifestEntry := entries["profile.json"]
	if manifestEntry == nil {
		return nil, fmt.Errorf("Android system profile archive has no profile.json")
	}
	manifestData, err := readAndroidSystemProfileArchiveEntry(manifestEntry, androidGuestSystemProfileManifestBytes)
	if err != nil {
		return nil, fmt.Errorf("read Android system profile manifest: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(manifestData))
	decoder.DisallowUnknownFields()
	var manifest androidGuestSystemProfileArchiveManifest
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decode Android system profile manifest: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("Android system profile manifest has trailing data")
	}
	if manifest.Version != 1 {
		return nil, fmt.Errorf("Android system profile archive version %d is unsupported", manifest.Version)
	}
	if len(manifest.Libraries) == 0 || len(manifest.Libraries) > processMaxLibraries {
		return nil, fmt.Errorf("Android system profile manifest has %d libraries; limit is %d",
			len(manifest.Libraries), processMaxLibraries)
	}
	if len(entries) != len(manifest.Libraries)+1 {
		return nil, fmt.Errorf("Android system profile archive has %d files for %d declared libraries",
			len(entries)-1, len(manifest.Libraries))
	}
	libraries := make(map[string][]byte, len(manifest.Libraries))
	var profileBytes uint64
	for _, soname := range manifest.Libraries {
		if !isGuestSystemLibrary(soname) {
			return nil, fmt.Errorf("%q is not an allowed Android system library SONAME", soname)
		}
		if _, exists := libraries[soname]; exists {
			return nil, fmt.Errorf("Android system profile manifest repeats library %q", soname)
		}
		entry := entries["lib/"+soname]
		if entry == nil {
			return nil, fmt.Errorf("Android system profile archive is missing lib/%s", soname)
		}
		if entry.UncompressedSize64 == 0 || entry.UncompressedSize64 > MaxProcessFileBytes ||
			entry.UncompressedSize64 > processMaxMappedBytes-profileBytes {
			return nil, fmt.Errorf("Android system profile exceeds the per-file or aggregate library size limit")
		}
		profileBytes += entry.UncompressedSize64
		library, err := readAndroidSystemProfileArchiveEntry(entry, MaxProcessFileBytes)
		if err != nil {
			return nil, fmt.Errorf("read Android system library %s: %w", soname, err)
		}
		libraries[soname] = library
	}
	for name := range entries {
		if name == "profile.json" {
			continue
		}
		if !strings.HasPrefix(name, "lib/") {
			return nil, fmt.Errorf("Android system profile archive has undeclared entry %q", name)
		}
		if _, ok := libraries[strings.TrimPrefix(name, "lib/")]; !ok {
			return nil, fmt.Errorf("Android system profile archive has undeclared entry %q", name)
		}
	}
	return newAndroidGuestSystemProfile(manifest.APILevel, manifest.ABI, libraries, false)
}

func validateAndroidSystemProfileArchiveSize(size uint64) error {
	if size == 0 || size > MaxAndroidGuestSystemProfileArchiveBytes {
		return fmt.Errorf("Android system profile archive is empty or exceeds %d bytes",
			MaxAndroidGuestSystemProfileArchiveBytes)
	}
	return nil
}

func readAndroidSystemProfileArchiveEntry(entry *zip.File, limit uint64) ([]byte, error) {
	if entry == nil || entry.UncompressedSize64 == 0 || entry.UncompressedSize64 > limit {
		return nil, fmt.Errorf("uncompressed entry size is empty or exceeds %d bytes", limit)
	}
	file, err := entry.Open()
	if err != nil {
		return nil, err
	}
	data := make([]byte, int(entry.UncompressedSize64))
	_, readErr := io.ReadFull(file, data)
	if readErr == nil {
		var trailing [1]byte
		n, eof := io.ReadFull(file, trailing[:])
		if n != 0 || eof != io.EOF {
			readErr = fmt.Errorf("ZIP entry has trailing bytes or invalid CRC: %v", eof)
		}
	}
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if uint64(len(data)) != entry.UncompressedSize64 || uint64(len(data)) > limit {
		return nil, fmt.Errorf("uncompressed entry size %d does not match declared size %d",
			len(data), entry.UncompressedSize64)
	}
	return data, nil
}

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
	return newAndroidGuestSystemProfile(apiLevel, abi, libraries, true)
}

func newAndroidGuestSystemProfile(apiLevel int, abi string, libraries map[string][]byte, copyData bool) (*AndroidGuestSystemProfile, error) {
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
		if copyData {
			data = append([]byte(nil), data...)
		}
		owned[soname] = data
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
