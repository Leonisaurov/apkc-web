package nativearm64

import (
	"debug/elf"
	"encoding/binary"
	"os"
	"strings"
	"testing"

	"github.com/ajinasokan/apkc/internal/arm64asm"
)

func TestResolvePreloadedUnversionedSymbolForVersionedBionicImport(t *testing.T) {
	provider := &Image{SONAME: "libtermux-exec-ld-preload.so", DynamicSymbols: map[SymbolVersion]DynamicSymbol{
		{Name: "execve"}: {Address: 0x70001234, Type: elf.STT_FUNC, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT},
	}}
	requirement := ImportRequirement{Name: "execve", Version: "LIBC", Library: "libc.so", Type: elf.STT_FUNC,
		Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT}
	if _, ok := ResolveDynamicImport(requirement, provider); ok {
		t.Fatal("ordinary dependency resolution incorrectly ignored the requested provider")
	}
	definition, ok := resolvePreloadedDynamicImport(requirement, provider)
	if !ok || definition.Address != 0x70001234 {
		t.Fatalf("preloaded execve definition=%+v found=%v; want the unversioned interposer", definition, ok)
	}
}

func TestReadDynamicSymbolVersions(t *testing.T) {
	image := &Image{Base: 0x10000000, MinVAddr: 0, MaxVAddr: 0x1000, Memory: make([]byte, 0x1000)}
	stringsData := []byte("\x00libc.so\x00LIBC\x00APKC_1\x00")
	putStringOffset := func(value string) uint32 {
		t.Helper()
		index := strings.Index(string(stringsData), "\x00"+value+"\x00")
		if index < 0 {
			t.Fatalf("missing fixture string %q", value)
		}
		return uint32(index + 1)
	}
	if err := image.write(image.Base+0x500, stringsData); err != nil {
		t.Fatal(err)
	}
	var versym [4]byte
	binary.LittleEndian.PutUint16(versym[0:2], 2)
	binary.LittleEndian.PutUint16(versym[2:4], versionHiddenBit|2)
	if err := image.write(image.Base+0x100, versym[:]); err != nil {
		t.Fatal(err)
	}

	var verneed [32]byte
	binary.LittleEndian.PutUint16(verneed[0:2], 1) // vn_version
	binary.LittleEndian.PutUint16(verneed[2:4], 1) // vn_cnt
	binary.LittleEndian.PutUint32(verneed[4:8], putStringOffset("libc.so"))
	binary.LittleEndian.PutUint32(verneed[8:12], 16) // vn_aux
	binary.LittleEndian.PutUint16(verneed[20:22], 0) // vna_flags
	binary.LittleEndian.PutUint16(verneed[22:24], 2) // vna_other
	binary.LittleEndian.PutUint32(verneed[24:28], putStringOffset("LIBC"))
	if err := image.write(image.Base+0x200, verneed[:]); err != nil {
		t.Fatal(err)
	}

	var verdef [28]byte
	binary.LittleEndian.PutUint16(verdef[0:2], 1)    // vd_version
	binary.LittleEndian.PutUint16(verdef[4:6], 2)    // vd_ndx
	binary.LittleEndian.PutUint16(verdef[6:8], 1)    // vd_cnt
	binary.LittleEndian.PutUint32(verdef[12:16], 20) // vd_aux
	binary.LittleEndian.PutUint32(verdef[20:24], putStringOffset("APKC_1"))
	if err := image.write(image.Base+0x300, verdef[:]); err != nil {
		t.Fatal(err)
	}

	dynamic := dynamicInfo{
		elf.DT_VERSYM: 0x100, elf.DT_VERNEED: 0x200, elf.DT_VERNEEDNUM: 1,
		elf.DT_VERDEF: 0x300, elf.DT_VERDEFNUM: 1, elf.DT_STRTAB: 0x500, elf.DT_STRSZ: uint64(len(stringsData)),
	}
	symbols := []dynSymbol{
		{name: "malloc", shndx: 0, info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_FUNC), visibility: elf.STV_DEFAULT},
		{name: "fixture_export", shndx: 1, value: 0x550,
			info: byte(elf.STB_GLOBAL)<<4 | byte(elf.STT_OBJECT), visibility: elf.STV_DEFAULT},
	}
	if err := readDynamicSymbolVersions(image, dynamic, symbols); err != nil {
		t.Fatal(err)
	}
	if symbols[0].version != "LIBC" || symbols[0].versionLib != "libc.so" || symbols[0].versionIdx != 2 ||
		symbols[0].versionHidden || symbols[0].versionFlags != 0 {
		t.Fatalf("undefined symbol version metadata=%+v", symbols[0])
	}
	if symbols[1].version != "APKC_1" || symbols[1].versionLib != "" || symbols[1].versionIdx != 2 || !symbols[1].versionHidden {
		t.Fatalf("defined symbol version metadata=%+v", symbols[1])
	}
	image.DynamicSymbols = map[SymbolVersion]DynamicSymbol{}
	image.Symbols = map[string]uint64{}
	image.ExportedSymbols = map[string]uint64{}
	recordDynamicSymbols(image, symbols)
	if got, want := image.DynamicSymbols[SymbolVersion{Name: "fixture_export", Version: "APKC_1", Index: 2, Hidden: true}], (DynamicSymbol{
		Address: image.Base + 0x550, Type: elf.STT_OBJECT, Binding: elf.STB_GLOBAL, Visibility: elf.STV_DEFAULT,
	}); got != want {
		t.Fatalf("versioned object export=%+v, want %+v", got, want)
	}

	t.Run("undefined index without provider record", func(t *testing.T) {
		bad := *image
		bad.Memory = append([]byte(nil), image.Memory...)
		var raw [2]byte
		binary.LittleEndian.PutUint16(raw[:], 3)
		if err := bad.write(bad.Base+0x100, raw[:]); err != nil {
			t.Fatal(err)
		}
		if err := readDynamicSymbolVersions(&bad, dynamic, append([]dynSymbol(nil), symbols...)); err == nil ||
			!strings.Contains(err.Error(), "missing DT_VERNEED index 3") {
			t.Fatalf("missing provider version error=%v", err)
		}
	})
}

