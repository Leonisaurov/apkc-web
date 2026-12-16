package nativearm64

import (
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"strings"
)

// JNIAssetAccess exposes only bytes from the current guest's APK. It must not
// resolve guest names against the host filesystem or another application's APK.
// Implementations must enforce the supplied limit before allocating the bytes.
type JNIAssetAccess interface {
	ReadJNIAsset(manager any, name string, limit uint64) ([]byte, error)
}

const (
	assetHandleBase  = uint64(0x2c000000)
	maxAssetManagers = 64
	maxOpenAssets    = 128
	maxAssetBytes    = uint64(32 << 20)
	maxAssetTotal    = uint64(64 << 20)
)

type guestAsset struct {
	name   string
	data   []byte
	pos    uint64
	buffer uint64
}
type guestAssets struct {
	managers                                        map[uint64]any
	open                                            map[uint64]*guestAsset
	bytes                                           uint64
	next                                            uint64
	opened, closed, openedBytes                     uint64
	readCalls, readBytes, bufferCopies, bufferBytes uint64
	lastOpened, lastAccess                          string
	lastPos, lastLength                             uint64
}

func (a *guestAssets) handle() (uint64, error) {
	if a.next == 0 {
		a.next = assetHandleBase
	}
	if a.next >= assetHandleBase+(1<<24) {
		return 0, fmt.Errorf("guest asset handle space exhausted")
	}
	h := a.next
	a.next += 8
	return h, nil
}
func guestAssetImport(name string) bool {
	switch name {
	case "AAssetManager_fromJava", "AAssetManager_open", "AAsset_close", "AAsset_read", "AAsset_seek", "AAsset_seek64", "AAsset_getLength", "AAsset_getLength64", "AAsset_getRemainingLength", "AAsset_getRemainingLength64", "AAsset_getBuffer", "AAsset_isAllocated":
		return true
	}
	return false
}
func validAssetName(name string) bool {
	return name != "" && len(name) <= 4096 && name != "." && name != ".." && !strings.HasPrefix(name, "/") && !strings.HasPrefix(name, "../") && !strings.ContainsAny(name, "\\\x00") && path.Clean(name) == name
}
func (r *Guest) callAssetImport(c *CPU, name string) error {
	a := &r.assets
	x0, x1, x2 := c.X[0], c.X[1], c.X[2]
	fail := func() error { c.X[0] = math.MaxUint64; return nil }
	switch name {
	case "AAssetManager_fromJava":
		c.X[0] = 0
		if x0 != probeJNIEnv {
			return fmt.Errorf("AAssetManager_fromJava invalid JNIEnv %#x", x0)
		}
		if x1 == 0 {
			return nil
		}
		obj, ok := r.objectRefs[x1]
		if !ok || jniObjectReferenceDescriptor(obj.class) != "Landroid/content/res/AssetManager;" {
			return fmt.Errorf("AAssetManager_fromJava invalid AssetManager reference %#x", x1)
		}
		if _, ok := r.staticFields.(JNIAssetAccess); !ok {
			return fmt.Errorf("AAssetManager_fromJava has no APK asset provider")
		}
		for handle, identity := range a.managers {
			if sameGuestIdentity(identity, obj.identity) {
				c.X[0] = handle
				return nil
			}
		}
		if len(a.managers) >= maxAssetManagers {
			return fmt.Errorf("guest AssetManager limit reached")
		}
		h, e := a.handle()
		if e != nil {
			return e
		}
		if a.managers == nil {
			a.managers = map[uint64]any{}
		}
		a.managers[h] = obj.identity
		c.X[0] = h
		return nil
	case "AAssetManager_open":
		c.X[0] = 0
		manager, ok := a.managers[x0]
		if !ok {
			return fmt.Errorf("AAssetManager_open invalid manager %#x", x0)
		}
		if x2 > 3 {
			return nil
		}
		p, e := readCStringLimit(c.Memory, x1, 4097)
		if e != nil {
			return e
		}
		if !validAssetName(p) {
			return nil
		}
		if len(a.open) >= maxOpenAssets || a.bytes >= maxAssetTotal {
			return nil
		}
		limit := minU64(maxAssetBytes, maxAssetTotal-a.bytes)
		provider, ok := r.staticFields.(JNIAssetAccess)
		if !ok {
			return fmt.Errorf("AAssetManager_open has no APK provider")
		}
		data, e := provider.ReadJNIAsset(manager, p, limit)
		if e != nil {
			if e == fs.ErrNotExist || e == fs.ErrInvalid {
				return nil
			}
			return fmt.Errorf("APK asset %q: %w", p, e)
		}
		if uint64(len(data)) > limit {
			return fmt.Errorf("asset provider exceeded guest byte budget")
		}
		h, e := a.handle()
		if e != nil {
			return e
		}
		if a.open == nil {
			a.open = map[uint64]*guestAsset{}
		}
		a.open[h] = &guestAsset{name: p, data: data}
		a.opened++
		a.openedBytes += uint64(len(data))
		a.lastOpened = p
		a.noteAssetAccess(a.open[h])
		a.bytes += uint64(len(data))
		c.X[0] = h
		return nil
	}
	asset, ok := a.open[x0]
	if !ok {
		return fmt.Errorf("%s invalid/closed asset %#x", name, x0)
	}
	length := uint64(len(asset.data))
	switch name {
	case "AAsset_close":
		if asset.buffer != 0 {
			r.release(asset.buffer)
		}
		a.bytes -= length
		delete(a.open, x0)
		a.closed++
		a.noteAssetAccess(asset)
		c.X[0] = 0
	case "AAsset_read":
		n := minU64(x2, length-asset.pos)
		if n > maxGuestMemoryOperation {
			return fail()
		}
		if n != 0 {
			if e := c.Memory.Write(x1, asset.data[asset.pos:asset.pos+n]); e != nil {
				return e
			}
			asset.pos += n
		}
		a.readCalls++
		a.readBytes += n
		a.noteAssetAccess(asset)
		c.X[0] = n
	case "AAsset_seek", "AAsset_seek64":
		base := int64(0)
		switch uint32(x2) {
		case 0:
		case 1:
			base = int64(asset.pos)
		case 2:
			base = int64(length)
		default:
			return fail()
		}
		offset := int64(x1)
		// Bound within the asset rather than performing unchecked signed addition.
		if offset < -base || offset > int64(length)-base {
			return fail()
		}
		asset.pos = uint64(base + offset)
		a.noteAssetAccess(asset)
		c.X[0] = asset.pos
	case "AAsset_getLength", "AAsset_getLength64":
		c.X[0] = length
	case "AAsset_getRemainingLength", "AAsset_getRemainingLength64":
		c.X[0] = length - asset.pos
	case "AAsset_getBuffer":
		if asset.buffer == 0 {
			p, e := r.allocate(max(length, 1))
			if e != nil {
				c.X[0] = 0
				return nil
			}
			if length != 0 {
				if e := r.memory.Write(p, asset.data); e != nil {
					r.release(p)
					return e
				}
			}
			asset.buffer = p
			a.bufferCopies++
			a.bufferBytes += length
		}
		a.noteAssetAccess(asset)
		c.X[0] = asset.buffer
	case "AAsset_isAllocated":
		c.X[0] = 1 // this implementation buffers the APK entry in allocated memory
	default:
		return fmt.Errorf("unimplemented asset import %q", name)
	}
	return nil
}

// Counters describe actual successful provider reads and guest transfers.
// They do not infer that a resource is decoded or that a frame was rendered.
func (a *guestAssets) noteAssetAccess(asset *guestAsset) {
	a.lastAccess, a.lastPos, a.lastLength = asset.name, asset.pos, uint64(len(asset.data))
}

func clipAssetDiagnosticName(s string) string {
	if len(s) > 256 {
		return s[:256] + "..."
	}
	return s
}

func (r *Guest) writeAssetDiagnostics(w io.Writer) {
	a := &r.assets
	fmt.Fprintf(w, "JNI-ASSET opens=%d closes=%d active=%d active_bytes=%d opened_bytes=%d reads=%d read_bytes=%d buffer_copies=%d buffer_bytes=%d last_opened=%q last_access=%q pos=%d length=%d\n",
		a.opened, a.closed, len(a.open), a.bytes, a.openedBytes, a.readCalls, a.readBytes, a.bufferCopies, a.bufferBytes, clipAssetDiagnosticName(a.lastOpened), clipAssetDiagnosticName(a.lastAccess), a.lastPos, a.lastLength)
}

func containsGuestDependency(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
