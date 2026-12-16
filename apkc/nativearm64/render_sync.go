package nativearm64

import "fmt"

const maxGuestSyncWaitNS uint64 = 100_000_000 // bounded 100 ms, including observed Godot wait.
const syncAlreadySignaled uint32 = 0x911a
const syncTimeoutExpired uint32 = 0x911b
const syncConditionSatisfied uint32 = 0x911c
const syncWaitFailed uint32 = 0x911d

type syncRenderBackend interface {
	FenceSync(condition, flags uint32) (uint32, error)
	DeleteSync(uint32) error
	ClientWaitSync(id, flags uint32, timeout uint64) (uint32, error)
	SyncParameter(id, pname uint32) (int32, error)
	Finish() error
}

func renderSyncImport(n string) bool {
	switch n {
	case "glFenceSync", "glDeleteSync", "glClientWaitSync", "glGetSynciv", "glFinish":
		return true
	}
	return false
}
func (d *RenderDevice) callSync(c *CPU, n string) error {
	b, ok := d.backend.(syncRenderBackend)
	if !ok {
		return fmt.Errorf("sync object backend unavailable")
	}
	if n == "glFinish" {
		return b.Finish()
	}
	if n == "glFenceSync" {
		if uint32(c.X[0]) != 0x9117 || uint32(c.X[1]) != 0 {
			return fmt.Errorf("invalid sync condition or flags")
		}
		id, e := b.FenceSync(uint32(c.X[0]), uint32(c.X[1]))
		c.X[0] = uint64(id)
		return e
	}
	if c.X[0] > 0xffffffff {
		return fmt.Errorf("invalid sync handle")
	}
	id := uint32(c.X[0])
	switch n {
	case "glDeleteSync":
		if id == 0 {
			return nil
		}
		return b.DeleteSync(id)
	case "glClientWaitSync":
		if c.X[2] > maxGuestSyncWaitNS || uint32(c.X[1])&^uint32(1) != 0 {
			return fmt.Errorf("unsupported sync timeout or flags")
		}
		v, e := b.ClientWaitSync(id, uint32(c.X[1]), c.X[2])
		c.X[0] = uint64(v)
		return e
	case "glGetSynciv":
		size := int32(c.X[2])
		if size < 0 {
			return fmt.Errorf("negative sync parameter buffer size")
		}
		p := uint32(c.X[1])
		switch p {
		case 0x9112, 0x9113, 0x9114, 0x9115:
		default:
			return fmt.Errorf("unsupported sync parameter %#x", p)
		}
		v, e := b.SyncParameter(id, p)
		if e != nil {
			return e
		}
		length := uint64(0)
		if size > 0 {
			if e = c.Memory.WriteUint(c.X[4], 4, uint64(uint32(v))); e != nil {
				return e
			}
			length = 1
		}
		if c.X[3] != 0 {
			return c.Memory.WriteUint(c.X[3], 4, length)
		}
		return nil
	}
	return fmt.Errorf("unsupported sync call %s", n)
}
