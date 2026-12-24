package nativearm64

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
)

type virtualShellResult struct {
	stdout     []byte
	stderr     []byte
	exitCode   int
	steps      uint64
	missing    []string
	running    bool
	session    *virtualShellSession
	dispatched []VirtualShellCommandTrace
	guestELFs  []VirtualGuestELFAttempt
	guestLogs  []GuestSystemLogEntry
	traceIndex int
}

// VirtualProcessResult is the bounded output of a one-shot command run by the Go shell guest.
// It contains no host process handle and does not expose host files or environment variables.
type VirtualProcessResult struct {
	Stdout           []byte
	Stderr           []byte
	ExitCode         int
	Steps            uint64
	MissingPaths     []string
	GuestELFAttempts []VirtualGuestELFAttempt   `json:"-"`
	GuestSystemLogs  []GuestSystemLogEntry      `json:"-"`
	Dispatched       []VirtualShellCommandTrace `json:"-"`
}

// RunVirtualProcess evaluates the supported subset of a one-shot shell request entirely in Go.
// Callers that need an interactive terminal should use the guest PTY API instead.
func RunVirtualProcess(request VirtualSubprocessRequest) VirtualProcessResult {
	if err := validateVirtualSubprocessRequest(request); err != nil {
		return VirtualProcessResult{Stderr: []byte("apkc: " + err.Error() + "\n"), ExitCode: 2}
	}
	result := runVirtualShell(request)
	return VirtualProcessResult{Stdout: result.stdout, Stderr: result.stderr, ExitCode: result.exitCode,
		Steps: result.steps, MissingPaths: append([]string(nil), result.missing...),
		GuestELFAttempts: append([]VirtualGuestELFAttempt(nil), result.guestELFs...),
		GuestSystemLogs:  append([]GuestSystemLogEntry(nil), result.guestLogs...),
		Dispatched:       cloneVirtualShellTrace(result.dispatched)}
}

func isELF(contents []byte) bool {
	return len(contents) >= 4 && bytes.Equal(contents[:4], []byte{0x7f, 'E', 'L', 'F'})
}

// readVirtualExecutable uses the larger native-process file budget only after the shell-sized
// read reports a limit. Ordinary scripts continue to use the smaller parser budget.
func readVirtualExecutable(filesystem VirtualFileSystem, executable string) ([]byte, error) {
	contents, err := filesystem.ReadFile(executable)
	if !errors.Is(err, ErrVirtualShellSourceTooLarge) {
		return contents, err
	}
	processFiles, ok := filesystem.(VirtualProcessFileSystem)
	if !ok {
		return nil, err
	}
	contents, err = processFiles.ReadProcessFile(executable)
	if err != nil {
		return nil, err
	}
	// A filesystem may deliberately reject a large text/script read even when its process-file
	// capability is present. The larger budget is only for identifying and loading ELF executables.
	if !isELF(contents) {
		return nil, ErrVirtualShellSourceTooLarge
	}
	if uint64(len(contents)) > MaxProcessFileBytes {
		return nil, fmt.Errorf("guest process file exceeds %d bytes: %w", MaxProcessFileBytes,
			ErrVirtualShellSourceTooLarge)
	}
	return contents, nil
}

