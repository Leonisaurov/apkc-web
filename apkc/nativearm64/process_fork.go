package nativearm64

import (
	"fmt"
	"math"
	"sort"
)

const (
	linuxCloneChildClearTID         = uint64(0x00200000)
	linuxCloneChildSetTID           = uint64(0x01000000)
	linuxCloneSIGCHLD               = uint64(17)
	linuxWaitNoHang                 = uint64(1)
	linuxWaitUntraced               = uint64(2)
	linuxWaitContinued              = uint64(8)
	linuxWaitNoWait                 = uint64(0x01000000)
	maxGuestProcessForks            = 64
	maxGuestForkDepth               = 8
	maxProcessInstructionLimit      = 20_000_000
	terminalProcessInstructionLimit = 8_000_000
)

type guestProcessIDAllocator struct {
	next  int32
	count int
}

type guestChildProcess struct {
	pid      int32
	exitCode int32
	exited   bool
}

func (ids *guestProcessIDAllocator) allocate() int32 {
	if ids == nil || ids.count >= maxGuestProcessForks || ids.next <= 0 || ids.next == math.MaxInt32 {
		return 0
	}
	pid := ids.next
	ids.next++
	ids.count++
	return pid
}

func resultChildren(result *ProcessResult) map[int32]*guestChildProcess {
	if result.children == nil {
		result.children = make(map[int32]*guestChildProcess)
	}
	return result.children
}

// runLinkedProcessFork implements the fork-shaped clone used by Bionic and shells. The child runs
// cooperatively until exit or execve, so no host thread, process, or syscall is created.
func runLinkedProcessFork(process *LinkedProcess, parentCPU *CPU, parentResult *ProcessResult,
	ids *guestProcessIDAllocator, depth int) (uint64, error) {
	flags := parentCPU.X[0]
	allowed := linuxCloneSIGCHLD | linuxCloneChildSetTID | linuxCloneChildClearTID
	if flags&0xff != linuxCloneSIGCHLD || flags & ^allowed != 0 || parentCPU.X[1] != 0 {
		return ^uint64(38), nil // -ENOSYS for thread, shared-memory, or custom-stack clone modes.
	}
	if depth >= maxGuestForkDepth || ids == nil || ids.count >= maxGuestProcessForks {
		return ^uint64(11), nil // -EAGAIN: bounded virtual process table.
	}
	childPID := ids.allocate()
	if childPID == 0 {
		return ^uint64(11), nil
	}
	childMemory, err := parentCPU.Memory.Clone()
	if err != nil {
		ids.count--
		ids.next--
		return ^uint64(11), nil
	}
	childCPU := *parentCPU
	childCPU.Memory = childMemory
	childCPU.Imports = cloneProcessImports(parentCPU.Imports)
	childCPU.X[0] = 0
	childCPU.Steps = 0
	childCPU.syscallHandler = nil
	childCPU.halted = false
	childCPU.exclusiveValid = false
	childProcess := *process
	childProcess.Memory = childMemory
	childProcess.Libraries = append([]*Image(nil), process.Libraries...)
	childProcess.BuiltinLibraries = append([]ProcessBuiltinLibrary(nil), process.BuiltinLibraries...)
	childProcess.scopeSONAMEs = append([]string(nil), process.scopeSONAMEs...)
	childProcess.preloadSONAMEs = append([]string(nil), process.preloadSONAMEs...)
	childProcess.Imports = childCPU.Imports
	childProcess.GuestPID = childPID
	childProcess.GuestPPID = parentResult.GuestPID
	childProcess.linkOptions.GuestPID = childPID
	childProcess.linkOptions.GuestPPID = parentResult.GuestPID
	childCPU.linkedProcess = &childProcess
	if childProcess.TLS != 0 {
		threadBase, err := childMemory.ReadUint(childProcess.TLS+8, 8)
		if err != nil || threadBase == 0 {
			ids.count--
			ids.next--
			return ^uint64(14), nil // -EFAULT
		}
		if err := updateProcessThreadIdentity(childMemory, threadBase, childPID); err != nil {
			ids.count--
			ids.next--
			return ^uint64(14), nil // -EFAULT
		}
	}
	childResult := cloneProcessResultForFork(parentResult, childPID, parentResult.GuestPID)
	childTID := parentCPU.X[4]
	if flags&linuxCloneChildSetTID != 0 && childTID != 0 {
		if err := childMemory.WriteUint(childTID, 4, uint64(uint32(childPID))); err != nil {
			ids.count--
			ids.next--
			return ^uint64(14), nil // -EFAULT
		}
	}
	childState := &guestChildProcess{pid: childPID}
	resultChildren(parentResult)[childPID] = childState
	if err := childCPU.runFromState(func(cpu *CPU, immediate uint16) (bool, error) {
		return runLinkedProcessSyscall(&childProcess, cpu, childResult, ids, depth+1, immediate)
	}); err != nil {
		childResult.ExitCode = 126
		appendBoundedProcessOutput(&childResult.Stderr,
			[]byte(fmt.Sprintf("guest child %d execution failed: %v\n", childPID, err)))
	}
	clearProcessTID(&childCPU, childResult)
	if flags&linuxCloneChildClearTID != 0 && childTID != 0 {
		_ = childMemory.WriteUint(childTID, 4, 0)
	}
	childState.exitCode = childResult.ExitCode
	childState.exited = true
	appendBoundedProcessOutput(&parentResult.Stdout, childResult.Stdout)
	appendBoundedProcessOutput(&parentResult.Stderr, childResult.Stderr)
	parentResult.Steps += childResult.Steps + childCPU.Steps
	parentCPU.X[0] = uint64(uint32(childPID))
	return parentCPU.X[0], nil
}

