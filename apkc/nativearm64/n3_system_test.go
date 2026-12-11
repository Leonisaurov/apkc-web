package nativearm64

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func n3ProfileArchive(t *testing.T, libs map[string][]byte, private []string, corrupt bool) []byte {
	t.Helper()
	m := androidGuestSystemProfileArchiveManifest{Version: 2, APILevel: 26, ABI: AndroidABIArm64V8A, PrivateLibraries: private, SHA256: map[string]string{}, Source: "TEST ONLY: compiled ARM64 namespace fixtures"}
	for n, b := range libs {
		m.Libraries = append(m.Libraries, n)
		h := sha256.Sum256(b)
		m.SHA256[n] = hex.EncodeToString(h[:])
		if corrupt {
			m.SHA256[n] = strings.Repeat("0", 64)
		}
	}
	sort.Strings(m.Libraries)
	raw, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	put := func(n string, b []byte) {
		f, e := w.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	put("profile.json", raw)
	for _, n := range m.Libraries {
		put("lib/"+n, libs[n])
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}
func TestN3PrivateSystemGraph(t *testing.T) {
	dir := os.Getenv("APKC_N3_FIXTURES")
	if dir == "" {
		t.Skip("set APKC_N3_FIXTURES")
	}
	read := func(n string) []byte {
		b, e := os.ReadFile(filepath.Join(dir, n))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	public, private, app, direct := read("libOpenSLES.so"), read("libn3private.so"), read("libn3consumer.so"), read("libn3direct.so")
	libs := map[string][]byte{"libOpenSLES.so": public, "libn3private.so": private}
	archive := n3ProfileArchive(t, libs, []string{"libn3private.so"}, false)
	profile, e := NewAndroidGuestSystemProfileFromArchive(archive)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = NewAndroidGuestSystemProfileFromArchive(n3ProfileArchive(t, libs, []string{"libn3private.so"}, true)); e == nil || !strings.Contains(e.Error(), "SHA-256 mismatch") {
		t.Fatalf("tampered profile accepted: %v", e)
	}
	if _, e = NewAndroidGuestSystemProfileFromArchive(n3ProfileArchive(t, libs, nil, false)); e == nil {
		t.Fatal("undeclared private SONAME accepted")
	}
	if _, e = profile.OpenLibrary("libn3private.so"); e == nil {
		t.Fatal("private direct profile read accepted")
	}
	t.Run("JNI", func(t *testing.T) {
		g, e := NewGuest(26)
		if e != nil {
			t.Fatal(e)
		}
		if e = g.SetAndroidSystemProfile(profile); e != nil {
			t.Fatal(e)
		}
		calls := 0
		resolver := func(string) ([]byte, error) { calls++; return private, nil }
		if _, _, e = g.LoadLibraryWithResolver("libn3private.so", private, resolver); e == nil {
			t.Fatal("private root accepted")
		}
		if _, _, e = g.LoadLibraryWithResolver("libalias.so", private, resolver); e == nil {
			t.Fatal("private alias accepted")
		}
		if _, _, e = g.LoadLibraryWithResolver("libn3direct.so", direct, resolver); e == nil || !strings.Contains(e.Error(), "private system library") {
			t.Fatalf("private DT_NEEDED accepted: %v", e)
		}
		img, v, e := g.LoadLibraryWithResolver("libn3consumer.so", app, resolver)
		if e != nil {
			t.Fatal(e)
		}
		result, e := g.Call(img.ExportedSymbols["Java_apkc_N2_probe"], nil, nil)
		if e != nil || result != 42 || v != 0x10006 || calls != 0 {
			t.Fatalf("result=%d v=%#x calls=%d err=%v", result, v, calls, e)
		}
		ptr, e := g.allocate(256)
		if e != nil {
			t.Fatal(e)
		}
		if e = writeCString(g.memory, ptr, "libn3private.so"); e != nil {
			t.Fatal(e)
		}
		if handle, e := g.Call(g.stub("dlopen"), []uint64{ptr, guestRTLDNow | guestRTLDNoLoad}, nil); e != nil || handle != 0 {
			t.Fatalf("private loaded handle leaked: %#x %v", handle, e)
		}
		if e = writeCString(g.memory, ptr, "private_answer"); e != nil {
			t.Fatal(e)
		}
		if addr, e := g.Call(g.stub("dlsym"), []uint64{g.loaded["libn3private.so"].Base, ptr}, nil); e != nil || addr != 0 {
			t.Fatalf("private symbol leaked %#x %v", addr, e)
		}
		t.Logf("JNI: graph=%v, constructor chain 19+20+2+1=%d, JNI=%#x, APK resolver calls=%d, mapped=%d", g.libraryOrder, result, v, calls, g.imageBytes)
	})
	t.Run("missing_private_no_fallback", func(t *testing.T) {
		p, e := NewAndroidGuestSystemProfileFromArchive(n3ProfileArchive(t, map[string][]byte{"libOpenSLES.so": public}, nil, false))
		if e != nil {
			t.Fatal(e)
		}
		g, _ := NewGuest(26)
		if e = g.SetAndroidSystemProfile(p); e != nil {
			t.Fatal(e)
		}
		calls := 0
		_, _, e = g.LoadLibraryWithResolver("libn3consumer.so", app, func(string) ([]byte, error) { calls++; return private, nil })
		if e == nil || !strings.Contains(e.Error(), "libn3private.so") || calls != 0 || g.imageBytes != 0 {
			t.Fatalf("err=%v calls=%d mapped=%d", e, calls, g.imageBytes)
		}
	})
	t.Run("process", func(t *testing.T) {
		calls := 0
		p, e := LinkDynamicProcess(read("n3-process"), []string{"n3-process"}, nil, ProcessLinkOptions{SystemProfile: profile, OpenLibrary: func(r ProcessLibraryRequest) ([]byte, error) { calls++; return nil, os.ErrNotExist }})
		if e != nil {
			t.Fatal(e)
		}
		result, e := RunLinkedProcess(p)
		if e != nil || result.ExitCode != 42 || calls != 0 {
			t.Fatalf("exit=%d calls=%d err=%v", result.ExitCode, calls, e)
		}
		t.Logf("ARM64 PIE exit=%d steps=%d system=%v", result.ExitCode, result.Steps, imageSONames(p.Libraries))
	})
}

func TestN3RealBionicMath(t *testing.T) {
	libcPath, libmPath := os.Getenv("APKC_ANDROID_BIONIC_LIBC_FIXTURE"), os.Getenv("APKC_N3_LIBM_FIXTURE")
	if libcPath == "" || libmPath == "" {
		t.Skip("set real SDK26 libc/libm paths")
	}
	libcData, e := os.ReadFile(libcPath)
	if e != nil {
		t.Fatal(e)
	}
	libmData, e := os.ReadFile(libmPath)
	if e != nil {
		t.Fatal(e)
	}
	// Relocate libc against explicitly unexecuted libdl trampolines; isolated math
	// functions do not need Bionic startup or a system service. Any unexpected call traps.
	libc, e := LoadAtVersioned(libcData, 0x10000000, func(r ImportRequirement) (uint64, bool) { return 0x30000000, r.Library == "libdl.so" })
	if e != nil {
		t.Fatal(e)
	}
	libm, e := LoadAtVersioned(libmData, 0x11000000, func(r ImportRequirement) (uint64, bool) { v, ok := ResolveDynamicImport(r, libc); return v.Address, ok })
	if e != nil {
		t.Fatal(e)
	}
	mem := NewMemory()
	for _, i := range []*Image{libc, libm} {
		if e = mem.Map(i.Base+i.MinVAddr, i.Memory); e != nil {
			t.Fatal(e)
		}
	}
	const stack = 0x70000000
	if e = mem.Map(stack, make([]byte, 65536)); e != nil {
		t.Fatal(e)
	}
	inputs := []float64{-3.75, -2.5, -0.5, math.Copysign(0, -1), 0, 0.5, 2.5, 3.75, 1e20, math.Inf(-1), math.Inf(1), math.NaN()}
	cases := []struct {
		n   string
		ref func(float64) float64
	}{{"fabs", math.Abs}, {"ceil", math.Ceil}, {"floor", math.Floor}, {"trunc", math.Trunc}, {"sqrt", math.Sqrt}}
	count := 0
	steps := uint64(0)
	for _, c := range cases {
		for _, single := range []bool{false, true} {
			name := c.n
			if single {
				name += "f"
			}
			addr := libm.ExportedSymbols[name]
			if addr == 0 {
				t.Fatal("missing " + name)
			}
			for _, input := range inputs {
				cpu := NewCPU(mem)
				arg := Float64Argument(input)
				want := c.ref(input)
				if single {
					arg = Float32Argument(float32(input))
					want = float64(float32(c.ref(float64(float32(input)))))
				}
				_, raw, e := cpu.CallWithFP(addr, stack+0xfff0, stack+0xfff0, nil, []ScalarFloatArgument{arg})
				if e != nil {
					t.Fatalf("%s(%v): %v", name, input, e)
				}
				got := math.Float64frombits(raw)
				if single {
					got = float64(math.Float32frombits(uint32(raw)))
				}
				if !(math.IsNaN(got) && math.IsNaN(want)) && math.Float64bits(got) != math.Float64bits(want) {
					t.Fatalf("%s(%v)=%v (%x) want %v (%x)", name, input, got, math.Float64bits(got), want, math.Float64bits(want))
				}
				count++
				steps += cpu.Steps
			}
		}
	}
	t.Logf("real Bionic libm: %d float/double comparisons, %d ARM64 instructions, libc=%x libm=%x", count, steps, sha256.Sum256(libcData), sha256.Sum256(libmData))
}

func TestN3ProfileFromSystemImage(t *testing.T) {
	path := os.Getenv("APKC_N3_REAL_PROFILE")
	if path == "" {
		t.Skip("set APKC_N3_REAL_PROFILE from SDK image acquisition")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	profile, e := NewAndroidGuestSystemProfileFromArchive(raw)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("actual image profile source=%s public+private libraries=%d private=%d bytes=%d sha256=%x", profile.source, len(profile.libraries), len(profile.private), len(raw), sha256.Sum256(raw))
	for _, name := range []string{"libOpenSLES.so", "libEGL.so", "libcamera2ndk.so", "libmediandk.so"} {
		data, e := profile.OpenLibrary(name)
		if e != nil {
			t.Logf("UNAVAILABLE %s: %v", name, e)
			continue
		}
		g, e := NewGuest(26)
		if e != nil {
			t.Fatal(e)
		}
		if e = g.SetAndroidSystemProfile(profile); e != nil {
			t.Fatal(e)
		}
		_, _, e = g.LoadLibraryWithResolver(name, data, func(n string) ([]byte, error) {
			return nil, fmt.Errorf("APK resolver must not provide system dependency %s", n)
		})
		if e != nil {
			t.Logf("REAL SERVICE BLOCK %s: %v", name, e)
		} else {
			t.Logf("REAL DSO LINK/INITIALIZERS completed %s (service functions not exercised)", name)
		}
	}
}

func TestN3PlatformSONAMEs(t *testing.T) {
	for _, name := range []string{"ld-android.so", "android.hardware.graphics.mapper@2.0.so", "android.hidl.base@1.0.so", "libstagefright_xmlparser@1.0.so"} {
		if !validProfileSONAME(name) {
			t.Errorf("rejecting valid platform SONAME %s", name)
		}
	}
	for _, name := range []string{"../libc.so", "android../libc.so", "android.foo/bar.so", "lib..so", "libx\\evil.so", "libx.so\n"} {
		if validProfileSONAME(name) {
			t.Errorf("accepting unsafe SONAME %q", name)
		}
	}
}