func TestLoadRealAndroidBionicLibcVersions(t *testing.T) {
	path := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE")
	if path == "" {
		t.Skip("set APKC_ANDROID_BIONIC_LIBC_FIXTURE to an Android ARM64 libc.so from an SDK/system image")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	resolved := make(map[ImportRequirement]uint64)
	image, err := LoadAtVersioned(data, 0x20000000, func(requirement ImportRequirement) (uint64, bool) {
		if requirement.Name == "" || requirement.Library != "libdl.so" || requirement.Version == "" ||
			(requirement.Type != elf.STT_FUNC && requirement.Type != elf.STT_OBJECT) {
			return 0, false
		}
		if address, ok := resolved[requirement]; ok {
			return address, true
		}
		address := uint64(0x30000000 + len(resolved)*16)
		resolved[requirement] = address
		return address, true
	})
	if err != nil {
		t.Fatalf("load Android ARM64 Bionic libc with explicit libdl guest addresses: %v", err)
	}
	if image.SONAME != "libc.so" || !equalStrings(image.Needed, []string{"libdl.so"}) {
		t.Fatalf("Android Bionic libc metadata: SONAME=%q NEEDED=%v", image.SONAME, image.Needed)
	}
	if image.Relocations.Relative != 1313 || image.Relocations.GlobDat != 37 ||
		image.Relocations.JumpSlot != 479 || image.Relocations.Abs64 != 19 ||
		len(resolved) == 0 || len(image.DynamicSymbols) == 0 {
		t.Fatalf("Android Bionic libc load: relocations=%+v imports=%d exports=%d",
			image.Relocations, len(resolved), len(image.DynamicSymbols))
	}
	foundStrlen := false
	for symbol, definition := range image.DynamicSymbols {
		if symbol.Name == "strlen" && symbol.Version == "LIBC" && !symbol.Hidden {
			if definition.Type != elf.STT_FUNC || definition.Address != image.Base+0x1d9d0 {
				t.Fatalf("Bionic strlen definition=%+v, want FUNC at %#x", definition, image.Base+0x1d9d0)
			}
			foundStrlen = true
		}
	}
	if !foundStrlen {
		t.Fatal("Bionic libc lost the default-version strlen@@LIBC export")
	}
	strlenRequirement := ImportRequirement{Name: "strlen", Version: "LIBC", Library: "libc.so", Type: elf.STT_FUNC}
	strlenDefinition, ok := ResolveDynamicImport(strlenRequirement, image)
	if !ok || strlenDefinition.Address != image.Base+0x1d9d0 {
		t.Fatalf("resolve versioned Bionic strlen=%+v ok=%v", strlenDefinition, ok)
	}
	if _, ok := ResolveDynamicImport(ImportRequirement{Name: "strlen", Version: "LIBC", Library: "libm.so", Type: elf.STT_FUNC}, image); ok {
		t.Fatal("Bionic provider accepted an import requesting libm.so")
	}
	if _, ok := ResolveDynamicImport(ImportRequirement{Name: "strlen", Version: "MISSING", Library: "libc.so", Type: elf.STT_FUNC}, image); ok {
		t.Fatal("Bionic provider accepted an unavailable symbol version")
	}
	if _, ok := ResolveDynamicImport(ImportRequirement{Name: "strlen", Version: "LIBC", Library: "libc.so", Type: elf.STT_OBJECT}, image); ok {
		t.Fatal("Bionic provider accepted an object import for a function symbol")
	}
	findDefaultVersionedFunction := func(name string) (DynamicSymbol, bool) {
		for symbol, definition := range image.DynamicSymbols {
			if symbol.Name == name && symbol.Version == "LIBC" && !symbol.Hidden && definition.Type == elf.STT_FUNC {
				return definition, true
			}
		}
		return DynamicSymbol{}, false
	}
	strlen, ok := findDefaultVersionedFunction("strlen")
	if !ok {
		t.Fatal("Bionic default-version strlen function is missing")
	}
	const stackBase = uint64(0x70000000)
	memory := NewMemory()
	if err := memory.Map(image.Base+image.MinVAddr, image.Memory); err != nil {
		t.Fatal(err)
	}
	if err := memory.Map(stackBase, make([]byte, 4096)); err != nil {
		t.Fatal(err)
	}
	t.Run("execute_real_bionic_strlen", func(t *testing.T) {
		const textAddress = stackBase + 0x100
		if err := memory.Write(textAddress, []byte("bionic-go\x00")); err != nil {
			t.Fatal(err)
		}
		cpu := NewCPU(memory)
		got, err := cpu.Call(strlen.Address, stackBase+0xff0, stackBase+0xff0, []uint64{textAddress}, nil)
		if err != nil {
			t.Fatalf("execute Bionic strlen: %v", err)
		}
		if got != uint64(len("bionic-go")) {
			t.Logf("Bionic strlen returned %#x after %d instructions; PC=%#x X0-X8=%#x/%#x/%#x/%#x/%#x/%#x/%#x/%#x/%#x",
				got, cpu.Steps, cpu.PC, cpu.X[0], cpu.X[1], cpu.X[2], cpu.X[3], cpu.X[4], cpu.X[5], cpu.X[6], cpu.X[7], cpu.X[8])
			trace := NewCPU(memory)
			trace.PC, trace.SP, trace.X[0], trace.X[30] = strlen.Address, stackBase+0xff0, textAddress, stackBase+0xff0
			for step := 0; step < 64 && trace.PC != stackBase+0xff0; step++ {
				var instruction [4]byte
				if err := memory.Read(trace.PC, instruction[:]); err != nil {
					t.Logf("trace read: %v", err)
					break
				}
				inst, err := arm64asm.Decode(instruction[:])
				if err != nil {
					t.Logf("trace decode at %#x: %v", trace.PC, err)
					break
				}
				t.Logf("trace %02d %#x %-28s X0-X5=%#x/%#x/%#x/%#x/%#x/%#x", step, trace.PC,
					arm64asm.GNUSyntax(inst), trace.X[0], trace.X[1], trace.X[2], trace.X[3], trace.X[4], trace.X[5])
				if err := trace.step(); err != nil {
					t.Logf("trace execution: %v", err)
					break
				}
			}
			t.Fatalf("Bionic strlen=%d, want %d", got, len("bionic-go"))
		}
		t.Logf("Bionic strlen returned %d after %d AArch64 instructions", got, cpu.Steps)
	})
	t.Run("execute_real_bionic_strcmp", func(t *testing.T) {
		strcmp, ok := findDefaultVersionedFunction("strcmp")
		if !ok {
			t.Fatal("Bionic default-version strcmp function is missing")
		}
		// Different alignments exercise Bionic's bytewise CCMP path as well as its word path.
		left, right := stackBase+0x101, stackBase+0x200
		if err := memory.Write(left, []byte("bionic-go\x00")); err != nil {
			t.Fatal(err)
		}
		if err := memory.Write(right, []byte("bionic-go\x00")); err != nil {
			t.Fatal(err)
		}
		cpu := NewCPU(memory)
		got, err := cpu.Call(strcmp.Address, stackBase+0xff0, stackBase+0xff0, []uint64{left, right}, nil)
		if err != nil || got != 0 {
			t.Fatalf("Bionic strcmp(equal)=%d, err=%v; want zero", int64(got), err)
		}
		if err := memory.Write(right, []byte("bionic-h\x00")); err != nil {
			t.Fatal(err)
		}
		got, err = cpu.Call(strcmp.Address, stackBase+0xff0, stackBase+0xff0, []uint64{left, right}, nil)
		if err != nil || int64(got) >= 0 {
			t.Fatalf("Bionic strcmp(\"bionic-go\", \"bionic-h\")=%d, err=%v; want negative", int64(got), err)
		}
		t.Logf("Bionic strcmp equal/different strings returned 0/%d", int64(got))
	})
	t.Run("execute_real_bionic_strcpy", func(t *testing.T) {
		strcpy, ok := findDefaultVersionedFunction("strcpy")
		if !ok {
			t.Fatal("Bionic default-version strcpy function is missing")
		}
		source, destination := stackBase+0x100, stackBase+0x300
		if err := memory.Write(source, []byte("bionic-go\x00")); err != nil {
			t.Fatal(err)
		}
		cpu := NewCPU(memory)
		got, err := cpu.Call(strcpy.Address, stackBase+0xff0, stackBase+0xff0, []uint64{destination, source}, nil)
		if err != nil || got != destination {
			t.Fatalf("Bionic strcpy return=%#x, err=%v; want destination %#x", got, err, destination)
		}
		buffer := make([]byte, len("bionic-go")+1)
		if err := memory.Read(destination, buffer); err != nil {
			t.Fatal(err)
		}
		if string(buffer) != "bionic-go\x00" {
			t.Fatalf("Bionic strcpy output=%q, want NUL-terminated input", buffer)
		}
		t.Logf("Bionic strcpy copied %d bytes through guest memory", len(buffer))
	})
	t.Run("execute_real_bionic_memory_primitives", func(t *testing.T) {
		const sourceText = "guest-memory-primitives-0123456789"
		source, destination := stackBase+0x400, stackBase+0x500
		if err := memory.Write(source, []byte(sourceText)); err != nil {
			t.Fatal(err)
		}
		memcpy, ok := findDefaultVersionedFunction("memcpy")
		if !ok {
			t.Fatal("Bionic default-version memcpy function is missing")
		}
		cpu := NewCPU(memory)
		got, err := cpu.Call(memcpy.Address, stackBase+0xff0, stackBase+0xff0,
			[]uint64{destination, source, uint64(len(sourceText))}, nil)
		if err != nil || got != destination {
			t.Fatalf("Bionic memcpy return=%#x, err=%v; want destination %#x", got, err, destination)
		}
		buffer := make([]byte, len(sourceText))
		if err := memory.Read(destination, buffer); err != nil || string(buffer) != sourceText {
			t.Fatalf("Bionic memcpy output=%q, err=%v; want %q", buffer, err, sourceText)
		}

		memmove, ok := findDefaultVersionedFunction("memmove")
		if !ok {
			t.Fatal("Bionic default-version memmove function is missing")
		}
		if err := memory.Write(destination, []byte(sourceText)); err != nil {
			t.Fatal(err)
		}
		got, err = NewCPU(memory).Call(memmove.Address, stackBase+0xff0, stackBase+0xff0,
			[]uint64{destination + 3, destination, uint64(len(sourceText) - 3)}, nil)
		if err != nil || got != destination+3 {
			t.Fatalf("Bionic overlapping memmove return=%#x, err=%v", got, err)
		}
		buffer = make([]byte, len(sourceText))
		if err := memory.Read(destination, buffer); err != nil || string(buffer) != sourceText[:3]+sourceText[:len(sourceText)-3] {
			t.Fatalf("Bionic overlapping memmove output=%q, err=%v", buffer, err)
		}

		memset, ok := findDefaultVersionedFunction("memset")
		if !ok {
			t.Fatal("Bionic default-version memset function is missing")
		}
		got, err = NewCPU(memory).Call(memset.Address, stackBase+0xff0, stackBase+0xff0,
			[]uint64{destination, 0xa5, 16}, nil)
		if err != nil || got != destination {
			t.Fatalf("Bionic memset return=%#x, err=%v; want destination %#x", got, err, destination)
		}
		buffer = make([]byte, 16)
		if err := memory.Read(destination, buffer); err != nil {
			t.Fatal(err)
		}
		for i, value := range buffer {
			if value != 0xa5 {
				t.Fatalf("Bionic memset byte %d=%#x, want 0xa5", i, value)
			}
		}

		memcmp, ok := findDefaultVersionedFunction("memcmp")
		if !ok {
			t.Fatal("Bionic default-version memcmp function is missing")
		}
		left, right := stackBase+0x700, stackBase+0x800
		if err := memory.Write(left, []byte("guest-buffer\x00")); err != nil {
			t.Fatal(err)
		}
		if err := memory.Write(right, []byte("guest-buffer\x00")); err != nil {
			t.Fatal(err)
		}
		got, err = NewCPU(memory).Call(memcmp.Address, stackBase+0xff0, stackBase+0xff0,
			[]uint64{left, right, uint64(len("guest-buffer"))}, nil)
		if err != nil || got != 0 {
			t.Fatalf("Bionic memcmp(equal)=%d, err=%v; want zero", int64(got), err)
		}
		if err := memory.Write(right, []byte("guest-buffet\x00")); err != nil {
			t.Fatal(err)
		}
		got, err = NewCPU(memory).Call(memcmp.Address, stackBase+0xff0, stackBase+0xff0,
			[]uint64{left, right, uint64(len("guest-buffer"))}, nil)
		if err != nil || int64(got) >= 0 {
			t.Fatalf("Bionic memcmp(different)=%d, err=%v; want negative", int64(got), err)
		}
		t.Logf("executed real Bionic memcpy, overlapping memmove, memset and memcmp against guest memory; memcmp returned %d", int64(got))
	})
	if termuxPath := os.Getenv("APKC_TERMUX_UPDATE_ALTERNATIVES_FIXTURE"); termuxPath != "" {
		t.Run("relocate_real_termux_pie_against_bionic_exports", func(t *testing.T) {
			data, err := os.ReadFile(termuxPath)
			if err != nil {
				t.Fatal(err)
			}
			linked, err := LoadAtVersioned(data, 0x50000000, func(requirement ImportRequirement) (uint64, bool) {
				definition, ok := ResolveDynamicImport(requirement, image)
				return definition.Address, ok
			})
			if err != nil {
				t.Fatalf("relocate real update-alternatives against Android Bionic exports: %v", err)
			}
			if len(linked.ImportRequirements) != 64 || len(linked.Imports) != 64 ||
				linked.Relocations.Relative != 20 || linked.Relocations.GlobDat != 4 || linked.Relocations.JumpSlot != 60 {
				t.Fatalf("Termux linked against Bionic: relocations=%+v imports=%d requirements=%d",
					linked.Relocations, len(linked.Imports), len(linked.ImportRequirements))
			}
			t.Logf("relocated all %d Termux imports against real libc.so exports at guest base %#x",
				len(linked.ImportRequirements), image.Base)
		})
	}
	t.Logf("loaded Android Bionic libc with %d versioned libdl imports, %d dynamic exports and relocations=%+v",
		len(image.ImportRequirements), len(image.DynamicSymbols), image.Relocations)
}
