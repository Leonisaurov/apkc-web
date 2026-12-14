package nativearm64

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

const (
	probeStubBase                   = uint64(0x20000000)
	probeStop                       = uint64(0x21000000)
	probeVM                         = uint64(0x22000000)
	probeJNIEnv                     = uint64(0x22001000)
	probeVMTable                    = uint64(0x22002000)
	probeJNITable                   = uint64(0x22003000)
	probeRefs                       = uint64(0x22010000)
	probeStack                      = uint64(0x23000000)
	probeHeap                       = uint64(0x24000000)
	maxGuestHeapSize                = uint64(64 << 20)
	maxGuestJNIByteArraySize        = maxGuestHeapSize - 4096
	probeTLS                        = uint64(0x29000000)
	probeMethodIDBase               = uint64(0x2a000000)
	probeFieldIDBase                = uint64(0x2b000000)
	probePlatformGlobalBase         = uint64(0x28000000)
	probePlatformFileBase           = uint64(0x28001000)
	probeErrnoOffset                = uint64(0x100)
	probeHeapSize                   = uint64(1 << 20)
	maxGuestImageMemory      uint64 = 128 << 20
	maxGuestLocalRefs               = 4096
	maxGuestGlobalRefs              = 4096
	maxGuestFileDescriptors         = 4096
	maxGuestPthreadKeys      uint32 = 1024
	maxGuestMemoryOperation         = uint64(16 << 20)
)

// NativeMethod is a native function resolved through RegisterNatives or a Java_* ELF export.
type NativeMethod struct {
	Class, Name, Signature string
	Entry                  uint64
	Symbol, Library        string
}

// GuestLog is an Android log call captured without forwarding guest pointers to the host.
type GuestLog struct {
	Priority int32
	Tag      string
	Format   string
}

// GuestBitmap is the bounded pixel store exposed through the AndroidBitmap NDK calls.
type GuestBitmap struct {
	Width, Height, Stride, Format uint32
	pixels                        []byte
	pixelsAddress                 uint64
	locked                        bool
}

// GuestString stores Java's UTF-16 code units behind an opaque JNI reference.
type GuestString struct{ UTF16 []uint16 }

// String returns the Unicode text represented by this guest string.
func (s *GuestString) String() string {
	if s == nil {
		return ""
	}
	return string(utf16.Decode(s.UTF16))
}

// PixelBytes returns a copy of the bitmap's RGBA_8888 pixel data.
func (b *GuestBitmap) PixelBytes() []byte { return append([]byte(nil), b.pixels...) }

// RGBAAt returns one pixel without exposing the guest-owned backing slice.
func (b *GuestBitmap) RGBAAt(x, y uint32) (r, g, bl, a byte, ok bool) {
	if b == nil || x >= b.Width || y >= b.Height || b.Stride < b.Width*4 {
		return 0, 0, 0, 0, false
	}
	offset := uint64(y)*uint64(b.Stride) + uint64(x)*4
	if offset+4 > uint64(len(b.pixels)) {
		return 0, 0, 0, 0, false
	}
	return b.pixels[offset], b.pixels[offset+1], b.pixels[offset+2], b.pixels[offset+3], true
}

// SetRGBAAt updates one pixel in the bounded guest bitmap.
func (b *GuestBitmap) SetRGBAAt(x, y uint32, r, g, bl, a byte) bool {
	if b == nil || x >= b.Width || y >= b.Height || b.Stride < b.Width*4 {
		return false
	}
	offset := uint64(y)*uint64(b.Stride) + uint64(x)*4
	if offset+4 > uint64(len(b.pixels)) {
		return false
	}
	b.pixels[offset], b.pixels[offset+1], b.pixels[offset+2], b.pixels[offset+3] = r, g, bl, a
	return true
}

type loadedNativeSymbol struct {
	Entry   uint64
	Library string
}

type guestObjectRef struct {
	identity any
	class    string
}

type guestPendingException struct {
	class   string
	message string
	object  any
}

type guestFileDescriptor struct {
	kind    string
	pty     *guestPTY
	ptySide guestPTYSide
	binder  *guestBinderDevice
}

type guestProcess struct {
	waitStatus uint32
	exited     bool
}

// VirtualSubprocessRequest describes one command passed to the Go guest process backend.
// Executable, arguments, environment and working directory stay guest data; no host process is run.
type VirtualFileSystem interface {
	// ReadFile reads a guest path. The implementation must not consult host paths.
	ReadFile(path string) ([]byte, error)
}

// VirtualProcessFileSystem optionally gives a native process a larger bounded file budget than
// shell source reads. Implementations must keep the same guest-only namespace as VirtualFileSystem.
type VirtualProcessFileSystem interface {
	ReadProcessFile(path string) ([]byte, error)
}

// VirtualProcessWriteFileSystem optionally commits one whole guest process file after a write
// syscall. Implementations must persist or copy data before returning and must never use host paths.
type VirtualProcessWriteFileSystem interface {
	WriteProcessFile(path string, data []byte, mode uint32) error
}

// VirtualProcessChmodFileSystem changes guest file permissions without rewriting file contents.
type VirtualProcessChmodFileSystem interface {
	ChmodProcessFile(path string, mode uint32) error
}

// VirtualProcessDirectoryFileSystem enumerates direct children of one guest directory.
// Entries are guest metadata and names; the implementation must never inspect host paths.
type VirtualProcessDirectoryFileSystem interface {
	ReadProcessDir(path string) ([]VirtualProcessDirEntry, error)
}

// VirtualProcessDirEntry describes one direct child returned by VirtualProcessDirectoryFileSystem.
type VirtualProcessDirEntry struct {
	Name  string
	Mode  uint32
	Inode uint64
}

// VirtualSymlinkFileSystem is an optional guest-filesystem capability for creating symbolic
// links. Read-only filesystems can keep implementing VirtualFileSystem without mutation methods.
type VirtualSymlinkFileSystem interface {
	Symlink(target, linkpath string) error
}

// VirtualReadlinkFileSystem reads the final symbolic link without following it.
type VirtualReadlinkFileSystem interface {
	Readlink(path string) (string, error)
}

// VirtualAlternativeFileSystem implements the bounded Go-backed `update-alternatives --install`
// action without executing a guest ELF or consulting the host filesystem.
type VirtualAlternativeFileSystem interface {
	InstallAlternative(name, link, target string, priority int32) error
}

// VirtualPathInfo is guest-only metadata for shell predicates and process stat calls.
type VirtualPathInfo struct {
	IsDir        bool
	IsExecutable bool
	Size         uint64
	Mode         uint32
	UID          uint32
	GID          uint32
}

// VirtualStatFileSystem is an optional metadata capability. VirtualFileSystem implementations
// that only read files remain source-compatible and simply do not support filesystem predicates.
type VirtualStatFileSystem interface {
	Stat(path string) (VirtualPathInfo, error)
}

// VirtualLstatFileSystem optionally inspects a final symbolic link without following it.
type VirtualLstatFileSystem interface {
	Lstat(path string) (VirtualPathInfo, error)
}

// VirtualGlobFileSystem is an optional, guest-only filename expansion capability. Implementations
// must enumerate virtual guest directories and must never delegate patterns to the host filesystem.
type VirtualGlobFileSystem interface {
	Glob(pattern string) ([]string, error)
}

// VirtualSystemPropertyFileSystem exposes a small, explicit set of Android guest properties to
// Go-backed system applets such as getprop. Implementations must never read host properties.
type VirtualSystemPropertyFileSystem interface {
	GetSystemProperty(name string) (string, bool)
}

// VirtualMkdirFileSystem creates bounded directories inside the owning guest package only.
type VirtualMkdirFileSystem interface {
	MkdirAll(path string) error
}

// VirtualRemoveFileSystem removes one non-directory guest file without following its final link.
type VirtualRemoveFileSystem interface {
	RemoveFile(path string) error
}

// VirtualRenameFileSystem renames one guest path within the same package-owned namespace.
type VirtualRenameFileSystem interface {
	RenameProcessPath(oldPath, newPath string) error
}

// VirtualCopyFileSystem copies a bounded regular guest file within the same package ROM.
type VirtualCopyFileSystem interface {
	CopyFile(source, destination string) error
}

// VirtualPseudoFileSystem exposes explicit guest pseudo-files without reading host /proc paths.
type VirtualPseudoFileSystem interface {
	ReadPseudoFile(path string) ([]byte, bool, error)
}

// VirtualOwnerExecuteFileSystem is an optional ROM mutation used by Termux's bootstrap to make a
// package maintainer script executable. It must resolve symlinks within the owning guest package.
type VirtualOwnerExecuteFileSystem interface {
	ChmodOwnerExecute(path string) error
}

type VirtualSubprocessRequest struct {
	Executable       string
	WorkingDirectory string
	Arguments        []string
	Environment      []string
	// GuestUID is the modeled UID of the Android application process. It is guest
	// metadata and must never be filled from the host process identity.
	GuestUID                      int32
	GuestPID                      int32
	GuestPPID                     int32
	Filesystem                    VirtualFileSystem
	Terminal                      bool
	TerminalRows, TerminalColumns uint16
	// ProcessLinkOptions opts this invocation into bounded dynamic ELF linking. The library
	// opener must resolve guest libraries only; omitting it preserves the fail-closed default.
	ProcessLinkOptions *ProcessLinkOptions
}

// ErrVirtualShellSourceTooLarge marks a script read from the guest filesystem that exceeds the
// parser's source budget. Callers can return a bounded shell diagnostic without copying it first.
var ErrVirtualShellSourceTooLarge = errors.New("virtual shell source exceeds byte limit")

// VirtualSubprocessExecution is a bounded diagnostic record for a command run by the Go shell.
// Environment values are intentionally omitted because they can contain app credentials.
type VirtualSubprocessExecution struct {
	Executable       string
	WorkingDirectory string
	Arguments        []string
	GuestUID         int32 `json:"-"`
	Stdout           []byte
	Stderr           []byte
	ExitCode         int
	Running          bool
	Steps            uint64
	// GuestELFAttempts records nested ARM64 guest binaries attempted by the Go shell. It contains no
	// arguments or environment values and is hidden from JSON because paths can be app data.
	GuestELFAttempts []VirtualGuestELFAttempt `json:"-"`
	GuestSystemLogs  []GuestSystemLogEntry    `json:"-"`
	// Dispatched records command names and option flags only. It omits operands
	// and is hidden from JSON because process arguments may contain private data.
	Dispatched []VirtualShellCommandTrace `json:"-"`
}

// VirtualGuestELFAttempt is bounded evidence for a nested ELF attempt through the guest linker.
type VirtualGuestELFAttempt struct {
	Executable    string
	ExitCode      int
	Steps         uint64
	FailedSyscall ProcessSyscallFailure `json:"-"`
}

// VirtualShellCommandTrace is a bounded record of selected Go-backed command dispatches. Path is
// populated only for a successful, package-confined ROM chmod operation.
type VirtualShellCommandTrace struct {
	Name      string
	Options   []string
	Arguments []string `json:"-"`
	Path      string
}

const (
	maxVirtualSubprocessHistory = 16
	maxVirtualSubprocessOutput  = 4096
)

// VirtualPTYSession describes an open guest PTY attached to a Go virtual subprocess.
type VirtualPTYSession struct {
	FD      int
	PID     int
	Rows    uint16
	Columns uint16
	XPixels uint16
	YPixels uint16
	Running bool
}

type guestPTY struct {
	rows, columns, xPixels, yPixels uint16
	inputFlags                      uint32
	number                          uint32
	slaveLocked                     bool
	toMaster                        []byte
	toSlave                         []byte
	shell                           *virtualShellSession
	childPID                        int
}

type guestPTYSide uint8

const (
	guestPTYMaster guestPTYSide = iota
	guestPTYSlave
	VirtualPTYBufferLimit = 1 << 20
	maxGuestPTYQueueBytes = VirtualPTYBufferLimit
)

const (
	guestTIOCGWINSZ                 = uint64(0x5413)
	guestTIOCSWINSZ                 = uint64(0x5414)
	guestTCGETS                     = uint64(0x5401)
	guestTCSETS                     = uint64(0x5402)
	guestTIOCGPTN                   = uint64(0x80045430)
	guestTIOCSPTLCK                 = uint64(0x40045431)
	guestTermiosSize                = 36
	guestTermiosIUTF8        uint32 = 1 << 14
	guestWaitNoHang                 = uint32(1)
	maxGuestProcesses               = 1024
	maxGuestPTYs                    = 1024
	maxVirtualShellLineBytes        = 64 << 10
)

type guestObjectArray struct {
	values  []any
	classes []string
}

func (a *guestObjectArray) JNIArrayLength() (int, error) {
	if a == nil {
		return 0, fmt.Errorf("JNI object array is nil")
	}
	return len(a.values), nil
}

func (a *guestObjectArray) GetJNIObjectArrayElement(index int) (any, bool, error) {
	if a == nil || index < 0 || index >= len(a.values) {
		length := 0
		if a != nil {
			length = len(a.values)
		}
		return nil, false, fmt.Errorf("index %d outside array length %d", index, length)
	}
	return a.values[index], true, nil
}

func (a *guestObjectArray) SetJNIObjectArrayElement(index int, value any) error {
	return a.SetElement(index, value, "")
}

func (a *guestObjectArray) SetElement(index int, value any, class string) error {
	if a == nil || index < 0 || index >= len(a.values) {
		length := 0
		if a != nil {
			length = len(a.values)
		}
		return fmt.Errorf("index %d outside array length %d", index, length)
	}
	a.values[index] = value
	if len(a.classes) != len(a.values) {
		a.classes = make([]string, len(a.values))
	}
	a.classes[index] = class
	return nil
}

// JNIFieldAccess lets the DEX host expose fields on an object passed to native code.
type JNIFieldAccess interface {
	GetJNIField(owner, name, signature string) (any, bool, error)
	SetJNIField(owner, name, signature string, value any) error
}

// JNIStaticFieldAccess lets the DEX host expose static fields declared by loaded classes.
type JNIStaticFieldAccess interface {
	GetJNIStaticField(owner, name, signature string) (any, bool, error)
	SetJNIStaticField(owner, name, signature string, value any) error
}

// GuestClass identifies an interned guest class, not a host Java class.
type GuestClass struct{ Name string }

// JNIClassLoaderAccess is an optional DEX-host adapter for existing class-loader semantics.
type JNIClassLoaderAccess interface {
	InvokeJNIClassLoaderMethod(owner, name, signature string, receiver any, args []any) (any, bool, error)
}

// JNIStaticFieldInitializer initializes a declaring class before its first active JNI access to a
// static field. Hosts without class-initialization semantics can omit this optional interface.
type JNIStaticFieldInitializer interface {
	InitializeJNIStaticField(owner, name, signature string) error
}

// JNIExceptionError exposes a Java exception so a failed host callback can become JNI pending state.
type JNIExceptionError interface {
	error
	JNIExceptionDetails() (class, message string)
}

type JNIExceptionObject interface {
	JNIExceptionObject() any
}

// JNIObjectField identifies an object value exposed by a host field adapter. The returned identity
// must be a non-nil pointer and class must be an internal JVM name, such as java/lang/Object.
type JNIObjectField interface {
	JNIObjectField() (identity any, class string, err error)
}

// JNIStringValue exposes the UTF-16 code units of a host-backed java/lang/String
// while keeping the original object identity (including across JNI callbacks).
type JNIStringValue interface {
	JNIStringUTF16() ([]uint16, error)
}

// JNIArrayField exposes the length of a DEX array passed through a JNI object handle.
type JNIArrayField interface {
	JNIArrayLength() (int, error)
}

// JNIObjectArrayField adds element access for reference arrays; primitive elements need typed JNI APIs.
type JNIObjectArrayField interface {
	JNIArrayField
	GetJNIObjectArrayElement(index int) (any, bool, error)
	SetJNIObjectArrayElement(index int, value any) error
}

// JNIReferenceAssignability decides runtime assignment using DEX class metadata when available.
// Inputs and outputs use JVM descriptors. A false known flag means the host lacks enough hierarchy
// information, so the guest must fail closed instead of silently accepting or rejecting the value.
type JNIReferenceAssignability func(target, source string) (assignable, known bool)

// JNIInstanceMethodInvoker synchronously dispatches an instance method ID into the Java host model.
type JNIInstanceMethodInvoker func(owner, name, signature string, receiver any, arguments []any) (any, error)

// JNIConstructorInvoker allocates an instance of owner and runs its DEX constructor.
type JNIConstructorInvoker func(owner, signature string, arguments []any) (any, error)

// JNIStaticMethodInvoker synchronously dispatches a static method ID into the Java host model.
type JNIStaticMethodInvoker func(owner, name, signature string, arguments []any) (any, error)

func jniReferenceFieldSignature(signature string) bool {
	return strings.HasPrefix(signature, "[") ||
		(strings.HasPrefix(signature, "L") && strings.HasSuffix(signature, ";"))
}

func jniClassNameForField(signature string) string {
	if strings.HasPrefix(signature, "L") && strings.HasSuffix(signature, ";") {
		return strings.TrimSuffix(strings.TrimPrefix(signature, "L"), ";")
	}
	return signature
}

func jniObjectArrayComponentDescriptor(class string) (string, error) {
	switch {
	case class == "" || class == "V":
		return "", fmt.Errorf("invalid component class")
	case strings.HasPrefix(class, "["):
		return class, nil
	case strings.HasPrefix(class, "L"):
		if !strings.HasSuffix(class, ";") || len(class) < 3 || strings.Contains(class[1:len(class)-1], ";") {
			return "", fmt.Errorf("invalid class descriptor")
		}
		return class, nil
	case strings.ContainsAny(class, ".;["):
		return "", fmt.Errorf("expected a JVM internal class name")
	default:
		return "L" + class + ";", nil
	}
}

func jniObjectReferenceDescriptor(class string) string {
	if strings.HasPrefix(class, "[") || (strings.HasPrefix(class, "L") && strings.HasSuffix(class, ";")) {
		return class
	}
	return "L" + class + ";"
}

func jniPrimitiveTypeDescriptor(descriptor string) bool {
	return len(descriptor) == 1 && strings.ContainsRune("ZBCSIJFDV", rune(descriptor[0]))
}

func (r *Guest) referenceAssignable(target, source string) (bool, bool) {
	if target == source {
		return true, true
	}
	if target == "Ljava/lang/Object;" {
		return true, true
	}
	targetArray, sourceArray := strings.HasPrefix(target, "["), strings.HasPrefix(source, "[")
	if sourceArray {
		if target == "Ljava/lang/Cloneable;" || target == "Ljava/io/Serializable;" {
			return true, true
		}
		if !targetArray {
			return false, true
		}
		targetComponent, sourceComponent := target[1:], source[1:]
		if jniPrimitiveTypeDescriptor(targetComponent) || jniPrimitiveTypeDescriptor(sourceComponent) {
			return targetComponent == sourceComponent, true
		}
		return r.referenceAssignable(targetComponent, sourceComponent)
	}
	if targetArray {
		return false, true
	}
	if r.assignability != nil {
		return r.assignability(target, source)
	}
	return false, false
}

type nativeMethodKey struct {
	Class, Name, Signature    string
	FirstSymbol, SecondSymbol string
}

type jniMethodKey struct {
	class, name, signature string
	static                 bool
}
type jniMethodID struct {
	class, name, signature string
	static                 bool
}

type jniFieldKey struct {
	class, name, signature string
	static                 bool
}
type jniFieldID struct {
	class, name, signature string
	static                 bool
}

// GuestLibraryResolver returns bytes for one APK-packaged DSO. Missing system libraries should
// wrap fs.ErrNotExist so the guest can distinguish them from unavailable packaged dependencies.
type GuestLibraryResolver func(name string) ([]byte, error)

// Guest is a bounded Go-only ARM64 process with a small JNI/Bionic host surface. It is an execution
// layer for native DSO work; callers still need to adapt their Java object model to JNI handles.
type Guest struct {
	renderDevice           *RenderDevice
	renderBridge           bool
	renderBindingSuspended bool // EGL logical unbind; host context retains its resources
	audioUnavailable       bool // explicitly selected no-device diagnostic
	renderStrings          map[uint32]uint64
	nativeWindows          map[uint64]*guestNativeWindow
	image                  *Image
	imageBytes             uint64
	imageMemoryLimit       uint64
	loaded                 map[string]*Image
	loadErrors             map[string]error
	loadVersions           map[string]uint32
	jniLoaded              map[string]bool
	initDone               map[string]bool
	libraryNeeded          map[string][]string
	libraryInitializers    map[string]processELFInitializers
	pinnedLibraries        map[string]bool
	finiDone               map[string]bool
	finiProgress           map[string]guestFiniProgress
	libraryResolver        GuestLibraryResolver
	systemProfile          *AndroidGuestSystemProfile
	workingDirectoryFS     VirtualFileSystem
	guestProcessState      ProcessResult
	targetSDK              uint32
	errnoAddress           uint64
	bionicStackPointer     uint64
	libraryOrder           []string
	globalLibraries        []string
	dlopenReferences       map[string]uint32
	dlopenError            string
	dlopenErrorStorage     uint64
	pthreadKeys            map[uint32]uint64
	pthreadValues          map[uint32]uint64
	nextPthreadKey         uint32
	freePthreadKeys        []uint32
	pthreadMutexes         map[uint64]guestMutex
	threads                guestThreadScheduler
	emulatedTLS            map[emutlsKey]emutlsAllocation
	emulatedTLSBytes       uint64
	nativeTLSBlocks        map[uint64]nativeTLSAllocation
	nativeSymbols          map[string][]loadedNativeSymbol
	nativeMethodCache      map[nativeMethodKey]NativeMethod
	jniMethodIDs           map[uint64]jniMethodID
	jniMethodByKey         map[jniMethodKey]uint64
	jniFieldIDs            map[uint64]jniFieldID
	jniFieldByKey          map[jniFieldKey]uint64
	nextBase               uint64
	memory                 *Memory
	cpu                    *CPU
	callDepth              int // synchronous native -> Java -> native reentry
	stubs                  map[string]uint64
	classes                map[uint64]string
	classRefs              map[string]uint64
	objectRefs             map[uint64]guestObjectRef
	globalRefs             map[uint64]bool
	staticFields           JNIStaticFieldAccess
	assignability          JNIReferenceAssignability
	instanceMethodInvoker  JNIInstanceMethodInvoker
	constructorInvoker     JNIConstructorInvoker
	staticMethodInvoker    JNIStaticMethodInvoker
	pendingException       *guestPendingException
	deletedArrayRefs       map[uint64]bool
	arrayRoots             map[uint64]uint64
	localRefFrames         [][]uint64
	localRefPositions      map[uint64]localRefPosition
	localRefLive           map[uint64]bool
	arrays                 map[uint64][]float32
	byteArrays             map[uint64][]byte
	intArrays              map[uint64][]int32
	longArrays             map[uint64][]int64
	shortArrays            map[uint64][]uint16
	doubleArrays           map[uint64][]float64
	arrayData              map[uint64]uint64
	stringBuffers          map[uint64]any
	fileDescriptors        map[int]guestFileDescriptor
	stdioErrors            [3]bool
	stdioObserved          [2]int
	nextFileDescriptor     int
	ptys                   map[uint32]*guestPTY
	nextPTYNumber          uint32
	processes              map[int]guestProcess
	nextProcessID          int
	nextSubprocess         *VirtualSubprocessRequest
	virtualSubprocesses    []VirtualSubprocessExecution
	subprocessPTYMasterFD  int
	registered             []NativeMethod
	logs                   []GuestLog
	guestDiagnostics       []string
	assets                 guestAssets
	nextRef                uint64
	freeRefs               []uint64
	heapNext               uint64
	heapBudget             uint64
	heapExtraNext          uint64
	heapExtraLimit         uint64
	heapFailures           uint64
	heapLastFailure        string
	heapLimit              uint64
	freeHeap               []heapBlock
	heapAllocs             map[uint64]uint64
	api                    int
}

type heapBlock struct{ base, size uint64 }

type localRefPosition struct{ frame, index int }

// NewGuest creates a fresh process with a deterministic API level, stack, TLS, heap, and JNI tables.
func NewGuest(api int) (*Guest, error) {
	budget, err := guestHeapBudgetFromEnvironment()
	if err != nil {
		return nil, err
	}
	r := &Guest{
		stubs:   map[string]uint64{},
		classes: map[uint64]string{}, classRefs: map[string]uint64{}, objectRefs: map[uint64]guestObjectRef{}, globalRefs: map[uint64]bool{},
		deletedArrayRefs: map[uint64]bool{},
		arrayRoots:       map[uint64]uint64{}, localRefFrames: [][]uint64{{}},
		localRefPositions: map[uint64]localRefPosition{}, localRefLive: map[uint64]bool{},
		arrays: map[uint64][]float32{}, byteArrays: map[uint64][]byte{}, intArrays: map[uint64][]int32{}, longArrays: map[uint64][]int64{}, shortArrays: map[uint64][]uint16{}, doubleArrays: map[uint64][]float64{}, arrayData: map[uint64]uint64{},
		stringBuffers: map[uint64]any{},
		fileDescriptors: map[int]guestFileDescriptor{
			0: {kind: "stdin"}, 1: {kind: "stdout"}, 2: {kind: "stderr"},
		},
		nextFileDescriptor: 64, ptys: map[uint32]*guestPTY{}, processes: map[int]guestProcess{}, nextProcessID: 1000,
		loaded: map[string]*Image{}, loadErrors: map[string]error{}, loadVersions: map[string]uint32{},
		jniLoaded: map[string]bool{}, initDone: map[string]bool{}, libraryNeeded: map[string][]string{},
		libraryInitializers: map[string]processELFInitializers{}, pinnedLibraries: map[string]bool{},
		finiDone: map[string]bool{}, finiProgress: map[string]guestFiniProgress{},
		dlopenReferences: map[string]uint32{},
		pthreadKeys:      map[uint32]uint64{}, pthreadValues: map[uint32]uint64{}, nextPthreadKey: 1,
		pthreadMutexes: map[uint64]guestMutex{},
		nativeSymbols:  map[string][]loadedNativeSymbol{}, nativeMethodCache: map[nativeMethodKey]NativeMethod{},
		jniMethodIDs: map[uint64]jniMethodID{}, jniMethodByKey: map[jniMethodKey]uint64{},
		jniFieldIDs: map[uint64]jniFieldID{}, jniFieldByKey: map[jniFieldKey]uint64{},
		nextRef: probeRefs, targetSDK: uint32(api), errnoAddress: probeTLS + probeErrnoOffset,
		heapNext: probeHeap, heapLimit: probeHeap + probeHeapSize, heapBudget: budget, heapExtraNext: guestExtraHeapBase, heapExtraLimit: guestExtraHeapBase, heapAllocs: map[uint64]uint64{}, nextBase: imageBase, api: api, imageMemoryLimit: maxGuestImageMemory,
	}
	r.memory = NewMemory()
	for _, mapSpec := range []struct {
		base uint64
		size int
	}{
		{probeStubBase, 1 << 20}, {probeStop, 4096}, {probeVM, 1 << 18},
		{probeStack, 1 << 20}, {probeHeap, int(probeHeapSize)}, {probeTLS, 4096},
		{probePlatformGlobalBase, 1 << 14},
	} {
		if err := r.memory.Map(mapSpec.base, make([]byte, mapSpec.size)); err != nil {
			return nil, err
		}
	}
	for index := uint64(0); index < 3; index++ {
		if err := r.memory.WriteUint(probePlatformGlobalBase+index*8, 8,
			probePlatformFileBase+index*0x100); err != nil {
			return nil, err
		}
	}
	r.audioUnavailable = guestAudioUnavailablePolicy()
	r.cpu = NewCPU(r.memory)
	r.cpu.TLS = probeTLS
	r.cpu.guestSafePoint = r.threadSafePoint
	if err := r.installJNITables(); err != nil {
		return nil, err
	}
	if err := r.memory.WriteUint(probeTLS+0x28, 8, 0x7a11c0ffee55aa33); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Guest) stub(name string) uint64 {
	if addr := r.stubs[name]; addr != 0 {
		return addr
	}
	addr := probeStubBase + uint64(len(r.stubs))*4
	r.stubs[name] = addr
	if r.cpu != nil {
		r.registerImport(name, addr)
	}
	return addr
}

// SetImageMemoryLimit configures the total guest image budget, capped by the existing
// process-wide hard ceiling. It never invalidates already mapped images.
func (r *Guest) SetImageMemoryLimit(limit uint64) error {
	if limit == 0 || limit > maxGuestImageMemory || limit < r.imageBytes {
		return fmt.Errorf("invalid guest ELF memory budget %d", limit)
	}
	r.imageMemoryLimit = limit
	return nil
}

func (r *Guest) remainingImageMemory() uint64 {
	if r.imageBytes >= r.imageMemoryLimit {
		return 0
	}
	return r.imageMemoryLimit - r.imageBytes
}

// LoadELF maps an ELF shared object without calling its constructors or JNI_OnLoad.
func (r *Guest) LoadELF(data []byte) (*Image, error) {
	img, err := loadAtVersionedWithLimit(data, r.nextBase, r.remainingImageMemory(), func(requirement ImportRequirement) (uint64, bool) {
		name := requirement.Name
		if address, ok := platformDataSymbolAddress(name); ok {
			return address, true
		}
		if !resolvableGuestImport(name) && !r.renderImportAddress(requirement, nil) {
			return 0, false
		}
		return r.stub(name), true
	})
	if err != nil {
		return nil, err
	}
	if uint64(len(img.Memory)) > r.remainingImageMemory() {
		return nil, fmt.Errorf("guest ELF memory budget exceeded: requested %d bytes, %d remain",
			len(img.Memory), r.remainingImageMemory())
	}
	if err := r.memory.MapImage(img); err != nil {
		return nil, err
	}
	r.image = img
	r.imageBytes += uint64(len(img.Memory))
	r.nextBase = alignUp(img.Base+img.MaxVAddr+0x10000, pageSize)
	return img, nil
}

func supportedGuestImport(name string) bool {
	if guestAssetImport(name) || guestStdioImport(name) {
		return true
	}
	if _, ok := jniInstanceMethodReturnType(name); ok {
		return true
	}
	if _, ok := jniStaticPrimitiveMethodReturnType(name); ok {
		return true
	}
	switch name {
	case "JavaVM.GetEnv", "JavaVM.AttachCurrentThread", "JavaVM.AttachCurrentThreadAsDaemon", "JavaVM.DetachCurrentThread", "JNIEnv.GetJavaVM", "JNIEnv.GetVersion", "JNIEnv.FindClass", "JNIEnv.IsSameObject",
		"JNIEnv.NewLocalRef", "JNIEnv.GetObjectClass", "JNIEnv.DeleteLocalRef",
		"JNIEnv.NewGlobalRef", "JNIEnv.DeleteGlobalRef",
		"JNIEnv.GetMethodID", "JNIEnv.GetStaticMethodID", "JNIEnv.NewObject", "JNIEnv.NewObjectV", "JNIEnv.NewObjectA",
		"JNIEnv.GetFieldID", "JNIEnv.GetObjectField", "JNIEnv.GetBooleanField", "JNIEnv.GetByteField",
		"JNIEnv.GetCharField", "JNIEnv.GetShortField", "JNIEnv.GetIntField", "JNIEnv.GetLongField",
		"JNIEnv.GetFloatField", "JNIEnv.GetDoubleField", "JNIEnv.SetBooleanField", "JNIEnv.SetByteField",
		"JNIEnv.SetCharField", "JNIEnv.SetShortField", "JNIEnv.SetIntField", "JNIEnv.SetLongField",
		"JNIEnv.SetFloatField", "JNIEnv.SetDoubleField", "JNIEnv.SetObjectField",
		"JNIEnv.GetStaticFieldID", "JNIEnv.GetStaticObjectField", "JNIEnv.GetStaticBooleanField",
		"JNIEnv.GetStaticByteField", "JNIEnv.GetStaticCharField", "JNIEnv.GetStaticShortField",
		"JNIEnv.GetStaticIntField", "JNIEnv.GetStaticLongField", "JNIEnv.GetStaticFloatField",
		"JNIEnv.GetStaticDoubleField", "JNIEnv.SetStaticObjectField", "JNIEnv.SetStaticBooleanField",
		"JNIEnv.SetStaticByteField", "JNIEnv.SetStaticCharField", "JNIEnv.SetStaticShortField",
		"JNIEnv.SetStaticIntField", "JNIEnv.SetStaticLongField", "JNIEnv.SetStaticFloatField",
		"JNIEnv.SetStaticDoubleField",
		"JNIEnv.RegisterNatives", "JNIEnv.GetArrayLength", "JNIEnv.GetObjectArrayElement",
		"JNIEnv.SetObjectArrayElement", "JNIEnv.NewObjectArray", "JNIEnv.NewBooleanArray", "JNIEnv.NewByteArray", "JNIEnv.NewCharArray", "JNIEnv.NewShortArray", "JNIEnv.NewIntArray", "JNIEnv.NewLongArray", "JNIEnv.NewFloatArray", "JNIEnv.NewDoubleArray",
		"JNIEnv.NewString", "JNIEnv.GetStringLength", "JNIEnv.GetStringChars", "JNIEnv.ReleaseStringChars",
		"JNIEnv.NewStringUTF", "JNIEnv.GetStringUTFLength", "JNIEnv.GetStringUTFChars", "JNIEnv.ReleaseStringUTFChars",
		"JNIEnv.GetStringCritical", "JNIEnv.ReleaseStringCritical",
		"JNIEnv.GetStringRegion", "JNIEnv.GetStringUTFRegion",
		"JNIEnv.GetBooleanArrayElements", "JNIEnv.ReleaseBooleanArrayElements", "JNIEnv.GetBooleanArrayRegion", "JNIEnv.SetBooleanArrayRegion",
		"JNIEnv.GetCharArrayElements", "JNIEnv.ReleaseCharArrayElements", "JNIEnv.GetCharArrayRegion", "JNIEnv.SetCharArrayRegion",
		"JNIEnv.GetShortArrayElements", "JNIEnv.ReleaseShortArrayElements", "JNIEnv.GetShortArrayRegion", "JNIEnv.SetShortArrayRegion",
		"JNIEnv.GetDoubleArrayElements", "JNIEnv.ReleaseDoubleArrayElements", "JNIEnv.GetDoubleArrayRegion", "JNIEnv.SetDoubleArrayRegion",
		"JNIEnv.GetByteArrayElements", "JNIEnv.ReleaseByteArrayElements",
		"JNIEnv.GetByteArrayRegion", "JNIEnv.SetByteArrayRegion", "JNIEnv.GetIntArrayElements",
		"JNIEnv.ReleaseIntArrayElements", "JNIEnv.GetIntArrayRegion", "JNIEnv.SetIntArrayRegion",
		"JNIEnv.GetLongArrayElements", "JNIEnv.ReleaseLongArrayElements", "JNIEnv.GetLongArrayRegion", "JNIEnv.SetLongArrayRegion", "JNIEnv.ExceptionCheck",
		"JNIEnv.Throw", "JNIEnv.ThrowNew", "JNIEnv.ExceptionOccurred", "JNIEnv.ExceptionDescribe", "JNIEnv.ExceptionClear",
		"__android_log_print", "android_get_application_target_sdk_version", "calloc", "memcpy", "memmove", "memset", "memcmp",
		"realloc", "strlen", "strcmp", "strncmp", "__emutls_get_address",
		"pthread_mutex_init", "pthread_mutex_destroy", "pthread_mutex_lock", "pthread_mutex_unlock",
		"pthread_create", "pthread_join", "pthread_detach", "pthread_self", "pthread_equal", "pthread_exit", "pthread_mutex_trylock", "pthread_cond_wait", "pthread_cond_init", "pthread_cond_destroy", "pthread_cond_signal", "pthread_cond_broadcast", "sched_yield",
		"JNIEnv.CallStaticObjectMethod", "JNIEnv.CallStaticObjectMethodV", "JNIEnv.CallStaticObjectMethodA",
		"JNIEnv.CallObjectMethod", "JNIEnv.CallObjectMethodV", "JNIEnv.CallObjectMethodA",
		"JNIEnv.CallBooleanMethodA", "JNIEnv.CallByteMethodA", "JNIEnv.CallCharMethodA", "JNIEnv.CallShortMethodA", "JNIEnv.CallIntMethodA", "JNIEnv.CallLongMethodA", "JNIEnv.CallFloatMethodA", "JNIEnv.CallDoubleMethodA", "JNIEnv.CallVoidMethodA",
		"AndroidBitmap_getInfo", "AndroidBitmap_lockPixels", "AndroidBitmap_unlockPixels",
		"JNIEnv.GetFloatArrayElements", "JNIEnv.GetPrimitiveArrayCritical",
		"JNIEnv.ReleaseFloatArrayElements", "JNIEnv.ReleasePrimitiveArrayCritical",
		"JNIEnv.GetFloatArrayRegion", "JNIEnv.SetFloatArrayRegion",
		"pthread_getspecific", "pthread_key_create", "pthread_key_delete", "pthread_setspecific",
		"dlopen", "dlsym", "dlclose", "dlerror",
		"chdir", "__errno", "__system_property_get", "atoi", "malloc", "free", "close", "ioctl", "read", "write", "waitpid", "fork", "strdup", "__open_2", "grantpt", "ptsname_r", "unlockpt", "__cxa_atexit",
		"__cxa_finalize", "__stack_chk_fail":
		return true
	default:
		return false
	}
}

