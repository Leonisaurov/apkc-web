//go:build js && wasm

package nativearm64

import (
	"fmt"
	"syscall/js"
	"time"
)

func (b *webGL2Backend) FenceSync(condition, flags uint32) (uint32, error) {
	if len(b.objects) >= maxGeometryObjects || b.nextObject == ^uint32(0) {
		return 0, fmt.Errorf("WebGL2 object limit")
	}
	v, e := b.result("fenceSync", condition, flags)
	if e != nil {
		return 0, e
	}
	if v.IsNull() || v.IsUndefined() {
		return 0, fmt.Errorf("WebGL2 fence creation failed")
	}
	if b.objects == nil {
		b.objects = map[uint32]webGLObject{}
	}
	b.nextObject++
	b.objects[b.nextObject] = webGLObject{"Sync", v}
	return b.nextObject, nil
}
func (b *webGL2Backend) DeleteSync(id uint32) error { return b.deleteObject("Sync", id) }
func (b *webGL2Backend) SyncParameter(id, pname uint32) (int32, error) {
	v, e := b.object("Sync", id, false)
	if e != nil {
		return 0, e
	}
	v, e = b.result("getSyncParameter", v, pname)
	if e != nil {
		return 0, e
	}
	return int32(v.Int()), nil
}
func (b *webGL2Backend) Finish() error { return b.invoke("finish") }
func (b *webGL2Backend) ClientWaitSync(id, flags uint32, timeout uint64) (uint32, error) {
	v, e := b.object("Sync", id, false)
	if e != nil {
		return syncWaitFailed, e
	}
	if timeout > maxGuestSyncWaitNS {
		return syncWaitFailed, fmt.Errorf("sync timeout exceeds bridge limit")
	}
	limit, e := b.result("getParameter", 0x9247)
	if e != nil {
		return syncWaitFailed, e
	}
	if limit.Type() != js.TypeNumber || limit.Float() < 0 {
		return syncWaitFailed, fmt.Errorf("invalid WebGL2 wait limit")
	}
	poll := func(f uint32, ns uint64) (uint32, error) {
		r, e := b.result("clientWaitSync", v, f, float64(ns))
		if e != nil {
			return syncWaitFailed, e
		}
		return uint32(r.Int()), nil
	}
	// Browser APIs may have a zero maximum synchronous wait and may not expose
	// a signaled fence until control returns to the event loop. The Go WASM
	// execution path runs in a goroutine; Sleep yields to that loop. Each poll
	// reads actual WebGL2 state. Never invent a signaled result or busy-spin.
	if float64(timeout) <= limit.Float() {
		return poll(flags, timeout)
	}
	deadline := time.Now().Add(time.Duration(timeout))
	waited := false
	for {
		status, e := poll(flags, 0)
		if e != nil {
			return status, e
		}
		if status != syncTimeoutExpired {
			if waited && status == syncAlreadySignaled {
				status = syncConditionSatisfied
			}
			return status, nil
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return status, nil
		}
		waited = true
		flags = 0 // issue flush only for the initial poll.
		if remaining > time.Millisecond {
			remaining = time.Millisecond
		}
		time.Sleep(remaining)
	}
}
