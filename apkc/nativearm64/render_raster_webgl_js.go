//go:build js && wasm

package nativearm64

import (
	"fmt"
	"strings"
	"syscall/js"
)

func (b *webGL2Backend) RasterState(name string, x [4]uint32, f [4]float32) error {
	n := strings.ToLower(name[2:3]) + name[3:]
	switch name {
	case "glBlendEquation", "glCullFace", "glDepthFunc", "glFrontFace", "glStencilMask":
		return b.invoke(n, x[0])
	case "glBlendFunc":
		return b.invoke(n, x[0], x[1])
	case "glBlendFuncSeparate":
		return b.invoke(n, x[0], x[1], x[2], x[3])
	case "glBlendColor":
		return b.invoke(n, f[0], f[1], f[2], f[3])
	case "glClearDepthf":
		return b.invoke("clearDepth", f[0])
	case "glClearStencil":
		return b.invoke(n, int32(x[0]))
	case "glColorMask":
		return b.invoke(n, uint8(x[0]) != 0, uint8(x[1]) != 0, uint8(x[2]) != 0, uint8(x[3]) != 0)
	case "glDepthMask":
		return b.invoke(n, uint8(x[0]) != 0)
	case "glStencilFunc":
		return b.invoke(n, x[0], int32(x[1]), x[2])
	case "glStencilOp":
		return b.invoke(n, x[0], x[1], x[2])
	case "glTexParameterf":
		return b.invoke(n, x[0], x[1], f[0])
	}
	return fmt.Errorf("unknown raster state %s", name)
}
func (b *webGL2Backend) ClearFloatBuffer(buffer uint32, drawbuffer int32, values []float32) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebGL2 clear buffer: %v", p)
		}
	}()
	a := js.Global().Get("Float32Array").New(len(values))
	for i, v := range values {
		a.SetIndex(i, v)
	}
	return b.invoke("clearBufferfv", buffer, drawbuffer, a)
}