// deferredGuestImport binds a known Bionic API to a guest trap. Linkers resolve an ELF import
// before knowing whether an app calls it; keeping these imports bindable lets unrelated methods
// run, while callImport reports the exact unsupported API if execution reaches the trap.
func deferredGuestImport(name string) bool {
	switch name {
	case "__google_potentially_blocking_region_begin",
		"__google_potentially_blocking_region_end", "__register_atfork", "__sF", "_exit",
		"abort", "asprintf", "clearenv", "closedir", "dirfd",
		"dl_iterate_phdr", "dup2", "execvp", "exit", "opendir", "perror", "putenv", "readdir",
		"setsid", "sigfillset", "sigprocmask", "pthread_cond_destroy",
		"pthread_cond_init", "pthread_cond_signal", "pthread_cond_wait", "pthread_create",
		"pthread_join", "pthread_once", "pthread_setspecific", "sprintf", "strerror", "syscall", "vsnprintf":
		return true
	default:
		return false
	}
}

func resolvableGuestImport(name string) bool {
	return supportedGuestImport(name) || deferredGuestImport(name)
}

// platformDataSymbolAddress returns guest addresses for Bionic's process-wide stdio globals.
// Each exported symbol is a pointer-sized cell containing an opaque FILE token in guest memory;
// the token is not a host FILE and stdio calls still need an explicit guest implementation.
func platformDataSymbolAddress(name string) (uint64, bool) {
	switch name {
	case "stdin":
		return probePlatformGlobalBase, true
	case "stdout":
		return probePlatformGlobalBase + 8, true
	case "stderr":
		return probePlatformGlobalBase + 16, true
	default:
		return 0, false
	}
}

// LoadLibrary loads one root DSO and its APK-packaged dependencies, runs constructors, then calls
// JNI_OnLoad for the requested library. Repeated loads return the already loaded image and version.
func (r *Guest) LoadLibrary(name string, data []byte) (*Image, uint32, error) {
	return r.LoadLibraryWithResolver(name, data, nil)
}

// LoadLibraryWithResolver loads APK-packaged DT_NEEDED dependencies before their consumers and
// resolves ELF imports only from that dependency graph or the guest's explicit Go imports.
func (r *Guest) LoadLibraryWithResolver(name string, data []byte, resolveLibrary GuestLibraryResolver) (*Image, uint32, error) {
	r.libraryResolver = resolveLibrary
	if err := r.systemProfile.checkAccess("<app>", name); err != nil {
		return nil, 0, err
	}
	// The root must obey the same provider rules as its dependencies: an APK
	// cannot preload a platform SONAME to bypass a later DT_NEEDED lookup.
	if isGuestSystemLibrary(name) {
		var err error
		data, err = r.resolveLibraryData(name)
		if err != nil {
			return nil, 0, fmt.Errorf("load Android system library %s: %w", name, err)
		}
	}
	if err := r.systemProfile.rejectAlias(name, data); err != nil {
		return nil, 0, err
	}
	return r.loadLibraryResolved(name, data, r.resolveLibraryData, true, false)
}

type pendingGuestLibrary struct {
	name         string
	data         []byte
	needed       []string
	image        *Image
	initializers processELFInitializers
}

type guestFiniProgress struct {
	arrayRemaining uint64
	dtFiniDone     bool
}

func (r *Guest) loadLibraryResolved(name string, data []byte, resolveLibrary GuestLibraryResolver, invokeJNI, nested bool) (*Image, uint32, error) {
	if err := r.loadErrors[name]; err != nil {
		return nil, 0, err
	}
	if image := r.loaded[name]; image != nil {
		if !r.initDone[name] {
			return nil, 0, fmt.Errorf("library %s is already mapped but its constructors are still running", name)
		}
		if invokeJNI {
			version, err := r.finishJNILoad(name, image)
			if err != nil {
				return nil, 0, err
			}
			r.pinLibraryScope(name)
			return image, version, nil
		}
		return image, r.loadVersions[name], nil
	}
	failed := func(err error) (*Image, uint32, error) {
		r.loadErrors[name] = err
		return nil, 0, err
	}

	order := make([]*pendingGuestLibrary, 0, 4)
	pending := map[string]*pendingGuestLibrary{}
	visiting := map[string]bool{}
	var sourceBytes uint64
	var visit func(string, []byte) error
	visit = func(library string, bytes []byte) error {
		if r.loaded[library] != nil || pending[library] != nil {
			return nil
		}
		if visiting[library] {
			return fmt.Errorf("DT_NEEDED dependency cycle reaches %s", library)
		}
		if len(r.loaded)+len(pending)+len(visiting) >= guestMaxLibraries {
			return fmt.Errorf("guest ELF graph exceeds %d loaded libraries", guestMaxLibraries)
		}
		if uint64(len(bytes)) > maxGuestImageMemory-sourceBytes {
			return fmt.Errorf("guest ELF source budget exceeded while staging %s", library)
		}
		sourceBytes += uint64(len(bytes))
		visiting[library] = true
		needed, err := neededLibraries(bytes)
		if err != nil {
			return fmt.Errorf("%s: %w", library, err)
		}
		for _, dependency := range needed {
			if err := r.systemProfile.checkAccess(library, dependency); err != nil {
				return err
			}
			if r.loaded[dependency] != nil || pending[dependency] != nil {
				continue
			}
			if err := r.loadErrors[dependency]; err != nil {
				return fmt.Errorf("dependency %s previously failed: %w", dependency, err)
			}
			if resolveLibrary == nil {
				if legacyGuestPlatformLibrary(dependency) {
					continue
				}
				return fmt.Errorf("%s needs packaged library %s but no resolver is available", library, dependency)
			}
			dependencyBytes, handled, resolveErr := r.systemProfile.resolveDependency(library, dependency)
			if !handled {
				dependencyBytes, resolveErr = resolveLibrary(dependency)
			}
			if resolveErr != nil {
				if errors.Is(resolveErr, fs.ErrNotExist) && isGuestSystemLibrary(dependency) {
					if legacyGuestPlatformLibrary(dependency) && !r.systemProfile.strict() {
						continue
					}
					return fmt.Errorf("%s requires Android system library %s (not an APK dependency): %w", library, dependency, resolveErr)
				}
				if handled {
					return fmt.Errorf("%s requires Android system library %s: %w", library, dependency, resolveErr)
				}
				if errors.Is(resolveErr, fs.ErrNotExist) {
					return fmt.Errorf("%s needs missing APK library %s: %w", library, dependency, resolveErr)
				}
				return fmt.Errorf("resolve %s needed by %s: %w", dependency, library, resolveErr)
			}
			if len(dependencyBytes) == 0 {
				return fmt.Errorf("resolver returned empty bytes for dependency %s", dependency)
			}
			if err := validateGuestDependencyIdentity(dependency, dependencyBytes); err != nil {
				return err
			}
			if err := visit(dependency, dependencyBytes); err != nil {
				return err
			}
		}
		delete(visiting, library)
		item := &pendingGuestLibrary{name: library, data: bytes, needed: needed}
		pending[library] = item
		order = append(order, item)
		return nil
	}
	if err := visit(name, data); err != nil {
		return failed(err)
	}
	if len(order) == 0 {
		return failed(fmt.Errorf("library %s was not staged", name))
	}
	if len(r.loaded)+len(order) > guestMaxLibraries {
		return failed(fmt.Errorf("guest ELF graph exceeds %d loaded libraries", guestMaxLibraries))
	}

	base := r.nextBase
	var stagedBytes uint64
	for _, library := range order {
		var resolveErr error
		image, err := loadAtVersionedWithTLS(library.data, base, r.remainingImageMemory()-stagedBytes, func(requirement ImportRequirement) (uint64, bool) {
			address, ok, linkErr := r.resolveLibraryImport(library, requirement, pending)
			if linkErr != nil {
				resolveErr = linkErr
				return 0, false
			}
			return address, ok
		}, r.nativeTLSResolver())
		if err != nil {
			if resolveErr != nil {
				err = resolveErr
			}
			return failed(fmt.Errorf("link %s: %w", library.name, err))
		}
		if stagedBytes > r.remainingImageMemory() ||
			uint64(len(image.Memory)) > r.remainingImageMemory()-stagedBytes {
			return failed(fmt.Errorf("guest ELF memory budget exceeded while staging %s", library.name))
		}
		initializers, err := readProcessELFInitializers(library.data, image, false)
		if err != nil {
			return failed(fmt.Errorf("read %s initializer/finalizer metadata: %w", library.name, err))
		}
		library.image = image
		library.initializers = initializers
		stagedBytes += uint64(len(image.Memory))
		base = alignUp(image.Base+image.MaxVAddr+0x10000, pageSize)
	}
	for _, library := range order {
		if err := r.memory.checkMap(library.image.Base+library.image.MinVAddr, len(library.image.Memory)); err != nil {
			return failed(fmt.Errorf("map %s: %w", library.name, err))
		}
	}
	for _, library := range order {
		if err := r.memory.MapImage(library.image); err != nil {
			return failed(fmt.Errorf("map %s: %w", library.name, err))
		}
	}
	r.imageBytes += stagedBytes
	r.nextBase = base
	for _, library := range order {
		r.loaded[library.name] = library.image
		if library.image.SONAME == "" {
			library.image.SONAME = library.name
		}
		r.libraryNeeded[library.name] = append([]string(nil), library.needed...)
		r.libraryInitializers[library.name] = library.initializers
		r.loadVersions[library.name] = 0
		r.jniLoaded[library.name] = false
		r.image = library.image
		r.libraryOrder = append(r.libraryOrder, library.name)
		r.indexNativeSymbols(library.name, library.image)
	}
	if r.systemProfile != nil && r.systemProfile.HasLibrary("libc.so") && r.bionicStackPointer != 0 {
		images := make([]*Image, 0, len(r.libraryOrder))
		for _, library := range r.libraryOrder {
			images = append(images, r.loaded[library])
		}
		if err := initializeProcessEnvironment(r.memory, images, r.bionicStackPointer, 1); err != nil {
			return failed(fmt.Errorf("initialize JNI guest Bionic environment: %w", err))
		}
	}
	for _, library := range order {
		var err error
		if nested {
			err = r.runInitArrayNested(library.data, library.image)
		} else {
			err = r.runInitArray(library.data, library.image)
		}
		if err != nil {
			wrapped := fmt.Errorf("constructors de %s: %w", library.name, err)
			r.loadErrors[library.name] = wrapped
			return failed(wrapped)
		}
		r.initDone[library.name] = true
	}
	if invokeJNI {
		version, err := r.finishJNILoad(name, r.loaded[name])
		if err != nil {
			return nil, 0, err
		}
		r.pinLibraryScope(name)
		return r.loaded[name], version, nil
	}
	return r.loaded[name], r.loadVersions[name], nil
}

func neededLibraries(data []byte) ([]string, error) {
	file, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read ELF dynamic dependencies: %w", err)
	}
	needed, err := executableNeededLibraries(file)
	if err != nil {
		return nil, fmt.Errorf("read DT_NEEDED: %w", err)
	}
	result := make([]string, 0, len(needed))
	seen := map[string]bool{}
	for _, dependency := range needed {
		if dependency == "" || strings.ContainsAny(dependency, "/\\") || dependency == "." || dependency == ".." {
			return nil, fmt.Errorf("invalid DT_NEEDED library name %q", dependency)
		}
		if !seen[dependency] {
			result = append(result, dependency)
			seen[dependency] = true
		}
	}
	return result, nil
}

// IsAndroidSystemLibrary identifies the supported platform namespace catalog.
func IsAndroidSystemLibrary(name string) bool { return isGuestSystemLibrary(name) }

func isGuestSystemLibrary(name string) bool {
	switch name {
	case "libc.so", "libm.so", "libdl.so", "ld-android.so", "liblog.so", "libandroid.so", "libz.so", "libstdc++.so",
		"libEGL.so", "libGLESv1_CM.so", "libGLESv2.so", "libGLESv3.so", "libOpenSLES.so",
		"libjnigraphics.so", "libvulkan.so", "libmediandk.so", "libnativewindow.so",
		"libcamera2ndk.so", "libaaudio.so", "libamidi.so", "libbinder_ndk.so", "libneuralnetworks.so":
		return true
	default:
		return false
	}
}

func validateGuestDependencyIdentity(name string, data []byte) error {
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("dependency %s: %w", name, err)
	}
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != elf.EM_AARCH64 || f.Type != elf.ET_DYN {
		return fmt.Errorf("dependency %s has unsupported ELF identity", name)
	}
	names, err := f.DynString(elf.DT_SONAME)
	if err != nil {
		return fmt.Errorf("dependency %s SONAME: %w", name, err)
	}
	if len(names) > 1 {
		return fmt.Errorf("dependency %s has multiple SONAMEs", name)
	}
	if len(names) == 1 {
		return validateProcessDependencySONAME(name, names[0])
	}
	return nil
}

// Only the pre-existing compatibility providers may be absent as ELF files.
// Native services (camera, graphics, media, etc.) must have an actual provider.
// This does not claim the legacy providers implement the entire Android ABI.
func legacyGuestPlatformLibrary(name string) bool {
	switch name {
	case "libc.so", "libm.so", "libdl.so", "ld-android.so", "liblog.so", "libandroid.so", "libz.so", "libstdc++.so", "libjnigraphics.so":
		return true
	default:
		return false
	}
}

func (r *Guest) resolveLibraryImport(current *pendingGuestLibrary, requirement ImportRequirement, pending map[string]*pendingGuestLibrary) (uint64, bool, error) {
	symbol := requirement.Name
	if r.audioUnavailableImport(requirement, current.needed) {
		return r.stub("audio-unavailable:slCreateEngine"), true, nil
	}
	if r.renderImportAddress(requirement, current.needed) {
		return r.stub(symbol), true, nil
	}
	if address, ok := platformDataSymbolAddress(symbol); ok {
		return address, true, nil
	}
	if current.name == "libdl.so" && strings.HasPrefix(symbol, "__loader_") {
		switch symbol {
		case "__loader_dlopen":
			return r.stub("__loader_dlopen"), true, nil
		case "__loader_dlsym":
			return r.stub("__loader_dlsym"), true, nil
		case "__loader_dlclose":
			return r.stub("dlclose"), true, nil
		case "__loader_dlerror":
			return r.stub("dlerror"), true, nil
		case "__loader_android_dlopen_ext":
			return r.stub("__loader_android_dlopen_ext"), true, nil
		default:
			// Keep optional linker entry points explicit; an executed stub still traps with its
			// exact internal symbol instead of silently jumping through an unresolved weak import.
			return r.stub(symbol), true, nil
		}
	}
	// NDK asset functions require the Java host's actual AssetManager. An Android
	// process-internal AssetManager pointer is not available to this JNI model.
	// Restrict the adapter to libandroid consumers (not arbitrary app symbols).
	if guestAssetImport(symbol) && (requirement.Library == "libandroid.so" || (requirement.Library == "" && containsGuestDependency(current.needed, "libandroid.so"))) {
		return r.stub(symbol), true, nil
	}
	profileLibdl := r.usesRealProfileLibdl(current, requirement, pending)
	// Use actual API26 Bionic for nonblocking thread helpers and strerror.
	// Blocking wait and creation use the cooperative guest scheduler.
	realBionicImport := r.systemProfile.strict() && requirement.Library == "libc.so" &&
		r.systemProfile.HasLibrary("libc.so") && (guestRealBionicThreadImport(symbol) || symbol == "strerror")
	if requirement.Library != "" && r.systemProfile != nil &&
		r.systemProfile.HasLibrary(requirement.Library) && resolvableGuestImport(symbol) &&
		!profileLibdl && !realBionicImport {
		return r.stub(symbol), true, nil
	}
	// Android API 23+ searches the local group breadth-first in DT_NEEDED order.
	// Strict profile namespace boundaries prevent APK code from importing private
	// platform definitions; system code cannot resolve against the app's objects.
	// Exact version/provider restrictions remain in effect.
	if r.systemProfile.strict() {
		systemRequester := r.systemProfile.HasLibrary(current.name)
		queue := append([]string(nil), current.needed...)
		seen := map[string]bool{}
		for len(queue) != 0 {
			name := queue[0]
			queue = queue[1:]
			if seen[name] || (systemRequester && !r.systemProfile.HasLibrary(name)) || (!systemRequester && r.systemProfile.isPrivate(name)) {
				continue
			}
			seen[name] = true
			image, deps := r.loaded[name], r.libraryNeeded[name]
			if node := pending[name]; node != nil {
				image, deps = node.image, node.needed
			}
			queue = append(queue, deps...)
			if image == nil {
				continue
			}
			if requirement.Library != "" && image.SONAME != requirement.Library {
				continue
			}
			if definition, ok := ResolveDynamicImport(requirement, image); ok && definition.Address != 0 {
				if r.unavailableRenderExport(symbol, name, definition.Type) {
					return r.renderUnavailableStub(symbol, name), true, nil
				}
				return definition.Address, true, nil
			}
		}
		if resolvableGuestImport(symbol) && !profileLibdl && !realBionicImport {
			return r.stub(symbol), true, nil
		}
		if requirement.Binding == elf.STB_WEAK {
			return 0, true, nil
		}
		return 0, false, nil
	}
	var matches []uint64
	var unavailableProvider string
	seenLibraries := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if seenLibraries[name] {
			return
		}
		seenLibraries[name] = true
		image := r.loaded[name]
		dependencies := r.libraryNeeded[name]
		if library := pending[name]; library != nil {
			image = library.image
			dependencies = library.needed
		}
		if image == nil {
			return
		}
		if requirement.Library != "" && image.SONAME != requirement.Library {
			for _, dependency := range dependencies {
				visit(dependency)
			}
			return
		}
		definition, defined := ResolveDynamicImport(requirement, image)
		address := uint64(0)
		if defined {
			address = definition.Address
		} else if requirement.Version == "" {
			address = image.ExportedSymbols[symbol]
		}
		if address != 0 {
			found := false
			for _, existing := range matches {
				if existing == address {
					found = true
					break
				}
			}
			if !found {
				matches = append(matches, address)
				if defined && r.unavailableRenderExport(symbol, name, definition.Type) {
					unavailableProvider = name
				}
			}
		}
		for _, dependency := range dependencies {
			visit(dependency)
		}
	}
	for _, dependency := range current.needed {
		visit(dependency)
	}
	if len(matches) > 1 {
		return 0, false, fmt.Errorf("ambiguous ELF import %q for %s resolves from multiple DT_NEEDED libraries", symbol, current.name)
	}
	if len(matches) == 1 {
		if unavailableProvider != "" {
			return r.renderUnavailableStub(symbol, unavailableProvider), true, nil
		}
		return matches[0], true, nil
	}
	if resolvableGuestImport(symbol) && !profileLibdl {
		return r.stub(symbol), true, nil
	}
	return 0, false, nil
}

func (r *Guest) usesRealProfileLibdl(current *pendingGuestLibrary, requirement ImportRequirement,
	pending map[string]*pendingGuestLibrary) bool {
	if r.systemProfile == nil || !r.systemProfile.HasLibrary("libdl.so") {
		return false
	}
	if requirement.Library != "" {
		return requirement.Library == "libdl.so"
	}
	if current == nil {
		return false
	}
	var profileLibdl *Image
	if library := pending["libdl.so"]; library != nil {
		profileLibdl = library.image
	}
	if profileLibdl == nil {
		profileLibdl = r.loaded["libdl.so"]
	}
	if profileLibdl == nil {
		return false
	}
	seen := make(map[string]bool)
	var hasLibrary func(string) bool
	hasLibrary = func(name string) bool {
		if name == "libdl.so" {
			return true
		}
		if seen[name] {
			return false
		}
		seen[name] = true
		dependencies := r.libraryNeeded[name]
		if library := pending[name]; library != nil {
			dependencies = library.needed
		}
		for _, dependency := range dependencies {
			if hasLibrary(dependency) {
				return true
			}
		}
		return false
	}
	for _, dependency := range current.needed {
		if hasLibrary(dependency) {
			if requirement.Version != "" {
				_, ok := ResolveDynamicImport(requirement, profileLibdl)
				return ok
			}
			return profileLibdl.ExportedSymbols[requirement.Name] != 0
		}
	}
	return false
}

func (r *Guest) finishJNILoad(name string, image *Image) (uint32, error) {
	if r.jniLoaded[name] {
		return r.loadVersions[name], nil
	}
	registeredBefore := len(r.registered)
	version := uint32(0)
	if entry := image.ExportedSymbols["JNI_OnLoad"]; entry != 0 {
		value, err := r.Call(entry, []uint64{probeVM, 0}, nil)
		if err == nil {
			version = uint32(value)
			err = validaVersionJNI(version)
		}
		if err != nil {
			err = fmt.Errorf("JNI_OnLoad de %s: %w", name, err)
			if len(r.registered) > registeredBefore {
				r.registered = r.registered[:registeredBefore]
			}
			r.loadErrors[name] = err
			return 0, err
		}
	}
	r.loadVersions[name] = version
	r.jniLoaded[name] = true
	return version, nil
}

func (r *Guest) indexNativeSymbols(library string, image *Image) {
	if image == nil {
		return
	}
	// A later DSO may add a collision or a better long JNI name. Drop prior resolutions before
	// publishing this image's symbols; successful lookups are constant-time between loads.
	r.nativeMethodCache = map[nativeMethodKey]NativeMethod{}
	for symbol, entry := range image.ExportedSymbols {
		if entry == 0 || !strings.HasPrefix(symbol, "Java_") {
			continue
		}
		owners := append(r.nativeSymbols[symbol], loadedNativeSymbol{Entry: entry, Library: library})
		sort.Slice(owners, func(i, j int) bool { return owners[i].Library < owners[j].Library })
		r.nativeSymbols[symbol] = owners
	}
}

func (r *Guest) unindexNativeSymbols(library string) {
	for symbol, owners := range r.nativeSymbols {
		retained := owners[:0]
		for _, owner := range owners {
			if owner.Library != library {
				retained = append(retained, owner)
			}
		}
		if len(retained) == 0 {
			delete(r.nativeSymbols, symbol)
		} else {
			r.nativeSymbols[symbol] = retained
		}
	}
}

func validaVersionJNI(version uint32) error {
	switch version {
	case 0x00010001, 0x00010002, 0x00010004, 0x00010006, 0x00010008:
		return nil
	default:
		return fmt.Errorf("devolvió una versión JNI no compatible %#08x", version)
	}
}

func (r *Guest) runInitArray(data []byte, img *Image) error {
	return r.runInitArrayWith(data, img, func(entry uint64, _ string) error {
		_, err := r.Call(entry, nil, nil)
		return err
	})
}

func (r *Guest) runInitArrayNested(data []byte, img *Image) error {
	return r.runInitArrayWith(data, img, func(entry uint64, kind string) error {
		return r.callNestedInitializer(entry, img.SONAME, kind)
	})
}

func (r *Guest) runInitArrayWith(data []byte, img *Image, call func(uint64, string) error) error {
	metadata, err := readProcessELFInitializers(data, img, false)
	if err != nil {
		return err
	}
	if metadata.Init != 0 {
		if err := call(metadata.Init, "DT_INIT"); err != nil {
			return fmt.Errorf("DT_INIT at %#x: %w", metadata.Init, err)
		}
	}
	for offset := uint64(0); offset < metadata.InitArraySize; offset += 8 {
		entry, err := r.memory.ReadUint(metadata.InitArray+offset, 8)
		if err != nil {
			return err
		}
		if entry != 0 && entry != math.MaxUint64 {
			if err := call(entry, fmt.Sprintf(".init_array[%d]", offset/8)); err != nil {
				return fmt.Errorf(".init_array at %#x: %w", entry, err)
			}
		}
	}
	return nil
}

func (r *Guest) installJNITables() error {
	// One attached JNI thread. These entries operate on that thread only;
	// they do not create or schedule a new native thread.
	for i, name := range []string{"JavaVM.AttachCurrentThread", "JavaVM.DetachCurrentThread", "JavaVM.GetEnv", "JavaVM.AttachCurrentThreadAsDaemon"} {
		index := i + 4
		if err := r.memory.WriteUint(probeVMTable+uint64(index*8), 8, r.stub(name)); err != nil {
			return err
		}
	}
	if err := r.memory.WriteUint(probeVM, 8, probeVMTable); err != nil {
		return err
	}
	known := map[int]string{
		4: "JNIEnv.GetVersion", 6: "JNIEnv.FindClass", 13: "JNIEnv.Throw", 14: "JNIEnv.ThrowNew",
		15: "JNIEnv.ExceptionOccurred", 16: "JNIEnv.ExceptionDescribe", 17: "JNIEnv.ExceptionClear",
		21: "JNIEnv.NewGlobalRef", 22: "JNIEnv.DeleteGlobalRef",
		23: "JNIEnv.DeleteLocalRef",
		24: "JNIEnv.IsSameObject", 25: "JNIEnv.NewLocalRef", 28: "JNIEnv.NewObject", 29: "JNIEnv.NewObjectV",
		30: "JNIEnv.NewObjectA", 31: "JNIEnv.GetObjectClass",
		33: "JNIEnv.GetMethodID", 113: "JNIEnv.GetStaticMethodID",
		34: "JNIEnv.CallObjectMethod", 35: "JNIEnv.CallObjectMethodV", 36: "JNIEnv.CallObjectMethodA",
		114: "JNIEnv.CallStaticObjectMethod", 115: "JNIEnv.CallStaticObjectMethodV",
		116: "JNIEnv.CallStaticObjectMethodA",
		94:  "JNIEnv.GetFieldID", 95: "JNIEnv.GetObjectField",
		96: "JNIEnv.GetBooleanField", 97: "JNIEnv.GetByteField", 98: "JNIEnv.GetCharField", 99: "JNIEnv.GetShortField",
		100: "JNIEnv.GetIntField", 101: "JNIEnv.GetLongField", 102: "JNIEnv.GetFloatField", 103: "JNIEnv.GetDoubleField",
		104: "JNIEnv.SetObjectField", 105: "JNIEnv.SetBooleanField", 106: "JNIEnv.SetByteField", 107: "JNIEnv.SetCharField",
		108: "JNIEnv.SetShortField", 109: "JNIEnv.SetIntField", 110: "JNIEnv.SetLongField", 111: "JNIEnv.SetFloatField", 112: "JNIEnv.SetDoubleField",
		144: "JNIEnv.GetStaticFieldID", 145: "JNIEnv.GetStaticObjectField",
		146: "JNIEnv.GetStaticBooleanField", 147: "JNIEnv.GetStaticByteField", 148: "JNIEnv.GetStaticCharField", 149: "JNIEnv.GetStaticShortField",
		150: "JNIEnv.GetStaticIntField", 151: "JNIEnv.GetStaticLongField", 152: "JNIEnv.GetStaticFloatField", 153: "JNIEnv.GetStaticDoubleField",
		154: "JNIEnv.SetStaticObjectField", 155: "JNIEnv.SetStaticBooleanField", 156: "JNIEnv.SetStaticByteField", 157: "JNIEnv.SetStaticCharField",
		158: "JNIEnv.SetStaticShortField", 159: "JNIEnv.SetStaticIntField", 160: "JNIEnv.SetStaticLongField", 161: "JNIEnv.SetStaticFloatField", 162: "JNIEnv.SetStaticDoubleField",
		171: "JNIEnv.GetArrayLength", 173: "JNIEnv.GetObjectArrayElement",
		172: "JNIEnv.NewObjectArray", 174: "JNIEnv.SetObjectArrayElement", 175: "JNIEnv.NewBooleanArray", 176: "JNIEnv.NewByteArray", 177: "JNIEnv.NewCharArray", 178: "JNIEnv.NewShortArray", 179: "JNIEnv.NewIntArray",
		180: "JNIEnv.NewLongArray", 181: "JNIEnv.NewFloatArray", 182: "JNIEnv.NewDoubleArray",
		163: "JNIEnv.NewString", 164: "JNIEnv.GetStringLength", 165: "JNIEnv.GetStringChars",
		166: "JNIEnv.ReleaseStringChars", 167: "JNIEnv.NewStringUTF", 168: "JNIEnv.GetStringUTFLength",
		169: "JNIEnv.GetStringUTFChars", 170: "JNIEnv.ReleaseStringUTFChars",
		219: "JNIEnv.GetJavaVM", 220: "JNIEnv.GetStringRegion", 221: "JNIEnv.GetStringUTFRegion",
		224: "JNIEnv.GetStringCritical", 225: "JNIEnv.ReleaseStringCritical",
		183: "JNIEnv.GetBooleanArrayElements", 184: "JNIEnv.GetByteArrayElements", 185: "JNIEnv.GetCharArrayElements", 186: "JNIEnv.GetShortArrayElements", 187: "JNIEnv.GetIntArrayElements", 188: "JNIEnv.GetLongArrayElements", 189: "JNIEnv.GetFloatArrayElements", 190: "JNIEnv.GetDoubleArrayElements",
		191: "JNIEnv.ReleaseBooleanArrayElements", 192: "JNIEnv.ReleaseByteArrayElements", 193: "JNIEnv.ReleaseCharArrayElements", 194: "JNIEnv.ReleaseShortArrayElements", 195: "JNIEnv.ReleaseIntArrayElements", 196: "JNIEnv.ReleaseLongArrayElements", 199: "JNIEnv.GetBooleanArrayRegion", 200: "JNIEnv.GetByteArrayRegion", 201: "JNIEnv.GetCharArrayRegion", 202: "JNIEnv.GetShortArrayRegion", 206: "JNIEnv.GetDoubleArrayRegion",
		197: "JNIEnv.ReleaseFloatArrayElements", 198: "JNIEnv.ReleaseDoubleArrayElements", 205: "JNIEnv.GetFloatArrayRegion",
		203: "JNIEnv.GetIntArrayRegion", 204: "JNIEnv.GetLongArrayRegion", 207: "JNIEnv.SetBooleanArrayRegion", 208: "JNIEnv.SetByteArrayRegion", 209: "JNIEnv.SetCharArrayRegion", 210: "JNIEnv.SetShortArrayRegion", 211: "JNIEnv.SetIntArrayRegion",
		212: "JNIEnv.SetLongArrayRegion", 214: "JNIEnv.SetDoubleArrayRegion",
		213: "JNIEnv.SetFloatArrayRegion", 215: "JNIEnv.RegisterNatives",
		222: "JNIEnv.GetPrimitiveArrayCritical", 223: "JNIEnv.ReleasePrimitiveArrayCritical",
		228: "JNIEnv.ExceptionCheck",
	}
	for index, method := range []string{"Boolean", "Byte", "Char", "Short", "Int", "Long", "Float", "Double", "Void"} {
		base := 37 + index*3
		known[base] = "JNIEnv.Call" + method + "Method"
		known[base+1] = "JNIEnv.Call" + method + "MethodV"
		known[base+2] = "JNIEnv.Call" + method + "MethodA"
	}
	for index, method := range []string{"Boolean", "Byte", "Char", "Short", "Int", "Long", "Float", "Double", "Void"} {
		base := 117 + index*3
		known[base] = "JNIEnv.CallStatic" + method + "Method"
		known[base+1] = "JNIEnv.CallStatic" + method + "MethodV"
		known[base+2] = "JNIEnv.CallStatic" + method + "MethodA"
	}
	for i := 0; i < 233; i++ {
		name := known[i]
		if name == "" {
			name = fmt.Sprintf("JNIEnv.slot%d", i)
		}
		if err := r.memory.WriteUint(probeJNITable+uint64(i*8), 8, r.stub(name)); err != nil {
			return err
		}
	}
	if err := r.memory.WriteUint(probeJNIEnv, 8, probeJNITable); err != nil {
		return err
	}
	for name, addr := range r.stubs {
		r.registerImport(name, addr)
	}
	return nil
}

