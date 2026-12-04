package nativearm64

import (
	"bytes"
	"fmt"
	"path"
	"strconv"
	"strings"
)

type virtualShellResult struct {
	stdout   []byte
	stderr   []byte
	exitCode int
}

func runVirtualShell(request VirtualSubprocessRequest) virtualShellResult {
	name := path.Base(request.Executable)
	if name != "sh" && name != "bash" && name != "ash" {
		return virtualShellResult{stderr: []byte("apkc: unsupported executable: " + request.Executable + "\n"), exitCode: 127}
	}
	var script string
	hasCommand := false
	for index, argument := range request.Arguments {
		if argument != "-c" {
			continue
		}
		if index+1 >= len(request.Arguments) {
			return virtualShellResult{stderr: []byte(name + ": -c requires a command\n"), exitCode: 2}
		}
		script = request.Arguments[index+1]
		hasCommand = true
		break
	}
	if !hasCommand {
		return virtualShellResult{stderr: []byte("apkc: interactive shell is not implemented\n"), exitCode: 127}
	}
	commands, err := splitVirtualShellCommands(script)
	if err != nil {
		return virtualShellResult{stderr: []byte(name + ": " + err.Error() + "\n"), exitCode: 2}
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
	var result virtualShellResult
	for _, command := range commands {
		for index := range command {
			command[index] = expandVirtualShellVariable(command[index], environment)
		}
		status, stop := executeVirtualShellCommand(&result, command, environment, &workingDirectory)
		result.exitCode = status
		if stop {
			break
		}
	}
	return result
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
	for _, character := range script {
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
	default:
		result.stderr = append(result.stderr, []byte(words[0]+": command not found\n")...)
		return 127, false
	}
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
