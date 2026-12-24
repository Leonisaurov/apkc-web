package nativearm64

// SetWorkingDirectoryFilesystem connects guest chdir to the same virtual namespace
// used by process syscalls. It never changes the host process working directory.
// It does not mount generic JNI file descriptors or change their ownership.
func (r *Guest) SetWorkingDirectoryFilesystem(filesystem VirtualFileSystem) {
	r.workingDirectoryFS = filesystem
}

func (r *Guest) guestChdir(c *CPU) error {
	// Reuse the existing process path and errno handling. The libc ABI returns
	// -1 and sets thread-local errno, while the kernel ABI returns -errno.
	previous := c.X[8]
	c.X[8] = linuxSysChdir
	_, err := handleProcessSyscallWithFilesystem(c, &r.guestProcessState, r.workingDirectoryFS, "/")
	c.X[8] = previous
	if err != nil {
		return err
	}
	if int64(c.X[0]) < 0 {
		return r.failGuestSyscall(c, uint32(-int64(c.X[0])))
	}
	return nil
}