func (r *Guest) registerImport(name string, addr uint64) {
	if r.cpu == nil {
		return
	}
	r.cpu.Imports[addr] = func(c *CPU) error { return r.callImport(c, name) }
}

func (r *Guest) failGuestSyscall(c *CPU, errno uint32) error {
	address := r.threadErrno(c)
	if err := c.Memory.WriteUint(address, 4, uint64(errno)); err != nil {
		return fmt.Errorf("write guest errno %d: %w", errno, err)
	}
	c.X[0] = uint64(uint32(0xffffffff))
	return nil
}

// recordGuestDiagnostic retains bounded, opt-in failure context without changing guest results.
func (r *Guest) recordGuestDiagnostic(message string) {
	if r == nil || message == "" || len(r.guestDiagnostics) >= 32 {
		return
	}
	if len(message) > 512 {
		message = message[:512] + "..."
	}
	r.guestDiagnostics = append(r.guestDiagnostics, message)
}

func (r *Guest) callImport(c *CPU, name string) error {
	if strings.HasPrefix(name, "render-unavailable:") {
		return fmt.Errorf("graphics export %s has no implementation in the current render bridge", strings.TrimPrefix(name, "render-unavailable:"))
	}
	if name == "audio-unavailable:slCreateEngine" {
		return r.rejectUnavailableAudio(c)
	}
	if renderImport(name) && r.renderBridge {
		return r.callRenderImport(c, name)
	}
	x0, x1, x2, x3, x4 := c.X[0], c.X[1], c.X[2], c.X[3], c.X[4]
	if c != r.cpu && (strings.HasPrefix(name, "JNIEnv.") || strings.HasPrefix(name, "JavaVM.") || name == "dlopen" || name == "dlclose" || name == "__loader_dlopen" || name == "__loader_android_dlopen_ext" || name == "__cxa_finalize" || name == "fork") {
		return fmt.Errorf("guest worker import %s requires per-thread JNI/loader/process support", name)
	}
	if handled, err := r.threadImport(c, name); handled {
		return err
	}
	if class, message, pending := r.PendingException(); pending && strings.HasPrefix(name, "JNIEnv.") && !jniAllowedWhileExceptionPending(name) {
		return fmt.Errorf("JNI %s called while %s is pending: %s", name, class, message)
	}
	if returnKind, ok := jniInstanceMethodReturnType(name); ok {
		result, err := r.callInstanceMethod(c, name, x1, x2, x3)
		if err != nil {
			return err
		}
		if r.pendingException != nil {
			c.X[0] = 0
			return nil
		}
		if returnKind == "L" {
			ref, err := r.newInstanceMethodObjectRef(result)
			if err != nil {
				return fmt.Errorf("JNI %s: %w", name, err)
			}
			if err := r.validateJNIObjectMethodReturn(name, r.jniMethodIDs[x2].signature, ref); err != nil {
				r.DeleteLocalRef(ref)
				return fmt.Errorf("JNI %s: %w", name, err)
			}
			c.X[0] = ref
			return nil
		}
		staticVariant := strings.Replace(name, "JNIEnv.Call", "JNIEnv.CallStatic", 1)
		return writeJNIStaticMethodResult(c, staticVariant, result, r.jniMethodIDs[x2].signature)
	}
	if _, ok := jniStaticPrimitiveMethodReturnType(name); ok {
		result, err := r.callStaticPrimitiveMethod(c, name, x1, x2, x3)
		if err != nil {
			return err
		}
		if r.pendingException != nil {
			c.X[0] = 0
			return nil
		}
		return writeJNIStaticMethodResult(c, name, result, r.jniMethodIDs[x2].signature)
	}
	if guestAssetImport(name) {
		return r.callAssetImport(c, name)
	}
	if guestStdioImport(name) {
		return r.callStdioImport(c, name)
	}
	switch name {
	case guestTLSDescName:
		return r.guestNativeTLSDescriptor(c)
	case "dlopen":
		return r.guestDlopen(c)
	case "__loader_android_get_exported_namespace":
		// Profiles currently inventory ELFs and access restrictions, but do not
		// declare exported namespaces. Android returns NULL for an absent name.
		// Never alias an unknown namespace to the default or relax checkAccess.
		if x0 != 0 {
			if _, err := readCStringLimit(c.Memory, x0, 4096); err != nil {
				return fmt.Errorf("read exported namespace name: %w", err)
			}
		}
		c.X[0] = 0
		return nil
	case "__loader_dlopen", "__loader_android_dlopen_ext":
		// Android libdl forwards the real caller PC, not libdl's return address.
		caller := c.X[2]
		if name == "__loader_android_dlopen_ext" {
			if c.X[2] != 0 {
				return r.dlopenFailure(c, fmt.Errorf("android_dlopen_ext extensions are unsupported"))
			}
			caller = c.X[3]
		}
		return r.guestDlopenFrom(c, caller)
	case "dlsym":
		return r.guestDlsym(c)
	case "__loader_dlsym":
		return r.guestDlsymFrom(c, c.X[2])
	case "dlclose":
		return r.guestDlclose(c)
	case "dlerror":
		return r.guestDlerror(c)
	case "JNIEnv.GetJavaVM":
		if x0 != probeJNIEnv {
			return fmt.Errorf("GetJavaVM on unknown JNIEnv %#x", x0)
		}
		if err := c.Memory.WriteUint(x1, 8, probeVM); err != nil {
			return err
		}
		c.X[0] = 0
	case "JavaVM.AttachCurrentThread", "JavaVM.AttachCurrentThreadAsDaemon":
		if x0 != probeVM {
			return fmt.Errorf("attach on unknown JavaVM %#x", x0)
		}
		// JNI attach is idempotent for an already attached thread. No new thread.
		if err := c.Memory.WriteUint(x1, 8, probeJNIEnv); err != nil {
			return err
		}
		c.X[0] = 0
	case "JavaVM.DetachCurrentThread":
		if x0 != probeVM {
			return fmt.Errorf("detach on unknown JavaVM %#x", x0)
		}
		// Calls currently execute on the Java-owned thread with an active frame.
		// It cannot be detached safely (JNI_ERR).
		c.X[0] = uint64(^uint32(0))
	case "JavaVM.GetEnv":
		if err := c.Memory.WriteUint(x1, 8, probeJNIEnv); err != nil {
			return err
		}
		c.X[0] = 0
	case "JNIEnv.GetVersion":
		c.X[0] = 0x00010006
	case "JNIEnv.ExceptionCheck":
		if r.pendingException != nil {
			c.X[0] = 1
		} else {
			c.X[0] = 0
		}
	case "JNIEnv.ExceptionOccurred":
		if r.pendingException == nil {
			c.X[0] = 0
			break
		}
		ref, err := r.NewObjectRef(r.pendingException, r.pendingException.class)
		if err != nil {
			return fmt.Errorf("JNI ExceptionOccurred: %w", err)
		}
		c.X[0] = ref
	case "JNIEnv.ExceptionDescribe":
		// JNI specifies that this diagnostic also clears the pending exception.
		// No fabricated stack trace: record only the class and message we have.
		if class, message, pending := r.PendingException(); pending {
			if len(r.logs) < 1024 {
				r.logs = append(r.logs, GuestLog{Priority: 6, Tag: "JNI.ExceptionDescribe", Format: class + ": " + message})
			}
			r.ClearPendingException()
		}
		c.X[0] = 0
	case "JNIEnv.ExceptionClear":
		r.ClearPendingException()
		c.X[0] = 0
	case "JNIEnv.Throw":
		object, known := r.objectRefs[x1]
		if x1 == 0 || !known || object.identity == nil {
			return fmt.Errorf("JNI Throw received null or unknown throwable reference %#x", x1)
		}
		descriptor := jniObjectReferenceDescriptor(object.class)
		if !strings.HasPrefix(descriptor, "L") || !strings.HasSuffix(descriptor, ";") {
			return fmt.Errorf("JNI Throw received non-Throwable class %q", object.class)
		}
		r.SetPendingException(strings.TrimSuffix(strings.TrimPrefix(descriptor, "L"), ";"), "")
		c.X[0] = 0
	case "JNIEnv.ThrowNew":
		class := r.classes[x1]
		if class == "" {
			return fmt.Errorf("JNI ThrowNew received unknown class reference %#x", x1)
		}
		message, err := readCStringLimit(c.Memory, x2, int(probeHeapSize))
		if err != nil {
			return fmt.Errorf("JNI ThrowNew message: %w", err)
		}
		r.SetPendingException(class, message)
		c.X[0] = 0
	case "AndroidBitmap_getInfo":
		bitmap, err := r.bitmapFromRef(x1)
		if err != nil {
			return err
		}
		info := make([]byte, 20)
		binary.LittleEndian.PutUint32(info[0:], bitmap.Width)
		binary.LittleEndian.PutUint32(info[4:], bitmap.Height)
		binary.LittleEndian.PutUint32(info[8:], bitmap.Stride)
		binary.LittleEndian.PutUint32(info[12:], bitmap.Format)
		if err := c.Memory.Write(x2, info); err != nil {
			return err
		}
		c.X[0] = 0
	case "AndroidBitmap_lockPixels":
		bitmap, err := r.bitmapFromRef(x1)
		if err != nil {
			return err
		}
		if bitmap.locked {
			return fmt.Errorf("AndroidBitmap_lockPixels called while pixels are already locked")
		}
		if bitmap.pixelsAddress == 0 {
			ptr, err := r.allocate(uint64(len(bitmap.pixels) + 16))
			if err != nil {
				return err
			}
			bitmap.pixelsAddress = ptr
		}
		if err := c.Memory.Write(bitmap.pixelsAddress, bitmap.pixels); err != nil {
			return err
		}
		if err := c.Memory.WriteUint(x2, 8, bitmap.pixelsAddress); err != nil {
			return err
		}
		bitmap.locked = true
		c.X[0] = 0
	case "AndroidBitmap_unlockPixels":
		bitmap, err := r.bitmapFromRef(x1)
		if err != nil {
			return err
		}
		if !bitmap.locked || bitmap.pixelsAddress == 0 {
			return fmt.Errorf("AndroidBitmap_unlockPixels called without a successful lock")
		}
		if err := c.Memory.Read(bitmap.pixelsAddress, bitmap.pixels); err != nil {
			return err
		}
		bitmap.locked = false
		c.X[0] = 0
	case "__android_log_print":
		tag, err := readCString(c.Memory, x1)
		if err != nil {
			return err
		}
		format, err := readCString(c.Memory, x2)
		if err != nil {
			return err
		}
		if len(r.logs) < 1024 {
			r.logs = append(r.logs, GuestLog{Priority: int32(x0), Tag: tag, Format: format})
		}
		c.X[0] = 0
	case "__emutls_get_address":
		return r.guestEmutlsGetAddress(c)
	case "calloc":
		if x1 != 0 && x0 > math.MaxUint64/x1 {
			return r.failAllocation(c, name, x0, fmt.Errorf("calloc product overflow: %d * %d", x0, x1))
		}
		size := x0 * x1
		ptr, err := r.allocate(size)
		if err != nil {
			return r.failAllocation(c, name, size, err)
		}
		if err := r.clearAllocation(ptr, r.heapAllocs[ptr]); err != nil {
			r.release(ptr)
			return err
		}
		c.X[0] = ptr
	case "realloc":
		if x0 == 0 {
			ptr, err := r.allocate(x1)
			if err != nil {
				return r.failAllocation(c, name, x1, err)
			}
			c.X[0] = ptr
			return nil
		}
		oldSize := r.heapAllocs[x0]
		if oldSize == 0 {
			return fmt.Errorf("guest realloc received unknown allocation %#x", x0)
		}
		if x1 == 0 {
			r.release(x0)
			c.X[0] = 0
			return nil
		}
		// Retain the original allocation if allocation of the new block fails.
		if x1 <= oldSize {
			c.X[0] = x0
			return nil
		}
		ptr, err := r.allocate(x1)
		if err != nil {
			return r.failAllocation(c, name, x1, err)
		}
		if err := r.copyAllocation(ptr, x0, oldSize); err != nil {
			r.release(ptr)
			return err
		}
		r.release(x0)
		c.X[0] = ptr
	case "memset":
		if x2 == 0 {
			c.X[0] = x0
			return nil
		}
		size, err := guestMemorySize(x2)
		if err != nil {
			return fmt.Errorf("guest memset: %w", err)
		}
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(x1)
		}
		if err := c.Memory.Write(x0, data); err != nil {
			return err
		}
		c.X[0] = x0
	case "memcpy", "memmove":
		if x2 == 0 {
			c.X[0] = x0
			return nil
		}
		size, err := guestMemorySize(x2)
		if err != nil {
			return fmt.Errorf("guest %s: %w", name, err)
		}
		data := make([]byte, size)
		if err := c.Memory.Read(x1, data); err != nil {
			return err
		}
		if err := c.Memory.Write(x0, data); err != nil {
			return err
		}
		c.X[0] = x0
	case "memcmp":
		if x2 == 0 {
			c.X[0] = 0
			return nil
		}
		size, err := guestMemorySize(x2)
		if err != nil {
			return fmt.Errorf("guest memcmp: %w", err)
		}
		left, right := make([]byte, size), make([]byte, size)
		if err := c.Memory.Read(x0, left); err != nil {
			return err
		}
		if err := c.Memory.Read(x1, right); err != nil {
			return err
		}
		result := int64(0)
		for i := range left {
			if left[i] != right[i] {
				result = int64(left[i]) - int64(right[i])
				break
			}
		}
		c.X[0] = uint64(result)
	case "strlen":
		value, err := readCStringLimit(c.Memory, x0, int(probeHeapSize))
		if err != nil {
			return err
		}
		c.X[0] = uint64(len(value))
	case "strncmp":
		limit, err := guestMemorySize(x2)
		if err != nil {
			return fmt.Errorf("guest strncmp: %w", err)
		}
		result, err := compareBoundedGuestStrings(c.Memory, x0, x1, limit)
		if err != nil {
			return err
		}
		c.X[0] = uint64(int64(result))
	case "strcmp":
		limit := int(probeHeapSize)
		left, err := readCStringLimit(c.Memory, x0, limit)
		if err != nil {
			return err
		}
		right, err := readCStringLimit(c.Memory, x1, limit)
		if err != nil {
			return err
		}
		c.X[0] = uint64(int64(compareGuestStrings(left, right, limit)))
	case "JNIEnv.FindClass":
		class, err := readCString(c.Memory, x1)
		if err != nil {
			return err
		}
		c.X[0] = r.EnsureClassRef(class)
	case "JNIEnv.IsSameObject":
		if r.IsSameObject(x1, x2) {
			c.X[0] = 1
		} else {
			c.X[0] = 0
		}
	case "JNIEnv.NewLocalRef":
		ref, err := r.NewLocalRef(x1)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.GetObjectClass":
		ref, err := r.GetObjectClass(x1)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.GetMethodID":
		id, err := r.jniMethodIDFromCall(c, x1, x2, x3, false)
		if err != nil {
			return err
		}
		c.X[0] = id
	case "JNIEnv.GetStaticMethodID":
		id, err := r.jniMethodIDFromCall(c, x1, x2, x3, true)
		if err != nil {
			return err
		}
		c.X[0] = id
	case "JNIEnv.NewObject", "JNIEnv.NewObjectV", "JNIEnv.NewObjectA":
		ref, err := r.newObject(c, name, x1, x2, x3)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewString":
		length := int32(uint32(x2))
		if length < 0 || uint64(length) > probeHeapSize/2 {
			return fmt.Errorf("JNI NewString length %d is outside the guest limit", length)
		}
		data := make([]byte, int(length)*2)
		if len(data) > 0 {
			if err := c.Memory.Read(x1, data); err != nil {
				return fmt.Errorf("JNI NewString UTF-16 input: %w", err)
			}
		}
		units := make([]uint16, int(length))
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(data[i*2 : i*2+2])
		}
		ref, err := r.newUTF16StringRef(units)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewStringUTF":
		if x1 == 0 {
			c.X[0] = 0
			break
		}
		encoded, err := readCStringLimit(c.Memory, x1, int(probeHeapSize))
		if err != nil {
			return fmt.Errorf("JNI NewStringUTF input: %w", err)
		}
		value, err := decodeModifiedUTF8(encoded)
		if err != nil {
			return fmt.Errorf("JNI NewStringUTF input: %w", err)
		}
		if uint64(len(value.UTF16)) > probeHeapSize/2 {
			return fmt.Errorf("JNI NewStringUTF length %d exceeds guest limit", len(value.UTF16))
		}
		ref, err := r.NewObjectRef(value, "java/lang/String")
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.GetStringLength", "JNIEnv.GetStringUTFLength":
		if x1 == 0 {
			c.X[0] = 0
			break
		}
		value, _, err := r.guestString(x1)
		if err != nil {
			return err
		}
		if name == "JNIEnv.GetStringLength" {
			c.X[0] = uint64(len(value.UTF16))
		} else {
			c.X[0] = uint64(len(modifiedUTF8(value)))
		}
	case "JNIEnv.GetStringRegion", "JNIEnv.GetStringUTFRegion":
		value, _, err := r.guestString(x1)
		if err != nil {
			return err
		}
		start, length := int32(uint32(x2)), int32(uint32(x3))
		end := int64(start) + int64(length)
		if start < 0 || length < 0 || end > int64(len(value.UTF16)) {
			return fmt.Errorf("JNI %s range [%d,%d) is outside string length %d",
				name, start, end, len(value.UTF16))
		}
		units := value.UTF16[int(start):int(end)]
		var data []byte
		if name == "JNIEnv.GetStringUTFRegion" {
			data = modifiedUTF8(&GuestString{UTF16: units})
		} else {
			data = make([]byte, len(units)*2)
			for i, unit := range units {
				binary.LittleEndian.PutUint16(data[i*2:i*2+2], unit)
			}
		}
		if len(data) > 0 {
			if err := c.Memory.Write(x4, data); err != nil {
				return fmt.Errorf("JNI %s output: %w", name, err)
			}
		}
	case "JNIEnv.GetStringChars", "JNIEnv.GetStringUTFChars", "JNIEnv.GetStringCritical":
		if x1 == 0 {
			c.X[0] = 0
			break
		}
		value, identity, err := r.guestString(x1)
		if err != nil {
			return err
		}
		var data []byte
		if name == "JNIEnv.GetStringUTFChars" {
			data = append(modifiedUTF8(value), 0)
		} else {
			data = make([]byte, len(value.UTF16)*2)
			for i, unit := range value.UTF16 {
				binary.LittleEndian.PutUint16(data[i*2:i*2+2], unit)
			}
		}
		pointer, err := r.pinStringBuffer(identity, data)
		if err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				r.releaseStringBuffer(x1, pointer)
				return err
			}
		}
		c.X[0] = pointer
	case "JNIEnv.ReleaseStringChars", "JNIEnv.ReleaseStringUTFChars", "JNIEnv.ReleaseStringCritical":
		if err := r.releaseStringBuffer(x1, x2); err != nil {
			return err
		}
	case "JNIEnv.CallStaticObjectMethod", "JNIEnv.CallStaticObjectMethodV", "JNIEnv.CallStaticObjectMethodA":
		result, err := r.callStaticObjectMethod(c, name, x1, x2, x3)
		if err != nil {
			return err
		}
		if r.pendingException != nil {
			c.X[0] = 0
			break
		}
		if err := r.validateJNIObjectMethodReturn(name, r.jniMethodIDs[x2].signature, result); err != nil {
			r.DeleteLocalRef(result)
			return fmt.Errorf("JNI %s: %w", name, err)
		}
		c.X[0] = result
	case "JNIEnv.DeleteLocalRef":
		r.DeleteLocalRef(x1)
	case "JNIEnv.NewGlobalRef":
		ref, err := r.NewGlobalRef(x1)
		if err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.DeleteGlobalRef":
		r.DeleteGlobalRef(x1)
	case "__cxa_finalize":
	case "free":
		if x0 != 0 {
			r.release(x0)
		}
	case "JNIEnv.GetFieldID":
		id, err := r.jniFieldIDFromCall(c, x1, x2, x3, false)
		if err != nil {
			return err
		}
		c.X[0] = id
	case "JNIEnv.GetStaticFieldID":
		id, err := r.jniFieldIDFromCall(c, x1, x2, x3, true)
		if err != nil {
			return err
		}
		field := r.jniFieldIDs[id]
		if err := r.initializeJNIStaticField(field); err != nil {
			if !r.setPendingJNIException(err) {
				return fmt.Errorf("JNI GetStaticFieldID %s.%s: %w", field.class, field.name, err)
			}
			c.X[0] = 0
			break
		}
		c.X[0] = id
	case "JNIEnv.GetBooleanField", "JNIEnv.GetByteField", "JNIEnv.GetCharField", "JNIEnv.GetShortField",
		"JNIEnv.GetFloatField", "JNIEnv.GetDoubleField", "JNIEnv.SetBooleanField", "JNIEnv.SetByteField",
		"JNIEnv.SetCharField", "JNIEnv.SetShortField", "JNIEnv.SetFloatField", "JNIEnv.SetDoubleField",
		"JNIEnv.GetStaticBooleanField", "JNIEnv.GetStaticByteField", "JNIEnv.GetStaticCharField", "JNIEnv.GetStaticShortField",
		"JNIEnv.GetStaticFloatField", "JNIEnv.GetStaticDoubleField", "JNIEnv.SetStaticBooleanField", "JNIEnv.SetStaticByteField",
		"JNIEnv.SetStaticCharField", "JNIEnv.SetStaticShortField", "JNIEnv.SetStaticFloatField", "JNIEnv.SetStaticDoubleField":
		if err := r.callJNIPrimitiveField(c, name); err != nil {
			return err
		}
	case "JNIEnv.GetObjectField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || field.static || !jniReferenceFieldSignature(field.signature) {
			return fmt.Errorf("JNI GetObjectField received unknown or non-reference field ID %#x", x2)
		}
		identity, ok := r.ObjectRef(x1)
		if !ok || identity == nil {
			return fmt.Errorf("JNI GetObjectField received unknown object reference %#x", x1)
		}
		fields, ok := identity.(JNIFieldAccess)
		if !ok {
			return fmt.Errorf("JNI GetObjectField object %T does not expose fields", identity)
		}
		value, found, err := fields.GetJNIField(field.class, field.name, field.signature)
		if err != nil {
			return fmt.Errorf("JNI GetObjectField %s.%s: %w", field.class, field.name, err)
		}
		if !found || value == nil {
			c.X[0] = 0
			break
		}
		objectIdentity, class := value, jniClassNameForField(field.signature)
		if object, ok := value.(JNIObjectField); ok {
			objectIdentity, class, err = object.JNIObjectField()
			if err != nil {
				return fmt.Errorf("JNI GetObjectField %s.%s: %w", field.class, field.name, err)
			}
		}
		ref, err := r.NewObjectRef(objectIdentity, class)
		if err != nil {
			return fmt.Errorf("JNI GetObjectField %s.%s: %w", field.class, field.name, err)
		}
		c.X[0] = ref
	case "JNIEnv.GetStaticObjectField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || !field.static || !jniReferenceFieldSignature(field.signature) {
			return fmt.Errorf("JNI GetStaticObjectField received unknown or non-reference static field ID %#x", x2)
		}
		if r.classes[x1] == "" || r.staticFields == nil {
			return fmt.Errorf("JNI GetStaticObjectField has no DEX static-field adapter for class reference %#x", x1)
		}
		if err := r.initializeJNIStaticField(field); err != nil {
			if !r.setPendingJNIException(err) {
				return fmt.Errorf("JNI GetStaticObjectField %s.%s: %w", field.class, field.name, err)
			}
			c.X[0] = 0
			break
		}
		value, found, err := r.staticFields.GetJNIStaticField(field.class, field.name, field.signature)
		if err != nil {
			return fmt.Errorf("JNI GetStaticObjectField %s.%s: %w", field.class, field.name, err)
		}
		if !found || value == nil {
			c.X[0] = 0
			break
		}
		objectIdentity, class := value, jniClassNameForField(field.signature)
		if object, ok := value.(JNIObjectField); ok {
			objectIdentity, class, err = object.JNIObjectField()
			if err != nil {
				return fmt.Errorf("JNI GetStaticObjectField %s.%s: %w", field.class, field.name, err)
			}
		}
		ref, err := r.NewObjectRef(objectIdentity, class)
		if err != nil {
			return fmt.Errorf("JNI GetStaticObjectField %s.%s: %w", field.class, field.name, err)
		}
		c.X[0] = ref
	case "JNIEnv.GetIntField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || field.static || field.signature != "I" {
			return fmt.Errorf("JNI GetIntField received unknown or non-int field ID %#x", x2)
		}
		identity, ok := r.ObjectRef(x1)
		if !ok || identity == nil {
			return fmt.Errorf("JNI GetIntField received unknown object reference %#x", x1)
		}
		fields, ok := identity.(JNIFieldAccess)
		if !ok {
			return fmt.Errorf("JNI GetIntField object %T does not expose fields", identity)
		}
		value, found, err := fields.GetJNIField(field.class, field.name, field.signature)
		if err != nil {
			return fmt.Errorf("JNI GetIntField %s.%s: %w", field.class, field.name, err)
		}
		if !found {
			c.X[0] = 0
			break
		}
		number, ok := jniInt32(value)
		if !ok {
			return fmt.Errorf("JNI GetIntField %s.%s has value %T, not an int", field.class, field.name, value)
		}
		c.X[0] = uint64(uint32(number))
	case "JNIEnv.SetIntField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || field.static || field.signature != "I" {
			return fmt.Errorf("JNI SetIntField received unknown or non-int field ID %#x", x2)
		}
		identity, ok := r.ObjectRef(x1)
		if !ok || identity == nil {
			return fmt.Errorf("JNI SetIntField received unknown object reference %#x", x1)
		}
		fields, ok := identity.(JNIFieldAccess)
		if !ok {
			return fmt.Errorf("JNI SetIntField object %T does not expose fields", identity)
		}
		if err := fields.SetJNIField(field.class, field.name, field.signature, int32(uint32(x3))); err != nil {
			return fmt.Errorf("JNI SetIntField %s.%s: %w", field.class, field.name, err)
		}
	case "JNIEnv.SetObjectField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || field.static || !jniReferenceFieldSignature(field.signature) {
			return fmt.Errorf("JNI SetObjectField received unknown or non-reference field ID %#x", x2)
		}
		identity, ok := r.ObjectRef(x1)
		if !ok || identity == nil {
			return fmt.Errorf("JNI SetObjectField received unknown object reference %#x", x1)
		}
		fields, ok := identity.(JNIFieldAccess)
		if !ok {
			return fmt.Errorf("JNI SetObjectField object %T does not expose fields", identity)
		}
		var value any
		if x3 != 0 {
			var found bool
			value, found = r.ObjectRef(x3)
			if !found || value == nil {
				return fmt.Errorf("JNI SetObjectField received unknown value reference %#x", x3)
			}
		}
		if err := fields.SetJNIField(field.class, field.name, field.signature, value); err != nil {
			return fmt.Errorf("JNI SetObjectField %s.%s: %w", field.class, field.name, err)
		}
	case "JNIEnv.GetLongField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || field.static || field.signature != "J" {
			return fmt.Errorf("JNI GetLongField received unknown or non-long field ID %#x", x2)
		}
		identity, ok := r.ObjectRef(x1)
		if !ok || identity == nil {
			return fmt.Errorf("JNI GetLongField received unknown object reference %#x", x1)
		}
		fields, ok := identity.(JNIFieldAccess)
		if !ok {
			return fmt.Errorf("JNI GetLongField object %T does not expose fields", identity)
		}
		value, found, err := fields.GetJNIField(field.class, field.name, field.signature)
		if err != nil {
			return fmt.Errorf("JNI GetLongField %s.%s: %w", field.class, field.name, err)
		}
		if !found {
			c.X[0] = 0
			break
		}
		number, ok := jniInt64(value)
		if !ok {
			return fmt.Errorf("JNI GetLongField %s.%s has value %T, not a long", field.class, field.name, value)
		}
		c.X[0] = uint64(number)
	case "JNIEnv.SetLongField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || field.static || field.signature != "J" {
			return fmt.Errorf("JNI SetLongField received unknown or non-long field ID %#x", x2)
		}
		identity, ok := r.ObjectRef(x1)
		if !ok || identity == nil {
			return fmt.Errorf("JNI SetLongField received unknown object reference %#x", x1)
		}
		fields, ok := identity.(JNIFieldAccess)
		if !ok {
			return fmt.Errorf("JNI SetLongField object %T does not expose fields", identity)
		}
		if err := fields.SetJNIField(field.class, field.name, field.signature, int64(x3)); err != nil {
			return fmt.Errorf("JNI SetLongField %s.%s: %w", field.class, field.name, err)
		}
	case "JNIEnv.GetStaticIntField", "JNIEnv.GetStaticLongField":
		field, ok := r.jniFieldIDs[x2]
		want := "I"
		if name == "JNIEnv.GetStaticLongField" {
			want = "J"
		}
		if !ok || !field.static || field.signature != want {
			return fmt.Errorf("JNI %s received unknown or mismatched static field ID %#x", name, x2)
		}
		if r.classes[x1] == "" || r.staticFields == nil {
			return fmt.Errorf("JNI %s has no DEX static-field adapter for class reference %#x", name, x1)
		}
		if err := r.initializeJNIStaticField(field); err != nil {
			if !r.setPendingJNIException(err) {
				return fmt.Errorf("JNI %s %s.%s: %w", name, field.class, field.name, err)
			}
			c.X[0] = 0
			break
		}
		value, found, err := r.staticFields.GetJNIStaticField(field.class, field.name, field.signature)
		if err != nil {
			return fmt.Errorf("JNI %s %s.%s: %w", name, field.class, field.name, err)
		}
		if !found || value == nil {
			c.X[0] = 0
			break
		}
		if want == "I" {
			number, ok := jniInt32(value)
			if !ok {
				return fmt.Errorf("JNI %s %s.%s has value %T, not an int", name, field.class, field.name, value)
			}
			c.X[0] = uint64(uint32(number))
		} else {
			number, ok := jniInt64(value)
			if !ok {
				return fmt.Errorf("JNI %s %s.%s has value %T, not a long", name, field.class, field.name, value)
			}
			c.X[0] = uint64(number)
		}
	case "JNIEnv.SetStaticIntField", "JNIEnv.SetStaticLongField":
		field, ok := r.jniFieldIDs[x2]
		want := "I"
		value := any(int32(uint32(x3)))
		if name == "JNIEnv.SetStaticLongField" {
			want = "J"
			value = int64(x3)
		}
		if !ok || !field.static || field.signature != want {
			return fmt.Errorf("JNI %s received unknown or mismatched static field ID %#x", name, x2)
		}
		if r.classes[x1] == "" || r.staticFields == nil {
			return fmt.Errorf("JNI %s has no DEX static-field adapter for class reference %#x", name, x1)
		}
		if err := r.initializeJNIStaticField(field); err != nil {
			if !r.setPendingJNIException(err) {
				return fmt.Errorf("JNI %s %s.%s: %w", name, field.class, field.name, err)
			}
			break
		}
		if err := r.staticFields.SetJNIStaticField(field.class, field.name, field.signature, value); err != nil {
			return fmt.Errorf("JNI %s %s.%s: %w", name, field.class, field.name, err)
		}
	case "JNIEnv.SetStaticObjectField":
		field, ok := r.jniFieldIDs[x2]
		if !ok || !field.static || !jniReferenceFieldSignature(field.signature) {
			return fmt.Errorf("JNI SetStaticObjectField received unknown or non-reference static field ID %#x", x2)
		}
		if r.classes[x1] == "" || r.staticFields == nil {
			return fmt.Errorf("JNI SetStaticObjectField has no DEX static-field adapter for class reference %#x", x1)
		}
		if err := r.initializeJNIStaticField(field); err != nil {
			if !r.setPendingJNIException(err) {
				return fmt.Errorf("JNI SetStaticObjectField %s.%s: %w", field.class, field.name, err)
			}
			break
		}
		var value any
		if x3 != 0 {
			var found bool
			value, found = r.ObjectRef(x3)
			if !found || value == nil {
				return fmt.Errorf("JNI SetStaticObjectField received unknown value reference %#x", x3)
			}
		}
		if err := r.staticFields.SetJNIStaticField(field.class, field.name, field.signature, value); err != nil {
			return fmt.Errorf("JNI SetStaticObjectField %s.%s: %w", field.class, field.name, err)
		}
	case "JNIEnv.RegisterNatives":
		class := r.classes[x1]
		count := int(x3)
		if count < 0 || count > 4096 {
			return fmt.Errorf("invalid RegisterNatives count %d", count)
		}
		for i := 0; i < count; i++ {
			row := x2 + uint64(i*24)
			namePtr, err := c.Memory.ReadUint(row, 8)
			if err != nil {
				return err
			}
			sigPtr, err := c.Memory.ReadUint(row+8, 8)
			if err != nil {
				return err
			}
			entry, err := c.Memory.ReadUint(row+16, 8)
			if err != nil {
				return err
			}
			method, err := readCString(c.Memory, namePtr)
			if err != nil {
				return err
			}
			sig, err := readCString(c.Memory, sigPtr)
			if err != nil {
				return err
			}
			r.registered = append(r.registered, NativeMethod{Class: class, Name: method, Signature: sig, Entry: entry})
		}
		c.X[0] = 0
	case "JNIEnv.NewByteArray":
		length := int64(x1)
		if length < 0 || uint64(length) > maxGuestJNIByteArraySize {
			return fmt.Errorf("JNI NewByteArray length %d is outside the guest limit", length)
		}
		ref := r.newByteArrayLength(int(length))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewBooleanArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize {
			return fmt.Errorf("JNI NewBooleanArray length %d is outside the guest limit", length)
		}
		ref := r.newBooleanArray(make([]byte, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewCharArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/2 {
			return fmt.Errorf("JNI NewCharArray length %d is outside the guest limit", length)
		}
		ref := r.newCharArray(make([]uint16, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewShortArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/2 {
			return fmt.Errorf("JNI NewShortArray length %d is outside the guest limit", length)
		}
		ref := r.newShortArray(make([]uint16, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewDoubleArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/8 {
			return fmt.Errorf("JNI NewDoubleArray length %d is outside the guest limit", length)
		}
		ref := r.newDoubleArray(make([]float64, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewIntArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/4 {
			return fmt.Errorf("JNI NewIntArray length %d is outside the guest limit", length)
		}
		ref := r.newIntArray(make([]int32, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewLongArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/8 {
			return fmt.Errorf("JNI NewLongArray length %d is outside the guest limit", length)
		}
		ref := r.newLongArray(make([]int64, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewFloatArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/4 {
			return fmt.Errorf("JNI NewFloatArray length %d is outside the guest limit", length)
		}
		ref := r.newFloatArray(make([]float32, int(length)))
		if err := r.trackNewArrayRef(ref); err != nil {
			return err
		}
		c.X[0] = ref
	case "JNIEnv.NewObjectArray":
		length := int64(int32(uint32(x1)))
		if length < 0 || uint64(length) > probeHeapSize/16 {
			return fmt.Errorf("JNI NewObjectArray length %d is outside the guest limit", length)
		}
		componentClass, knownClass := r.classes[x2]
		if !knownClass {
			return fmt.Errorf("JNI NewObjectArray received unknown class reference %#x", x2)
		}
		componentDescriptor, err := jniObjectArrayComponentDescriptor(componentClass)
		if err != nil {
			return fmt.Errorf("JNI NewObjectArray class %q: %w", componentClass, err)
		}
		var initial any
		if x3 != 0 {
			object, knownObject := r.objectRefs[x3]
			if !knownObject {
				return fmt.Errorf("JNI NewObjectArray received unknown initial element reference %#x", x3)
			}
			initial = object.identity
			actualDescriptor := jniObjectReferenceDescriptor(object.class)
			assignable, hierarchyKnown := r.referenceAssignable(componentDescriptor, actualDescriptor)
			if !assignable {
				if !hierarchyKnown {
					r.SetPendingException("java/lang/ArrayStoreException",
						fmt.Sprintf("cannot determine whether %s is assignable to %s", actualDescriptor, componentDescriptor))
				} else {
					r.SetPendingException("java/lang/ArrayStoreException",
						fmt.Sprintf("%s is not assignable to %s", actualDescriptor, componentDescriptor))
				}
				c.X[0] = 0
				break
			}
		}
		values := make([]any, int(length))
		classes := make([]string, int(length))
		for index := range values {
			values[index] = initial
			if x3 != 0 {
				classes[index] = r.objectRefs[x3].class
			}
		}
		array := &guestObjectArray{values: values, classes: classes}
		ref, err := r.NewObjectRef(array, "["+componentDescriptor)
		if err != nil {
			return fmt.Errorf("JNI NewObjectArray: %w", err)
		}
		c.X[0] = ref
	case "JNIEnv.GetArrayLength":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetArrayLength used a deleted local array reference %#x", x1)
		}
		if values, ok := r.arrays[x1]; ok {
			c.X[0] = uint64(len(values))
		} else if values, ok := r.byteArrays[x1]; ok {
			c.X[0] = uint64(len(values))
		} else if values, ok := r.intArrays[x1]; ok {
			c.X[0] = uint64(len(values))
		} else if values, ok := r.longArrays[x1]; ok {
			c.X[0] = uint64(len(values))
		} else if values, ok := r.shortArrays[x1]; ok {
			c.X[0] = uint64(len(values))
		} else if values, ok := r.doubleArrays[x1]; ok {
			c.X[0] = uint64(len(values))
		} else {
			if object, known := r.objectRefs[x1]; known {
				if strings.HasPrefix(object.class, "[") {
					array, ok := object.identity.(JNIArrayField)
					if !ok {
						return fmt.Errorf("JNI GetArrayLength %s does not expose array length", object.class)
					}
					length, err := array.JNIArrayLength()
					if err != nil {
						return fmt.Errorf("JNI GetArrayLength %s: %w", object.class, err)
					}
					if length < 0 || uint64(length) > math.MaxInt32 {
						return fmt.Errorf("JNI GetArrayLength %s returned invalid length %d", object.class, length)
					}
					c.X[0] = uint64(uint32(length))
					break
				}
				return fmt.Errorf("JNI GetArrayLength does not support %s", object.class)
			}
			return fmt.Errorf("JNI GetArrayLength received unknown array reference %#x", x1)
		}
	case "JNIEnv.GetObjectArrayElement":
		if x1 == 0 {
			return fmt.Errorf("JNI GetObjectArrayElement received null array")
		}
		object, known := r.objectRefs[x1]
		if !known || !strings.HasPrefix(object.class, "[") {
			return fmt.Errorf("JNI GetObjectArrayElement received unknown or non-array reference %#x", x1)
		}
		if !strings.HasPrefix(object.class, "[L") && !strings.HasPrefix(object.class, "[[") {
			return fmt.Errorf("JNI GetObjectArrayElement expects an object array, got %s", object.class)
		}
		array, ok := object.identity.(JNIObjectArrayField)
		if !ok {
			return fmt.Errorf("JNI GetObjectArrayElement %s does not expose object elements", object.class)
		}
		index := int32(uint32(x2))
		if index < 0 {
			return fmt.Errorf("JNI GetObjectArrayElement received negative index %d", index)
		}
		value, found, err := array.GetJNIObjectArrayElement(int(index))
		if err != nil {
			return fmt.Errorf("JNI GetObjectArrayElement %s[%d]: %w", object.class, index, err)
		}
		if !found || value == nil {
			c.X[0] = 0
			break
		}
		identity, class := value, jniClassNameForField(object.class[1:])
		hasRuntimeClass := false
		if guestArray, isGuestArray := object.identity.(*guestObjectArray); isGuestArray && int(index) < len(guestArray.classes) {
			if guestArray.classes[index] != "" {
				class = jniClassNameForField(guestArray.classes[index])
				hasRuntimeClass = true
			}
		}
		if text, isString := value.(string); isString {
			// DEX stores const-string values as Go strings. Once one crosses JNI it must have
			// an object identity so GetStringUTFChars and repeated array reads see a Java String.
			ref, err := r.NewStringRef(text)
			if err != nil {
				return fmt.Errorf("JNI GetObjectArrayElement %s[%d]: %w", object.class, index, err)
			}
			identity, _ = r.ObjectRef(ref)
			class = "java/lang/String"
			if guestArray, isGuestArray := object.identity.(*guestObjectArray); isGuestArray {
				err = guestArray.SetElement(int(index), identity, class)
			} else {
				err = array.SetJNIObjectArrayElement(int(index), identity)
			}
			if err != nil {
				r.DeleteLocalRef(ref)
				return fmt.Errorf("JNI GetObjectArrayElement %s[%d] materializing String: %w", object.class, index, err)
			}
			c.X[0] = ref
			break
		}
		if _, isString := value.(*GuestString); isString {
			class = "java/lang/String"
		} else if field, ok := value.(JNIObjectField); ok {
			var fieldClass string
			identity, fieldClass, err = field.JNIObjectField()
			if err != nil {
				return fmt.Errorf("JNI GetObjectArrayElement %s[%d]: %w", object.class, index, err)
			}
			if !hasRuntimeClass {
				class = fieldClass
			}
		}
		ref, err := r.NewObjectRef(identity, class)
		if err != nil {
			return fmt.Errorf("JNI GetObjectArrayElement %s[%d]: %w", object.class, index, err)
		}
		c.X[0] = ref
	case "JNIEnv.SetObjectArrayElement":
		if x1 == 0 {
			return fmt.Errorf("JNI SetObjectArrayElement received null array")
		}
		object, known := r.objectRefs[x1]
		if !known || !strings.HasPrefix(object.class, "[") {
			return fmt.Errorf("JNI SetObjectArrayElement received unknown or non-array reference %#x", x1)
		}
		if !strings.HasPrefix(object.class, "[L") && !strings.HasPrefix(object.class, "[[") {
			return fmt.Errorf("JNI SetObjectArrayElement expects an object array, got %s", object.class)
		}
		array, ok := object.identity.(JNIObjectArrayField)
		if !ok {
			return fmt.Errorf("JNI SetObjectArrayElement %s does not expose object elements", object.class)
		}
		index := int32(uint32(x2))
		if index < 0 {
			return fmt.Errorf("JNI SetObjectArrayElement received negative index %d", index)
		}
		var value any
		var valueClass string
		if x3 != 0 {
			valueRef, found := r.objectRefs[x3]
			if !found || valueRef.identity == nil {
				return fmt.Errorf("JNI SetObjectArrayElement received unknown value reference %#x", x3)
			}
			value, valueClass = valueRef.identity, jniObjectReferenceDescriptor(valueRef.class)
			componentDescriptor := object.class[1:]
			assignable, hierarchyKnown := r.referenceAssignable(componentDescriptor, valueClass)
			if !assignable {
				if !hierarchyKnown {
					r.SetPendingException("java/lang/ArrayStoreException",
						fmt.Sprintf("cannot determine whether %s is assignable to %s", valueClass, componentDescriptor))
				} else {
					r.SetPendingException("java/lang/ArrayStoreException",
						fmt.Sprintf("%s is not assignable to %s", valueClass, componentDescriptor))
				}
				c.X[0] = 0
				break
			}
		}
		var storeErr error
		if guestArray, isGuestArray := object.identity.(*guestObjectArray); isGuestArray {
			storeErr = guestArray.SetElement(int(index), value, valueClass)
		} else {
			storeErr = array.SetJNIObjectArrayElement(int(index), value)
		}
		if storeErr != nil {
			return fmt.Errorf("JNI SetObjectArrayElement %s[%d]: %w", object.class, index, storeErr)
		}
	case "JNIEnv.GetIntArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetIntArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.intArrays[x1]
		if !ok {
			if x1 == 0 {
				c.X[0] = 0
				return nil
			}
			if object, known := r.objectRefs[x1]; known {
				return fmt.Errorf("JNI GetIntArrayElements expects int[], got %s", object.class)
			}
			return fmt.Errorf("JNI GetIntArrayElements received unknown array reference %#x", x1)
		}
		root := r.arrayRoots[x1]
		if root == 0 {
			root = x1
			r.arrayRoots[x1] = root
		}
		ptr := r.arrayData[root]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values)*4 + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[root] = ptr
		}
		if err := r.writeIntArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseIntArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI ReleaseIntArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.intArrays[x1]
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI ReleaseIntArrayElements received unknown array reference %#x", x1)
		}
		if ok && x3 != 2 {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
			}
			ptr := r.arrayData[root]
			if ptr == 0 || ptr != x2 {
				return fmt.Errorf("JNI ReleaseIntArrayElements without matching GetIntArrayElements")
			}
			updated, err := r.readIntArray(ptr, len(values))
			if err != nil {
				return err
			}
			copy(values, updated)
		}
	case "JNIEnv.GetIntArrayRegion", "JNIEnv.SetIntArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI int array region used a deleted local reference %#x", x1)
		}
		values, ok := r.intArrays[x1]
		start, count := int(int32(uint32(x2))), int(int32(uint32(x3)))
		if !ok || start < 0 || count < 0 || start > len(values) || count > len(values)-start {
			return fmt.Errorf("int array region out of bounds: start=%d length=%d", start, count)
		}
		if name == "JNIEnv.GetIntArrayRegion" {
			return r.writeIntArray(x4, values[start:start+count])
		}
		updated, err := r.readIntArray(x4, count)
		if err != nil {
			return err
		}
		copy(values[start:start+count], updated)
	case "JNIEnv.GetLongArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetLongArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.longArrays[x1]
		if !ok {
			if x1 == 0 {
				c.X[0] = 0
				return nil
			}
			if object, known := r.objectRefs[x1]; known {
				return fmt.Errorf("JNI GetLongArrayElements expects long[], got %s", object.class)
			}
			return fmt.Errorf("JNI GetLongArrayElements received unknown array reference %#x", x1)
		}
		root := r.arrayRoots[x1]
		if root == 0 {
			root = x1
			r.arrayRoots[x1] = root
		}
		ptr := r.arrayData[root]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values)*8 + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[root] = ptr
		}
		if err := r.writeLongArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseLongArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI ReleaseLongArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.longArrays[x1]
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI ReleaseLongArrayElements received unknown array reference %#x", x1)
		}
		if ok && x3 != 2 {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
			}
			ptr := r.arrayData[root]
			if ptr == 0 || ptr != x2 {
				return fmt.Errorf("JNI ReleaseLongArrayElements without matching GetLongArrayElements")
			}
			updated, err := r.readLongArray(ptr, len(values))
			if err != nil {
				return err
			}
			copy(values, updated)
		}
	case "JNIEnv.GetLongArrayRegion", "JNIEnv.SetLongArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI long array region used a deleted local reference %#x", x1)
		}
		values, ok := r.longArrays[x1]
		start, count := int(int32(uint32(x2))), int(int32(uint32(x3)))
		if !ok || start < 0 || count < 0 || start > len(values) || count > len(values)-start {
			return fmt.Errorf("long array region out of bounds: start=%d length=%d", start, count)
		}
		if name == "JNIEnv.GetLongArrayRegion" {
			return r.writeLongArray(x4, values[start:start+count])
		}
		updated, err := r.readLongArray(x4, count)
		if err != nil {
			return err
		}
		copy(values[start:start+count], updated)
	case "JNIEnv.GetCharArrayElements", "JNIEnv.GetShortArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI %s used a deleted local array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		values, ok := r.shortArrays[x1]
		wantClass, wantName := "[C", "char[]"
		if name == "JNIEnv.GetShortArrayElements" {
			wantClass, wantName = "[S", "short[]"
		}
		if object, known := r.objectRefs[x1]; known && object.class != wantClass {
			return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
		}
		if !ok {
			if x1 == 0 {
				c.X[0] = 0
				return nil
			}
			return fmt.Errorf("JNI %s received unknown array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		root := r.arrayRoots[x1]
		if root == 0 {
			root = x1
			r.arrayRoots[x1] = root
		}
		ptr := r.arrayData[root]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values)*2 + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[root] = ptr
		}
		if err := r.writeShortArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseCharArrayElements", "JNIEnv.ReleaseShortArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI %s used a deleted local array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		values, ok := r.shortArrays[x1]
		wantClass, wantName := "[C", "char[]"
		if name == "JNIEnv.ReleaseShortArrayElements" {
			wantClass, wantName = "[S", "short[]"
		}
		if object, known := r.objectRefs[x1]; known && object.class != wantClass {
			return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
		}
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI %s received unknown array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		if ok && x3 != 2 {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
			}
			ptr := r.arrayData[root]
			if ptr == 0 || ptr != x2 {
				return fmt.Errorf("JNI %s without matching Get%sArrayElements", strings.TrimPrefix(name, "JNIEnv."), strings.TrimSuffix(wantName, "[]"))
			}
			updated, err := r.readShortArray(ptr, len(values))
			if err != nil {
				return err
			}
			copy(values, updated)
		}
	case "JNIEnv.GetCharArrayRegion", "JNIEnv.SetCharArrayRegion", "JNIEnv.GetShortArrayRegion", "JNIEnv.SetShortArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI %s used a deleted local array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		values, ok := r.shortArrays[x1]
		wantClass, wantName := "[C", "char[]"
		if strings.Contains(name, "Short") {
			wantClass, wantName = "[S", "short[]"
		}
		if object, known := r.objectRefs[x1]; known && object.class != wantClass {
			return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
		}
		start, count := int(int32(uint32(x2))), int(int32(uint32(x3)))
		if !ok || start < 0 || count < 0 || start > len(values) || count > len(values)-start {
			return fmt.Errorf("%s region out of bounds: start=%d length=%d", wantName, start, count)
		}
		if strings.HasPrefix(name, "JNIEnv.Get") {
			return r.writeShortArray(x4, values[start:start+count])
		}
		updated, err := r.readShortArray(x4, count)
		if err != nil {
			return err
		}
		copy(values[start:start+count], updated)
	case "JNIEnv.GetDoubleArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetDoubleArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.doubleArrays[x1]
		if object, known := r.objectRefs[x1]; known && object.class != "[D" {
			return fmt.Errorf("JNI GetDoubleArrayElements expects double[], got %s", object.class)
		}
		if !ok {
			if x1 == 0 {
				c.X[0] = 0
				return nil
			}
			return fmt.Errorf("JNI GetDoubleArrayElements received unknown array reference %#x", x1)
		}
		root := r.arrayRoots[x1]
		if root == 0 {
			root = x1
			r.arrayRoots[x1] = root
		}
		ptr := r.arrayData[root]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values)*8 + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[root] = ptr
		}
		if err := r.writeDoubleArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseDoubleArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI ReleaseDoubleArrayElements used a deleted local array reference %#x", x1)
		}
		values, ok := r.doubleArrays[x1]
		if object, known := r.objectRefs[x1]; known && object.class != "[D" {
			return fmt.Errorf("JNI ReleaseDoubleArrayElements expects double[], got %s", object.class)
		}
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI ReleaseDoubleArrayElements received unknown array reference %#x", x1)
		}
		if ok && x3 != 2 {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
			}
			ptr := r.arrayData[root]
			if ptr == 0 || ptr != x2 {
				return fmt.Errorf("JNI ReleaseDoubleArrayElements without matching GetDoubleArrayElements")
			}
			updated, err := r.readDoubleArray(ptr, len(values))
			if err != nil {
				return err
			}
			copy(values, updated)
		}
	case "JNIEnv.GetDoubleArrayRegion", "JNIEnv.SetDoubleArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI double[] region used a deleted local reference %#x", x1)
		}
		values, ok := r.doubleArrays[x1]
		if object, known := r.objectRefs[x1]; known && object.class != "[D" {
			return fmt.Errorf("JNI %s expects double[], got %s", strings.TrimPrefix(name, "JNIEnv."), object.class)
		}
		start, count := int(int32(uint32(x2))), int(int32(uint32(x3)))
		if !ok || start < 0 || count < 0 || start > len(values) || count > len(values)-start {
			return fmt.Errorf("double[] region out of bounds: start=%d length=%d", start, count)
		}
		if name == "JNIEnv.GetDoubleArrayRegion" {
			return r.writeDoubleArray(x4, values[start:start+count])
		}
		updated, err := r.readDoubleArray(x4, count)
		if err != nil {
			return err
		}
		copy(values[start:start+count], updated)
	case "JNIEnv.GetBooleanArrayElements", "JNIEnv.GetByteArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI %s used a deleted local array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		values, ok := r.byteArrays[x1]
		wantClass, wantName := "[B", "byte[]"
		if name == "JNIEnv.GetBooleanArrayElements" {
			wantClass, wantName = "[Z", "boolean[]"
		}
		if object, known := r.objectRefs[x1]; known && object.class != wantClass {
			return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
		}
		if !ok {
			if x1 == 0 {
				c.X[0] = 0
				return nil
			}
			if object, known := r.objectRefs[x1]; known {
				return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
			}
			return fmt.Errorf("JNI %s received unknown array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		root := r.arrayRoots[x1]
		if root == 0 {
			root = x1
			r.arrayRoots[x1] = root
		}
		ptr := r.arrayData[root]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values) + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[root] = ptr
		}
		if err := r.writeByteArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseBooleanArrayElements", "JNIEnv.ReleaseByteArrayElements":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI %s used a deleted local array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		values, ok := r.byteArrays[x1]
		wantClass, wantName := "[B", "byte[]"
		if name == "JNIEnv.ReleaseBooleanArrayElements" {
			wantClass, wantName = "[Z", "boolean[]"
		}
		if object, known := r.objectRefs[x1]; known && object.class != wantClass {
			return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
		}
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI %s received unknown array reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		if ok && x3 != 2 {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
			}
			ptr := r.arrayData[root]
			if ptr == 0 {
				return fmt.Errorf("JNI ReleaseByteArrayElements without GetByteArrayElements")
			}
			if err := c.Memory.Read(x2, values); err != nil {
				return err
			}
			if wantClass == "[Z" {
				for i, value := range values {
					if value != 0 {
						values[i] = 1
					}
				}
			}
		}
	case "JNIEnv.GetBooleanArrayRegion", "JNIEnv.SetBooleanArrayRegion", "JNIEnv.GetByteArrayRegion", "JNIEnv.SetByteArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI %s used a deleted local reference %#x", strings.TrimPrefix(name, "JNIEnv."), x1)
		}
		values, ok := r.byteArrays[x1]
		wantClass, wantName := "[B", "byte[]"
		if strings.Contains(name, "Boolean") {
			wantClass, wantName = "[Z", "boolean[]"
		}
		if object, known := r.objectRefs[x1]; known && object.class != wantClass {
			return fmt.Errorf("JNI %s expects %s, got %s", strings.TrimPrefix(name, "JNIEnv."), wantName, object.class)
		}
		start, count := int(int32(uint32(x2))), int(int32(uint32(x3)))
		if !ok || start < 0 || count < 0 || start > len(values) || count > len(values)-start {
			return fmt.Errorf("%s region out of bounds: start=%d length=%d", wantName, start, count)
		}
		if strings.HasPrefix(name, "JNIEnv.Get") {
			return c.Memory.Write(x4, values[start:start+count])
		}
		updated := values[start : start+count]
		if err := c.Memory.Read(x4, updated); err != nil {
			return err
		}
		if wantClass == "[Z" {
			for i, value := range updated {
				if value != 0 {
					updated[i] = 1
				}
			}
		}
		copy(values[start:start+count], updated)
	case "JNIEnv.GetFloatArrayElements", "JNIEnv.GetPrimitiveArrayCritical":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI GetFloatArrayElements used a deleted local array reference %#x", x1)
		}
		if values, ok := r.shortArrays[x1]; ok {
			if name != "JNIEnv.GetPrimitiveArrayCritical" {
				class := r.objectRefs[x1].class
				return fmt.Errorf("JNI GetFloatArrayElements expects float[], got %s", class)
			}
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
				r.arrayRoots[x1] = root
			}
			ptr := r.arrayData[root]
			if ptr == 0 {
				allocated, err := r.allocate(uint64(len(values)*2 + 16))
				if err != nil {
					return err
				}
				ptr = allocated
				r.arrayData[root] = ptr
			}
			if err := r.writeShortArray(ptr, values); err != nil {
				return err
			}
			if x2 != 0 {
				if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
					return err
				}
			}
			c.X[0] = ptr
			return nil
		}
		if values, ok := r.doubleArrays[x1]; ok {
			if name != "JNIEnv.GetPrimitiveArrayCritical" {
				return fmt.Errorf("JNI GetFloatArrayElements expects float[], got double[]")
			}
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
				r.arrayRoots[x1] = root
			}
			ptr := r.arrayData[root]
			if ptr == 0 {
				allocated, err := r.allocate(uint64(len(values)*8 + 16))
				if err != nil {
					return err
				}
				ptr = allocated
				r.arrayData[root] = ptr
			}
			if err := r.writeDoubleArray(ptr, values); err != nil {
				return err
			}
			if x2 != 0 {
				if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
					return err
				}
			}
			c.X[0] = ptr
			return nil
		}
		if values, ok := r.longArrays[x1]; ok {
			if name != "JNIEnv.GetPrimitiveArrayCritical" {
				return fmt.Errorf("JNI GetFloatArrayElements expects float[], got long[]")
			}
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
				r.arrayRoots[x1] = root
			}
			ptr := r.arrayData[root]
			if ptr == 0 {
				allocated, err := r.allocate(uint64(len(values)*8 + 16))
				if err != nil {
					return err
				}
				ptr = allocated
				r.arrayData[root] = ptr
			}
			if err := r.writeLongArray(ptr, values); err != nil {
				return err
			}
			if x2 != 0 {
				if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
					return err
				}
			}
			c.X[0] = ptr
			return nil
		}
		if values, ok := r.intArrays[x1]; ok {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
				r.arrayRoots[x1] = root
			}
			ptr := r.arrayData[root]
			if ptr == 0 {
				allocated, err := r.allocate(uint64(len(values)*4 + 16))
				if err != nil {
					return err
				}
				ptr = allocated
				r.arrayData[root] = ptr
			}
			if err := r.writeIntArray(ptr, values); err != nil {
				return err
			}
			if x2 != 0 {
				if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
					return err
				}
			}
			c.X[0] = ptr
			return nil
		}
		if values, ok := r.byteArrays[x1]; ok {
			root := r.arrayRoots[x1]
			if root == 0 {
				root = x1
				r.arrayRoots[x1] = root
			}
			ptr := r.arrayData[root]
			if ptr == 0 {
				allocated, err := r.allocate(uint64(len(values) + 16))
				if err != nil {
					return err
				}
				ptr = allocated
				r.arrayData[root] = ptr
			}
			if err := r.writeByteArray(ptr, values); err != nil {
				return err
			}
			if x2 != 0 {
				if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
					return err
				}
			}
			c.X[0] = ptr
			return nil
		}
		values, ok := r.arrays[x1]
		if !ok {
			if object, known := r.objectRefs[x1]; known && object.class != "[F" {
				return fmt.Errorf("JNI GetFloatArrayElements expects float[], got %s", object.class)
			}
			if x1 != 0 {
				return fmt.Errorf("JNI GetFloatArrayElements received unknown array reference %#x", x1)
			}
			c.X[0] = 0
			return nil
		}
		ptr := r.arrayData[r.arrayRoots[x1]]
		if ptr == 0 {
			allocated, err := r.allocate(uint64(len(values)*4 + 16))
			if err != nil {
				return err
			}
			ptr = allocated
			r.arrayData[r.arrayRoots[x1]] = ptr
		}
		if err := r.writeFloatArray(ptr, values); err != nil {
			return err
		}
		if x2 != 0 {
			if err := c.Memory.WriteUint(x2, 1, 1); err != nil {
				return err
			}
		}
		c.X[0] = ptr
	case "JNIEnv.ReleaseFloatArrayElements", "JNIEnv.ReleasePrimitiveArrayCritical":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI ReleaseFloatArrayElements used a deleted local array reference %#x", x1)
		}
		if values, ok := r.shortArrays[x1]; ok {
			if name != "JNIEnv.ReleasePrimitiveArrayCritical" {
				class := r.objectRefs[x1].class
				return fmt.Errorf("JNI ReleaseFloatArrayElements expects float[], got %s", class)
			}
			if x3 != 2 {
				root := r.arrayRoots[x1]
				if root == 0 {
					root = x1
				}
				ptr := r.arrayData[root]
				if ptr == 0 || ptr != x2 {
					return fmt.Errorf("JNI ReleasePrimitiveArrayCritical does not match GetPrimitiveArrayCritical")
				}
				updated, err := r.readShortArray(ptr, len(values))
				if err != nil {
					return err
				}
				copy(values, updated)
			}
			return nil
		}
		if values, ok := r.doubleArrays[x1]; ok {
			if name != "JNIEnv.ReleasePrimitiveArrayCritical" {
				return fmt.Errorf("JNI ReleaseFloatArrayElements expects float[], got double[]")
			}
			if x3 != 2 {
				root := r.arrayRoots[x1]
				if root == 0 {
					root = x1
				}
				ptr := r.arrayData[root]
				if ptr == 0 || ptr != x2 {
					return fmt.Errorf("JNI ReleasePrimitiveArrayCritical does not match GetPrimitiveArrayCritical")
				}
				updated, err := r.readDoubleArray(ptr, len(values))
				if err != nil {
					return err
				}
				copy(values, updated)
			}
			return nil
		}
		if values, ok := r.longArrays[x1]; ok {
			if name != "JNIEnv.ReleasePrimitiveArrayCritical" {
				return fmt.Errorf("JNI ReleaseFloatArrayElements expects float[], got long[]")
			}
			if x3 != 2 {
				root := r.arrayRoots[x1]
				if root == 0 {
					root = x1
				}
				ptr := r.arrayData[root]
				if ptr == 0 || ptr != x2 {
					return fmt.Errorf("JNI ReleasePrimitiveArrayCritical does not match GetPrimitiveArrayCritical")
				}
				updated, err := r.readLongArray(ptr, len(values))
				if err != nil {
					return err
				}
				copy(values, updated)
			}
			return nil
		}
		if values, ok := r.intArrays[x1]; ok {
			if name != "JNIEnv.ReleasePrimitiveArrayCritical" {
				return fmt.Errorf("JNI ReleaseFloatArrayElements expects float[], got int[]")
			}
			if x3 != 2 {
				root := r.arrayRoots[x1]
				if root == 0 {
					root = x1
				}
				ptr := r.arrayData[root]
				if ptr == 0 || ptr != x2 {
					return fmt.Errorf("JNI ReleasePrimitiveArrayCritical does not match GetPrimitiveArrayCritical")
				}
				updated, err := r.readIntArray(ptr, len(values))
				if err != nil {
					return err
				}
				copy(values, updated)
			}
			return nil
		}
		if values, ok := r.byteArrays[x1]; ok {
			if x3 != 2 {
				root := r.arrayRoots[x1]
				if root == 0 {
					root = x1
				}
				ptr := r.arrayData[root]
				if ptr == 0 || ptr != x2 {
					return fmt.Errorf("JNI ReleasePrimitiveArrayCritical does not match GetPrimitiveArrayCritical")
				}
				updated := make([]byte, len(values))
				if err := c.Memory.Read(ptr, updated); err != nil {
					return err
				}
				if object := r.objectRefs[x1]; object.class == "[Z" {
					for i, value := range updated {
						if value != 0 {
							updated[i] = 1
						}
					}
				}
				copy(values, updated)
			}
			return nil
		}
		values, ok := r.arrays[x1]
		if !ok && x1 != 0 {
			return fmt.Errorf("JNI ReleaseFloatArrayElements received unknown array reference %#x", x1)
		}
		if ok && x3 != 2 {
			ptr := r.arrayData[r.arrayRoots[x1]]
			if ptr == 0 {
				return fmt.Errorf("release without GetFloatArrayElements")
			}
			updated, err := r.readFloatArray(ptr, len(values))
			if err != nil {
				return err
			}
			copy(values, updated)
		}
	case "JNIEnv.GetFloatArrayRegion", "JNIEnv.SetFloatArrayRegion":
		if r.deletedArrayRefs[x1] {
			return fmt.Errorf("JNI float array region used a deleted local reference %#x", x1)
		}
		values, ok := r.arrays[x1]
		start, count := int(x2), int(x3)
		if !ok || start < 0 || count < 0 || start > len(values) || count > len(values)-start {
			return fmt.Errorf("float array region out of bounds: start=%d length=%d", start, count)
		}
		if name == "JNIEnv.GetFloatArrayRegion" {
			return r.writeFloatArray(x4, values[start:start+count])
		}
		updated, err := r.readFloatArray(x4, count)
		if err != nil {
			return err
		}
		copy(values[start:start+count], updated)
	case "android_get_application_target_sdk_version":
		c.X[0] = uint64(r.targetSDK)
	case "__system_property_get":
		key, err := readCString(c.Memory, x0)
		if err != nil {
			return err
		}
		value := ""
		if strings.Contains(strings.ToLower(key), "sdk") {
			value = strconv.Itoa(r.api)
		}
		if err := writeCString(c.Memory, x1, value); err != nil {
			return err
		}
		c.X[0] = uint64(len(value))
	case "chdir":
		return r.guestChdir(c)
	case "__errno":
		c.X[0] = r.threadErrno(c)
	case "close":
		fd := int(int32(x0))
		file, open := r.fileDescriptors[fd]
		if !open {
			if err := r.failGuestSyscall(c, 9); err != nil { // EBADF
				return fmt.Errorf("close(%d): %w", fd, err)
			}
			break
		}
		delete(r.fileDescriptors, fd)
		if file.binder != nil {
			delete(r.guestProcessState.openFiles, uint64(fd))
			delete(r.guestProcessState.fdCloseOnExec, uint64(fd))
		}
		if file.pty != nil {
			if r.subprocessPTYMasterFD == fd {
				r.subprocessPTYMasterFD = 0
			}
			r.releaseVirtualPTYIfUnused(file.pty)
		}
		c.X[0] = 0
	case "__open_2":
		if x0 == 0 {
			if err := r.failGuestSyscall(c, 14); err != nil { // EFAULT
				return fmt.Errorf("open(null): %w", err)
			}
			break
		}
		path, err := readCStringLimit(c.Memory, x0, 4096)
		if err != nil {
			if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
				return fmt.Errorf("open path: %w", writeErr)
			}
			break
		}
		switch {
		case path == "/dev/binder":
			fd, errno := r.openGuestBinderDevice(path, x1)
			if errno != 0 {
				r.recordGuestDiagnostic(fmt.Sprintf("open path=%q flags=%#x errno=%d", path, x1, errno))
				if writeErr := r.failGuestSyscall(c, errno); writeErr != nil {
					return fmt.Errorf("open(%q): %w", path, writeErr)
				}
				break
			}
			r.recordGuestDiagnostic(fmt.Sprintf("open path=%q flags=%#x fd=%d result=0", path, x1, fd))
			c.X[0] = uint64(uint32(fd))
		case path == "/dev/ptmx":
			if len(r.ptys) >= maxGuestPTYs || len(r.fileDescriptors)+2 > maxGuestFileDescriptors {
				if err := r.failGuestSyscall(c, 24); err != nil { // EMFILE
					return fmt.Errorf("open(%q): %w", path, err)
				}
				break
			}
			masterFD, slaveFD, openErr := r.OpenVirtualPTYPair()
			if openErr != nil {
				if err := r.failGuestSyscall(c, 24); err != nil { // EMFILE
					return fmt.Errorf("open(%q): %w", path, err)
				}
				break
			}
			delete(r.fileDescriptors, slaveFD)
			pty := r.fileDescriptors[masterFD].pty
			pty.slaveLocked = true
			r.subprocessPTYMasterFD = masterFD
			c.X[0] = uint64(uint32(masterFD))
		case strings.HasPrefix(path, "/dev/pts/"):
			numberText := strings.TrimPrefix(path, "/dev/pts/")
			number, parseErr := strconv.ParseUint(numberText, 10, 32)
			pty := r.ptys[uint32(number)]
			if parseErr != nil || pty == nil {
				if err := r.failGuestSyscall(c, 2); err != nil { // ENOENT
					return fmt.Errorf("open(%q): %w", path, err)
				}
				break
			}
			if pty.slaveLocked {
				if err := r.failGuestSyscall(c, 13); err != nil { // EACCES
					return fmt.Errorf("open(%q): %w", path, err)
				}
				break
			}
			fd, openErr := r.OpenVirtualFileDescriptor("pty-slave")
			if openErr != nil {
				if err := r.failGuestSyscall(c, 24); err != nil { // EMFILE
					return fmt.Errorf("open(%q): %w", path, err)
				}
				break
			}
			r.fileDescriptors[fd] = guestFileDescriptor{kind: "pty-slave", pty: pty, ptySide: guestPTYSlave}
			c.X[0] = uint64(uint32(fd))
		default:
			if strings.HasPrefix(path, "/dev/") {
				r.recordGuestDiagnostic(fmt.Sprintf("open path=%q flags=%#x result=-ENOENT", path, x1))
			}
			if err := r.failGuestSyscall(c, 2); err != nil { // ENOENT: filesystem is not mounted
				return fmt.Errorf("open(%q): %w", path, err)
			}
		}
	case "grantpt", "unlockpt":
		fd := int(int32(x0))
		file, open := r.fileDescriptors[fd]
		if !open {
			if err := r.failGuestSyscall(c, 9); err != nil { // EBADF
				return fmt.Errorf("%s(%d): %w", name, fd, err)
			}
			break
		}
		if file.pty == nil || file.ptySide != guestPTYMaster {
			if err := r.failGuestSyscall(c, 25); err != nil { // ENOTTY
				return fmt.Errorf("%s(%d): %w", name, fd, err)
			}
			break
		}
		if name == "unlockpt" {
			file.pty.slaveLocked = false
		}
		c.X[0] = 0
	case "ptsname_r":
		fd := int(int32(x0))
		file, open := r.fileDescriptors[fd]
		if !open {
			c.X[0] = 9 // EBADF is returned directly by ptsname_r.
			break
		}
		if file.pty == nil || file.ptySide != guestPTYMaster {
			c.X[0] = 25 // ENOTTY is returned directly by ptsname_r.
			break
		}
		name := fmt.Sprintf("/dev/pts/%d", file.pty.number)
		if x1 == 0 {
			c.X[0] = 14 // EFAULT
			break
		}
		if x2 < uint64(len(name)+1) {
			c.X[0] = 34 // ERANGE
			break
		}
		if err := writeCString(c.Memory, x1, name); err != nil {
			c.X[0] = 14 // EFAULT
			break
		}
		c.X[0] = 0
	case "strdup":
		if x0 == 0 {
			if err := r.failGuestSyscall(c, 14); err != nil { // EFAULT
				return fmt.Errorf("strdup(null): %w", err)
			}
			c.X[0] = 0
			break
		}
		value, err := readCStringLimit(c.Memory, x0, int(probeHeapSize))
		if err != nil {
			if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
				return fmt.Errorf("strdup(%#x): %w", x0, writeErr)
			}
			c.X[0] = 0
			break
		}
		pointer, err := r.allocate(uint64(len(value) + 1))
		if err != nil {
			if writeErr := r.failGuestSyscall(c, 12); writeErr != nil { // ENOMEM
				return fmt.Errorf("strdup allocation: %w", writeErr)
			}
			c.X[0] = 0
			break
		}
		if err := writeCString(c.Memory, pointer, value); err != nil {
			r.release(pointer)
			if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
				return fmt.Errorf("strdup output: %w", writeErr)
			}
			c.X[0] = 0
			break
		}
		c.X[0] = pointer
	case "read":
		fd := int(int32(x0))
		file, open := r.fileDescriptors[fd]
		if !open {
			if err := r.failGuestSyscall(c, 9); err != nil { // EBADF
				return fmt.Errorf("read(%d): %w", fd, err)
			}
			break
		}
		if file.pty == nil {
			if err := r.failGuestSyscall(c, 95); err != nil { // ENOTSUP
				return fmt.Errorf("read(%d): %w", fd, err)
			}
			break
		}
		if x2 == 0 {
			c.X[0] = 0
			break
		}
		queue := guestPTYReadQueue(file)
		if len(*queue) == 0 {
			if err := r.failGuestSyscall(c, 11); err != nil { // EAGAIN
				return fmt.Errorf("read(%d): %w", fd, err)
			}
			break
		}
		count := uint64(len(*queue))
		if count > x2 {
			count = x2
		}
		if err := c.Memory.Write(x1, (*queue)[:int(count)]); err != nil {
			if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
				return fmt.Errorf("read(%d) destination: %w", fd, writeErr)
			}
			break
		}
		*queue = (*queue)[int(count):]
		c.X[0] = count
	case "write":
		fd := int(int32(x0))
		if fd == 1 || fd == 2 {
			if _, open := r.fileDescriptors[fd]; !open {
				return r.failGuestSyscall(c, 9)
			}
			n := processWrite(c, &r.guestProcessState, r.workingDirectoryFS, uint64(fd), x1, x2)
			if int64(n) < 0 {
				return r.failGuestSyscall(c, uint32(-int64(n)))
			}
			c.X[0] = n
			break
		}
		file, open := r.fileDescriptors[fd]
		if !open {
			if err := r.failGuestSyscall(c, 9); err != nil { // EBADF
				return fmt.Errorf("write(%d): %w", fd, err)
			}
			break
		}
		if file.pty == nil {
			if err := r.failGuestSyscall(c, 95); err != nil { // ENOTSUP
				return fmt.Errorf("write(%d): %w", fd, err)
			}
			break
		}
		if x2 == 0 {
			c.X[0] = 0
			break
		}
		queue := guestPTYWriteQueue(file)
		room := maxGuestPTYQueueBytes - len(*queue)
		if room <= 0 {
			if err := r.failGuestSyscall(c, 11); err != nil { // EAGAIN
				return fmt.Errorf("write(%d): %w", fd, err)
			}
			break
		}
		count := x2
		if count > uint64(room) {
			count = uint64(room)
		}
		payload := make([]byte, int(count))
		if err := c.Memory.Read(x1, payload); err != nil {
			if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
				return fmt.Errorf("write(%d) source: %w", fd, writeErr)
			}
			break
		}
		*queue = append(*queue, payload...)
		c.X[0] = count
	case "waitpid":
		pid := int(int32(x0))
		options := uint32(x2)
		if options&^guestWaitNoHang != 0 {
			if err := r.failGuestSyscall(c, 22); err != nil { // EINVAL
				return fmt.Errorf("waitpid options %#x: %w", options, err)
			}
			break
		}
		if pid == 0 || pid < -1 {
			if err := r.failGuestSyscall(c, 95); err != nil { // ENOTSUP: process groups are not modeled
				return fmt.Errorf("waitpid process group %d: %w", pid, err)
			}
			break
		}
		if pid == -1 {
			pid = 0
			for candidate := range r.processes {
				if pid == 0 || candidate < pid {
					pid = candidate
				}
			}
		}
		process, exists := r.processes[pid]
		if !exists {
			if err := r.failGuestSyscall(c, 10); err != nil { // ECHILD
				return fmt.Errorf("waitpid(%d): %w", pid, err)
			}
			break
		}
		if !process.exited {
			// The preview cannot block a Java thread while a virtual process awaits user input.
			// Keep the child registered; a later waitpid can reap it after the shell exits.
			c.X[0] = 0
			break
		}
		if x1 != 0 {
			if err := c.Memory.WriteUint(x1, 4, uint64(process.waitStatus)); err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("waitpid(%d) status: %w", pid, writeErr)
				}
				break
			}
		}
		delete(r.processes, pid)
		c.X[0] = uint64(uint32(pid))
	case "fork":
		pid, errno, err := r.startVirtualSubprocess()
		if err != nil {
			return fmt.Errorf("fork: %w", err)
		}
		if errno != 0 {
			if err := r.failGuestSyscall(c, errno); err != nil {
				return fmt.Errorf("fork: %w", err)
			}
			break
		}
		c.X[0] = uint64(uint32(pid))
	case "ioctl":
		fd := int(int32(x0))
		file, open := r.fileDescriptors[fd]
		if !open {
			r.recordGuestDiagnostic(fmt.Sprintf("ioctl fd=%d request=%#x result=-EBADF", fd, x1))
			if err := r.failGuestSyscall(c, 9); err != nil { // EBADF
				return fmt.Errorf("ioctl(%d): %w", fd, err)
			}
			break
		}
		if file.binder != nil {
			if x1 == guestBinderIoctlWriteRead {
				return r.binderWriteReadImport(c, file.binder, x2, false)
			}
			file.binder.threadState(r.threadID(c)).seen = true
			errno := file.binder.ioctl(c.Memory, x1, x2)
			if errno != 0 {
				r.recordGuestDiagnostic(fmt.Sprintf("binder ioctl path=%q request=%#x errno=%d", file.binder.path, x1, errno))
				if writeErr := r.failGuestSyscall(c, errno); writeErr != nil {
					return fmt.Errorf("binder ioctl(%#x): %w", x1, writeErr)
				}
				break
			}
			r.recordGuestDiagnostic(fmt.Sprintf("binder ioctl path=%q request=%#x result=0", file.binder.path, x1))
			c.X[0] = 0
			break
		}
		if file.pty == nil {
			r.recordGuestDiagnostic(fmt.Sprintf("ioctl fd=%d request=%#x kind=%q result=-ENOTTY", fd, x1, file.kind))
			if err := r.failGuestSyscall(c, 25); err != nil { // ENOTTY
				return fmt.Errorf("ioctl(%d, %#x): %w", fd, x1, err)
			}
			break
		}
		switch x1 {
		case guestTIOCGPTN:
			if file.ptySide != guestPTYMaster {
				if err := r.failGuestSyscall(c, 25); err != nil { // ENOTTY
					return fmt.Errorf("ioctl(TIOCGPTN): %w", err)
				}
				break
			}
			if err := c.Memory.WriteUint(x2, 4, uint64(file.pty.number)); err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("ioctl(TIOCGPTN) pointer: %w", writeErr)
				}
				break
			}
			c.X[0] = 0
		case guestTIOCSPTLCK:
			if file.ptySide != guestPTYMaster {
				if err := r.failGuestSyscall(c, 25); err != nil { // ENOTTY
					return fmt.Errorf("ioctl(TIOCSPTLCK): %w", err)
				}
				break
			}
			locked, err := c.Memory.ReadUint(x2, 4)
			if err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("ioctl(TIOCSPTLCK) pointer: %w", writeErr)
				}
				break
			}
			file.pty.slaveLocked = locked != 0
			c.X[0] = 0
		case guestTIOCSWINSZ:
			winsize := make([]byte, 8)
			err := c.Memory.Read(x2, winsize)
			if err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("ioctl(TIOCSWINSZ) pointer: %w", writeErr)
				}
				break
			}
			if err := r.SetVirtualPTYWindowSize(fd, binary.LittleEndian.Uint16(winsize[0:2]),
				binary.LittleEndian.Uint16(winsize[2:4]), binary.LittleEndian.Uint16(winsize[4:6]),
				binary.LittleEndian.Uint16(winsize[6:8])); err != nil {
				if writeErr := r.failGuestSyscall(c, 25); writeErr != nil { // ENOTTY
					return fmt.Errorf("ioctl(TIOCSWINSZ): %w", writeErr)
				}
				break
			}
			c.X[0] = 0
		case guestTIOCGWINSZ:
			winsize := make([]byte, 8)
			binary.LittleEndian.PutUint16(winsize[0:2], file.pty.rows)
			binary.LittleEndian.PutUint16(winsize[2:4], file.pty.columns)
			binary.LittleEndian.PutUint16(winsize[4:6], file.pty.xPixels)
			binary.LittleEndian.PutUint16(winsize[6:8], file.pty.yPixels)
			if err := c.Memory.Write(x2, winsize); err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("ioctl(TIOCGWINSZ) pointer: %w", writeErr)
				}
				break
			}
			c.X[0] = 0
		case guestTCGETS:
			termios := make([]byte, guestTermiosSize)
			binary.LittleEndian.PutUint32(termios[0:4], file.pty.inputFlags)
			if err := c.Memory.Write(x2, termios); err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("ioctl(TCGETS) pointer: %w", writeErr)
				}
				break
			}
			c.X[0] = 0
		case guestTCSETS:
			termios := make([]byte, guestTermiosSize)
			if err := c.Memory.Read(x2, termios); err != nil {
				if writeErr := r.failGuestSyscall(c, 14); writeErr != nil { // EFAULT
					return fmt.Errorf("ioctl(TCSETS) pointer: %w", writeErr)
				}
				break
			}
			file.pty.inputFlags = binary.LittleEndian.Uint32(termios[0:4])
			r.fileDescriptors[fd] = file
			c.X[0] = 0
		default:
			if err := r.failGuestSyscall(c, 25); err != nil { // ENOTTY
				return fmt.Errorf("ioctl(%d, %#x): %w", fd, x1, err)
			}
		}
	case "atoi":
		value, err := readCString(c.Memory, x0)
		if err != nil {
			return err
		}
		n, _ := strconv.Atoi(strings.TrimSpace(value))
		c.X[0] = uint64(uint32(n))
	case "malloc":
		size := x0
		if size < 16 {
			size = 16
		}
		ptr, err := r.allocate(size)
		if err != nil {
			return r.failAllocation(c, name, size, err)
		}
		c.X[0] = ptr
	case "__cxa_atexit":
		c.X[0] = 0
	case "pthread_key_create":
		var key uint32
		if count := len(r.freePthreadKeys); count > 0 {
			key = r.freePthreadKeys[count-1]
			r.freePthreadKeys = r.freePthreadKeys[:count-1]
		} else if r.nextPthreadKey == 0 || r.nextPthreadKey > maxGuestPthreadKeys {
			c.X[0] = 11 // EAGAIN: the bounded guest key table is exhausted.
			break
		} else {
			key = r.nextPthreadKey
			r.nextPthreadKey++
		}
		if err := c.Memory.WriteUint(x0, 4, uint64(key)); err != nil {
			return fmt.Errorf("pthread_key_create output: %w", err)
		}
		r.pthreadKeys[key] = x1
		c.X[0] = 0
	case "pthread_getspecific":
		key := uint32(x0)
		if _, ok := r.pthreadKeys[key]; !ok {
			c.X[0] = 0
			break
		}
		c.X[0] = r.threadValues(c)[key]
	case "pthread_setspecific":
		key := uint32(x0)
		if _, ok := r.pthreadKeys[key]; !ok {
			c.X[0] = 22 // EINVAL
			break
		}
		r.threadValues(c)[key] = x1
		c.X[0] = 0
	case "pthread_key_delete":
		key := uint32(x0)
		if _, ok := r.pthreadKeys[key]; !ok {
			c.X[0] = 22 // EINVAL
			break
		}
		delete(r.pthreadKeys, key)
		delete(r.pthreadValues, key)
		for _, t := range r.threads.workers {
			delete(t.values, key)
		}
		r.freePthreadKeys = append(r.freePthreadKeys, key)
		c.X[0] = 0
	case "__stack_chk_fail":
		return fmt.Errorf("guest stack protector rejected the call")
	default:
		if strings.HasPrefix(name, "JNIEnv.slot") {
			return fmt.Errorf("unimplemented JNI function %s", name)
		}
		return fmt.Errorf("unimplemented guest import %q", name)
	}
	return nil
}

