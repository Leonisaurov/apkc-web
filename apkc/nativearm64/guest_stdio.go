package nativearm64

import (
	"fmt"
	"io"
)

// Standard streams use the same bounded process output storage as the guest
// write syscall. FILE pointers are opaque guest tokens, never host pointers.
func guestStdioImport(name string) bool {
	switch name {
	case "fwrite", "fputs", "fputc", "fflush", "ferror", "clearerr", "fileno":
		return true
	}
	return false
}

func (r *Guest) stdioFD(token uint64) (int, bool) {
	if token < probePlatformFileBase || token > probePlatformFileBase+0x200 || (token-probePlatformFileBase)%0x100 != 0 {
		return 0, false
	}
	fd := int((token - probePlatformFileBase) / 0x100)
	_, open := r.fileDescriptors[fd]
	return fd, open && processFDOpen(&r.guestProcessState, uint64(fd))
}

func (r *Guest) stdioFailure(c *CPU, fd int, errno uint32, result uint64) error {
	if fd >= 0 && fd < 3 {
		r.stdioErrors[fd] = true
	}
	if err := r.failGuestSyscall(c, errno); err != nil {
		return err
	}
	c.X[0] = result
	return nil
}

func (r *Guest) callStdioImport(c *CPU, name string) error {
	const eof = uint64(0xffffffff)
	x0, x1, x2, x3 := c.X[0], c.X[1], c.X[2], c.X[3]
	token := x0
	switch name {
	case "fwrite":
		if x1 == 0 || x2 == 0 {
			c.X[0] = 0
			return nil
		}
		token = x3
	case "fputs", "fputc":
		token = x1
	case "fflush":
		// These streams are unbuffered; no pending bytes are discarded.
		if token == 0 {
			c.X[0] = 0
			return nil
		}
	}
	fd, ok := r.stdioFD(token)
	if !ok {
		result := eof
		if name == "fwrite" {
			result = 0
		}
		return r.stdioFailure(c, -1, 9, result)
	}
	switch name {
	case "fileno":
		c.X[0] = uint64(fd)
		return nil
	case "ferror":
		c.X[0] = 0
		if r.stdioErrors[fd] {
			c.X[0] = 1
		}
		return nil
	case "clearerr":
		r.stdioErrors[fd] = false
		c.X[0] = 0
		return nil
	case "fflush":
		c.X[0] = 0
		return nil
	}
	failResult := eof
	if name == "fwrite" {
		failResult = 0
	}
	if fd == 0 {
		return r.stdioFailure(c, fd, 9, failResult)
	}
	var data []byte
	switch name {
	case "fwrite":
		if x1 > processMaxWriteBytes || x2 > processMaxWriteBytes/x1 {
			return r.stdioFailure(c, fd, 22, 0)
		}
		data = make([]byte, int(x1*x2))
		if err := c.Memory.Read(x0, data); err != nil {
			return r.stdioFailure(c, fd, 14, 0)
		}
	case "fputs":
		s, err := readCStringLimit(c.Memory, x0, processMaxWriteBytes)
		if err != nil {
			return r.stdioFailure(c, fd, 14, eof)
		}
		data = []byte(s)
	case "fputc":
		data = []byte{byte(x0)}
	}
	n := processWriteBytes(&r.guestProcessState, r.workingDirectoryFS, uint64(fd), data)
	if int64(n) < 0 {
		return r.stdioFailure(c, fd, uint32(-int64(n)), failResult)
	}
	if n < uint64(len(data)) {
		if name == "fwrite" {
			failResult = n / x1
		}
		return r.stdioFailure(c, fd, 28, failResult)
	}
	switch name {
	case "fwrite":
		c.X[0] = x2
	case "fputc":
		c.X[0] = uint64(data[0])
	default:
		c.X[0] = 0
	}
	return nil
}

// Only called through opted-in JNI diagnostics. Quote guest bytes, report the
// cumulative length, and bound each record even if a large write took place.
func (r *Guest) observeGuestStdio(w io.Writer) {
	for i, b := range [][]byte{r.guestProcessState.Stdout, r.guestProcessState.Stderr} {
		old := r.stdioObserved[i]
		if old > len(b) {
			old = 0
		}
		r.stdioObserved[i] = len(b)
		if len(b) == old {
			continue
		}
		start := max(old, len(b)-1024)
		fmt.Fprintf(w, "JNI-STDIO fd=%d total=%d new=%d omitted=%d bytes=%q\n", i+1, len(b), len(b)-old, start-old, string(b[start:]))
	}
}