func cloneProcessImports(imports map[uint64]ImportFunc) map[uint64]ImportFunc {
	clone := make(map[uint64]ImportFunc, len(imports))
	for address, function := range imports {
		clone[address] = function
	}
	return clone
}

func cloneProcessResultForFork(parent *ProcessResult, pid, ppid int32) *ProcessResult {
	child := &ProcessResult{GuestUID: parent.GuestUID, GuestGID: parent.GuestGID,
		GuestPID: pid, GuestPPID: ppid, WorkingDirectory: parent.WorkingDirectory,
		standardCloseOnExec: parent.standardCloseOnExec, standardNonblock: parent.standardNonblock,
		mmapNext: parent.mmapNext, mmapBytes: parent.mmapBytes, umask: parent.umask,
		umaskSet: parent.umaskSet, openFileBytes: parent.openFileBytes, signalMask: parent.signalMask,
		signalStack: parent.signalStack,
		terminal:    parent.terminal, terminalRows: parent.terminalRows, terminalColumns: parent.terminalColumns}
	child.signalFrames = append([]uint64(nil), parent.signalFrames...)
	child.signalOnAltStack = parent.signalOnAltStack
	child.terminalEcho = parent.terminalEcho
	child.terminalCanonical = parent.terminalCanonical
	child.stdinData = append([]byte(nil), parent.stdinData...)
	child.stdinEOF = parent.stdinEOF
	if parent.fdCloseOnExec != nil {
		child.fdCloseOnExec = make(map[uint64]bool, len(parent.fdCloseOnExec))
		for fd, value := range parent.fdCloseOnExec {
			child.fdCloseOnExec[fd] = value
		}
	}
	if parent.openFiles != nil {
		child.openFiles = make(map[uint64]*processGuestFile, len(parent.openFiles))
		for fd, file := range parent.openFiles {
			child.openFiles[fd] = file // fork duplicates descriptors to the same open-file description.
		}
	}
	if parent.fdAliases != nil {
		child.fdAliases = make(map[uint64]uint64, len(parent.fdAliases))
		for fd, standard := range parent.fdAliases {
			child.fdAliases[fd] = standard
		}
	}
	if parent.fdAliasFiles != nil {
		child.fdAliasFiles = make(map[uint64]*processGuestFile, len(parent.fdAliasFiles))
		for fd, file := range parent.fdAliasFiles {
			child.fdAliasFiles[fd] = file
		}
	}
	if parent.statTimes != nil {
		child.statTimes = make(map[string]processStatTimes, len(parent.statTimes))
		for filename, times := range parent.statTimes {
			child.statTimes[filename] = times
		}
	}
	if parent.signalActions != nil {
		child.signalActions = make(map[uint64]processSignalAction, len(parent.signalActions))
		for signal, action := range parent.signalActions {
			child.signalActions[signal] = action
		}
	}
	if parent.closedFDs != nil {
		child.closedFDs = make(map[uint64]bool, len(parent.closedFDs))
		for fd, value := range parent.closedFDs {
			child.closedFDs[fd] = value
		}
	}
	child.mmapRegions = append([]processGuestMapping(nil), parent.mmapRegions...)
	return child
}