func (r *Guest) callStaticObjectMethod(c *CPU, variant string, classRef, methodRef, argumentPointer uint64) (uint64, error) {
	method, ok := r.jniMethodIDs[methodRef]
	if !ok || !method.static {
		return 0, fmt.Errorf("JNI %s received unknown or non-static method ID %#x", variant, methodRef)
	}
	class := r.classes[classRef]
	if class == "" || class != method.class {
		return 0, fmt.Errorf("JNI %s class reference %q does not match method owner %q", variant, class, method.class)
	}
	close := strings.IndexByte(method.signature, ')')
	if close < 0 || !jniReferenceFieldSignature(method.signature[close+1:]) {
		return 0, fmt.Errorf("JNI %s cannot call method with return type %q", variant, method.signature)
	}
	bitmapFactory := method.class == "android/graphics/Bitmap" ||
		method.class == "com/bumptech/glide/integration/webp/WebpBitmapFactory"
	if !bitmapFactory || method.name != "createBitmap" {
		return r.callStaticObjectMethodDEX(c, variant, method, argumentPointer)
	}
	kinds, err := jniParameterKinds(method.signature)
	if err != nil {
		return 0, err
	}
	var values []uint64
	switch variant {
	case "JNIEnv.CallStaticObjectMethodV":
		values, err = readJNIArgumentsFromVAList(c.Memory, argumentPointer, kinds)
	case "JNIEnv.CallStaticObjectMethodA":
		values, err = readJNIArgumentsFromJValues(c.Memory, argumentPointer, kinds)
	default:
		values, err = readJNIArgumentsFromRegisters(c, kinds)
	}
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.%s%s arguments: %w", variant, method.class, method.name, method.signature, err)
	}
	if len(values) != 3 || len(kinds) != 3 || kinds[0] != "I" || kinds[1] != "I" || kinds[2] != "L" {
		return 0, fmt.Errorf("JNI %s unsupported Bitmap.createBitmap signature %s", variant, method.signature)
	}
	width, height := int32(uint32(values[0])), int32(uint32(values[1]))
	if width <= 0 || height <= 0 {
		return 0, fmt.Errorf("Bitmap.createBitmap dimensions %dx%d are invalid", width, height)
	}
	bitmap, err := newGuestBitmap(uint32(width), uint32(height))
	if err != nil {
		return 0, err
	}
	return r.NewObjectRef(bitmap, "android/graphics/Bitmap")
}