func runLinkedVirtualExecutableBytes(request VirtualSubprocessRequest, executable string, arguments []string, contents []byte) virtualShellResult {
	if request.ProcessLinkOptions == nil {
		return virtualShellResult{stderr: []byte(executable + ": guest ELF execution is not implemented\n"), exitCode: 126}
	}
	if !isELF(contents) {
		return virtualShellResult{stderr: []byte(executable + ": cannot execute guest file\n"), exitCode: 126}
	}
	argv := append([]string(nil), arguments...)
	if len(argv) == 0 {
		argv = []string{executable}
	}
	options := *request.ProcessLinkOptions
	// Process syscalls must mutate the exact ROM from which the command was read.
	options.Filesystem = request.Filesystem
	options.ExecutablePath = cleanGuestExecutablePath(request.WorkingDirectory, executable)
	if request.GuestPID > 0 {
		options.GuestPID = request.GuestPID
	}
	if request.GuestPPID > 0 {
		options.GuestPPID = request.GuestPPID
	}
	if options.GuestUID <= 0 {
		options.GuestUID = request.GuestUID
	}
	if options.GuestUID <= 0 {
		options.GuestUID = 10000
	}
	if options.GuestGID <= 0 {
		options.GuestGID = options.GuestUID
	}
	if request.WorkingDirectory != "" {
		options.WorkingDirectory = request.WorkingDirectory
	}
	if request.Terminal {
		options.Terminal = true
		options.TerminalRows = request.TerminalRows
		options.TerminalColumns = request.TerminalColumns
		if options.MaxSteps < terminalProcessInstructionLimit {
			options.MaxSteps = terminalProcessInstructionLimit
		}
	}
	linked, err := LinkDynamicProcess(contents, argv, request.Environment, options)
	if err != nil {
		return virtualShellResult{stderr: []byte(fmt.Sprintf("%s: guest ELF link failed: %v\n", executable, err)), exitCode: 126,
			guestELFs: []VirtualGuestELFAttempt{{Executable: options.ExecutablePath, ExitCode: 126}}}
	}
	result, err := RunLinkedProcess(linked)
	var guestLogs []GuestSystemLogEntry
	if options.guestLogs != nil {
		guestLogs = options.guestLogs.snapshot()
	}
	if err != nil {
		stderr := append([]byte(nil), result.Stderr...)
		stderr = append(stderr, []byte(fmt.Sprintf("%s: guest ELF execution failed: %v\n", executable, err))...)
		attempts := appendProcessGuestELFAttempts(result.GuestELFAttempts,
			[]VirtualGuestELFAttempt{{Executable: options.ExecutablePath, ExitCode: 126, Steps: result.Steps}})
		guestLogs = appendProcessGuestLogs(result.GuestSystemLogs, guestLogs)
		return virtualShellResult{stdout: result.Stdout, stderr: stderr, exitCode: 126,
			steps: result.Steps, guestELFs: attempts, guestLogs: guestLogs}
	}
	attempts := appendProcessGuestELFAttempts(result.GuestELFAttempts,
		[]VirtualGuestELFAttempt{{Executable: options.ExecutablePath, ExitCode: int(result.ExitCode),
			Steps: result.Steps, FailedSyscall: result.FailedSyscall}})
	guestLogs = appendProcessGuestLogs(result.GuestSystemLogs, guestLogs)
	if result.blocked && result.execution != nil {
		session := &virtualShellSession{name: path.Base(executable), environment: make(map[string]string),
			workingDir: result.WorkingDirectory, filesystem: request.Filesystem, processLink: request.ProcessLinkOptions,
			guestUID: request.GuestUID, guestPID: request.GuestPID, guestPPID: request.GuestPPID,
			terminal: request.Terminal, terminalRows: request.TerminalRows, terminalColumns: request.TerminalColumns,
			linkedExecution: result.execution}
		for _, entry := range request.Environment {
			key, value, found := strings.Cut(entry, "=")
			if found && key != "" {
				session.environment[key] = value
			}
		}
		return virtualShellResult{stdout: result.Stdout, stderr: result.Stderr, exitCode: int(result.ExitCode),
			steps: result.Steps, missing: append([]string(nil), result.MissingPaths...), guestELFs: attempts,
			guestLogs: guestLogs, running: true, session: session}
	}
	return virtualShellResult{stdout: result.Stdout, stderr: result.Stderr, exitCode: int(result.ExitCode),
		steps: result.Steps, missing: append([]string(nil), result.MissingPaths...),
		guestELFs: attempts,
		guestLogs: guestLogs}
}