func processWait4(cpu *CPU, _ *ProcessResult, requestedPID int32, statusAddress, options, usageAddress uint64,
	children map[int32]*guestChildProcess) uint64 {
	if options & ^(linuxWaitNoHang|linuxWaitUntraced|linuxWaitContinued|linuxWaitNoWait) != 0 {
		return ^uint64(22) // -EINVAL
	}
	var child *guestChildProcess
	if requestedPID > 0 {
		child = children[requestedPID]
	} else if requestedPID == 0 || requestedPID == -1 {
		pids := make([]int, 0, len(children))
		for pid := range children {
			pids = append(pids, int(pid))
		}
		sort.Ints(pids)
		for _, pid := range pids {
			if children[int32(pid)].exited {
				child = children[int32(pid)]
				break
			}
		}
	}
	if child == nil || !child.exited {
		return ^uint64(10) // -ECHILD; virtual children complete before control returns to the parent.
	}
	if statusAddress != 0 {
		status := uint32(uint8(child.exitCode)) << 8
		if err := cpu.Memory.WriteUint(statusAddress, 4, uint64(status)); err != nil {
			return ^uint64(14) // -EFAULT
		}
	}
	if usageAddress != 0 {
		var usage [144]byte // struct rusage on AArch64 Linux.
		if err := cpu.Memory.Write(usageAddress, usage[:]); err != nil {
			return ^uint64(14) // -EFAULT
		}
	}
	if options&linuxWaitNoWait == 0 {
		delete(children, child.pid)
	}
	return uint64(uint32(child.pid))
}

func appendBoundedProcessOutput(destination *[]byte, source []byte) {
	if len(source) == 0 || len(*destination) >= processMaxOutputBytes {
		return
	}
	remaining := processMaxOutputBytes - len(*destination)
	if len(source) > remaining {
		source = source[:remaining]
	}
	*destination = append(*destination, source...)
}

func appendProcessGuestELFAttempts(destination, source []VirtualGuestELFAttempt) []VirtualGuestELFAttempt {
	if len(destination) >= maxVirtualShellGuestELFAttempts || len(source) == 0 {
		return destination
	}
	remaining := maxVirtualShellGuestELFAttempts - len(destination)
	if len(source) > remaining {
		source = source[:remaining]
	}
	return append(destination, source...)
}

func appendProcessGuestLogs(destination, source []GuestSystemLogEntry) []GuestSystemLogEntry {
	const maxProcessGuestLogs = 256
	if len(destination) >= maxProcessGuestLogs || len(source) == 0 {
		return destination
	}
	remaining := maxProcessGuestLogs - len(destination)
	if len(source) > remaining {
		source = source[:remaining]
	}
	return append(destination, source...)
}