func (r *Guest) callStaticObjectMethodDEX(c *CPU, variant string, method jniMethodID, argumentPointer uint64) (uint64, error) {
	if r.staticMethodInvoker == nil {
		return 0, fmt.Errorf("JNI %s has no Java static-method host", variant)
	}
	kinds, err := jniParameterKinds(method.signature)
	if err != nil {
		return 0, err
	}
	var words []uint64
	switch variant {
	case "JNIEnv.CallStaticObjectMethodA":
		words, err = readJNIArgumentsFromJValues(c.Memory, argumentPointer, kinds)
	case "JNIEnv.CallStaticObjectMethodV":
		words, err = readJNIArgumentsFromVAList(c.Memory, argumentPointer, kinds)
	case "JNIEnv.CallStaticObjectMethod":
		words, err = readJNIArgumentsFromVariadicRegisters(c, kinds)
	default:
		return 0, fmt.Errorf("JNI %s is unsupported", variant)
	}
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.%s%s arguments: %w", variant, method.class, method.name, method.signature, err)
	}
	if variant != "JNIEnv.CallStaticObjectMethodA" {
		words = normalizeJNIVariadicArguments(kinds, words)
	}
	arguments, err := r.decodeJNIArguments(kinds, words)
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.%s%s arguments: %w", variant, method.class, method.name, method.signature, err)
	}
	value, err := r.staticMethodInvoker(method.class, method.name, method.signature, arguments)
	if err != nil {
		return 0, err
	}
	if r.pendingException != nil {
		return 0, nil
	}
	ref, err := r.newInstanceMethodObjectRef(value)
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.%s%s: %w", variant, method.class, method.name, method.signature, err)
	}
	return ref, nil
}

func (r *Guest) callStaticPrimitiveMethod(c *CPU, variant string, classRef, methodRef, argumentPointer uint64) (any, error) {
	method, ok := r.jniMethodIDs[methodRef]
	if !ok || !method.static {
		return nil, fmt.Errorf("JNI %s received unknown or non-static method ID %#x", variant, methodRef)
	}
	class := r.classes[classRef]
	if class == "" || class != method.class {
		return nil, fmt.Errorf("JNI %s class reference %q does not match method owner %q", variant, class, method.class)
	}
	close := strings.IndexByte(method.signature, ')')
	wantReturn, supported := jniStaticPrimitiveMethodReturnType(variant)
	if !supported {
		return nil, fmt.Errorf("JNI %s is unsupported", variant)
	}
	if close < 0 || method.signature[close+1:] != wantReturn {
		return nil, fmt.Errorf("JNI %s cannot call method with return type %q", variant, method.signature)
	}
	if r.staticMethodInvoker == nil {
		return nil, fmt.Errorf("JNI %s has no Java static-method host", variant)
	}
	kinds, err := jniParameterKinds(method.signature)
	if err != nil {
		return nil, err
	}
	var words []uint64
	switch jniStaticPrimitiveMethodMode(variant) {
	case 'A':
		words, err = readJNIArgumentsFromJValues(c.Memory, argumentPointer, kinds)
	case 'V':
		words, err = readJNIArgumentsFromVAList(c.Memory, argumentPointer, kinds)
	default:
		words, err = readJNIArgumentsFromVariadicRegisters(c, kinds)
	}
	if err != nil {
		return nil, fmt.Errorf("JNI %s %s.%s%s arguments: %w", variant, method.class, method.name, method.signature, err)
	}
	if jniStaticPrimitiveMethodMode(variant) != 'A' {
		words = normalizeJNIVariadicArguments(kinds, words)
	}
	arguments, err := r.decodeJNIArguments(kinds, words)
	if err != nil {
		return nil, fmt.Errorf("JNI %s %s.%s%s arguments: %w", variant, method.class, method.name, method.signature, err)
	}
	return r.staticMethodInvoker(method.class, method.name, method.signature, arguments)
}

func jniStaticPrimitiveMethodReturnType(variant string) (string, bool) {
	for _, method := range []struct{ name, descriptor string }{
		{"Boolean", "Z"}, {"Byte", "B"}, {"Char", "C"}, {"Short", "S"}, {"Int", "I"},
		{"Long", "J"}, {"Float", "F"}, {"Double", "D"}, {"Void", "V"},
	} {
		prefix := "JNIEnv.CallStatic" + method.name + "Method"
		if variant == prefix || variant == prefix+"V" || variant == prefix+"A" {
			return method.descriptor, true
		}
	}
	return "", false
}

func jniStaticPrimitiveMethodMode(variant string) byte {
	if strings.HasSuffix(variant, "MethodA") {
		return 'A'
	}
	if strings.HasSuffix(variant, "MethodV") {
		return 'V'
	}
	return 0
}

func normalizeJNIVariadicArguments(kinds []string, words []uint64) []uint64 {
	normalized := append([]uint64(nil), words...)
	for index, kind := range kinds {
		if kind == "F" {
			value := math.Float64frombits(normalized[index])
			normalized[index] = uint64(math.Float32bits(float32(value)))
		}
	}
	return normalized
}

func writeJNIStaticMethodResult(c *CPU, variant string, result any, signature string) error {
	returnKind, ok := jniStaticPrimitiveMethodReturnType(variant)
	if !ok {
		return fmt.Errorf("JNI %s is unsupported", variant)
	}
	close := strings.IndexByte(signature, ')')
	if close < 0 || signature[close+1:] != returnKind {
		return fmt.Errorf("JNI %s cannot return %q for %s", variant, returnKind, signature)
	}
	if returnKind == "V" {
		c.X[0] = 0
		return nil
	}
	if returnKind == "F" {
		value, ok := jniFloat32(result)
		if !ok {
			return fmt.Errorf("JNI %s returned %T for %s", variant, result, signature)
		}
		c.X[0] = 0
		c.V[0] = Vector{}
		binary.LittleEndian.PutUint32(c.V[0][:4], math.Float32bits(value))
		return nil
	}
	if returnKind == "D" {
		value, ok := jniFloat64(result)
		if !ok {
			return fmt.Errorf("JNI %s returned %T for %s", variant, result, signature)
		}
		c.X[0] = 0
		c.V[0] = Vector{}
		binary.LittleEndian.PutUint64(c.V[0][:8], math.Float64bits(value))
		return nil
	}
	if returnKind == "J" {
		value, ok := jniInt64(result)
		if !ok {
			return fmt.Errorf("JNI %s returned %T for %s", variant, result, signature)
		}
		c.X[0] = uint64(value)
		return nil
	}
	value, ok := jniInt32(result)
	if !ok {
		return fmt.Errorf("JNI %s returned %T for %s", variant, result, signature)
	}
	switch returnKind {
	case "Z":
		if value != 0 {
			value = 1
		}
	case "B":
		value = int32(int8(value))
	case "C":
		value = int32(uint16(value))
	case "S":
		value = int32(int16(value))
	}
	c.X[0] = uint64(uint32(value))
	return nil
}

func jniAllowedWhileExceptionPending(name string) bool {
	// These are the recovery calls whose semantics this guest currently implements.
	switch name {
	case "JNIEnv.DeleteGlobalRef", "JNIEnv.DeleteLocalRef", "JNIEnv.ExceptionCheck", "JNIEnv.ExceptionClear",
		"JNIEnv.ExceptionOccurred", "JNIEnv.ExceptionDescribe", "JNIEnv.ReleasePrimitiveArrayCritical",
		"JNIEnv.ReleaseStringChars", "JNIEnv.ReleaseStringCritical", "JNIEnv.ReleaseStringUTFChars":
		return true
	}
	for _, arrayKind := range []string{"Boolean", "Byte", "Char", "Short", "Int", "Long", "Float", "Double"} {
		if name == "JNIEnv.Release"+arrayKind+"ArrayElements" {
			return true
		}
	}
	return false
}

func (r *Guest) callInstanceMethod(c *CPU, variant string, receiverRef, methodRef, argumentPointer uint64) (any, error) {
	method, ok := r.jniMethodIDs[methodRef]
	if !ok || method.static {
		return nil, fmt.Errorf("JNI %s received unknown or static method ID %#x", variant, methodRef)
	}
	close := strings.IndexByte(method.signature, ')')
	if close < 0 {
		return nil, fmt.Errorf("JNI %s received invalid signature %q", variant, method.signature)
	}
	returnKind := method.signature[close+1:]
	wantReturn, supported := jniInstanceMethodReturnType(variant)
	if !supported || returnKind != wantReturn && !(wantReturn == "L" && jniReferenceFieldSignature(returnKind)) {
		return nil, fmt.Errorf("JNI %s cannot call method with return type %q", variant, returnKind)
	}
	if r.instanceMethodInvoker == nil {
		return nil, fmt.Errorf("JNI %s has no Java instance-method host", variant)
	}
	receiver, ok := r.objectRefs[receiverRef]
	var identity any
	if ok {
		identity = receiver.identity
	} else if name := r.classes[receiverRef]; name != "" {
		identity = GuestClass{Name: name}
	}
	if receiverRef == 0 || identity == nil {
		return nil, fmt.Errorf("JNI %s %s.%s%s received null or unknown receiver %#x", variant, method.class, method.name, method.signature, receiverRef)
	}
	kinds, err := jniParameterKinds(method.signature)
	if err != nil {
		return nil, err
	}
	var words []uint64
	switch jniInstanceMethodMode(variant) {
	case 'V':
		words, err = readJNIArgumentsFromVAList(c.Memory, argumentPointer, kinds)
	case 0:
		words, err = readJNIArgumentsFromVariadicRegisters(c, kinds)
	case 'A':
		words, err = readJNIArgumentsFromJValues(c.Memory, argumentPointer, kinds)
	}
	if err != nil {
		return nil, fmt.Errorf("JNI %s arguments: %w", variant, err)
	}
	if jniInstanceMethodMode(variant) != 'A' {
		words = normalizeJNIVariadicArguments(kinds, words)
	}
	arguments, err := r.decodeJNIArguments(kinds, words)
	if err != nil {
		return nil, fmt.Errorf("JNI %s arguments: %w", variant, err)
	}
	if host, ok := r.staticFields.(JNIClassLoaderAccess); ok {
		value, handled, err := host.InvokeJNIClassLoaderMethod(method.class, method.name, method.signature, identity, arguments)
		if handled || err != nil {
			return value, err
		}
	}
	value, err := r.instanceMethodInvoker(method.class, method.name, method.signature, identity, arguments)
	if err != nil {
		return nil, fmt.Errorf("JNI %s callback %s.%s%s: %w", variant, method.class, method.name, method.signature, err)
	}
	return value, nil
}

func (r *Guest) newObject(c *CPU, variant string, classRef, methodRef, argumentPointer uint64) (uint64, error) {
	method, ok := r.jniMethodIDs[methodRef]
	if !ok || method.static {
		return 0, fmt.Errorf("JNI %s received unknown or static method ID %#x", variant, methodRef)
	}
	class := r.classes[classRef]
	if class == "" || class != method.class {
		return 0, fmt.Errorf("JNI %s class reference %q does not match method owner %q", variant, class, method.class)
	}
	if method.name != "<init>" {
		return 0, fmt.Errorf("JNI %s requires <init>, got %s", variant, method.name)
	}
	close := strings.IndexByte(method.signature, ')')
	if close < 0 || method.signature[close+1:] != "V" {
		return 0, fmt.Errorf("JNI %s constructor must return void, got %q", variant, method.signature)
	}
	if r.constructorInvoker == nil {
		return 0, fmt.Errorf("JNI %s has no Java constructor host", variant)
	}
	kinds, err := jniParameterKinds(method.signature)
	if err != nil {
		return 0, err
	}
	var words []uint64
	switch variant {
	case "JNIEnv.NewObjectA":
		words, err = readJNIArgumentsFromJValues(c.Memory, argumentPointer, kinds)
	case "JNIEnv.NewObjectV":
		words, err = readJNIArgumentsFromVAList(c.Memory, argumentPointer, kinds)
	case "JNIEnv.NewObject":
		words, err = readJNIArgumentsFromVariadicRegisters(c, kinds)
	default:
		return 0, fmt.Errorf("JNI %s is unsupported", variant)
	}
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.%s arguments: %w", variant, method.class, method.signature, err)
	}
	if variant != "JNIEnv.NewObjectA" {
		words = normalizeJNIVariadicArguments(kinds, words)
	}
	arguments, err := r.decodeJNIArguments(kinds, words)
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.%s arguments: %w", variant, method.class, method.signature, err)
	}
	value, err := r.constructorInvoker(method.class, method.signature, arguments)
	if r.pendingException != nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.<init>%s: %w", variant, method.class, method.signature, err)
	}
	if value == nil {
		return 0, fmt.Errorf("JNI %s constructor %s.<init>%s returned no object", variant, method.class, method.signature)
	}
	ref, err := r.newInstanceMethodObjectRef(value)
	if err != nil {
		return 0, fmt.Errorf("JNI %s %s.<init>%s: %w", variant, method.class, method.signature, err)
	}
	object, ok := r.objectRefs[ref]
	if !ok || object.identity == nil {
		return 0, fmt.Errorf("JNI %s constructor %s.<init>%s returned a null object reference", variant, method.class, method.signature)
	}
	target := jniObjectReferenceDescriptor(method.class)
	source := jniObjectReferenceDescriptor(object.class)
	assignable, known := r.referenceAssignable(target, source)
	if !known {
		return 0, fmt.Errorf("JNI %s cannot verify that %s is assignable to %s", variant, source, target)
	}
	if !assignable {
		return 0, fmt.Errorf("JNI %s constructor returned %s for class %s", variant, source, target)
	}
	return ref, nil
}

func jniInstanceMethodReturnType(variant string) (string, bool) {
	for _, method := range []struct{ name, descriptor string }{
		{"Object", "L"}, {"Boolean", "Z"}, {"Byte", "B"}, {"Char", "C"}, {"Short", "S"},
		{"Int", "I"}, {"Long", "J"}, {"Float", "F"}, {"Double", "D"}, {"Void", "V"},
	} {
		prefix := "JNIEnv.Call" + method.name + "Method"
		if variant == prefix || variant == prefix+"V" || variant == prefix+"A" {
			return method.descriptor, true
		}
	}
	return "", false
}

func jniInstanceMethodMode(variant string) byte {
	if strings.HasSuffix(variant, "MethodA") {
		return 'A'
	}
	if strings.HasSuffix(variant, "MethodV") {
		return 'V'
	}
	return 0
}

func (r *Guest) newInstanceMethodObjectRef(value any) (uint64, error) {
	if class, ok := value.(GuestClass); ok {
		if class.Name == "" {
			return 0, fmt.Errorf("empty guest class identity")
		}
		return r.NewLocalRef(r.EnsureClassRef(class.Name))
	}
	if value == nil {
		return 0, nil
	}
	if text, ok := value.(string); ok {
		return r.NewStringRef(text)
	}
	object, ok := value.(JNIObjectField)
	if !ok {
		return 0, fmt.Errorf("host returned %T, which has no JNI object identity", value)
	}
	identity, class, err := object.JNIObjectField()
	if err != nil {
		return 0, err
	}
	if identity == nil {
		return 0, nil
	}
	return r.NewObjectRef(identity, class)
}

func (r *Guest) validateJNIObjectMethodReturn(variant, signature string, ref uint64) error {
	close := strings.IndexByte(signature, ')')
	if close < 0 || !jniReferenceFieldSignature(signature[close+1:]) {
		return fmt.Errorf("invalid object return descriptor %q", signature)
	}
	if ref == 0 {
		return nil
	}
	target := signature[close+1:]
	var source string
	if r.classes[ref] != "" {
		source = "Ljava/lang/Class;"
	} else {
		object, ok := r.objectRefs[ref]
		if !ok || object.identity == nil {
			return fmt.Errorf("returned reference %#x has no runtime object", ref)
		}
		source = jniObjectReferenceDescriptor(object.class)
	}
	assignable, known := r.referenceAssignable(target, source)
	if !known {
		return fmt.Errorf("cannot verify that returned %s is assignable to %s", source, target)
	}
	if !assignable {
		return fmt.Errorf("returned %s is not assignable to declared type %s", source, target)
	}
	return nil
}

func (r *Guest) decodeJNIArguments(kinds []string, words []uint64) ([]any, error) {
	if len(kinds) != len(words) {
		return nil, fmt.Errorf("JNI argument count mismatch: %d kinds, %d values", len(kinds), len(words))
	}
	arguments := make([]any, len(kinds))
	for i, kind := range kinds {
		value := words[i]
		switch kind {
		case "L":
			if value == 0 {
				arguments[i] = nil
				continue
			}
			object, ok := r.objectRefs[value]
			if !ok || object.identity == nil {
				return nil, fmt.Errorf("unknown object reference %#x at parameter %d", value, i)
			}
			arguments[i] = object.identity
		case "Z":
			if value == 0 {
				arguments[i] = int32(0)
			} else {
				arguments[i] = int32(1)
			}
		case "B":
			arguments[i] = int32(int8(uint8(value)))
		case "C":
			arguments[i] = int32(uint16(value))
		case "S":
			arguments[i] = int32(int16(uint16(value)))
		case "I":
			arguments[i] = int32(uint32(value))
		case "J":
			arguments[i] = int64(value)
		case "F":
			arguments[i] = float64(math.Float32frombits(uint32(value)))
		case "D":
			arguments[i] = math.Float64frombits(value)
		default:
			return nil, fmt.Errorf("unsupported JNI parameter kind %q", kind)
		}
	}
	return arguments, nil
}

