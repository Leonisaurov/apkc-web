package nativearm64

const linuxODupCloseOnExec = uint64(0x80000)

// processResolveFD returns either a standard stream number or the open-file description behind a
// descriptor. Aliases retain the target description even after the original descriptor is closed.
func processResolveFD(result *ProcessResult, fd uint64) (standard uint64, file *processGuestFile, ok bool) {
	fd = uint64(uint32(fd))
	if result == nil || result.closedFDs[fd] {
		return 0, nil, false
	}
	if target, exists := result.fdAliases[fd]; exists {
		return target, nil, true
	}
	if target, exists := result.fdAliasFiles[fd]; exists {
		return ^uint64(0), target, target != nil
	}
	if fd <= 2 {
		return fd, nil, true
	}
	if result.openFiles != nil && result.openFiles[fd] != nil {
		return ^uint64(0), result.openFiles[fd], true
	}
	return 0, nil, false
}

func processFDOpen(result *ProcessResult, fd uint64) bool {
	_, _, ok := processResolveFD(result, fd)
	return ok
}

func processDup(result *ProcessResult, oldFD uint64) uint64 {
	standard, file, ok := processResolveFD(result, oldFD)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	for target := uint64(0); target < 3+processMaxOpenFiles; target++ {
		if !processFDOpen(result, target) {
			return processDupTo(result, standard, file, target, false)
		}
	}
	return ^uint64(24) // -EMFILE
}

func processDup3(result *ProcessResult, oldFD, newFD, flags uint64) uint64 {
	oldFD, newFD = uint64(uint32(oldFD)), uint64(uint32(newFD))
	if flags & ^linuxODupCloseOnExec != 0 || oldFD == newFD {
		return ^uint64(21) // -EINVAL
	}
	if newFD >= 3+processMaxOpenFiles {
		return ^uint64(9) // -EBADF: target exceeds the bounded descriptor table.
	}
	standard, file, ok := processResolveFD(result, oldFD)
	if !ok {
		return ^uint64(8) // -EBADF
	}
	return processDupTo(result, standard, file, newFD, flags&linuxODupCloseOnExec != 0)
}

func processDupTo(result *ProcessResult, standard uint64, file *processGuestFile, target uint64, closeOnExec bool) uint64 {
	if result == nil || target >= 3+processMaxOpenFiles {
		return ^uint64(24) // -EMFILE
	}
	processMarkFDClosed(result, target)
	delete(result.fdCloseOnExec, target)
	if result.closedFDs != nil {
		delete(result.closedFDs, target)
	}
	if target <= 2 {
		result.standardCloseOnExec[target] = closeOnExec
	} else if closeOnExec {
		if result.fdCloseOnExec == nil {
			result.fdCloseOnExec = make(map[uint64]bool)
		}
		result.fdCloseOnExec[target] = true
	}
	if file != nil {
		if target > 2 {
			if result.openFiles == nil {
				result.openFiles = make(map[uint64]*processGuestFile)
			}
			result.openFiles[target] = file
		} else {
			if result.fdAliasFiles == nil {
				result.fdAliasFiles = make(map[uint64]*processGuestFile)
			}
			result.fdAliasFiles[target] = file
		}
	} else if target != standard {
		if result.fdAliases == nil {
			result.fdAliases = make(map[uint64]uint64)
		}
		result.fdAliases[target] = standard
	}
	return target
}

func processCloseOnExec(result *ProcessResult) {
	if result == nil {
		return
	}
	for fd, closeOnExec := range result.fdCloseOnExec {
		if closeOnExec {
			processMarkFDClosed(result, fd)
		}
	}
	for fd, closeOnExec := range result.standardCloseOnExec {
		if closeOnExec {
			processMarkFDClosed(result, uint64(fd))
		}
	}
}

func processMarkFDClosed(result *ProcessResult, fd uint64) {
	if result == nil {
		return
	}
	fd = uint64(uint32(fd))
	file := result.fdAliasFiles[fd]
	if fd > 2 && file == nil {
		file = result.openFiles[fd]
	}
	delete(result.openFiles, fd)
	delete(result.fdAliasFiles, fd)
	if file != nil {
		stillOpen := false
		for _, other := range result.openFiles {
			if other == file {
				stillOpen = true
				break
			}
		}
		if !stillOpen {
			for _, other := range result.fdAliasFiles {
				if other == file {
					stillOpen = true
					break
				}
			}
		}
		if !stillOpen {
			result.openFileBytes -= uint64(len(file.data)) + file.dirEntryBytes
		}
	}
	if fd <= 2 {
		delete(result.fdAliases, fd)
		if result.closedFDs == nil {
			result.closedFDs = make(map[uint64]bool)
		}
		result.closedFDs[fd] = true
		return
	}
	delete(result.fdAliases, fd)
	delete(result.fdAliasFiles, fd)
	delete(result.fdCloseOnExec, fd)
	if result.closedFDs == nil {
		result.closedFDs = make(map[uint64]bool)
	}
	result.closedFDs[fd] = true
}
