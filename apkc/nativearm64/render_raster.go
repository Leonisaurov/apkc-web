package nativearm64

import (
	"encoding/binary"
	"fmt"
	"math"
)

// These raster-state operations belong to the actual GLES import inventory
// of Godot. Both adapters apply them to the current real context.
type rasterStateBackend interface {
	RasterState(name string, x [4]uint32, f [4]float32) error
	ClearFloatBuffer(buffer uint32, drawbuffer int32, values []float32) error
}

func renderRasterImport(name string) bool {
	switch name {
	case "glBlendColor", "glBlendEquation", "glBlendFunc", "glBlendFuncSeparate",
		"glClearDepthf", "glClearStencil", "glColorMask", "glCullFace", "glDepthFunc", "glDepthMask", "glFrontFace",
		"glStencilFunc", "glStencilMask", "glStencilOp", "glTexParameterf", "glClearBufferfv":
		return true
	}
	return false
}
func (d *RenderDevice) callRaster(c *CPU, name string) error {
	b, ok := d.backend.(rasterStateBackend)
	if !ok {
		return fmt.Errorf("raster state backend unavailable")
	}
	var x [4]uint32
	var f [4]float32
	for i := range x {
		x[i] = uint32(c.X[i])
		f[i] = math.Float32frombits(binary.LittleEndian.Uint32(c.V[i][:4]))
	}
	if name != "glClearBufferfv" {
		return b.RasterState(name, x, f)
	}
	n := 0
	switch x[0] {
	case 0x1800:
		n = 4 // GL_COLOR
	case 0x1801:
		n = 1 // GL_DEPTH
	default:
		return fmt.Errorf("unsupported floating clear buffer %#x", x[0])
	}
	var raw [16]byte
	if c.X[2] == 0 {
		return fmt.Errorf("null clear buffer value pointer")
	}
	if err := c.Memory.Read(c.X[2], raw[:4*n]); err != nil {
		return err
	}
	for i := 0; i < n; i++ {
		f[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	if err := b.ClearFloatBuffer(x[0], int32(x[1]), f[:n]); err != nil {
		return err
	}
	if x[0] == 0x1800 {
		d.markWindowDraw()
	}
	return nil
}