func jniParameterKinds(signature string) ([]string, error) {
	start := strings.IndexByte(signature, '(')
	end := strings.IndexByte(signature, ')')
	if start < 0 || end <= start {
		return nil, fmt.Errorf("invalid JNI method signature %q", signature)
	}
	kinds := make([]string, 0, 8)
	for i := start + 1; i < end; {
		switch signature[i] {
		case 'L':
			semi := strings.IndexByte(signature[i:end], ';')
			if semi < 0 {
				return nil, fmt.Errorf("invalid object parameter in JNI signature %q", signature)
			}
			kinds = append(kinds, "L")
			i += semi + 1
		case '[':
			i++
			for i < end && signature[i] == '[' {
				i++
			}
			if i >= end {
				return nil, fmt.Errorf("invalid array parameter in JNI signature %q", signature)
			}
			if signature[i] == 'L' {
				semi := strings.IndexByte(signature[i:end], ';')
				if semi < 0 {
					return nil, fmt.Errorf("invalid array object parameter in JNI signature %q", signature)
				}
				i += semi + 1
			} else {
				i++
			}
			kinds = append(kinds, "L")
		default:
			kinds = append(kinds, signature[i:i+1])
			i++
		}
	}
	return kinds, nil
}

func readJNIArgumentsFromRegisters(c *CPU, kinds []string) ([]uint64, error) {
	values := make([]uint64, len(kinds))
	for i := range kinds {
		reg := 3 + i
		if reg < 8 {
			values[i] = c.X[reg]
			continue
		}
		addr := c.SP + uint64((reg-len(c.X))*8)
		value, err := c.Memory.ReadUint(addr, 8)
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	return values, nil
}

func readJNIArgumentsFromVariadicRegisters(c *CPU, kinds []string) ([]uint64, error) {
	values := make([]uint64, len(kinds))
	generalRegister, vectorRegister := 3, 0
	stackOffset := uint64(0)
	for index, kind := range kinds {
		if kind == "F" || kind == "D" {
			if vectorRegister < 8 {
				values[index] = binary.LittleEndian.Uint64(c.V[vectorRegister][:8])
				vectorRegister++
				continue
			}
		} else if generalRegister < 8 {
			values[index] = c.X[generalRegister]
			generalRegister++
			continue
		}
		value, err := c.Memory.ReadUint(c.SP+stackOffset, 8)
		if err != nil {
			return nil, fmt.Errorf("parameter %d (%s) at stack offset %#x: %w", index, kind, stackOffset, err)
		}
		values[index] = value
		stackOffset += 8
	}
	return values, nil
}

func readJNIArgumentsFromJValues(memory *Memory, address uint64, kinds []string) ([]uint64, error) {
	values := make([]uint64, len(kinds))
	for i := range kinds {
		value, err := memory.ReadUint(address+uint64(i*8), 8)
		if err != nil {
			return nil, err
		}
		values[i] = value
	}
	return values, nil
}

func readJNIArgumentsFromVAList(memory *Memory, address uint64, kinds []string) ([]uint64, error) {
	if address == 0 {
		return nil, fmt.Errorf("null va_list")
	}
	stack, err := memory.ReadUint(address, 8)
	if err != nil {
		return nil, err
	}
	grTop, err := memory.ReadUint(address+8, 8)
	if err != nil {
		return nil, err
	}
	vrTop, err := memory.ReadUint(address+16, 8)
	if err != nil {
		return nil, err
	}
	grOffValue, err := memory.ReadUint(address+24, 4)
	if err != nil {
		return nil, err
	}
	vrOffValue, err := memory.ReadUint(address+28, 4)
	if err != nil {
		return nil, err
	}
	grOff, vrOff := int32(grOffValue), int32(vrOffValue)
	values := make([]uint64, len(kinds))
	for i, kind := range kinds {
		var argAddress uint64
		switch kind {
		case "F", "D":
			if vrOff < 0 {
				argAddress = uint64(int64(vrTop) + int64(vrOff))
				vrOff += 16
			} else {
				argAddress = stack
				stack += 8
			}
		default:
			if grOff < 0 {
				argAddress = uint64(int64(grTop) + int64(grOff))
				grOff += 8
			} else {
				argAddress = stack
				stack += 8
			}
		}
		value, err := memory.ReadUint(argAddress, 8)
		if err != nil {
			return nil, fmt.Errorf("parameter %d (%s) at %#x: %w", i, kind, argAddress, err)
		}
		values[i] = value
	}
	return values, nil
}

func newGuestBitmap(width, height uint32) (*GuestBitmap, error) {
	pixels := uint64(width) * uint64(height)
	if width == 0 || height == 0 || pixels > probeHeapSize/4 {
		return nil, fmt.Errorf("Bitmap.createBitmap dimensions %dx%d exceed the %d-byte guest pixel budget", width, height, probeHeapSize)
	}
	stride := width * 4
	return &GuestBitmap{Width: width, Height: height, Stride: stride, Format: 1,
		pixels: make([]byte, int(stride*height))}, nil
}

func (r *Guest) bitmapFromRef(ref uint64) (*GuestBitmap, error) {
	identity, ok := r.ObjectRef(ref)
	if !ok {
		return nil, fmt.Errorf("AndroidBitmap received unknown jobject %#x", ref)
	}
	bitmap, ok := identity.(*GuestBitmap)
	if !ok {
		return nil, fmt.Errorf("AndroidBitmap expected android.graphics.Bitmap, got %T", identity)
	}
	return bitmap, nil
}

// Allocation failure is an ordinary C ABI result, not an emulator trap.
func (r *Guest) failAllocation(c *CPU, name string, requested uint64, cause error) error {
	r.heapFailures++
	r.heapLastFailure = fmt.Sprintf("%s request=%d lr=%#x: %v", name, requested, c.X[30], cause)
	if err := r.failGuestSyscall(c, 12); err != nil {
		return err
	}
	c.X[0] = 0
	return nil
}

// Use a fixed buffer so calloc/realloc cannot double the host allocation size.
func (r *Guest) clearAllocation(ptr, size uint64) error {
	var zero [4096]byte
	for off := uint64(0); off < size; {
		n := minU64(uint64(len(zero)), size-off)
		if err := r.memory.Write(ptr+off, zero[:int(n)]); err != nil {
			return err
		}
		off += n
	}
	return nil
}
func (r *Guest) copyAllocation(dst, src, size uint64) error {
	var buf [4096]byte
	for off := uint64(0); off < size; {
		n := minU64(uint64(len(buf)), size-off)
		if err := r.memory.Read(src+off, buf[:int(n)]); err != nil {
			return err
		}
		if err := r.memory.Write(dst+off, buf[:int(n)]); err != nil {
			return err
		}
		off += n
	}
	return nil
}
func (r *Guest) allocate(size uint64) (uint64, error) {
	// malloc(0), calloc(0,n), realloc(NULL,0) still return distinct freeable blocks.
	if size == 0 {
		size = 1
	}

	if size > math.MaxUint64-15 {
		return 0, fmt.Errorf("guest heap allocation size overflows: %d", size)
	}
	size = (size + 15) &^ 15
	for i, block := range r.freeHeap {
		if block.size < size {
			continue
		}
		ptr := block.base
		if block.size == size {
			r.freeHeap = append(r.freeHeap[:i], r.freeHeap[i+1:]...)
		} else {
			r.freeHeap[i].base += size
			r.freeHeap[i].size -= size
		}
		r.heapAllocs[ptr] = size
		return ptr, nil
	}
	if r.heapNext > math.MaxUint64-15 {
		return 0, fmt.Errorf("guest heap pointer overflows")
	}
	ptr := (r.heapNext + 15) &^ 15
	// Keep the original low arena and all ABI/platform addresses stable. An
	// explicitly larger budget provides a second, non-overlapping ARM64 arena.
	if ptr > probeHeap+maxGuestHeapSize || size > probeHeap+maxGuestHeapSize-ptr {
		return r.allocateExtraHeap(size)
	}
	if ptr > r.heapLimit || size > r.heapLimit-ptr {
		if err := r.growHeap(ptr + size); err != nil {
			return 0, fmt.Errorf("guest heap exhausted: requested %d bytes, %d remain (%v)",
				size, r.heapLimit-minU64(ptr, r.heapLimit), err)
		}
	}
	r.heapNext = ptr + size
	r.heapAllocs[ptr] = size
	return ptr, nil
}

func (r *Guest) growHeap(requiredEnd uint64) error {
	if requiredEnd < probeHeap {
		return fmt.Errorf("requested heap end %#x precedes the heap", requiredEnd)
	}
	needed := requiredEnd - probeHeap
	if needed > maxGuestHeapSize {
		return fmt.Errorf("requested heap size %d exceeds the %d-byte process limit", needed, maxGuestHeapSize)
	}
	current := r.heapLimit - probeHeap
	if current >= needed {
		return nil
	}
	grown := current
	for grown < needed {
		if grown > maxGuestHeapSize/2 {
			grown = maxGuestHeapSize
			break
		}
		grown *= 2
	}
	if grown == 0 {
		grown = needed
	}
	if grown < needed {
		return fmt.Errorf("requested heap size %d exceeds the %d-byte process limit", needed, maxGuestHeapSize)
	}
	if err := r.memory.Grow(probeHeap, int(grown)); err != nil {
		return err
	}
	r.heapLimit = probeHeap + grown
	return nil
}

func (r *Guest) release(ptr uint64) {
	size := r.heapAllocs[ptr]
	if size == 0 {
		return
	}
	delete(r.heapAllocs, ptr)
	r.freeHeap = append(r.freeHeap, heapBlock{base: ptr, size: size})
	r.coalesceFreeHeap()
}

// DeleteFloatArray ends a JNI local reference and returns any pinned element buffer to the
// bounded guest heap. The next local array can reuse both its opaque handle and buffer.
func (r *Guest) DeleteFloatArray(ref uint64) {
	if root := r.arrayRoots[ref]; root != 0 && root != ref {
		r.DeleteLocalRef(ref)
		return
	}
	_, ok := r.arrays[ref]
	if !ok {
		return
	}
	if ptr := r.arrayData[ref]; ptr != 0 {
		r.release(ptr)
		delete(r.arrayData, ref)
	}
	for alias, root := range r.arrayRoots {
		if root == ref {
			if r.globalRefs[alias] {
				r.arrayRoots[alias] = alias
				continue
			}
			delete(r.arrays, alias)
			delete(r.objectRefs, alias)
			delete(r.arrayRoots, alias)
			delete(r.arrayData, alias)
		}
	}
	delete(r.arrays, ref)
	delete(r.objectRefs, ref)
	delete(r.deletedArrayRefs, ref)
	delete(r.arrayRoots, ref)
	r.freeRefs = append(r.freeRefs, ref)
}

func (r *Guest) coalesceFreeHeap() {
	for i := 1; i < len(r.freeHeap); i++ {
		for j := i; j > 0 && r.freeHeap[j].base < r.freeHeap[j-1].base; j-- {
			r.freeHeap[j], r.freeHeap[j-1] = r.freeHeap[j-1], r.freeHeap[j]
		}
	}
	merged := r.freeHeap[:0]
	for _, block := range r.freeHeap {
		if n := len(merged); n != 0 && merged[n-1].base+merged[n-1].size == block.base {
			merged[n-1].size += block.size
		} else {
			merged = append(merged, block)
		}
	}
	r.freeHeap = merged
}

func minU64(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}

func (r *Guest) writeFloatArray(addr uint64, values []float32) error {
	data := make([]byte, len(values)*4)
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[i*4:], math.Float32bits(value))
	}
	return r.memory.Write(addr, data)
}

func (r *Guest) writeByteArray(addr uint64, values []byte) error {
	return r.memory.Write(addr, values)
}

func (r *Guest) writeIntArray(addr uint64, values []int32) error {
	data := make([]byte, len(values)*4)
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[i*4:], uint32(value))
	}
	return r.memory.Write(addr, data)
}

func (r *Guest) writeLongArray(addr uint64, values []int64) error {
	data := make([]byte, len(values)*8)
	for i, value := range values {
		binary.LittleEndian.PutUint64(data[i*8:], uint64(value))
	}
	return r.memory.Write(addr, data)
}

func (r *Guest) writeShortArray(addr uint64, values []uint16) error {
	data := make([]byte, len(values)*2)
	for i, value := range values {
		binary.LittleEndian.PutUint16(data[i*2:], value)
	}
	return r.memory.Write(addr, data)
}

func (r *Guest) writeDoubleArray(addr uint64, values []float64) error {
	data := make([]byte, len(values)*8)
	for i, value := range values {
		binary.LittleEndian.PutUint64(data[i*8:], math.Float64bits(value))
	}
	return r.memory.Write(addr, data)
}

func (r *Guest) readFloatArray(addr uint64, count int) ([]float32, error) {
	data := make([]byte, count*4)
	if err := r.memory.Read(addr, data); err != nil {
		return nil, err
	}
	values := make([]float32, count)
	for i := range values {
		values[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[i*4:]))
	}
	return values, nil
}

func (r *Guest) readIntArray(addr uint64, count int) ([]int32, error) {
	data := make([]byte, count*4)
	if err := r.memory.Read(addr, data); err != nil {
		return nil, err
	}
	values := make([]int32, count)
	for i := range values {
		values[i] = int32(binary.LittleEndian.Uint32(data[i*4:]))
	}
	return values, nil
}

func (r *Guest) readLongArray(addr uint64, count int) ([]int64, error) {
	data := make([]byte, count*8)
	if err := r.memory.Read(addr, data); err != nil {
		return nil, err
	}
	values := make([]int64, count)
	for i := range values {
		values[i] = int64(binary.LittleEndian.Uint64(data[i*8:]))
	}
	return values, nil
}