func environmentEntries(environment map[string]string) []string {
	keys := make([]string, 0, len(environment))
	for key := range environment {
		if isVirtualShellPositional(key) {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	entries := make([]string, 0, len(keys))
	for _, key := range keys {
		entries = append(entries, key+"="+environment[key])
	}
	return entries
}

func isVirtualShellPositional(key string) bool {
	if key == "" {
		return false
	}
	for index := 0; index < len(key); index++ {
		if key[index] < '0' || key[index] > '9' {
			return false
		}
	}
	return true
}

type virtualShellSession struct {
	name               string
	environment        map[string]string
	workingDir         string
	filesystem         VirtualFileSystem
	processLink        *ProcessLinkOptions
	guestUID           int32
	guestPID           int32
	guestPPID          int32
	terminal           bool
	terminalRows       uint16
	terminalColumns    uint16
	scriptDepth        int
	positional         []string
	input              []byte
	lastStatus         int
	exitCode           int
	exited             bool
	ignoreNextLF       bool
	linkedExecution    *LinkedProcessExecution
	subprocessRecord   int
	subprocessRecorded bool
}

func virtualShellProcessIdentity(session *virtualShellSession) (pid, ppid int32) {
	if session == nil || session.guestPID <= 0 {
		pid = 1000
	} else {
		pid = session.guestPID
	}
	if session == nil || session.guestPPID <= 0 {
		ppid = 1
	} else {
		ppid = session.guestPPID
	}
	return pid, ppid
}

func virtualShellChildPID(parentPID int32) int32 {
	if parentPID < 1 || parentPID == int32(^uint32(0)>>1) {
		return 1001
	}
	return parentPID + 1
}

var virtualAndroidProperties = []struct{ key, value string }{
	{"ro.build.id", "APKC-VIRTUAL"},
	{"ro.build.display.id", "APKC Android 15"},
	{"ro.build.version.codename", "REL"},
	{"ro.build.version.sdk", "35"},
	{"ro.build.version.release", "15"},
	{"ro.build.version.incremental", "apkc-virtual"},
	{"ro.build.type", "userdebug"},
	{"ro.product.brand", "APKC"},
	{"ro.product.device", "apkc_arm64"},
	{"ro.product.name", "apkc_arm64"},
	{"ro.product.board", "apkc"},
	{"ro.hardware", "apkc"},
	{"ro.product.cpu.abi", "arm64-v8a"},
	{"ro.product.cpu.abilist", "arm64-v8a"},
	{"ro.product.cpu.abilist64", "arm64-v8a"},
	{"ro.product.cpu.abilist32", ""},
	{"ro.product.manufacturer", "APKC"},
	{"ro.product.model", "APKC Virtual Device"},
	{"ro.debuggable", "1"},
	{"ro.boot.qemu", "1"},
}

func runVirtualShell(request VirtualSubprocessRequest) virtualShellResult {
	name := path.Base(request.Executable)
	if name == "getprop" {
		arguments := request.Arguments
		if len(arguments) != 0 && path.Base(arguments[0]) == "getprop" {
			arguments = arguments[1:]
		}
		return runVirtualGetprop(arguments)
	}
	if !esIntérpreteShell(name) && request.Filesystem != nil {
		contenido, err := readVirtualExecutable(request.Filesystem, request.Executable)
		if errors.Is(err, ErrVirtualShellSourceTooLarge) {
			return virtualShellSourceLimitResult(name)
		}
		if err == nil {
			if isELF(contenido) {
				if request.ProcessLinkOptions != nil {
					return runLinkedVirtualExecutableBytes(request, request.Executable, request.Arguments, contenido)
				}
				return virtualShellResult{stderr: []byte(request.Executable + ": guest ELF execution is not implemented\n"), exitCode: 126}
			}
			primeraLinea := contenido
			if fin := bytes.IndexByte(primeraLinea, '\n'); fin >= 0 {
				primeraLinea = primeraLinea[:fin]
			}
			if bytes.HasPrefix(primeraLinea, []byte("#!")) {
				if len(contenido) > MaxVirtualShellSourceBytes {
					return virtualShellResult{stderr: []byte(fmt.Sprintf("%s: script exceeds %d-byte limit\n", name, MaxVirtualShellSourceBytes)), exitCode: 2}
				}
				primeraLineaTexto := string(primeraLinea)
				interprete := strings.Fields(strings.TrimSpace(strings.TrimPrefix(primeraLineaTexto, "#!")))
				if len(interprete) != 0 && esIntérpreteShell(path.Base(interprete[0])) {
					argumentos := []string{interprete[0]}
					argumentos = append(argumentos, interprete[1:]...)
					argumentos = append(argumentos, request.Executable)
					if len(request.Arguments) > 1 {
						argumentos = append(argumentos, request.Arguments[1:]...)
					}
					request.Arguments = argumentos
					request.Executable = interprete[0]
					name = path.Base(interprete[0])
				}
			}
		}
	}
	if !esIntérpreteShell(name) {
		return virtualShellResult{stderr: []byte("apkc: unsupported executable: " + request.Executable + "\n"), exitCode: 127}
	}
	var script string
	hasCommand := false
	scriptPath := ""
	var scriptArguments []string
	for index := 1; index < len(request.Arguments); index++ {
		argument := request.Arguments[index]
		switch argument {
		case "-c":
			if index+1 >= len(request.Arguments) {
				return virtualShellResult{stderr: []byte(name + ": -c requires a command\n"), exitCode: 2}
			}
			script = request.Arguments[index+1]
			hasCommand = true
			index++
		case "-l", "-i", "--login", "-e", "-u", "-x", "-n":
		case "--":
			if index+1 < len(request.Arguments) {
				scriptPath = request.Arguments[index+1]
				scriptArguments = append(scriptArguments, request.Arguments[index+2:]...)
				index = len(request.Arguments)
			}
		default:
			if strings.HasPrefix(argument, "-") {
				return virtualShellResult{stderr: []byte(name + ": unsupported option " + argument + "\n"), exitCode: 2}
			}
			if scriptPath == "" {
				scriptPath = argument
			} else {
				scriptArguments = append(scriptArguments, argument)
			}
		}
	}
	environment := make(map[string]string, len(request.Environment))
	for _, entry := range request.Environment {
		key, value, found := strings.Cut(entry, "=")
		if found && key != "" {
			environment[key] = value
		}
	}
	workingDirectory := request.WorkingDirectory
	if workingDirectory == "" {
		workingDirectory = "/"
	}
	if !strings.HasPrefix(workingDirectory, "/") {
		workingDirectory = "/" + workingDirectory
	}
	workingDirectory = path.Clean(workingDirectory)
	session := &virtualShellSession{name: name, environment: environment, workingDir: workingDirectory,
		filesystem: request.Filesystem, processLink: request.ProcessLinkOptions, guestUID: request.GuestUID,
		guestPID: request.GuestPID, guestPPID: request.GuestPPID, terminal: request.Terminal,
		terminalRows: request.TerminalRows, terminalColumns: request.TerminalColumns}
	if !hasCommand && scriptPath == "" {
		return virtualShellResult{stdout: []byte("$ "), running: true, session: session}
	}
	if !hasCommand {
		if request.Filesystem == nil {
			return virtualShellResult{stderr: []byte(name + ": guest filesystem is unavailable\n"), exitCode: 126}
		}
		contenido, err := request.Filesystem.ReadFile(scriptPath)
		if err != nil {
			if errors.Is(err, ErrVirtualShellSourceTooLarge) {
				return virtualShellSourceLimitResult(name)
			}
			return virtualShellResult{stderr: []byte(name + ": " + scriptPath + ": " + err.Error() + "\n"), exitCode: 127}
		}
		if len(contenido) > MaxVirtualShellSourceBytes {
			return virtualShellResult{stderr: []byte(fmt.Sprintf("%s: script exceeds %d-byte limit\n", name, MaxVirtualShellSourceBytes)), exitCode: 2}
		}
		script = string(contenido)
		environment["0"] = scriptPath
		for index, argument := range scriptArguments {
			environment[strconv.Itoa(index+1)] = argument
		}
		session.positional = append([]string(nil), scriptArguments...)
	}
	if len(script) > MaxVirtualShellSourceBytes {
		return virtualShellSourceLimitResult(name)
	}
	var result virtualShellResult
	if name == "bash" {
		result = session.executeBashScript(script, scriptPath)
	} else {
		result = session.execute(script)
	}
	if !result.running {
		session.exited = true
	}
	return result
}

func virtualShellSourceLimitResult(name string) virtualShellResult {
	return virtualShellResult{stderr: []byte(fmt.Sprintf("%s: script exceeds %d-byte limit\n", name, MaxVirtualShellSourceBytes)), exitCode: 2}
}

func esIntérpreteShell(name string) bool {
	return name == "sh" || name == "bash" || name == "ash"
}

func (session *virtualShellSession) execute(script string) virtualShellResult {
	if _, supportsExecutableMetadata := session.filesystem.(VirtualStatFileSystem); supportsExecutableMetadata {
		return session.executeASTScript(script, "<pty>", session.name == "bash")
	}
	commands, err := splitVirtualShellCommands(script)
	if err != nil {
		session.lastStatus = 2
		return virtualShellResult{stderr: []byte(session.name + ": " + err.Error() + "\n"), exitCode: 2}
	}
	var result virtualShellResult
	result.exitCode = session.lastStatus
	for _, command := range commands {
		for index := range command {
			command[index] = expandVirtualShellVariable(command[index], session.environment)
		}
		status, stop := executeVirtualShellCommand(&result, command, session.environment, &session.workingDir)
		result.exitCode = status
		session.lastStatus = status
		if stop {
			session.exited = true
			session.exitCode = status
			break
		}
	}
	return result
}

func (session *virtualShellSession) writeInput(input []byte) (virtualShellResult, error) {
	var combined virtualShellResult
	for _, character := range input {
		if session.ignoreNextLF {
			session.ignoreNextLF = false
			if character == '\n' {
				continue
			}
		}
		if session.exited {
			return virtualShellResult{}, fmt.Errorf("virtual shell has exited")
		}
		switch character {
		case '\r', '\n':
			if character == '\r' {
				session.ignoreNextLF = true
			}
			combined.stdout = append(combined.stdout, '\r', '\n')
			command := string(session.input)
			session.input = session.input[:0]
			result := session.execute(command)
			combined.stdout = append(combined.stdout, result.stdout...)
			combined.stderr = append(combined.stderr, result.stderr...)
			combined.exitCode = result.exitCode
			if !session.exited && !result.running {
				combined.stdout = append(combined.stdout, '$', ' ')
			}
		case '\b', 0x7f:
			if len(session.input) != 0 {
				for len(session.input) != 0 && session.input[len(session.input)-1]&0xc0 == 0x80 {
					session.input = session.input[:len(session.input)-1]
				}
				if len(session.input) != 0 {
					session.input = session.input[:len(session.input)-1]
				}
				combined.stdout = append(combined.stdout, '\b', ' ', '\b')
			}
		case 0x04:
			if len(session.input) == 0 {
				session.exited = true
				session.exitCode = session.lastStatus
				combined.exitCode = session.exitCode
			} else {
				combined.stdout = append(combined.stdout, '\r', '\n')
				command := string(session.input)
				session.input = session.input[:0]
				result := session.execute(command)
				combined.stdout = append(combined.stdout, result.stdout...)
				combined.stderr = append(combined.stderr, result.stderr...)
				combined.exitCode = result.exitCode
				if !session.exited && !result.running {
					combined.stdout = append(combined.stdout, '$', ' ')
				}
			}
		default:
			if character < 0x20 && character != '\t' {
				continue
			}
			if len(session.input) >= maxVirtualShellLineBytes {
				return virtualShellResult{}, fmt.Errorf("virtual shell input line exceeds %d bytes", maxVirtualShellLineBytes)
			}
			session.input = append(session.input, character)
			combined.stdout = append(combined.stdout, character)
		}
	}
	combined.running = !session.exited
	combined.session = session
	if session.exited {
		combined.exitCode = session.exitCode
	}
	return combined, nil
}

func splitVirtualShellCommands(script string) ([][]string, error) {
	var commands [][]string
	var words []string
	var word strings.Builder
	singleQuoted, doubleQuoted, escaped, started := false, false, false, false
	flushWord := func() {
		if started {
			words = append(words, word.String())
			word.Reset()
			started = false
		}
	}
	flushCommand := func() {
		flushWord()
		if len(words) != 0 {
			commands = append(commands, words)
			words = nil
		}
	}
	comentario := false
	for _, character := range script {
		if comentario {
			if character == '\n' {
				comentario = false
				flushCommand()
			}
			continue
		}
		if escaped {
			word.WriteRune(character)
			started = true
			escaped = false
			continue
		}
		if singleQuoted {
			if character == '\'' {
				singleQuoted = false
			} else {
				word.WriteRune(character)
			}
			continue
		}
		if doubleQuoted {
			switch character {
			case '"':
				doubleQuoted = false
			case '\\':
				escaped = true
			default:
				word.WriteRune(character)
			}
			continue
		}
		switch character {
		case '#':
			if !started {
				comentario = true
			} else {
				word.WriteRune(character)
			}
		case '\'':
			singleQuoted, started = true, true
		case '"':
			doubleQuoted, started = true, true
		case '\\':
			escaped = true
		case ' ', '\t', '\r':
			flushWord()
		case ';', '\n':
			flushCommand()
		case '&', '|', '<', '>':
			return nil, fmt.Errorf("shell operator %q is not implemented", character)
		default:
			word.WriteRune(character)
			started = true
		}
	}
	if escaped || singleQuoted || doubleQuoted {
		return nil, fmt.Errorf("unterminated quote or escape")
	}
	flushCommand()
	return commands, nil
}

func expandVirtualShellVariable(word string, environment map[string]string) string {
	var expanded strings.Builder
	for index := 0; index < len(word); {
		if word[index] != '$' {
			expanded.WriteByte(word[index])
			index++
			continue
		}
		index++
		start := index
		if index < len(word) && word[index] == '{' {
			index++
			start = index
			for index < len(word) && word[index] != '}' {
				index++
			}
			if index == len(word) {
				expanded.WriteByte('$')
				continue
			}
			name := word[start:index]
			index++
			expanded.WriteString(environment[name])
			continue
		}
		for index < len(word) && (word[index] == '_' || word[index] >= 'A' && word[index] <= 'Z' ||
			word[index] >= 'a' && word[index] <= 'z' || index > start && word[index] >= '0' && word[index] <= '9') {
			index++
		}
		if index == start {
			expanded.WriteByte('$')
			continue
		}
		expanded.WriteString(environment[word[start:index]])
	}
	return expanded.String()
}

func executeVirtualShellCommand(result *virtualShellResult, words []string, environment map[string]string, cwd *string) (status int, stop bool) {
	if len(words) == 0 {
		return 0, false
	}
	arguments := words[1:]
	switch words[0] {
	case "echo":
		newline := true
		if len(arguments) > 0 && arguments[0] == "-n" {
			newline = false
			arguments = arguments[1:]
		}
		result.stdout = append(result.stdout, []byte(strings.Join(arguments, " "))...)
		if newline {
			result.stdout = append(result.stdout, '\n')
		}
		return 0, false
	case "printf":
		if len(arguments) == 0 {
			return 0, false
		}
		output, err := runVirtualPrintf(arguments[0], arguments[1:])
		if err != nil {
			result.stderr = append(result.stderr, []byte("printf: "+err.Error()+"\n")...)
			return 2, false
		}
		result.stdout = append(result.stdout, output...)
		return 0, false
	case "pwd":
		result.stdout = append(result.stdout, []byte(*cwd+"\n")...)
		return 0, false
	case "cd":
		target := environment["HOME"]
		if len(arguments) > 0 {
			target = arguments[0]
		}
		if target == "" {
			target = "/"
		}
		if !strings.HasPrefix(target, "/") {
			target = path.Join(*cwd, target)
		}
		*cwd = path.Clean(target)
		return 0, false
	case "true":
		return 0, false
	case "false":
		return 1, false
	case "exit":
		if len(arguments) == 0 {
			return result.exitCode, true
		}
		code, err := strconv.Atoi(arguments[0])
		if err != nil {
			result.stderr = append(result.stderr, []byte("exit: numeric argument required\n")...)
			return 2, true
		}
		return code & 255, true
	case "uname":
		if len(arguments) == 1 && arguments[0] == "-m" {
			result.stdout = append(result.stdout, []byte("aarch64\n")...)
		} else {
			result.stdout = append(result.stdout, []byte("Linux\n")...)
		}
		return 0, false
	case "getprop":
		getprop := runVirtualGetprop(arguments)
		result.stdout = append(result.stdout, getprop.stdout...)
		result.stderr = append(result.stderr, getprop.stderr...)
		return getprop.exitCode, false
	default:
		result.stderr = append(result.stderr, []byte(words[0]+": command not found\n")...)
		return 127, false
	}
}

func runVirtualGetprop(arguments []string) virtualShellResult {
	var result virtualShellResult
	if len(arguments) == 0 {
		for _, property := range virtualAndroidProperties {
			result.stdout = append(result.stdout, []byte("["+property.key+"]: ["+property.value+"]\n")...)
		}
		return result
	}
	if len(arguments) == 1 {
		for _, property := range virtualAndroidProperties {
			if arguments[0] == property.key {
				result.stdout = append(result.stdout, property.value...)
				result.stdout = append(result.stdout, '\n')
				return result
			}
		}
		result.stdout = []byte("\n")
		return result
	}
	result.stderr = append(result.stderr, []byte("getprop: unsupported arguments\n")...)
	result.exitCode = 2
	return result
}

func runVirtualPrintf(format string, arguments []string) ([]byte, error) {
	var output bytes.Buffer
	argumentIndex := 0
	for index := 0; index < len(format); index++ {
		character := format[index]
		if character == '\\' {
			if index+1 >= len(format) {
				output.WriteByte(character)
				continue
			}
			index++
			switch format[index] {
			case 'n':
				output.WriteByte('\n')
			case 'r':
				output.WriteByte('\r')
			case 't':
				output.WriteByte('\t')
			case '\\':
				output.WriteByte('\\')
			default:
				return nil, fmt.Errorf("escape \\%c is not implemented", format[index])
			}
			continue
		}
		if character != '%' {
			output.WriteByte(character)
			continue
		}
		if index+1 >= len(format) {
			return nil, fmt.Errorf("trailing %%")
		}
		index++
		if format[index] == '%' {
			output.WriteByte('%')
			continue
		}
		if argumentIndex >= len(arguments) {
			return nil, fmt.Errorf("not enough arguments for %%%c", format[index])
		}
		argument := arguments[argumentIndex]
		argumentIndex++
		switch format[index] {
		case 's':
			output.WriteString(argument)
		case 'b':
			decoded, err := runVirtualPrintf(argument, nil)
			if err != nil {
				return nil, err
			}
			output.Write(decoded)
		case 'd', 'i':
			value, err := strconv.ParseInt(argument, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%q is not an integer", argument)
			}
			output.WriteString(strconv.FormatInt(value, 10))
		case 'c':
			if argument != "" {
				output.WriteByte(argument[0])
			}
		default:
			return nil, fmt.Errorf("format %%%c is not implemented", format[index])
		}
	}
	return output.Bytes(), nil
}
