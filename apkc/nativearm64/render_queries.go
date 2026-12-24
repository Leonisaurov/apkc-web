package nativearm64

import (
	"encoding/binary"
	"fmt"
)

type queryRenderBackend interface {
	CreateQuery() (uint32, error)
	DeleteQuery(uint32) error
}

func renderQueryImport(name string) bool { return name == "glGenQueries" || name == "glDeleteQueries" }
func (d *RenderDevice) callQuery(c *CPU, name string) error {
	b, ok := d.backend.(queryRenderBackend)
	if !ok {
		return fmt.Errorf("query object backend unavailable")
	}
	count := int32(c.X[0])
	if count < 0 || count > maxGeometryObjects {
		return fmt.Errorf("invalid query object count")
	}
	if count == 0 {
		return nil
	}
	data := make([]byte, int(count)*4)
	if name == "glDeleteQueries" {
		if e := c.Memory.Read(c.X[1], data); e != nil {
			return e
		}
		for i := int32(0); i < count; i++ {
			if e := b.DeleteQuery(binary.LittleEndian.Uint32(data[int(i)*4:])); e != nil {
				return e
			}
		}
		return nil
	}
	ids := make([]uint32, 0, count)
	complete := false
	defer func() {
		if !complete {
			for _, id := range ids {
				_ = b.DeleteQuery(id)
			}
		}
	}()
	for i := int32(0); i < count; i++ {
		id, e := b.CreateQuery()
		if e != nil {
			return e
		}
		if id == 0 {
			return fmt.Errorf("zero query object name")
		}
		ids = append(ids, id)
		binary.LittleEndian.PutUint32(data[int(i)*4:], id)
	}
	if e := c.Memory.Write(c.X[1], data); e != nil {
		return e
	}
	complete = true
	return nil
}