func (r *Guest) readShortArray(addr uint64, count int) ([]uint16, error) {
	data := make([]byte, count*2)
	if err := r.memory.Read(addr, data); err != nil {
		return nil, err
	}
	values := make([]uint16, count)
	for i := range values {
		values[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	return values, nil
}

func (r *Guest) readDoubleArray(addr uint64, count int) ([]float64, error) {
	data := make([]byte, count*8)
	if err := r.memory.Read(addr, data); err != nil {
		return nil, err
	}
	values := make([]float64, count)
	for i := range values {
		values[i] = math.Float64frombits(binary.LittleEndian.Uint64(data[i*8:]))
	}
	return values, nil
}

func guestMemorySize(size uint64) (int, error) {
	if size > maxGuestMemoryOperation {
		return 0, fmt.Errorf("operation size %d exceeds the %d-byte guest limit", size, maxGuestMemoryOperation)
	}
	return int(size), nil
}

func readCString(m *Memory, addr uint64) (string, error) {
	return readCStringLimit(m, addr, 4096)
}

func readCStringLimit(m *Memory, addr uint64, limit int) (string, error) {
	if limit < 0 || limit > int(maxGuestMemoryOperation) {
		return "", fmt.Errorf("invalid guest C string limit %d", limit)
	}
	data := make([]byte, 0, 128)
	for i := 0; i < limit; i++ {
		v, err := m.ReadUint(addr+uint64(i), 1)
		if err != nil {
			return "", err
		}
		if v == 0 {
			return string(data), nil
		}
		data = append(data, byte(v))
	}
	return "", fmt.Errorf("unterminated guest string at %#x within %d bytes", addr, limit)
}

// strncmp compares at most n unsigned bytes. Neither argument needs a NUL
// inside those n bytes, and a mismatch/NUL terminates the read immediately.
// Keep strict readCStringLimit for APIs that actually require a C string.
func compareBoundedGuestStrings(m *Memory, left, right uint64, n int) (int, error) {
	for i := 0; i < n; i++ {
		a, err := m.ReadUint(left+uint64(i), 1)
		if err != nil {
			return 0, fmt.Errorf("guest strncmp left byte %d: %w", i, err)
		}
		b, err := m.ReadUint(right+uint64(i), 1)
		if err != nil {
			return 0, fmt.Errorf("guest strncmp right byte %d: %w", i, err)
		}
		if a != b || a == 0 {
			return int(a) - int(b), nil
		}
	}
	return 0, nil
}

func compareGuestStrings(left, right string, limit int) int {
	for i := 0; i < limit; i++ {
		var a, b byte
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		if a != b {
			return int(a) - int(b)
		}
		if a == 0 {
			return 0
		}
	}
	return 0
}

func writeCString(m *Memory, addr uint64, s string) error { return m.Write(addr, append([]byte(s), 0)) }

func (r *Guest) newFloatArray(values []float32) uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	r.arrays[ref] = append([]float32(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[F"}
	return ref
}

func (r *Guest) newByteArray(values []byte) uint64 {
	ref := r.nextArrayReference()
	r.byteArrays[ref] = append([]byte(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[B"}
	return ref
}

func (r *Guest) newByteArrayLength(length int) uint64 {
	ref := r.nextArrayReference()
	r.byteArrays[ref] = make([]byte, length)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[B"}
	return ref
}

func (r *Guest) nextArrayReference() uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	return ref
}

func (r *Guest) newBooleanArray(values []byte) uint64 {
	normalized := append([]byte(nil), values...)
	for i, value := range normalized {
		if value != 0 {
			normalized[i] = 1
		}
	}
	ref := r.newByteArray(normalized)
	object := r.objectRefs[ref]
	object.class = "[Z"
	r.objectRefs[ref] = object
	return ref
}

func (r *Guest) newIntArray(values []int32) uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	r.intArrays[ref] = append([]int32(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[I"}
	return ref
}

func (r *Guest) newLongArray(values []int64) uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	r.longArrays[ref] = append([]int64(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[J"}
	return ref
}

func (r *Guest) newCharArray(values []uint16) uint64 {
	ref := r.newShortStorageArray(values, "[C")
	return ref
}

func (r *Guest) newShortArray(values []uint16) uint64 {
	return r.newShortStorageArray(values, "[S")
}

func (r *Guest) newShortStorageArray(values []uint16, class string) uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	r.shortArrays[ref] = append([]uint16(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: class}
	return ref
}

func (r *Guest) newDoubleArray(values []float64) uint64 {
	var ref uint64
	if len(r.freeRefs) != 0 {
		ref = r.freeRefs[len(r.freeRefs)-1]
		r.freeRefs = r.freeRefs[:len(r.freeRefs)-1]
	} else {
		ref = r.nextRef
		r.nextRef += 0x100
	}
	r.doubleArrays[ref] = append([]float64(nil), values...)
	r.arrayRoots[ref] = ref
	delete(r.deletedArrayRefs, ref)
	r.objectRefs[ref] = guestObjectRef{identity: ref, class: "[D"}
	return ref
}

func (r *Guest) call(entry uint64, args []uint64, floats []float32) (uint64, error) {
	fpArgs := make([]ScalarFloatArgument, len(floats))
	for index, value := range floats {
		fpArgs[index] = Float32Argument(value)
	}
	v, _, err := r.callWithFP(entry, args, fpArgs, nil)
	if err != nil {
		return 0, fmt.Errorf("%w (pc=%#x x0=%#x sp=%#x)", err, r.cpu.PC, r.cpu.X[0], r.cpu.SP)
	}
	return v, nil
}

func (r *Guest) callFloat32(entry uint64, args []uint64, floats []float32) (float32, error) {
	fpArgs := make([]ScalarFloatArgument, len(floats))
	for index, value := range floats {
		fpArgs[index] = Float32Argument(value)
	}
	_, bits, err := r.callWithFP(entry, args, fpArgs, nil)
	if err != nil {
		return 0, fmt.Errorf("%w (pc=%#x x0=%#x sp=%#x)", err, r.cpu.PC, r.cpu.X[0], r.cpu.SP)
	}
	return math.Float32frombits(uint32(bits)), nil
}

// Call executes an ELF entry using AAPCS64 integer and scalar-float argument registers.
func (r *Guest) Call(entry uint64, args []uint64, floats []float32) (uint64, error) {
	return r.call(entry, args, floats)
}

// CallFloat32 invokes guest code that returns its scalar result in s0.
func (r *Guest) CallFloat32(entry uint64, args []uint64, floats []float32) (float32, error) {
	return r.callFloat32(entry, args, floats)
}

// CallWithFP executes guest code with mixed scalar float/double arguments and returns both x0 and
// the low 64 bits of v0. JNI uses the latter for float and double method results.
func (r *Guest) CallWithFP(entry uint64, args []uint64, fpArgs []ScalarFloatArgument) (uint64, uint64, error) {
	limit, err := r.jniCallBudget()
	if err != nil {
		return 0, 0, err
	}
	oldLimit := r.cpu.MaxSteps
	if r.callDepth == 0 {
		r.cpu.MaxSteps = limit
	}
	defer func() { r.cpu.MaxSteps = oldLimit }()
	oldInterval, oldObserver := r.cpu.progressInterval, r.cpu.progressObserver
	defer func() { r.cpu.progressInterval, r.cpu.progressObserver = oldInterval, oldObserver }()
	if observer, ok := r.staticFields.(JNIExecutionObserver); ok && observer.JNIExecutionDiagnosticsEnabled() {
		r.cpu.progressInterval = 8_000_000
		r.cpu.progressObserver = r.writeJNIProgress
	}
	integer, fp, err := r.callWithFP(entry, args, fpArgs, r.observeJNIExecution)
	if err != nil {
		return 0, 0, fmt.Errorf("%w (pc=%#x x0=%#x sp=%#x)", err, r.cpu.PC, r.cpu.X[0], r.cpu.SP)
	}
	return integer, fp, nil
}

func (r *Guest) callWithFP(entry uint64, args []uint64, fpArgs []ScalarFloatArgument, observe func(uint64, uint64, error)) (integer, fp uint64, err error) {
	// Java callbacks can call another native method synchronously. Both calls
	// are on the same guest thread, but the suspended machine frame must survive.
	// Share memory, JNI references, TLS memory and scheduler state; only preserve
	// registers and the caller's stack. Charge nested work to the outer budget.
	const maxCallDepth = 32
	if r.callDepth >= maxCallDepth {
		return 0, 0, fmt.Errorf("guest native call depth limit %d", maxCallDepth)
	}
	nested := r.callDepth != 0
	stackCeiling := probeStack + 0x100000 - 0x100
	if nested {
		outer := cpuSnapshot(r.cpu)
		if outer.steps >= outer.maxSteps {
			return 0, 0, fmt.Errorf("AArch64 instruction limit %d exhausted before nested call", outer.maxSteps)
		}
		if outer.sp < probeStack+0x1000 || outer.sp > stackCeiling || outer.sp&15 != 0 {
			return 0, 0, fmt.Errorf("invalid suspended guest stack %#x", outer.sp)
		}
		stackCeiling = outer.sp
		r.cpu.MaxSteps = outer.maxSteps - outer.steps
		tls := r.cpu.TLS
		// Only charge work after the nested CPU actually starts. Validation
		// errors must not charge the caller's preexisting instruction count.
		started := false
		defer func() {
			used := uint64(0)
			if started {
				used = r.cpu.Steps
			}
			if err != nil {
				err = fmt.Errorf("nested native at %#x (pc=%#x sp=%#x): %w", entry, r.cpu.PC, r.cpu.SP, err)
			}
			restoreCPUSnapshot(r.cpu, outer)
			r.cpu.Steps = outer.steps + used
			r.cpu.TLS = tls
			// Calls are not atomic with respect to the exclusive monitor.
			r.cpu.exclusiveValid = false
		}()
		// Starting is deferred until the shared validation below succeeds.
		return r.runCallFrame(entry, args, fpArgs, stackCeiling, true, &started, observe)
	}
	started := false
	return r.runCallFrame(entry, args, fpArgs, stackCeiling, false, &started, observe)
}

func (r *Guest) runCallFrame(entry uint64, args []uint64, fpArgs []ScalarFloatArgument, stackCeiling uint64, nested bool, started *bool, observe func(uint64, uint64, error)) (uint64, uint64, error) {
	if len(fpArgs) > 8 {
		return 0, 0, fmt.Errorf("guest calls with more than eight scalar floating-point arguments are not supported")
	}
	for _, arg := range fpArgs {
		if arg.width != 4 && arg.width != 8 {
			return 0, 0, fmt.Errorf("invalid scalar FP argument width %d", arg.width)
		}
	}
	const stackCapacity = uint64(64 * 1024)
	var stackArgs []uint64
	if len(args) > 8 {
		if len(args)-8 > int(stackCapacity/8) {
			return 0, 0, fmt.Errorf("guest call has too many stack arguments: %d", len(args)-8)
		}
		stackArgs = args[8:]
	}
	stackBytes := uint64(len(stackArgs) * 8)
	stackBytes = (stackBytes + 15) &^ 15
	if stackBytes > stackCeiling-probeStack {
		return 0, 0, fmt.Errorf("guest call stack arguments exceed the reserved stack area")
	}
	stackTop := stackCeiling - stackBytes
	if stackTop < probeStack+0x1000 {
		return 0, 0, fmt.Errorf("guest call stack arguments exceed the reserved stack area")
	}
	for index, value := range stackArgs {
		if err := r.memory.WriteUint(stackTop+uint64(index*8), 8, value); err != nil {
			return 0, 0, fmt.Errorf("write guest stack argument %d: %w", index+8, err)
		}
	}
	registerArgs := args
	if len(registerArgs) > 8 {
		registerArgs = registerArgs[:8]
	}
	if r.threads.fatal != nil {
		return 0, 0, r.threads.fatal
	}
	if !nested {
		r.threads.budget = r.cpu.MaxSteps
		r.threads.idleAdvanceNS = 0
	}
	r.callDepth++
	defer func() { r.callDepth-- }()
	*started = true
	integer, fp, err := r.cpu.CallWithFP(entry, probeStop, stackTop, registerArgs, fpArgs)
	if err != nil && len(r.threads.workers) != 0 {
		r.threads.fatal = err
	}
	if observe != nil {
		observe(entry, integer, err)
	}
	return integer, fp, err
}

// CallFloat64 invokes guest code with double-precision arguments and returns scalar d0.
func (r *Guest) CallFloat64(entry uint64, args []uint64, floats []float64) (float64, error) {
	fpArgs := make([]ScalarFloatArgument, len(floats))
	for i, value := range floats {
		fpArgs[i] = Float64Argument(value)
	}
	_, bits, err := r.CallWithFP(entry, args, fpArgs)
	return math.Float64frombits(bits), err
}

// Image returns the most recently loaded ELF image.
func (r *Guest) Image() *Image { return r.image }

// LoadedImage returns the mapped image recorded under the exact library name used by the guest.
// It is useful for inspecting an already loaded dependency without changing its load scope.
func (r *Guest) LoadedImage(name string) (*Image, bool) {
	if r == nil {
		return nil, false
	}
	image, ok := r.loaded[name]
	return image, ok
}

// OpenVirtualFileDescriptor allocates a descriptor in the guest process without opening a host
// file. OpenVirtualPTY adds bounded terminal state to a descriptor; a generic descriptor only
// tracks its lifetime.
func (r *Guest) OpenVirtualFileDescriptor(kind string) (int, error) {
	if kind == "" {
		return -1, fmt.Errorf("virtual file descriptor kind must not be empty")
	}
	if len(r.fileDescriptors) >= maxGuestFileDescriptors {
		return -1, fmt.Errorf("guest file descriptor limit (%d) reached", maxGuestFileDescriptors)
	}
	if r.nextFileDescriptor < 3 {
		r.nextFileDescriptor = 64
	}
	for attempts := 0; attempts < maxGuestFileDescriptors; attempts++ {
		fd := r.nextFileDescriptor
		r.nextFileDescriptor++
		if _, exists := r.fileDescriptors[fd]; exists {
			continue
		}
		r.fileDescriptors[fd] = guestFileDescriptor{kind: kind}
		return fd, nil
	}
	return -1, fmt.Errorf("no guest file descriptor slot available")
}

// RegisterVirtualChild records a child that already exited normally with the supplied code.
// It is the deterministic process boundary used by guest waitpid until command execution exists.
func (r *Guest) RegisterVirtualChild(exitCode int) (int, error) {
	if exitCode < 0 || exitCode > 255 {
		return -1, fmt.Errorf("virtual child exit code %d outside 0..255", exitCode)
	}
	if len(r.processes) >= maxGuestProcesses {
		return -1, fmt.Errorf("guest process limit (%d) reached", maxGuestProcesses)
	}
	pid := r.nextProcessID
	if pid < 1 {
		pid = 1000
	}
	r.nextProcessID = pid + 1
	r.processes[pid] = guestProcess{waitStatus: uint32(exitCode) << 8, exited: true}
	return pid, nil
}

func (r *Guest) registerVirtualRunningChild(pty *guestPTY, session *virtualShellSession) (int, error) {
	if len(r.processes) >= maxGuestProcesses {
		return -1, fmt.Errorf("guest process limit (%d) reached", maxGuestProcesses)
	}
	pid := r.nextProcessID
	if pid < 1 {
		pid = 1000
	}
	r.nextProcessID = pid + 1
	r.processes[pid] = guestProcess{}
	pty.shell = session
	pty.childPID = pid
	return pid, nil
}

func (r *Guest) finishVirtualChild(pid, exitCode int) {
	if exitCode < 0 {
		exitCode = 128
	}
	if exitCode > 255 {
		exitCode &= 255
	}
	process, exists := r.processes[pid]
	if !exists {
		return
	}
	process.waitStatus = uint32(exitCode) << 8
	process.exited = true
	r.processes[pid] = process
}

// VirtualChildRunning reports whether pid belongs to a child that has not exited yet.
func (r *Guest) VirtualChildRunning(pid int) bool {
	process, exists := r.processes[pid]
	return exists && !process.exited
}

// VirtualPTYSessions lists open PTY masters that belong to virtual subprocesses.
func (r *Guest) VirtualPTYSessions() []VirtualPTYSession {
	var sessions []VirtualPTYSession
	for fd, file := range r.fileDescriptors {
		if file.pty == nil || file.ptySide != guestPTYMaster || file.pty.childPID <= 0 {
			continue
		}
		process, exists := r.processes[file.pty.childPID]
		sessions = append(sessions, VirtualPTYSession{
			FD: fd, PID: file.pty.childPID, Rows: file.pty.rows, Columns: file.pty.columns,
			XPixels: file.pty.xPixels, YPixels: file.pty.yPixels,
			Running: exists && !process.exited,
		})
	}
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].FD < sessions[j].FD })
	return sessions
}

// SetNextVirtualSubprocess supplies command data for the next guest fork. The request is consumed
// by Bionic fork and executed by the Go virtual shell; it never invokes os/exec or a host process.
func (r *Guest) SetNextVirtualSubprocess(request VirtualSubprocessRequest) error {
	if err := validateVirtualSubprocessRequest(request); err != nil {
		return err
	}
	if r.nextSubprocess != nil {
		return fmt.Errorf("a virtual subprocess request is already pending")
	}
	copyRequest := request
	copyRequest.Arguments = append([]string(nil), request.Arguments...)
	copyRequest.Environment = append([]string(nil), request.Environment...)
	r.nextSubprocess = &copyRequest
	return nil
}

func validateVirtualSubprocessRequest(request VirtualSubprocessRequest) error {
	if request.Executable == "" || strings.ContainsRune(request.Executable, '\x00') ||
		len(request.Executable) > 4096 || len(request.WorkingDirectory) > 4096 {
		return fmt.Errorf("invalid virtual subprocess executable or working directory")
	}
	if len(request.Arguments) > 256 || len(request.Environment) > 256 {
		return fmt.Errorf("virtual subprocess exceeds the argument or environment limit")
	}
	validateString := func(value string) bool {
		return len(value) <= 4096 && !strings.ContainsRune(value, '\x00')
	}
	if !validateString(request.Executable) || !validateString(request.WorkingDirectory) {
		return fmt.Errorf("virtual subprocess string exceeds 4096 bytes or contains NUL")
	}
	for _, value := range request.Arguments {
		if !validateString(value) {
			return fmt.Errorf("virtual subprocess string exceeds 4096 bytes or contains NUL")
		}
	}
	for _, value := range request.Environment {
		if !validateString(value) {
			return fmt.Errorf("virtual subprocess string exceeds 4096 bytes or contains NUL")
		}
	}
	return nil
}

// CancelNextVirtualSubprocess drops a request if the native DSO failed before reaching fork.
func (r *Guest) CancelNextVirtualSubprocess() {
	r.nextSubprocess = nil
	r.subprocessPTYMasterFD = 0
}

func (r *Guest) startVirtualSubprocess() (pid int, errno uint32, err error) {
	request := r.nextSubprocess
	masterFD := r.subprocessPTYMasterFD
	if request == nil {
		return -1, 95, nil // ENOTSUP: this guest fork has no Java command context.
	}
	master, open := r.fileDescriptors[masterFD]
	if !open || master.pty == nil || master.ptySide != guestPTYMaster {
		return -1, 6, nil // ENXIO: createSubprocess has not established a PTY master.
	}
	if len(r.processes) >= maxGuestProcesses {
		return -1, 11, nil // EAGAIN: bounded guest process table is full.
	}
	ptyRequest := *request
	ptyRequest.Terminal = true
	ptyRequest.TerminalRows = master.pty.rows
	ptyRequest.TerminalColumns = master.pty.columns
	result := runVirtualShell(ptyRequest)
	recordIndex := r.recordVirtualSubprocess(ptyRequest, result)
	output := append(append([]byte(nil), result.stdout...), result.stderr...)
	if len(output) > maxGuestPTYQueueBytes {
		output = output[:maxGuestPTYQueueBytes]
	}
	master.pty.toMaster = append(master.pty.toMaster, output...)
	if result.running && result.session != nil {
		result.session.subprocessRecord = recordIndex
		result.session.subprocessRecorded = true
		pid, err = r.registerVirtualRunningChild(master.pty, result.session)
		if err != nil {
			return -1, 11, nil
		}
		r.CancelNextVirtualSubprocess()
		return pid, 0, nil
	}
	pid, err = r.RegisterVirtualChild(result.exitCode)
	if err != nil {
		return -1, 11, nil
	}
	r.CancelNextVirtualSubprocess()
	return pid, 0, nil
}

func (r *Guest) recordVirtualSubprocess(request VirtualSubprocessRequest, result virtualShellResult) int {
	if r == nil {
		return -1
	}
	copyOutput := func(output []byte) []byte {
		if len(output) > maxVirtualSubprocessOutput {
			output = output[:maxVirtualSubprocessOutput]
		}
		return append([]byte(nil), output...)
	}
	entry := VirtualSubprocessExecution{
		Executable: request.Executable, WorkingDirectory: request.WorkingDirectory,
		Arguments: append([]string(nil), request.Arguments...), GuestUID: request.GuestUID,
		Stdout: copyOutput(result.stdout), Stderr: copyOutput(result.stderr), ExitCode: result.exitCode,
		Running:          result.running,
		Steps:            result.steps,
		Dispatched:       cloneVirtualShellTrace(result.dispatched),
		GuestELFAttempts: append([]VirtualGuestELFAttempt(nil), result.guestELFs...),
		GuestSystemLogs:  append([]GuestSystemLogEntry(nil), result.guestLogs...),
	}
	if len(r.virtualSubprocesses) == maxVirtualSubprocessHistory {
		copy(r.virtualSubprocesses, r.virtualSubprocesses[1:])
		r.virtualSubprocesses = r.virtualSubprocesses[:maxVirtualSubprocessHistory-1]
	}
	r.virtualSubprocesses = append(r.virtualSubprocesses, entry)
	return len(r.virtualSubprocesses) - 1
}

// VirtualSubprocessExecutions returns the bounded diagnostics for guest shell commands.
// Captured output is capped per stream, and environment values are never recorded.
func (r *Guest) VirtualSubprocessExecutions() []VirtualSubprocessExecution {
	if r == nil || len(r.virtualSubprocesses) == 0 {
		return nil
	}
	entries := make([]VirtualSubprocessExecution, len(r.virtualSubprocesses))
	for index, entry := range r.virtualSubprocesses {
		entries[index] = entry
		entries[index].Arguments = append([]string(nil), entry.Arguments...)
		entries[index].Stdout = append([]byte(nil), entry.Stdout...)
		entries[index].Stderr = append([]byte(nil), entry.Stderr...)
		entries[index].Dispatched = cloneVirtualShellTrace(entry.Dispatched)
		entries[index].GuestELFAttempts = append([]VirtualGuestELFAttempt(nil), entry.GuestELFAttempts...)
		entries[index].GuestSystemLogs = append([]GuestSystemLogEntry(nil), entry.GuestSystemLogs...)
	}
	return entries
}

// VirtualFileDescriptorOpen reports whether fd still belongs to this guest process.
func (r *Guest) VirtualFileDescriptorOpen(fd int) bool {
	_, open := r.fileDescriptors[fd]
	return open
}

// OpenVirtualPTY creates one Go-owned pseudo-terminal endpoint with an 80×24 window.
func (r *Guest) OpenVirtualPTY() (int, error) {
	fd, err := r.OpenVirtualFileDescriptor("pty")
	if err != nil {
		return -1, err
	}
	pty, err := r.newVirtualPTY()
	if err != nil {
		delete(r.fileDescriptors, fd)
		return -1, err
	}
	file := r.fileDescriptors[fd]
	file.pty = pty
	file.ptySide = guestPTYMaster
	r.fileDescriptors[fd] = file
	return fd, nil
}

// OpenVirtualPTYPair opens the master and slave endpoints without touching host descriptors.
func (r *Guest) OpenVirtualPTYPair() (masterFD, slaveFD int, err error) {
	masterFD, err = r.OpenVirtualFileDescriptor("pty-master")
	if err != nil {
		return -1, -1, err
	}
	slaveFD, err = r.OpenVirtualFileDescriptor("pty-slave")
	if err != nil {
		delete(r.fileDescriptors, masterFD)
		return -1, -1, err
	}
	pty, err := r.newVirtualPTY()
	if err != nil {
		delete(r.fileDescriptors, masterFD)
		delete(r.fileDescriptors, slaveFD)
		return -1, -1, err
	}
	r.fileDescriptors[masterFD] = guestFileDescriptor{kind: "pty-master", pty: pty, ptySide: guestPTYMaster}
	r.fileDescriptors[slaveFD] = guestFileDescriptor{kind: "pty-slave", pty: pty, ptySide: guestPTYSlave}
	return masterFD, slaveFD, nil
}

func (r *Guest) newVirtualPTY() (*guestPTY, error) {
	if len(r.ptys) >= maxGuestPTYs {
		return nil, fmt.Errorf("guest PTY limit (%d) reached", maxGuestPTYs)
	}
	number := r.nextPTYNumber
	r.nextPTYNumber++
	pty := &guestPTY{rows: 24, columns: 80, number: number}
	r.ptys[number] = pty
	return pty, nil
}

func (r *Guest) releaseVirtualPTYIfUnused(pty *guestPTY) {
	for _, file := range r.fileDescriptors {
		if file.pty == pty {
			return
		}
	}
	delete(r.ptys, pty.number)
}

func guestPTYReadQueue(file guestFileDescriptor) *[]byte {
	if file.ptySide == guestPTYMaster {
		return &file.pty.toMaster
	}
	return &file.pty.toSlave
}

func guestPTYWriteQueue(file guestFileDescriptor) *[]byte {
	if file.ptySide == guestPTYMaster {
		return &file.pty.toSlave
	}
	return &file.pty.toMaster
}

// VirtualPTYWindowSize returns the stored row, column and pixel dimensions for a virtual PTY.
func (r *Guest) VirtualPTYWindowSize(fd int) (rows, columns, xPixels, yPixels uint16, ok bool) {
	file, open := r.fileDescriptors[fd]
	if !open || file.pty == nil {
		return 0, 0, 0, 0, false
	}
	return file.pty.rows, file.pty.columns, file.pty.xPixels, file.pty.yPixels, true
}

// SetVirtualPTYWindowSize updates the virtual kernel winsize and sends SIGWINCH to a suspended
// foreground ELF process, matching Linux PTY resize behavior.
func (r *Guest) SetVirtualPTYWindowSize(fd int, rows, columns, xPixels, yPixels uint16) error {
	file, open := r.fileDescriptors[fd]
	if !open {
		return fmt.Errorf("PTY resize on closed guest fd %d", fd)
	}
	if file.pty == nil {
		return fmt.Errorf("PTY resize requires a guest PTY, fd %d is %s", fd, file.kind)
	}
	file.pty.rows = rows
	file.pty.columns = columns
	file.pty.xPixels = xPixels
	file.pty.yPixels = yPixels
	if session := file.pty.shell; session != nil {
		session.terminalRows = rows
		session.terminalColumns = columns
		if execution := session.linkedExecution; execution != nil {
			if execution.result != nil {
				execution.result.terminalRows = rows
				execution.result.terminalColumns = columns
			}
			if execution.process != nil {
				execution.process.linkOptions.TerminalRows = rows
				execution.process.linkOptions.TerminalColumns = columns
			}
			if execution.cpu == nil || execution.result == nil {
				return nil
			}
			result, stdout, stderr, err := execution.Interrupt(linuxSIGWINCH)
			if err != nil {
				return fmt.Errorf("deliver PTY SIGWINCH: %w", err)
			}
			output := append(append([]byte(nil), stdout...), stderr...)
			if len(file.pty.toMaster)+len(output) > maxGuestPTYQueueBytes {
				return fmt.Errorf("PTY output queue has insufficient space for SIGWINCH result")
			}
			file.pty.toMaster = append(file.pty.toMaster, output...)
			if result.execution == nil {
				session.linkedExecution = nil
				session.exited = true
				session.exitCode = int(result.ExitCode)
			} else {
				session.linkedExecution = result.execution
			}
			if session.subprocessRecorded {
				r.updateVirtualSubprocess(session.subprocessRecord, result, stdout, stderr, result.execution != nil)
			}
			if session.exited {
				r.finishVirtualChild(file.pty.childPID, session.exitCode)
			}
		}
	}
	return nil
}

// ReadVirtualPTYOutput drains up to maxBytes of terminal output from a guest PTY master. Browser
// frontends use it to render guest bytes without exposing host descriptors or the PTY queue.
func (r *Guest) ReadVirtualPTYOutput(fd, maxBytes int) ([]byte, error) {
	if maxBytes < 0 || maxBytes > maxGuestPTYQueueBytes {
		return nil, fmt.Errorf("PTY output read length %d is outside [0,%d]", maxBytes, maxGuestPTYQueueBytes)
	}
	file, open := r.fileDescriptors[fd]
	if !open {
		return nil, fmt.Errorf("PTY output read on closed guest fd %d", fd)
	}
	if file.pty == nil || file.ptySide != guestPTYMaster {
		return nil, fmt.Errorf("PTY output read requires a guest PTY master, fd %d is %s", fd, file.kind)
	}
	queue := &file.pty.toMaster
	count := len(*queue)
	if count > maxBytes {
		count = maxBytes
	}
	output := append([]byte(nil), (*queue)[:count]...)
	copy(*queue, (*queue)[count:])
	*queue = (*queue)[:len(*queue)-count]
	return output, nil
}

// WriteVirtualPTYInput delivers browser or host input to a guest PTY and its virtual shell session.
// Input and resulting output remain in bounded Go-owned buffers; this does not open a host PTY.
func (r *Guest) WriteVirtualPTYInput(fd int, input []byte) (int, error) {
	if len(input) > maxGuestPTYQueueBytes {
		return 0, fmt.Errorf("PTY input length %d exceeds %d bytes", len(input), maxGuestPTYQueueBytes)
	}
	file, open := r.fileDescriptors[fd]
	if !open {
		return 0, fmt.Errorf("PTY input write on closed guest fd %d", fd)
	}
	if file.pty == nil || file.ptySide != guestPTYMaster {
		return 0, fmt.Errorf("PTY input write requires a guest PTY master, fd %d is %s", fd, file.kind)
	}
	if file.pty.shell == nil || file.pty.shell.exited {
		return 0, fmt.Errorf("guest PTY fd %d has no running interactive shell", fd)
	}
	session := *file.pty.shell
	session.input = append([]byte(nil), session.input...)
	var result virtualShellResult
	var err error
	if session.linkedExecution != nil {
		processResult, stdout, stderr, resumeErr := session.linkedExecution.Resume(input)
		if resumeErr != nil {
			return 0, resumeErr
		}
		result.stdout, result.stderr = stdout, stderr
		if processResult.execution == nil {
			session.linkedExecution = nil
			session.exited = true
			session.exitCode = int(processResult.ExitCode)
			result.exitCode = session.exitCode
		} else {
			session.linkedExecution = processResult.execution
			result.running = true
		}
		if session.subprocessRecorded {
			r.updateVirtualSubprocess(session.subprocessRecord, processResult, stdout, stderr, result.running)
		}
	} else {
		result, err = session.writeInput(input)
	}
	if err != nil {
		return 0, err
	}
	output := append(append([]byte(nil), result.stdout...), result.stderr...)
	if len(file.pty.toMaster)+len(output) > maxGuestPTYQueueBytes {
		return 0, fmt.Errorf("guest PTY output queue has insufficient space for input result")
	}
	file.pty.shell = &session
	file.pty.toMaster = append(file.pty.toMaster, output...)
	if session.exited {
		r.finishVirtualChild(file.pty.childPID, session.exitCode)
	}
	return len(input), nil
}

func (r *Guest) updateVirtualSubprocess(index int, result *ProcessResult, stdout, stderr []byte, running bool) {
	if r == nil || result == nil || index < 0 || index >= len(r.virtualSubprocesses) {
		return
	}
	entry := &r.virtualSubprocesses[index]
	entry.Running = running
	entry.ExitCode = int(result.ExitCode)
	entry.Steps = result.Steps
	entry.Stdout = appendBoundedShellOutput(entry.Stdout, stdout)
	entry.Stderr = appendBoundedShellOutput(entry.Stderr, stderr)
}

// SetStaticFieldAccess attaches the DEX storage adapter used by JNI static field slots.
func (r *Guest) SetStaticFieldAccess(access JNIStaticFieldAccess) {
	r.staticFields = access
}

// SetReferenceAssignability attaches the class hierarchy used by reference arrays and JNI stores.
func (r *Guest) SetReferenceAssignability(check JNIReferenceAssignability) {
	r.assignability = check
}

// SetInstanceMethodInvoker connects supported JNI instance calls to the host Java interpreter.
func (r *Guest) SetInstanceMethodInvoker(invoke JNIInstanceMethodInvoker) {
	r.instanceMethodInvoker = invoke
}

// SetConstructorInvoker connects JNI object construction to the host DEX allocator and constructor.
func (r *Guest) SetConstructorInvoker(invoke JNIConstructorInvoker) {
	r.constructorInvoker = invoke
}

// SetStaticMethodInvoker connects static JNI calls to methods in the Java host model.
func (r *Guest) SetStaticMethodInvoker(invoke JNIStaticMethodInvoker) {
	r.staticMethodInvoker = invoke
}

// SetPendingException records the first exception raised during a native call, as JNI does.
func (r *Guest) SetPendingException(class, message string) {
	r.SetPendingExceptionObject(class, message, nil)
}

func (r *Guest) SetPendingExceptionObject(class, message string, object any) {
	if r == nil || r.pendingException != nil || class == "" {
		return
	}
	r.pendingException = &guestPendingException{class: class, message: message, object: object}
}

func (r *Guest) setPendingJNIException(err error) bool {
	exception, ok := err.(JNIExceptionError)
	if !ok {
		return false
	}
	class, message := exception.JNIExceptionDetails()
	if class == "" {
		return false
	}
	var object any
	if value, ok := err.(JNIExceptionObject); ok {
		object = value.JNIExceptionObject()
	}
	r.SetPendingExceptionObject(class, message, object)
	return true
}

func (r *Guest) PendingExceptionObject() any {
	if r == nil || r.pendingException == nil {
		return nil
	}
	return r.pendingException.object
}

// PendingException reports the class and message of an exception that has not been cleared.
func (r *Guest) PendingException() (class, message string, pending bool) {
	if r == nil || r.pendingException == nil {
		return "", "", false
	}
	return r.pendingException.class, r.pendingException.message, true
}

// ClearPendingException ends pending state after ExceptionClear or DEX exception transfer.
func (r *Guest) ClearPendingException() {
	if r != nil {
		r.pendingException = nil
	}
}

func (r *Guest) initializeJNIStaticField(field jniFieldID) error {
	initializer, ok := r.staticFields.(JNIStaticFieldInitializer)
	if !ok {
		return nil
	}
	return initializer.InitializeJNIStaticField(field.class, field.name, field.signature)
}

func (r *Guest) callJNIPrimitiveField(c *CPU, name string) error {
	operation := strings.TrimPrefix(name, "JNIEnv.")
	static := strings.HasPrefix(operation, "GetStatic") || strings.HasPrefix(operation, "SetStatic")
	set := strings.HasPrefix(operation, "Set")
	kind := strings.TrimPrefix(operation, "Get")
	if set {
		kind = strings.TrimPrefix(operation, "Set")
	}
	kind = strings.TrimPrefix(kind, "Static")
	var signature string
	switch kind {
	case "BooleanField":
		signature = "Z"
	case "ByteField":
		signature = "B"
	case "CharField":
		signature = "C"
	case "ShortField":
		signature = "S"
	case "FloatField":
		signature = "F"
	case "DoubleField":
		signature = "D"
	default:
		return fmt.Errorf("unsupported JNI primitive field operation %q", name)
	}
	fieldRef, fieldID := c.X[1], c.X[2]
	field, ok := r.jniFieldIDs[fieldID]
	if !ok || field.static != static || field.signature != signature {
		return fmt.Errorf("JNI %s received unknown or mismatched field ID %#x", operation, fieldID)
	}

	var fields JNIFieldAccess
	if static {
		if r.classes[fieldRef] == "" || r.staticFields == nil {
			return fmt.Errorf("JNI %s has no DEX static-field adapter for class reference %#x", operation, fieldRef)
		}
		if err := r.initializeJNIStaticField(field); err != nil {
			if !r.setPendingJNIException(err) {
				return fmt.Errorf("JNI %s %s.%s: %w", operation, field.class, field.name, err)
			}
			c.X[0] = 0
			return nil
		}
	} else {
		identity, found := r.ObjectRef(fieldRef)
		if !found || identity == nil {
			return fmt.Errorf("JNI %s received unknown object reference %#x", operation, fieldRef)
		}
		var exposed bool
		fields, exposed = identity.(JNIFieldAccess)
		if !exposed {
			return fmt.Errorf("JNI %s object %T does not expose fields", operation, identity)
		}
	}

	if set {
		var value any
		switch signature {
		case "Z":
			if uint8(c.X[3]) != 0 {
				value = int32(1)
			} else {
				value = int32(0)
			}
		case "B":
			value = int32(int8(uint8(c.X[3])))
		case "C":
			value = int32(uint16(c.X[3]))
		case "S":
			value = int32(int16(uint16(c.X[3])))
		case "F":
			value = math.Float32frombits(binary.LittleEndian.Uint32(c.V[0][:4]))
		case "D":
			value = math.Float64frombits(binary.LittleEndian.Uint64(c.V[0][:8]))
		}
		var err error
		if static {
			err = r.staticFields.SetJNIStaticField(field.class, field.name, field.signature, value)
		} else {
			err = fields.SetJNIField(field.class, field.name, field.signature, value)
		}
		if err != nil {
			return fmt.Errorf("JNI %s %s.%s: %w", operation, field.class, field.name, err)
		}
		return nil
	}

	var value any
	var found bool
	var err error
	if static {
		value, found, err = r.staticFields.GetJNIStaticField(field.class, field.name, field.signature)
	} else {
		value, found, err = fields.GetJNIField(field.class, field.name, field.signature)
	}
	if err != nil {
		return fmt.Errorf("JNI %s %s.%s: %w", operation, field.class, field.name, err)
	}
	if !found || value == nil {
		value = int32(0)
		if signature == "F" {
			value = float32(0)
		} else if signature == "D" {
			value = float64(0)
		}
	}
	if signature == "F" {
		number, ok := jniFloat32(value)
		if !ok {
			return fmt.Errorf("JNI %s %s.%s has value %T, not a float", operation, field.class, field.name, value)
		}
		c.X[0] = 0
		c.V[0] = Vector{}
		binary.LittleEndian.PutUint32(c.V[0][:4], math.Float32bits(number))
		return nil
	}
	if signature == "D" {
		number, ok := jniFloat64(value)
		if !ok {
			return fmt.Errorf("JNI %s %s.%s has value %T, not a double", operation, field.class, field.name, value)
		}
		c.X[0] = 0
		c.V[0] = Vector{}
		binary.LittleEndian.PutUint64(c.V[0][:8], math.Float64bits(number))
		return nil
	}
	number, ok := jniInt32(value)
	if !ok {
		return fmt.Errorf("JNI %s %s.%s has value %T, not an integer", operation, field.class, field.name, value)
	}
	switch signature {
	case "Z":
		if number != 0 {
			number = 1
		}
	case "B":
		number = int32(int8(number))
	case "C":
		number = int32(uint16(number))
	case "S":
		number = int32(int16(number))
	}
	c.X[0] = uint64(uint32(number))
	return nil
}

func jniFloat32(value any) (float32, bool) {
	switch number := value.(type) {
	case float32:
		return number, true
	case float64:
		return float32(number), true
	case int32:
		// A DEX return register carries the raw IEEE-754 bits for a declared float.
		return math.Float32frombits(uint32(number)), true
	default:
		return 0, false
	}
}

func jniFloat64(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case float32:
		return float64(number), true
	case int64:
		// A DEX return-wide carries the raw IEEE-754 bits for a declared double.
		return math.Float64frombits(uint64(number)), true
	default:
		return 0, false
	}
}

// RegisteredMethods returns a copy of the methods recorded by JNI RegisterNatives.
func (r *Guest) RegisteredMethods() []NativeMethod {
	return append([]NativeMethod(nil), r.registered...)
}

// Logs returns the bounded Android log calls captured from guest code.
func (r *Guest) Logs() []GuestLog { return append([]GuestLog(nil), r.logs...) }

func (r *Guest) jniMethodIDFromCall(c *CPU, classRef, nameAddress, signatureAddress uint64, static bool) (uint64, error) {
	class := r.classes[classRef]
	if class == "" {
		return 0, fmt.Errorf("JNI GetMethodID received unknown class reference %#x", classRef)
	}
	name, err := readCString(c.Memory, nameAddress)
	if err != nil {
		return 0, fmt.Errorf("JNI GetMethodID method name: %w", err)
	}
	signature, err := readCString(c.Memory, signatureAddress)
	if err != nil {
		return 0, fmt.Errorf("JNI GetMethodID signature: %w", err)
	}
	if name == "" || signature == "" {
		return 0, fmt.Errorf("JNI GetMethodID received an empty name or signature")
	}
	return r.methodID(class, name, signature, static)
}

func (r *Guest) jniFieldIDFromCall(c *CPU, classRef, nameAddress, signatureAddress uint64, static bool) (uint64, error) {
	operation := "GetFieldID"
	if static {
		operation = "GetStaticFieldID"
	}
	class := r.classes[classRef]
	if class == "" {
		return 0, fmt.Errorf("JNI %s received unknown class reference %#x", operation, classRef)
	}
	if !strings.HasPrefix(class, "[") && !(strings.HasPrefix(class, "L") && strings.HasSuffix(class, ";")) {
		class = "L" + class + ";"
	}
	name, err := readCString(c.Memory, nameAddress)
	if err != nil {
		return 0, fmt.Errorf("JNI %s field name: %w", operation, err)
	}
	signature, err := readCString(c.Memory, signatureAddress)
	if err != nil {
		return 0, fmt.Errorf("JNI %s signature: %w", operation, err)
	}
	if name == "" || signature == "" {
		return 0, fmt.Errorf("JNI %s received an empty field name or signature", operation)
	}
	key := jniFieldKey{class: class, name: name, signature: signature, static: static}
	if id := r.jniFieldByKey[key]; id != 0 {
		return id, nil
	}
	if len(r.jniFieldIDs) >= 4096 {
		return 0, fmt.Errorf("JNI field ID limit exceeded (4096)")
	}
	id := probeFieldIDBase + uint64(len(r.jniFieldIDs))*0x10
	r.jniFieldIDs[id] = jniFieldID{class: class, name: name, signature: signature, static: static}
	r.jniFieldByKey[key] = id
	return id, nil
}

func jniInt32(value any) (int32, bool) {
	switch number := value.(type) {
	case int32:
		return number, true
	case int:
		return int32(number), true
	case int64:
		return int32(number), true
	case uint32:
		return int32(number), true
	case uint64:
		return int32(number), true
	default:
		return 0, false
	}
}

func jniInt64(value any) (int64, bool) {
	switch number := value.(type) {
	case int64:
		return number, true
	case int32:
		return int64(number), true
	case int:
		return int64(number), true
	case uint32:
		return int64(number), true
	case uint64:
		return int64(number), true
	default:
		return 0, false
	}
}

func (r *Guest) methodID(class, name, signature string, static bool) (uint64, error) {
	key := jniMethodKey{class: class, name: name, signature: signature, static: static}
	if id := r.jniMethodByKey[key]; id != 0 {
		return id, nil
	}
	if len(r.jniMethodIDs) >= 4096 {
		return 0, fmt.Errorf("JNI method ID limit exceeded (4096)")
	}
	id := probeMethodIDBase + uint64(len(r.jniMethodIDs))*0x10
	r.jniMethodIDs[id] = jniMethodID{class: class, name: name, signature: signature, static: static}
	r.jniMethodByKey[key] = id
	return id, nil
}

// RegisteredMethod looks up one exact RegisterNatives tuple.
func (r *Guest) RegisteredMethod(class, name, signature string) (NativeMethod, bool) {
	for _, method := range r.registered {
		if method.Class == class && method.Name == name && method.Signature == signature {
			return method, true
		}
	}
	return NativeMethod{}, false
}

// ResolveJavaNativeMethod prefers an exact RegisterNatives entry, then searches indexed JNI
// symbols in candidate order. More than one DSO exporting the selected name is rejected because
// this guest does not yet model Android class-loader namespaces.
func (r *Guest) ResolveJavaNativeMethod(class, name, signature string, candidates []string) (NativeMethod, bool, error) {
	if method, ok := r.RegisteredMethod(class, name, signature); ok {
		return method, true, nil
	}
	key := nativeMethodKey{Class: class, Name: name, Signature: signature}
	if len(candidates) > 0 {
		key.FirstSymbol = candidates[0]
	}
	if len(candidates) > 1 {
		key.SecondSymbol = candidates[1]
	}
	cacheable := len(candidates) <= 2
	if method, ok := r.nativeMethodCache[key]; cacheable && ok {
		return method, true, nil
	}
	for _, symbol := range candidates {
		if symbol == "" {
			continue
		}
		owners := r.nativeSymbols[symbol]
		if len(owners) > 1 {
			libraries := make([]string, len(owners))
			for i := range owners {
				libraries[i] = owners[i].Library
			}
			return NativeMethod{}, false, fmt.Errorf("JNI symbol %q is ambiguous across loaded DSOs: %s",
				symbol, strings.Join(libraries, ", "))
		}
		if len(owners) == 1 {
			method := NativeMethod{Class: class, Name: name, Signature: signature,
				Entry: owners[0].Entry, Symbol: symbol, Library: owners[0].Library}
			if cacheable {
				r.nativeMethodCache[key] = method
			}
			return method, true, nil
		}
	}
	return NativeMethod{}, false, nil
}

// ClassRef returns the JNI class handle recorded by FindClass, or zero when the class was not found.
func (r *Guest) ClassRef(name string) uint64 { return r.classRefs[name] }

// EnsureClassRef returns the existing JNI class handle or creates one for a class resolved by the
// DEX runtime. JNI symbol lookup does not require the DSO to call FindClass from JNI_OnLoad first.
func (r *Guest) EnsureClassRef(name string) uint64 {
	if ref := r.classRefs[name]; ref != 0 {
		return ref
	}
	ref := r.nextRef
	r.nextRef += 8
	r.classRefs[name], r.classes[ref] = ref, name
	return ref
}

// BeginLocalRefFrame marks the start of one native call's local JNI references.
func (r *Guest) BeginLocalRefFrame() int {
	mark := len(r.localRefFrames)
	r.localRefFrames = append(r.localRefFrames, nil)
	return mark
}

// EndLocalRefFrame invalidates references created since mark without reusing their handle values.
func (r *Guest) EndLocalRefFrame(mark int) {
	if mark < 1 || mark >= len(r.localRefFrames) {
		return
	}
	for frame := len(r.localRefFrames) - 1; frame >= mark; frame-- {
		refs := append([]uint64(nil), r.localRefFrames[frame]...)
		for i := len(refs) - 1; i >= 0; i-- {
			r.DeleteLocalRef(refs[i])
		}
	}
	r.localRefFrames = r.localRefFrames[:mark]
}

// NewObjectRef creates a bounded local jobject for one host object identity. Host values must be
// non-nil pointers; this keeps identity comparisons safe and prevents equal scalar values from
// masquerading as the same Java object.
func (r *Guest) NewObjectRef(identity any, class string) (uint64, error) {
	if identity == nil {
		return 0, nil
	}
	typeOf := reflect.TypeOf(identity)
	value := reflect.ValueOf(identity)
	if typeOf == nil || typeOf.Kind() != reflect.Pointer || value.IsNil() {
		return 0, fmt.Errorf("JNI object identity must be a non-nil host pointer, got %T", identity)
	}
	if class == "" {
		return 0, fmt.Errorf("JNI object reference has no runtime class")
	}
	ref, err := r.newLocalRefID()
	if err != nil {
		return 0, err
	}
	r.objectRefs[ref] = guestObjectRef{identity: identity, class: class}
	return ref, nil
}

// NewStringRef creates a JNI reference to a Java string made from Go Unicode text.
func (r *Guest) NewStringRef(value string) (uint64, error) {
	if uint64(len(value)) > probeHeapSize {
		return 0, fmt.Errorf("JNI string length %d exceeds guest limit", len(value))
	}
	units := utf16.Encode([]rune(value))
	return r.newUTF16StringRef(units)
}

func (r *Guest) newUTF16StringRef(units []uint16) (uint64, error) {
	if uint64(len(units)) > probeHeapSize/2 {
		return 0, fmt.Errorf("JNI string length %d exceeds guest limit", len(units))
	}
	identity := &GuestString{UTF16: append([]uint16(nil), units...)}
	return r.NewObjectRef(identity, "java/lang/String")
}

func (r *Guest) guestString(ref uint64) (*GuestString, any, error) {
	identity, ok := r.ObjectRef(ref)
	if !ok {
		return nil, nil, fmt.Errorf("JNI string function received unknown reference %#x", ref)
	}
	class := r.objectRefs[ref].class
	if jniClassNameForField(class) != "java/lang/String" {
		return nil, nil, fmt.Errorf("JNI string function expected java/lang/String, got %s", class)
	}
	if value, ok := identity.(*GuestString); ok && value != nil {
		return value, identity, nil
	}
	if host, ok := identity.(JNIStringValue); ok {
		units, err := host.JNIStringUTF16()
		if err != nil {
			return nil, nil, fmt.Errorf("JNI host String UTF-16: %w", err)
		}
		if uint64(len(units)) > probeHeapSize/2 {
			return nil, nil, fmt.Errorf("JNI string length %d exceeds guest limit", len(units))
		}
		return &GuestString{UTF16: append([]uint16(nil), units...)}, identity, nil
	}
	return nil, nil, fmt.Errorf("JNI java/lang/String identity %T has no UTF-16 adapter", identity)
}

func modifiedUTF8(value *GuestString) []byte {
	if value == nil {
		return nil
	}
	encoded := make([]byte, 0, len(value.UTF16)*3)
	for _, unit := range value.UTF16 {
		switch {
		case unit >= 0x0001 && unit <= 0x007f:
			encoded = append(encoded, byte(unit))
		case unit <= 0x07ff:
			encoded = append(encoded, byte(0xc0|unit>>6), byte(0x80|unit&0x3f))
		default:
			encoded = append(encoded, byte(0xe0|unit>>12), byte(0x80|unit>>6&0x3f), byte(0x80|unit&0x3f))
		}
	}
	return encoded
}

func decodeModifiedUTF8(encoded string) (*GuestString, error) {
	units := make([]uint16, 0, len(encoded))
	for i := 0; i < len(encoded); {
		first := encoded[i]
		switch {
		case first >= 0x01 && first <= 0x7f:
			units = append(units, uint16(first))
			i++
		case first&0xe0 == 0xc0:
			if i+1 >= len(encoded) || encoded[i+1]&0xc0 != 0x80 {
				return nil, fmt.Errorf("malformed modified UTF-8 at byte %d", i)
			}
			unit := uint16(first&0x1f)<<6 | uint16(encoded[i+1]&0x3f)
			if unit < 0x80 && unit != 0 {
				return nil, fmt.Errorf("overlong modified UTF-8 at byte %d", i)
			}
			units = append(units, unit)
			i += 2
		case first&0xf0 == 0xe0:
			if i+2 >= len(encoded) || encoded[i+1]&0xc0 != 0x80 || encoded[i+2]&0xc0 != 0x80 {
				return nil, fmt.Errorf("malformed modified UTF-8 at byte %d", i)
			}
			unit := uint16(first&0x0f)<<12 | uint16(encoded[i+1]&0x3f)<<6 | uint16(encoded[i+2]&0x3f)
			if unit < 0x800 {
				return nil, fmt.Errorf("overlong modified UTF-8 at byte %d", i)
			}
			units = append(units, unit)
			i += 3
		default:
			return nil, fmt.Errorf("invalid modified UTF-8 lead byte %#x at byte %d", first, i)
		}
	}
	return &GuestString{UTF16: units}, nil
}

func (r *Guest) releaseStringBuffer(ref, pointer uint64) error {
	if pointer == 0 {
		return nil
	}
	_, _, err := r.guestString(ref)
	if err != nil {
		return err
	}
	// Release is keyed by the pinned guest pointer. Real DSOs can pass a different valid jstring
	// here, so pointer ownership is the safety check; requiring identity equality rejects them.
	if _, ok := r.stringBuffers[pointer]; !ok {
		return fmt.Errorf("JNI ReleaseStringChars received an unknown buffer %#x for string %#x", pointer, ref)
	}
	delete(r.stringBuffers, pointer)
	r.release(pointer)
	return nil
}

func (r *Guest) pinStringBuffer(identity any, data []byte) (uint64, error) {
	if uint64(len(data)) > probeHeapSize {
		return 0, fmt.Errorf("JNI string buffer length %d exceeds guest heap limit", len(data))
	}
	size := uint64(len(data))
	if size == 0 {
		size = 1
	}
	pointer, err := r.allocate(size)
	if err != nil {
		return 0, err
	}
	if err := r.memory.Write(pointer, data); err != nil {
		r.release(pointer)
		return 0, err
	}
	r.stringBuffers[pointer] = identity
	return pointer, nil
}

// BindObjectRef attaches the host object identity to an existing JNI array reference so
// IsSameObject, GetObjectClass, and object-return marshaling preserve the Java array identity.
func (r *Guest) BindObjectRef(ref uint64, identity any, class string) error {
	_, isFloatArray := r.arrays[ref]
	_, isByteArray := r.byteArrays[ref]
	_, isIntArray := r.intArrays[ref]
	_, isLongArray := r.longArrays[ref]
	_, isShortArray := r.shortArrays[ref]
	_, isDoubleArray := r.doubleArrays[ref]
	if !isFloatArray && !isByteArray && !isIntArray && !isLongArray && !isShortArray && !isDoubleArray {
		return fmt.Errorf("unknown guest JNI array reference %#x", ref)
	}
	typeOf := reflect.TypeOf(identity)
	value := reflect.ValueOf(identity)
	if typeOf == nil || typeOf.Kind() != reflect.Pointer || value.IsNil() {
		return fmt.Errorf("JNI array identity must be a non-nil host pointer, got %T", identity)
	}
	if class == "" {
		return fmt.Errorf("JNI array reference has no runtime class")
	}
	r.objectRefs[ref] = guestObjectRef{identity: identity, class: class}
	return nil
}

// ObjectRef resolves a live JNI object handle to its original host identity.
func (r *Guest) ObjectRef(ref uint64) (any, bool) {
	object, ok := r.objectRefs[ref]
	if !ok {
		return nil, false
	}
	_, isFloatArray := r.arrays[ref]
	_, isByteArray := r.byteArrays[ref]
	_, isIntArray := r.intArrays[ref]
	_, isLongArray := r.longArrays[ref]
	_, isShortArray := r.shortArrays[ref]
	_, isDoubleArray := r.doubleArrays[ref]
	isArray := isFloatArray || isByteArray || isIntArray || isLongArray || isShortArray || isDoubleArray
	if isArray && object.identity == ref {
		return nil, false
	}
	if isArray {
		root := r.arrayRoots[ref]
		if identity, ok := object.identity.(uint64); ok && identity == root {
			return nil, false
		}
	}
	return object.identity, true
}

// IsSameObject compares the underlying Java identity rather than the opaque local handle.
func (r *Guest) IsSameObject(first, second uint64) bool {
	if first == 0 || second == 0 {
		return first == second
	}
	firstObject, firstIsObject := r.objectRefs[first]
	secondObject, secondIsObject := r.objectRefs[second]
	if firstIsObject || secondIsObject {
		if !firstIsObject || !secondIsObject {
			return false
		}
		return sameGuestIdentity(firstObject.identity, secondObject.identity)
	}
	firstClass, firstIsClass := r.classes[first]
	secondClass, secondIsClass := r.classes[second]
	return firstIsClass && secondIsClass && firstClass == secondClass
}

// NewLocalRef creates another local handle to a live object or class reference.
func (r *Guest) NewLocalRef(ref uint64) (uint64, error) {
	if ref == 0 {
		return 0, nil
	}
	if r.deletedArrayRefs[ref] {
		return 0, fmt.Errorf("JNI NewLocalRef received deleted array reference %#x", ref)
	}
	if values, isArray := r.arrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.arrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			r.objectRefs[local] = guestObjectRef{identity: ref, class: "[F"}
		}
		return local, nil
	}
	if values, isArray := r.intArrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.intArrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			r.objectRefs[local] = guestObjectRef{identity: ref, class: "[I"}
		}
		return local, nil
	}
	if values, isArray := r.longArrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.longArrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			r.objectRefs[local] = guestObjectRef{identity: ref, class: "[J"}
		}
		return local, nil
	}
	if values, isArray := r.shortArrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.shortArrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			return 0, fmt.Errorf("JNI NewLocalRef found short array %#x without runtime class", ref)
		}
		return local, nil
	}
	if values, isArray := r.doubleArrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.doubleArrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			r.objectRefs[local] = guestObjectRef{identity: ref, class: "[D"}
		}
		return local, nil
	}
	if values, isArray := r.byteArrays[ref]; isArray {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.byteArrays[local] = values
		r.arrayRoots[local] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[local] = object
		} else {
			r.objectRefs[local] = guestObjectRef{identity: ref, class: "[B"}
		}
		return local, nil
	}
	if object, ok := r.objectRefs[ref]; ok {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		r.objectRefs[local] = object
		return local, nil
	}
	if class, ok := r.classes[ref]; ok {
		local, err := r.newLocalRefID()
		if err != nil {
			return 0, err
		}
		r.classes[local] = class
		return local, nil
	}
	return 0, fmt.Errorf("JNI NewLocalRef received unknown reference %#x", ref)
}

// NewGlobalRef creates a bounded object handle that survives native local-reference frames.
func (r *Guest) NewGlobalRef(ref uint64) (uint64, error) {
	if ref == 0 {
		return 0, nil
	}
	if r.deletedArrayRefs[ref] {
		return 0, fmt.Errorf("JNI NewGlobalRef received deleted array reference %#x", ref)
	}
	_, isFloatArray := r.arrays[ref]
	_, isByteArray := r.byteArrays[ref]
	_, isIntArray := r.intArrays[ref]
	_, isLongArray := r.longArrays[ref]
	_, isShortArray := r.shortArrays[ref]
	_, isDoubleArray := r.doubleArrays[ref]
	isArray := isFloatArray || isByteArray || isIntArray || isLongArray || isShortArray || isDoubleArray
	_, isObject := r.objectRefs[ref]
	_, isClass := r.classes[ref]
	if !isArray && !isObject && !isClass {
		return 0, fmt.Errorf("JNI NewGlobalRef received unknown reference %#x", ref)
	}
	if len(r.globalRefs) >= maxGuestGlobalRefs {
		return 0, fmt.Errorf("JNI global reference limit exceeded (%d)", maxGuestGlobalRefs)
	}
	global, err := r.newGlobalRefID()
	if err != nil {
		return 0, err
	}
	if values, isArray := r.arrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.arrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			r.objectRefs[global] = guestObjectRef{identity: ref, class: "[F"}
		}
	} else if values, isArray := r.byteArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.byteArrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			r.objectRefs[global] = guestObjectRef{identity: ref, class: "[B"}
		}
	} else if values, isArray := r.intArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.intArrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			r.objectRefs[global] = guestObjectRef{identity: ref, class: "[I"}
		}
	} else if values, isArray := r.longArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.longArrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			r.objectRefs[global] = guestObjectRef{identity: ref, class: "[J"}
		}
	} else if values, isArray := r.shortArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.shortArrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			return 0, fmt.Errorf("JNI NewGlobalRef found short array %#x without runtime class", ref)
		}
	} else if values, isArray := r.doubleArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
			r.arrayRoots[ref] = root
		}
		r.doubleArrays[global] = values
		r.arrayRoots[global] = root
		if object, ok := r.objectRefs[ref]; ok {
			r.objectRefs[global] = object
		} else {
			r.objectRefs[global] = guestObjectRef{identity: ref, class: "[D"}
		}
	} else if object, ok := r.objectRefs[ref]; ok {
		r.objectRefs[global] = object
	} else if class, ok := r.classes[ref]; ok {
		r.classes[global] = class
	}
	r.globalRefs[global] = true
	return global, nil
}

func (r *Guest) newGlobalRefID() (uint64, error) {
	if r.nextRef > ^uint64(0)-0x100 {
		return 0, fmt.Errorf("JNI reference handle space exhausted")
	}
	ref := r.nextRef
	r.nextRef += 0x100
	return ref, nil
}

// GetObjectClass returns the class handle for a live object. A jclass is itself an instance of
// java.lang.Class and therefore maps to the stable Class class handle.
func (r *Guest) GetObjectClass(ref uint64) (uint64, error) {
	if ref == 0 {
		return 0, fmt.Errorf("JNI GetObjectClass received null")
	}
	if object, ok := r.objectRefs[ref]; ok {
		return r.EnsureClassRef(object.class), nil
	}
	if _, ok := r.classes[ref]; ok {
		return r.EnsureClassRef("java/lang/Class"), nil
	}
	return 0, fmt.Errorf("JNI GetObjectClass received unknown reference %#x", ref)
}

// DeleteLocalRef invalidates a local object/class handle; interned jclass handles stay alive.
func (r *Guest) DeleteLocalRef(ref uint64) {
	if ref == 0 {
		return
	}
	if r.globalRefs[ref] {
		return
	}
	_, wasLocal := r.localRefLive[ref]
	delete(r.localRefLive, ref)
	if position, ok := r.localRefPositions[ref]; ok {
		refs := r.localRefFrames[position.frame]
		last := len(refs) - 1
		if position.index != last {
			moved := refs[last]
			refs[position.index] = moved
			r.localRefPositions[moved] = localRefPosition{frame: position.frame, index: position.index}
		}
		r.localRefFrames[position.frame] = refs[:last]
		delete(r.localRefPositions, ref)
	}
	if _, isArray := r.arrays[ref]; isArray {
		delete(r.objectRefs, ref)
		if wasLocal {
			delete(r.arrays, ref)
			delete(r.arrayRoots, ref)
			delete(r.arrayData, ref)
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	if _, isArray := r.byteArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		if wasLocal {
			delete(r.byteArrays, ref)
			delete(r.objectRefs, ref)
			delete(r.arrayRoots, ref)
			if ref != root {
				delete(r.arrayData, ref)
				return
			}
			ptr := r.arrayData[root]
			kept := false
			for alias, aliasRoot := range r.arrayRoots {
				if aliasRoot != root {
					continue
				}
				if r.globalRefs[alias] {
					r.arrayRoots[alias] = alias
					if ptr != 0 {
						r.arrayData[alias] = ptr
					}
					kept = true
					continue
				}
				delete(r.byteArrays, alias)
				delete(r.objectRefs, alias)
				delete(r.arrayRoots, alias)
				delete(r.arrayData, alias)
			}
			delete(r.arrayData, root)
			if ptr != 0 && !kept {
				r.release(ptr)
			}
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	if _, isArray := r.intArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		if wasLocal {
			delete(r.intArrays, ref)
			delete(r.objectRefs, ref)
			delete(r.arrayRoots, ref)
			if ref != root {
				delete(r.arrayData, ref)
				return
			}
			ptr := r.arrayData[root]
			kept := false
			for alias, aliasRoot := range r.arrayRoots {
				if aliasRoot != root {
					continue
				}
				if r.globalRefs[alias] {
					r.arrayRoots[alias] = alias
					if ptr != 0 {
						r.arrayData[alias] = ptr
					}
					kept = true
					continue
				}
				delete(r.intArrays, alias)
				delete(r.objectRefs, alias)
				delete(r.arrayRoots, alias)
				delete(r.arrayData, alias)
			}
			delete(r.arrayData, root)
			if ptr != 0 && !kept {
				r.release(ptr)
			}
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	if _, isArray := r.longArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		if wasLocal {
			delete(r.longArrays, ref)
			delete(r.objectRefs, ref)
			delete(r.arrayRoots, ref)
			if ref != root {
				delete(r.arrayData, ref)
				return
			}
			ptr := r.arrayData[root]
			kept := false
			for alias, aliasRoot := range r.arrayRoots {
				if aliasRoot != root {
					continue
				}
				if r.globalRefs[alias] {
					r.arrayRoots[alias] = alias
					if ptr != 0 {
						r.arrayData[alias] = ptr
					}
					kept = true
					continue
				}
				delete(r.longArrays, alias)
				delete(r.objectRefs, alias)
				delete(r.arrayRoots, alias)
				delete(r.arrayData, alias)
			}
			delete(r.arrayData, root)
			if ptr != 0 && !kept {
				r.release(ptr)
			}
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	if _, isArray := r.shortArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		if wasLocal {
			delete(r.shortArrays, ref)
			delete(r.objectRefs, ref)
			delete(r.arrayRoots, ref)
			if ref != root {
				delete(r.arrayData, ref)
				return
			}
			ptr := r.arrayData[root]
			kept := false
			for alias, aliasRoot := range r.arrayRoots {
				if aliasRoot != root {
					continue
				}
				if r.globalRefs[alias] {
					r.arrayRoots[alias] = alias
					if ptr != 0 {
						r.arrayData[alias] = ptr
					}
					kept = true
					continue
				}
				delete(r.shortArrays, alias)
				delete(r.objectRefs, alias)
				delete(r.arrayRoots, alias)
				delete(r.arrayData, alias)
			}
			delete(r.arrayData, root)
			if ptr != 0 && !kept {
				r.release(ptr)
			}
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	if _, isArray := r.doubleArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		if wasLocal {
			delete(r.doubleArrays, ref)
			delete(r.objectRefs, ref)
			delete(r.arrayRoots, ref)
			if ref != root {
				delete(r.arrayData, ref)
				return
			}
			ptr := r.arrayData[root]
			kept := false
			for alias, aliasRoot := range r.arrayRoots {
				if aliasRoot != root {
					continue
				}
				if r.globalRefs[alias] {
					r.arrayRoots[alias] = alias
					if ptr != 0 {
						r.arrayData[alias] = ptr
					}
					kept = true
					continue
				}
				delete(r.doubleArrays, alias)
				delete(r.objectRefs, alias)
				delete(r.arrayRoots, alias)
				delete(r.arrayData, alias)
			}
			delete(r.arrayData, root)
			if ptr != 0 && !kept {
				r.release(ptr)
			}
		} else {
			r.deletedArrayRefs[ref] = true
		}
		return
	}
	delete(r.objectRefs, ref)
	if class, ok := r.classes[ref]; ok && r.classRefs[class] != ref {
		delete(r.classes, ref)
	}
}

// DeleteGlobalRef releases a global alias while leaving its source local reference untouched.
func (r *Guest) DeleteGlobalRef(ref uint64) {
	if ref == 0 || !r.globalRefs[ref] {
		return
	}
	delete(r.globalRefs, ref)
	if _, isArray := r.arrays[ref]; isArray {
		if ptr := r.arrayData[ref]; ptr != 0 {
			r.release(ptr)
		}
		delete(r.arrays, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.objectRefs, ref)
		return
	}
	if _, isArray := r.byteArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		delete(r.byteArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		if ref == root {
			if ptr := r.arrayData[root]; ptr != 0 {
				r.release(ptr)
				delete(r.arrayData, root)
			}
		}
		return
	}
	if _, isArray := r.intArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		delete(r.intArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		if ref == root {
			if ptr := r.arrayData[root]; ptr != 0 {
				r.release(ptr)
				delete(r.arrayData, root)
			}
		}
		return
	}
	if _, isArray := r.longArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		delete(r.longArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		if ref == root {
			if ptr := r.arrayData[root]; ptr != 0 {
				r.release(ptr)
				delete(r.arrayData, root)
			}
		}
		return
	}
	if _, isArray := r.shortArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		delete(r.shortArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		if ref == root {
			if ptr := r.arrayData[root]; ptr != 0 {
				r.release(ptr)
				delete(r.arrayData, root)
			}
		}
		return
	}
	if _, isArray := r.doubleArrays[ref]; isArray {
		root := r.arrayRoots[ref]
		if root == 0 {
			root = ref
		}
		delete(r.doubleArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		if ref == root {
			if ptr := r.arrayData[root]; ptr != 0 {
				r.release(ptr)
				delete(r.arrayData, root)
			}
		}
		return
	}
	delete(r.objectRefs, ref)
	if class, ok := r.classes[ref]; ok && r.classRefs[class] != ref {
		delete(r.classes, ref)
	}
}

func (r *Guest) newLocalRefID() (uint64, error) {
	if len(r.localRefLive) >= maxGuestLocalRefs {
		return 0, fmt.Errorf("JNI local reference limit exceeded (%d)", maxGuestLocalRefs)
	}
	if r.nextRef > ^uint64(0)-0x100 {
		return 0, fmt.Errorf("JNI reference handle space exhausted")
	}
	ref := r.nextRef
	r.nextRef += 0x100
	if len(r.localRefFrames) == 0 {
		r.localRefFrames = [][]uint64{{}}
	}
	frame := len(r.localRefFrames) - 1
	r.localRefPositions[ref] = localRefPosition{frame: frame, index: len(r.localRefFrames[frame])}
	r.localRefFrames[frame] = append(r.localRefFrames[frame], ref)
	r.localRefLive[ref] = true
	return ref, nil
}

func (r *Guest) trackNewArrayRef(ref uint64) error {
	if ref == 0 {
		return nil
	}
	if len(r.localRefLive) >= maxGuestLocalRefs {
		r.deleteArrayStorage(ref)
		return fmt.Errorf("JNI local reference limit exceeded (%d)", maxGuestLocalRefs)
	}
	if _, exists := r.localRefLive[ref]; exists {
		r.deleteArrayStorage(ref)
		return fmt.Errorf("JNI array handle %#x is already a live local reference", ref)
	}
	if len(r.localRefFrames) == 0 {
		r.localRefFrames = [][]uint64{{}}
	}
	frame := len(r.localRefFrames) - 1
	r.localRefPositions[ref] = localRefPosition{frame: frame, index: len(r.localRefFrames[frame])}
	r.localRefFrames[frame] = append(r.localRefFrames[frame], ref)
	r.localRefLive[ref] = true
	return nil
}

func (r *Guest) deleteArrayStorage(ref uint64) {
	object := r.objectRefs[ref]
	switch object.class {
	case "[Z":
		r.DeleteBooleanArray(ref)
	case "[B":
		r.DeleteByteArray(ref)
	case "[C":
		r.DeleteCharArray(ref)
	case "[S":
		r.DeleteShortArray(ref)
	case "[I":
		r.DeleteIntArray(ref)
	case "[J":
		r.DeleteLongArray(ref)
	case "[F":
		r.DeleteFloatArray(ref)
	case "[D":
		r.DeleteDoubleArray(ref)
	}
}

func sameGuestIdentity(first, second any) bool {
	typeOf := reflect.TypeOf(first)
	return typeOf != nil && typeOf == reflect.TypeOf(second) && typeOf.Comparable() && first == second
}

// NewFloatArray creates a guest JNI float-array handle for a host-provided value slice.
func (r *Guest) NewFloatArray(values []float32) uint64 { return r.newFloatArray(values) }

// FloatArray returns a copy of a guest float array, or nil if the handle is not a float array.
func (r *Guest) FloatArray(ref uint64) []float32 { return append([]float32(nil), r.arrays[ref]...) }

// NewByteArray creates a bounded guest JNI byte-array handle for a host-provided value slice.
func (r *Guest) NewByteArray(values []byte) (uint64, error) {
	if len(values) > int(maxGuestJNIByteArraySize) {
		return 0, fmt.Errorf("JNI byte array length %d exceeds process limit %d", len(values), maxGuestJNIByteArraySize)
	}
	return r.newByteArray(values), nil
}

// PrimitiveByteArray returns a copy of a native-created JNI byte[] without materializing one Go
// interface value per byte, which keeps large APK assets proportional to their actual size.
func (r *Guest) PrimitiveByteArray(ref uint64) ([]byte, bool) {
	if ref == 0 || r.deletedArrayRefs[ref] || r.objectRefs[ref].class != "[B" {
		return nil, false
	}
	values, ok := r.byteArrays[ref]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), values...), true
}

// ByteArray returns a copy of a guest JNI byte array.
func (r *Guest) ByteArray(ref uint64) []byte { return append([]byte(nil), r.byteArrays[ref]...) }

// NewBooleanArray creates a bounded guest JNI boolean-array handle. Nonzero inputs normalize to JNI_TRUE.
func (r *Guest) NewBooleanArray(values []byte) (uint64, error) {
	if len(values) > int(probeHeapSize) {
		return 0, fmt.Errorf("JNI boolean array length %d exceeds guest limit %d", len(values), probeHeapSize)
	}
	return r.newBooleanArray(values), nil
}

// BooleanArray returns a copy of a guest JNI boolean array normalized to JNI_FALSE or JNI_TRUE.
func (r *Guest) BooleanArray(ref uint64) []byte {
	values := append([]byte(nil), r.byteArrays[ref]...)
	for i, value := range values {
		if value != 0 {
			values[i] = 1
		}
	}
	return values
}

// SetBooleanArray updates a boolean array and any pinned guest-memory copy, normalizing values.
func (r *Guest) SetBooleanArray(ref uint64, values []byte) error {
	object, ok := r.objectRefs[ref]
	if !ok || object.class != "[Z" {
		return fmt.Errorf("unknown guest JNI boolean-array reference %#x", ref)
	}
	normalized := append([]byte(nil), values...)
	for i, value := range normalized {
		if value != 0 {
			normalized[i] = 1
		}
	}
	return r.SetByteArray(ref, normalized)
}

// DeleteBooleanArray releases a local boolean-array handle and its pinned guest-memory buffer.
func (r *Guest) DeleteBooleanArray(ref uint64) {
	if object, ok := r.objectRefs[ref]; ok && object.class == "[Z" {
		r.DeleteByteArray(ref)
	}
}

// NewCharArray creates a bounded JNI char[] whose elements are unsigned UTF-16 code units.
func (r *Guest) NewCharArray(values []uint16) (uint64, error) {
	if uint64(len(values)) > probeHeapSize/2 {
		return 0, fmt.Errorf("JNI char array length %d exceeds guest limit", len(values))
	}
	return r.newCharArray(values), nil
}

// CharArray returns a copy of a guest JNI char[] as unsigned UTF-16 code units.
func (r *Guest) CharArray(ref uint64) []uint16 {
	if object := r.objectRefs[ref]; object.class != "[C" {
		return nil
	}
	return append([]uint16(nil), r.shortArrays[ref]...)
}

// SetCharArray updates all char[] aliases and any pinned guest-memory copy.
func (r *Guest) SetCharArray(ref uint64, values []uint16) error {
	return r.setShortStorageArray(ref, values, "[C", "char")
}

// DeleteCharArray releases a local JNI char[] handle and its pinned guest-memory buffer.
func (r *Guest) DeleteCharArray(ref uint64) { r.deleteShortStorageArray(ref, "[C") }

// NewShortArray creates a bounded JNI short[] while preserving signed Java values.
func (r *Guest) NewShortArray(values []int16) (uint64, error) {
	if uint64(len(values)) > probeHeapSize/2 {
		return 0, fmt.Errorf("JNI short array length %d exceeds guest limit", len(values))
	}
	raw := make([]uint16, len(values))
	for i, value := range values {
		raw[i] = uint16(value)
	}
	return r.newShortArray(raw), nil
}

// ShortArray returns a copy of a guest JNI short[] with Java's signed 16-bit interpretation.
func (r *Guest) ShortArray(ref uint64) []int16 {
	if object := r.objectRefs[ref]; object.class != "[S" {
		return nil
	}
	raw := r.shortArrays[ref]
	values := make([]int16, len(raw))
	for i, value := range raw {
		values[i] = int16(value)
	}
	return values
}

// SetShortArray updates all short[] aliases and any pinned guest-memory copy.
func (r *Guest) SetShortArray(ref uint64, values []int16) error {
	raw := make([]uint16, len(values))
	for i, value := range values {
		raw[i] = uint16(value)
	}
	return r.setShortStorageArray(ref, raw, "[S", "short")
}

// DeleteShortArray releases a local JNI short[] handle and its pinned guest-memory buffer.
func (r *Guest) DeleteShortArray(ref uint64) { r.deleteShortStorageArray(ref, "[S") }

// NewDoubleArray creates a bounded JNI double[] and copies the supplied values.
func (r *Guest) NewDoubleArray(values []float64) (uint64, error) {
	if uint64(len(values)) > probeHeapSize/8 {
		return 0, fmt.Errorf("JNI double array length %d exceeds guest limit", len(values))
	}
	return r.newDoubleArray(values), nil
}

// DoubleArray returns a copy of a guest JNI double[].
func (r *Guest) DoubleArray(ref uint64) []float64 {
	if object := r.objectRefs[ref]; object.class != "[D" {
		return nil
	}
	return append([]float64(nil), r.doubleArrays[ref]...)
}

// PrimitiveArray snapshots a JNI primitive array as Dalvik values and its exact descriptor.
// The interpreter uses it when a native method returns an array created inside the guest.
func (r *Guest) PrimitiveArray(ref uint64) (string, []any, bool) {
	if ref == 0 || r.deletedArrayRefs[ref] {
		return "", nil, false
	}
	object, ok := r.objectRefs[ref]
	if !ok {
		return "", nil, false
	}
	var values []any
	switch object.class {
	case "[Z":
		array, exists := r.byteArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			if value == 0 {
				values[i] = int32(0)
			} else {
				values[i] = int32(1)
			}
		}
	case "[B":
		array, exists := r.byteArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = int32(int8(value))
		}
	case "[C":
		array, exists := r.shortArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = int32(value)
		}
	case "[S":
		array, exists := r.shortArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = int32(int16(value))
		}
	case "[I":
		array, exists := r.intArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = value
		}
	case "[J":
		array, exists := r.longArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = value
		}
	case "[F":
		array, exists := r.arrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = value
		}
	case "[D":
		array, exists := r.doubleArrays[ref]
		if !exists {
			return "", nil, false
		}
		values = make([]any, len(array))
		for i, value := range array {
			values[i] = value
		}
	default:
		return "", nil, false
	}
	return object.class, values, true
}

// ObjectArray snapshots a JNI-created reference array using its runtime array descriptor.
func (r *Guest) ObjectArray(ref uint64) (string, []any, bool) {
	if ref == 0 {
		return "", nil, false
	}
	object, ok := r.objectRefs[ref]
	if !ok || (!strings.HasPrefix(object.class, "[L") && !strings.HasPrefix(object.class, "[[")) {
		return "", nil, false
	}
	array, ok := object.identity.(*guestObjectArray)
	if !ok || array == nil {
		return "", nil, false
	}
	return object.class, append([]any(nil), array.values...), true
}

// SetDoubleArray updates all aliases and any pinned guest-memory copy.
func (r *Guest) SetDoubleArray(ref uint64, values []float64) error {
	object, ok := r.objectRefs[ref]
	if !ok || object.class != "[D" {
		return fmt.Errorf("unknown guest JNI double-array reference %#x", ref)
	}
	if _, ok := r.doubleArrays[ref]; !ok {
		return fmt.Errorf("unknown guest JNI double-array reference %#x", ref)
	}
	if uint64(len(values)) > probeHeapSize/8 {
		return fmt.Errorf("JNI double array length %d exceeds guest limit", len(values))
	}
	copyValues := append([]float64(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.doubleArrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeDoubleArray(ptr, copyValues)
	}
	return nil
}

// DeleteDoubleArray releases a local JNI double[] handle and its pinned buffer.
func (r *Guest) DeleteDoubleArray(ref uint64) {
	if ref == 0 || r.globalRefs[ref] {
		return
	}
	object, hasObject := r.objectRefs[ref]
	if !hasObject || object.class != "[D" {
		return
	}
	if _, ok := r.doubleArrays[ref]; !ok {
		return
	}
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	if root != ref {
		delete(r.doubleArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.deletedArrayRefs, ref)
		return
	}
	ptr := r.arrayData[root]
	kept := false
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot != root {
			continue
		}
		if r.globalRefs[alias] {
			r.arrayRoots[alias] = alias
			if ptr != 0 {
				r.arrayData[alias] = ptr
			}
			kept = true
			continue
		}
		delete(r.doubleArrays, alias)
		delete(r.objectRefs, alias)
		delete(r.arrayRoots, alias)
		delete(r.arrayData, alias)
		delete(r.deletedArrayRefs, alias)
	}
	delete(r.doubleArrays, ref)
	delete(r.objectRefs, ref)
	delete(r.arrayRoots, ref)
	delete(r.arrayData, ref)
	delete(r.deletedArrayRefs, ref)
	if ptr != 0 && !kept {
		r.release(ptr)
	}
	r.freeRefs = append(r.freeRefs, ref)
}

func (r *Guest) setShortStorageArray(ref uint64, values []uint16, class, label string) error {
	object, ok := r.objectRefs[ref]
	if !ok || object.class != class {
		return fmt.Errorf("unknown guest JNI %s-array reference %#x", label, ref)
	}
	if _, ok := r.shortArrays[ref]; !ok {
		return fmt.Errorf("unknown guest JNI %s-array reference %#x", label, ref)
	}
	if uint64(len(values)) > probeHeapSize/2 {
		return fmt.Errorf("JNI %s array length %d exceeds guest limit", label, len(values))
	}
	copyValues := append([]uint16(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.shortArrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeShortArray(ptr, copyValues)
	}
	return nil
}

func (r *Guest) deleteShortStorageArray(ref uint64, class string) {
	if ref == 0 || r.globalRefs[ref] {
		return
	}
	object, hasObject := r.objectRefs[ref]
	if !hasObject || object.class != class {
		return
	}
	if _, ok := r.shortArrays[ref]; !ok {
		return
	}
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	if root != ref {
		delete(r.shortArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.deletedArrayRefs, ref)
		return
	}
	ptr := r.arrayData[root]
	kept := false
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot != root {
			continue
		}
		if r.globalRefs[alias] {
			r.arrayRoots[alias] = alias
			if ptr != 0 {
				r.arrayData[alias] = ptr
			}
			kept = true
			continue
		}
		delete(r.shortArrays, alias)
		delete(r.objectRefs, alias)
		delete(r.arrayRoots, alias)
		delete(r.arrayData, alias)
		delete(r.deletedArrayRefs, alias)
	}
	delete(r.shortArrays, ref)
	delete(r.objectRefs, ref)
	delete(r.arrayRoots, ref)
	delete(r.arrayData, ref)
	delete(r.deletedArrayRefs, ref)
	if ptr != 0 && !kept {
		r.release(ptr)
	}
	r.freeRefs = append(r.freeRefs, ref)
}

// NewIntArray creates a bounded guest JNI int-array handle for a host-provided value slice.
func (r *Guest) NewIntArray(values []int32) (uint64, error) {
	if uint64(len(values)) > probeHeapSize/4 {
		return 0, fmt.Errorf("JNI int array length %d exceeds guest limit", len(values))
	}
	return r.newIntArray(values), nil
}

// IntArray returns a copy of a guest JNI int array.
func (r *Guest) IntArray(ref uint64) []int32 { return append([]int32(nil), r.intArrays[ref]...) }

// SetIntArray updates an existing guest int-array handle and any pinned guest-memory copy.
func (r *Guest) SetIntArray(ref uint64, values []int32) error {
	if _, ok := r.intArrays[ref]; !ok {
		return fmt.Errorf("unknown guest JNI int-array reference %#x", ref)
	}
	if uint64(len(values)) > probeHeapSize/4 {
		return fmt.Errorf("JNI int array length %d exceeds guest limit", len(values))
	}
	copyValues := append([]int32(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.intArrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeIntArray(ptr, copyValues)
	}
	return nil
}

// DeleteIntArray releases the local array handle and its pinned guest-memory buffer.
func (r *Guest) DeleteIntArray(ref uint64) {
	if ref == 0 || r.globalRefs[ref] {
		return
	}
	if _, ok := r.intArrays[ref]; !ok {
		return
	}
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	if root != ref {
		delete(r.intArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.deletedArrayRefs, ref)
		return
	}
	ptr := r.arrayData[root]
	kept := false
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot != root {
			continue
		}
		if r.globalRefs[alias] {
			r.arrayRoots[alias] = alias
			if ptr != 0 {
				r.arrayData[alias] = ptr
			}
			kept = true
			continue
		}
		delete(r.intArrays, alias)
		delete(r.objectRefs, alias)
		delete(r.arrayRoots, alias)
		delete(r.arrayData, alias)
	}
	delete(r.intArrays, ref)
	delete(r.objectRefs, ref)
	delete(r.arrayRoots, ref)
	delete(r.arrayData, ref)
	delete(r.deletedArrayRefs, ref)
	if ptr != 0 && !kept {
		r.release(ptr)
	}
	r.freeRefs = append(r.freeRefs, ref)
}

// NewLongArray creates a bounded guest JNI long-array handle for a host-provided slice.
func (r *Guest) NewLongArray(values []int64) (uint64, error) {
	if uint64(len(values)) > probeHeapSize/8 {
		return 0, fmt.Errorf("JNI long array length %d exceeds guest limit", len(values))
	}
	return r.newLongArray(values), nil
}

// LongArray returns a copy of a guest JNI long array.
func (r *Guest) LongArray(ref uint64) []int64 { return append([]int64(nil), r.longArrays[ref]...) }

// SetLongArray updates an existing guest long-array handle and any pinned guest-memory copy.
func (r *Guest) SetLongArray(ref uint64, values []int64) error {
	if _, ok := r.longArrays[ref]; !ok {
		return fmt.Errorf("unknown guest JNI long-array reference %#x", ref)
	}
	if uint64(len(values)) > probeHeapSize/8 {
		return fmt.Errorf("JNI long array length %d exceeds guest limit", len(values))
	}
	copyValues := append([]int64(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.longArrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeLongArray(ptr, copyValues)
	}
	return nil
}

// DeleteLongArray releases the local array handle and its pinned guest-memory buffer.
func (r *Guest) DeleteLongArray(ref uint64) {
	if ref == 0 || r.globalRefs[ref] {
		return
	}
	if _, ok := r.longArrays[ref]; !ok {
		return
	}
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	if root != ref {
		delete(r.longArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.deletedArrayRefs, ref)
		return
	}
	ptr := r.arrayData[root]
	kept := false
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot != root {
			continue
		}
		if r.globalRefs[alias] {
			r.arrayRoots[alias] = alias
			if ptr != 0 {
				r.arrayData[alias] = ptr
			}
			kept = true
			continue
		}
		delete(r.longArrays, alias)
		delete(r.objectRefs, alias)
		delete(r.arrayRoots, alias)
		delete(r.arrayData, alias)
	}
	delete(r.longArrays, ref)
	delete(r.objectRefs, ref)
	delete(r.arrayRoots, ref)
	delete(r.arrayData, ref)
	delete(r.deletedArrayRefs, ref)
	if ptr != 0 && !kept {
		r.release(ptr)
	}
	r.freeRefs = append(r.freeRefs, ref)
}

// SetByteArray updates all aliases and any pinned guest-memory copy.
func (r *Guest) SetByteArray(ref uint64, values []byte) error {
	if _, ok := r.byteArrays[ref]; !ok {
		return fmt.Errorf("unknown guest JNI byte-array reference %#x", ref)
	}
	if len(values) > int(maxGuestJNIByteArraySize) {
		return fmt.Errorf("JNI byte array length %d exceeds process limit %d", len(values), maxGuestJNIByteArraySize)
	}
	copyValues := append([]byte(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.byteArrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeByteArray(ptr, copyValues)
	}
	return nil
}

// DeleteByteArray releases the input handle and any pinned guest-memory buffer.
func (r *Guest) DeleteByteArray(ref uint64) {
	if ref == 0 || r.globalRefs[ref] {
		return
	}
	if _, ok := r.byteArrays[ref]; !ok {
		return
	}
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	if root != ref {
		delete(r.byteArrays, ref)
		delete(r.objectRefs, ref)
		delete(r.arrayRoots, ref)
		delete(r.arrayData, ref)
		delete(r.deletedArrayRefs, ref)
		return
	}
	ptr := r.arrayData[root]
	kept := false
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot != root {
			continue
		}
		if r.globalRefs[alias] {
			r.arrayRoots[alias] = alias
			if ptr != 0 {
				r.arrayData[alias] = ptr
			}
			kept = true
			continue
		}
		delete(r.byteArrays, alias)
		delete(r.objectRefs, alias)
		delete(r.arrayRoots, alias)
		delete(r.arrayData, alias)
	}
	delete(r.byteArrays, ref)
	delete(r.objectRefs, ref)
	delete(r.arrayRoots, ref)
	delete(r.arrayData, ref)
	delete(r.deletedArrayRefs, ref)
	if ptr != 0 && !kept {
		r.release(ptr)
	}
	r.freeRefs = append(r.freeRefs, ref)
}

// SetFloatArray updates an existing guest float-array handle and its pinned guest-memory copy.
func (r *Guest) SetFloatArray(ref uint64, values []float32) error {
	if _, ok := r.arrays[ref]; !ok {
		return fmt.Errorf("unknown guest float-array reference %#x", ref)
	}
	copyValues := append([]float32(nil), values...)
	root := r.arrayRoots[ref]
	if root == 0 {
		root = ref
	}
	for alias, aliasRoot := range r.arrayRoots {
		if aliasRoot == root {
			r.arrays[alias] = copyValues
		}
	}
	if ptr := r.arrayData[root]; ptr != 0 {
		return r.writeFloatArray(ptr, copyValues)
	}
	return nil
}

// JavaVMHandle is the guest pointer passed to JNI_OnLoad.
func (r *Guest) JavaVMHandle() uint64 { return probeVM }

// JNIEnvHandle is the guest pointer supplied to registered native methods.
func (r *Guest) JNIEnvHandle() uint64 { return probeJNIEnv }

// InstructionCount reports how many guest instructions the most recent Call executed.
func (r *Guest) InstructionCount() uint64 { return r.cpu.Steps }
