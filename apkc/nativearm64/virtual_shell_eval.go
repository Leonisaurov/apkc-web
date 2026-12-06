package nativearm64

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"mvdan.cc/sh/v3/syntax"
)

const (
	virtualBashVersion              = "5.2.15(1)-release"
	maxVirtualShellASTSteps         = 100_000
	maxVirtualShellASTFunctionDepth = 64
	maxVirtualShellASTOutput        = 1 << 20
	maxVirtualShellPipelineStages   = 8
	maxVirtualShellForItems         = 128
	maxVirtualShellTraceEntries     = 256
	maxVirtualShellGuestELFAttempts = 32
	maxVirtualShellGuestSystemLogs  = 128
	maxVirtualShellPathBytes        = 4096
	maxVirtualShellPATHBytes        = 4096
	maxVirtualShellPATHEntries      = 32
	maxVirtualShellCaseItems        = 128
	maxVirtualShellScriptExecDepth  = 8
	maxVirtualShellChildEnvEntries  = 256
	maxVirtualShellChildEnvBytes    = 1 << 20
)

type virtualShellFlow uint8

const (
	virtualShellContinue virtualShellFlow = iota
	virtualShellReturn
	virtualShellExit
	virtualShellBreak
	virtualShellSuspend
)

type virtualShellScopeValue struct {
	value   string
	existed bool
}

type virtualShellEvaluator struct {
	session       *virtualShellSession
	functions     map[string]*syntax.FuncDecl
	positional    []string
	localScopes   []map[string]virtualShellScopeValue
	functionDepth int
	scriptDepth   int
	sourceDepth   int
	steps         int
	loopDepth     int
	pipelineInput []byte
}

func (session *virtualShellSession) executeBashScript(script, filename string) virtualShellResult {
	return session.executeASTScript(script, filename, true)
}

func (session *virtualShellSession) executeASTScript(script, filename string, bashMode bool) virtualShellResult {
	if len(script) > MaxVirtualShellSourceBytes {
		return virtualShellResult{stderr: []byte(fmt.Sprintf("%s: script exceeds %d-byte limit\n", session.name, MaxVirtualShellSourceBytes)), exitCode: 2}
	}
	parsed, err := ParseVirtualShellScript([]byte(script), filename)
	if err != nil {
		return virtualShellResult{stderr: []byte(session.name + ": " + err.Error() + "\n"), exitCode: 2}
	}
	if bashMode && session.environment["BASH_VERSION"] == "" {
		// El perfil virtual marca la semántica Bash necesaria para la app; no afirma que
		// el ELF de Bash ya se haya ejecutado dentro del guest.
		session.environment["BASH_VERSION"] = virtualBashVersion
	}
	functions := make(map[string]*syntax.FuncDecl)
	for _, statement := range parsed.File.Stmts {
		if function, ok := statement.Cmd.(*syntax.FuncDecl); ok && function.Name != nil {
			functions[function.Name.Value] = function
		}
	}
	evaluator := &virtualShellEvaluator{session: session, functions: functions, scriptDepth: session.scriptDepth,
		positional: append([]string(nil), session.positional...)}
	var result virtualShellResult
	for _, statement := range parsed.File.Stmts {
		if _, ok := statement.Cmd.(*syntax.FuncDecl); ok {
			continue
		}
		evaluator.steps++
		if evaluator.steps > maxVirtualShellASTSteps {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte(session.name+": virtual shell statement budget exceeded\n"))
			result.exitCode = 124
			break
		}
		status, flow := evaluator.evalStmt(statement, &result)
		result.exitCode = status
		if flow == virtualShellExit {
			session.exited = true
			session.exitCode = status
			break
		}
		if flow == virtualShellSuspend {
			result.running = true
			result.session = session
			break
		}
		if flow == virtualShellReturn {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte(session.name+": return: can only `return' from a function or sourced script\n"))
			result.exitCode = 1
			break
		}
	}
	session.lastStatus = result.exitCode
	return result
}

func (evaluator *virtualShellEvaluator) evalStatements(statements []*syntax.Stmt, result *virtualShellResult) (int, virtualShellFlow) {
	status := evaluator.session.lastStatus
	for _, statement := range statements {
		evaluator.steps++
		if evaluator.steps > maxVirtualShellASTSteps {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte(evaluator.session.name+": virtual shell statement budget exceeded\n"))
			return 124, virtualShellExit
		}
		var statementResult virtualShellResult
		var flow virtualShellFlow
		status, flow = evaluator.evalStmt(statement, &statementResult)
		appendVirtualShellResult(result, statementResult)
		if flow != virtualShellContinue {
			return status, flow
		}
	}
	return status, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalStmt(statement *syntax.Stmt, result *virtualShellResult) (int, virtualShellFlow) {
	if statement == nil {
		return evaluator.session.lastStatus, virtualShellContinue
	}
	status, flow := evaluator.evalCommand(statement.Cmd, result)
	if statement.Negated && flow == virtualShellContinue {
		if status == 0 {
			status = 1
		} else {
			status = 0
		}
	}
	if err := applyVirtualShellASTRedirections(statement.Redirs, result); err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
		status = 2
		flow = virtualShellContinue
	}
	evaluator.session.lastStatus = status
	return status, flow
}

func (evaluator *virtualShellEvaluator) evalCommand(command syntax.Command, result *virtualShellResult) (int, virtualShellFlow) {
	switch node := command.(type) {
	case nil:
		return 0, virtualShellContinue
	case *syntax.FuncDecl:
		if node.Name != nil {
			evaluator.functions[node.Name.Value] = node
		}
		return 0, virtualShellContinue
	case *syntax.DeclClause:
		return evaluator.evalDeclClause(node, result)
	case *syntax.Block:
		return evaluator.evalStatements(node.Stmts, result)
	case *syntax.CallExpr:
		return evaluator.evalCall(node, result)
	case *syntax.IfClause:
		return evaluator.evalIf(node, result)
	case *syntax.ForClause:
		return evaluator.evalForClause(node, result)
	case *syntax.BinaryCmd:
		if node.Op.String() == "|" {
			return evaluator.evalPipeline(node, result)
		}
		status, flow := evaluator.evalStmt(node.X, result)
		if flow != virtualShellContinue {
			return status, flow
		}
		switch node.Op.String() {
		case "&&":
			if status != 0 {
				return status, virtualShellContinue
			}
			return evaluator.evalStmt(node.Y, result)
		case "||":
			if status == 0 {
				return status, virtualShellContinue
			}
			return evaluator.evalStmt(node.Y, result)
		default:
			return evaluator.unsupported(result, "binary command "+node.Op.String())
		}
	case *syntax.Subshell:
		return evaluator.evalSubshell(node, result)
	case *syntax.TestClause:
		ok, err := evaluator.evalTestExpression(node.X, result)
		if err != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
			return 2, virtualShellContinue
		}
		if ok {
			return 0, virtualShellContinue
		}
		return 1, virtualShellContinue
	case *syntax.CaseClause:
		return evaluator.evalCase(node, result)
	default:
		return evaluator.unsupported(result, fmt.Sprintf("syntax node %T", command))
	}
}

func (evaluator *virtualShellEvaluator) evalForClause(clause *syntax.ForClause, result *virtualShellResult) (int, virtualShellFlow) {
	if clause == nil || clause.Select {
		return evaluator.unsupported(result, "select clause")
	}
	loop, ok := clause.Loop.(*syntax.WordIter)
	if !ok || loop.Name == nil || loop.Name.Value == "" {
		return evaluator.unsupported(result, "for loop form")
	}
	items := make([]string, 0, len(loop.Items))
	if !loop.InPos.IsValid() {
		items = append(items, evaluator.positional...)
	} else {
		if len(loop.Items) > maxVirtualShellForItems {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte(fmt.Sprintf("bash: virtual for loop exceeds %d item limit\n", maxVirtualShellForItems)))
			return 124, virtualShellExit
		}
		for _, word := range loop.Items {
			values, _, _, err := evaluator.evalWord(word, result)
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
				return 2, virtualShellExit
			}
			if wordHasUnquotedGlob(word) {
				if len(values) != 1 {
					return evaluator.unsupported(result, "for-loop glob word expansion")
				}
				globber, supported := evaluator.session.filesystem.(VirtualGlobFileSystem)
				if !supported {
					return evaluator.unsupported(result, "guest filesystem glob")
				}
				pattern := values[0]
				if !path.IsAbs(pattern) {
					pattern = path.Join(evaluator.session.workingDir, pattern)
				}
				matches, err := globber.Glob(pattern)
				if err != nil {
					result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
					return 2, virtualShellExit
				}
				if len(matches) != 0 {
					values = matches
				}
			}
			if len(values) > maxVirtualShellForItems-len(items) {
				result.stderr = appendBoundedShellOutput(result.stderr,
					[]byte(fmt.Sprintf("bash: virtual for loop exceeds %d item limit\n", maxVirtualShellForItems)))
				return 124, virtualShellExit
			}
			items = append(items, values...)
		}
	}
	if len(items) > maxVirtualShellForItems {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("bash: virtual for loop exceeds %d item limit\n", maxVirtualShellForItems)))
		return 124, virtualShellExit
	}
	for _, value := range items {
		evaluator.steps++
		if evaluator.steps > maxVirtualShellASTSteps {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: virtual shell statement budget exceeded\n"))
			return 124, virtualShellExit
		}
		evaluator.session.environment[loop.Name.Value] = value
		evaluator.loopDepth++
		status, flow := evaluator.evalStatements(clause.Do, result)
		evaluator.loopDepth--
		if flow == virtualShellBreak {
			return status, virtualShellContinue
		}
		if flow != virtualShellContinue {
			return status, flow
		}
	}
	return evaluator.session.lastStatus, virtualShellContinue
}

func wordHasUnquotedGlob(word *syntax.Word) bool {
	if word == nil {
		return false
	}
	for _, part := range word.Parts {
		literal, ok := part.(*syntax.Lit)
		if !ok {
			continue
		}
		for index := 0; index < len(literal.Value); index++ {
			switch literal.Value[index] {
			case '\\':
				index++
			case '*', '?', '[':
				return true
			}
		}
	}
	return false
}

func (evaluator *virtualShellEvaluator) evalPipeline(node *syntax.BinaryCmd, result *virtualShellResult) (int, virtualShellFlow) {
	stages := make([]*syntax.Stmt, 0, 3)
	flattenVirtualShellPipeline(&syntax.Stmt{Cmd: node}, &stages)
	if len(stages) > maxVirtualShellPipelineStages {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("bash: virtual pipeline exceeds %d-stage limit\n", maxVirtualShellPipelineStages)))
		return 124, virtualShellContinue
	}
	previousInput := evaluator.pipelineInput
	defer func() { evaluator.pipelineInput = previousInput }()
	var input []byte
	status := 0
	for _, stage := range stages {
		evaluator.steps++
		if evaluator.steps > maxVirtualShellASTSteps {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: virtual shell statement budget exceeded\n"))
			return 124, virtualShellContinue
		}
		if len(input) > maxVirtualShellASTOutput {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: virtual pipeline input exceeds output budget\n"))
			return 124, virtualShellContinue
		}
		evaluator.pipelineInput = input
		var stageResult virtualShellResult
		status, flow := evaluator.evalStmt(stage, &stageResult)
		result.stderr = appendBoundedShellOutput(result.stderr, stageResult.stderr)
		appendVirtualShellTrace(result, stageResult.dispatched)
		appendVirtualProcessMetadata(result, stageResult)
		if flow != virtualShellContinue {
			return status, flow
		}
		input = append(input[:0], stageResult.stdout...)
	}
	result.stdout = appendBoundedShellOutput(result.stdout, input)
	return status, virtualShellContinue
}

func flattenVirtualShellPipeline(statement *syntax.Stmt, stages *[]*syntax.Stmt) {
	if statement == nil {
		return
	}
	if binary, ok := statement.Cmd.(*syntax.BinaryCmd); ok && binary.Op.String() == "|" {
		flattenVirtualShellPipeline(binary.X, stages)
		flattenVirtualShellPipeline(binary.Y, stages)
		return
	}
	*stages = append(*stages, statement)
}

func (evaluator *virtualShellEvaluator) evalDeclClause(clause *syntax.DeclClause, result *virtualShellResult) (int, virtualShellFlow) {
	if clause == nil || clause.Variant == nil {
		return 0, virtualShellContinue
	}
	variant := clause.Variant.Value
	for _, assignment := range clause.Args {
		if assignment == nil || assignment.Name == nil {
			continue
		}
		name, value := assignment.Name.Value, ""
		if assignment.Value != nil {
			values, _, _, err := evaluator.evalWord(assignment.Value, result)
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			value = strings.Join(values, " ")
		}
		switch variant {
		case "local":
			if status, flow := evaluator.declareLocal([]string{name + "=" + value}, result); status != 0 || flow != virtualShellContinue {
				return status, flow
			}
		case "export":
			evaluator.session.environment[name] = value
		default:
			return evaluator.unsupported(result, "declaration "+variant)
		}
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalIf(clause *syntax.IfClause, result *virtualShellResult) (int, virtualShellFlow) {
	for current := clause; current != nil; current = current.Else {
		if len(current.Cond) == 0 {
			return evaluator.evalStatements(current.Then, result)
		}
		condition, flow := evaluator.evalStatements(current.Cond, result)
		if flow != virtualShellContinue {
			return condition, flow
		}
		if condition == 0 {
			return evaluator.evalStatements(current.Then, result)
		}
		if current.Else == nil {
			return 0, virtualShellContinue
		}
		if len(current.Else.Cond) == 0 {
			return evaluator.evalStatements(current.Else.Then, result)
		}
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalSubshell(node *syntax.Subshell, result *virtualShellResult) (int, virtualShellFlow) {
	previousEnvironment := evaluator.session.environment
	previousWorkingDirectory := evaluator.session.workingDir
	copyEnvironment := make(map[string]string, len(previousEnvironment))
	for name, value := range previousEnvironment {
		copyEnvironment[name] = value
	}
	evaluator.session.environment = copyEnvironment
	status, flow := evaluator.evalStatements(node.Stmts, result)
	evaluator.session.environment = previousEnvironment
	evaluator.session.workingDir = previousWorkingDirectory
	if flow == virtualShellExit {
		// In Bash, exit terminates this subshell process while the parent shell keeps running.
		return status, virtualShellContinue
	}
	if flow == virtualShellReturn && evaluator.functionDepth == 0 {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte("bash: return: can only `return' from a function or sourced script\n"))
		return 1, virtualShellContinue
	}
	return status, flow
}

func (evaluator *virtualShellEvaluator) evalCall(call *syntax.CallExpr, result *virtualShellResult) (int, virtualShellFlow) {
	if call == nil {
		return 0, virtualShellContinue
	}
	arguments := make([]string, 0, len(call.Args))
	lastSubstitutionStatus := 0
	hadSubstitution := false
	for _, word := range call.Args {
		values, substitutionStatus, substituted, err := evaluator.evalWord(word, result)
		if err != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
			return 2, virtualShellContinue
		}
		arguments = append(arguments, values...)
		if substituted {
			lastSubstitutionStatus, hadSubstitution = substitutionStatus, true
		}
	}
	for _, assignment := range call.Assigns {
		if assignment == nil || assignment.Name == nil {
			continue
		}
		value := ""
		if assignment.Value != nil {
			values, substitutionStatus, substituted, err := evaluator.evalWord(assignment.Value, result)
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			value = strings.Join(values, " ")
			if substituted {
				lastSubstitutionStatus, hadSubstitution = substitutionStatus, true
			}
		}
		evaluator.session.environment[assignment.Name.Value] = value
	}
	if len(arguments) == 0 {
		if hadSubstitution {
			return lastSubstitutionStatus, virtualShellContinue
		}
		return 0, virtualShellContinue
	}
	name := arguments[0]
	commandArguments := arguments[1:]
	if function := evaluator.functions[name]; function != nil {
		return evaluator.callFunction(function, commandArguments, result)
	}
	result.traceIndex = -1
	if name != "update-alternatives" && name != "mkdir" && name != "rm" && name != "cp" {
		traceVirtualShellCommand(result, name, commandArguments)
	}
	switch name {
	case "local":
		return evaluator.declareLocal(commandArguments, result)
	case "export":
		return evaluator.exportVariables(commandArguments, result)
	case "return":
		status := evaluator.session.lastStatus
		if len(commandArguments) > 0 {
			parsed, err := strconv.Atoi(commandArguments[0])
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: return: numeric argument required\n"))
				return 2, virtualShellReturn
			}
			status = parsed & 255
		}
		if evaluator.functionDepth == 0 && evaluator.sourceDepth == 0 {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: return: can only `return' from a function or sourced script\n"))
			return 1, virtualShellContinue
		}
		return status, virtualShellReturn
	case "exit":
		status := evaluator.session.lastStatus
		if len(commandArguments) > 0 {
			parsed, err := strconv.Atoi(commandArguments[0])
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: exit: numeric argument required\n"))
				return 2, virtualShellExit
			}
			status = parsed & 255
		}
		return status, virtualShellExit
	case "break":
		if len(commandArguments) > 1 {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: break: only one loop level is supported\n"))
			return 2, virtualShellContinue
		}
		if evaluator.loopDepth == 0 {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: break: only meaningful in a for, while, or until loop\n"))
			return 1, virtualShellContinue
		}
		return evaluator.session.lastStatus, virtualShellBreak
	case "command":
		return evaluator.evalCommandBuiltin(commandArguments, result)
	case ".", "source":
		return evaluator.evalSource(commandArguments, result)
	case "exec":
		if len(commandArguments) == 0 {
			return 0, virtualShellContinue
		}
		status, flow := evaluator.evalGuestShellScript(commandArguments[0], commandArguments[1:], result)
		if flow == virtualShellContinue {
			return status, virtualShellExit
		}
		return status, flow
	case ":", "true":
		return 0, virtualShellContinue
	case "false":
		return 1, virtualShellContinue
	case "shift":
		return evaluator.evalShift(commandArguments, result)
	case "unset":
		return evaluator.evalUnset(commandArguments, result)
	case "[":
		return evaluator.evalLegacyVirtualShellTest(commandArguments, result)
	case "test":
		return evaluator.evalLegacyVirtualShellTest(commandArguments, result)
	case "echo":
		return evaluator.evalEcho(commandArguments, result)
	case "printf":
		if len(commandArguments) == 0 {
			return 0, virtualShellContinue
		}
		output, err := runVirtualPrintf(commandArguments[0], commandArguments[1:])
		if err != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("printf: "+err.Error()+"\n"))
			return 2, virtualShellContinue
		}
		result.stdout = appendBoundedShellOutput(result.stdout, output)
		return 0, virtualShellContinue
	case "id":
		return evaluator.evalID(commandArguments, result)
	case "ln":
		return evaluator.evalLN(commandArguments, result)
	case "chmod":
		return evaluator.evalChmod(commandArguments, result)
	case "mkdir":
		if status, flow, handled := evaluator.runGuestCommandIfPresent(name, commandArguments, result); handled {
			return status, flow
		}
		traceVirtualShellCommand(result, name, commandArguments)
		return evaluator.evalMkdir(commandArguments, result)
	case "rm":
		if status, flow, handled := evaluator.runGuestCommandIfPresent(name, commandArguments, result); handled {
			return status, flow
		}
		traceVirtualShellCommand(result, name, commandArguments)
		return evaluator.evalRemove(commandArguments, result)
	case "cp":
		if status, flow, handled := evaluator.runGuestCommandIfPresent(name, commandArguments, result); handled {
			return status, flow
		}
		traceVirtualShellCommand(result, name, commandArguments)
		return evaluator.evalCopy(commandArguments, result)
	case "cat":
		return evaluator.evalCat(commandArguments, result)
	case "update-alternatives":
		if status, flow, handled := evaluator.runGuestCommandIfPresent(name, commandArguments, result); handled {
			return status, flow
		}
		traceVirtualShellCommand(result, name, commandArguments)
		return evaluator.evalUpdateAlternatives(commandArguments, result)
	case "cd":
		return evaluator.evalCD(commandArguments, result)
	case "dpkg":
		return evaluator.evalDpkg(commandArguments, result)
	case "head":
		return evaluator.evalHead(commandArguments, result)
	case "sed":
		return evaluator.evalSed(commandArguments, result)
	case "getprop":
		return evaluator.evalGetprop(commandArguments, result)
	case "eval":
		return evaluator.evalBoundedAssignment(commandArguments, result)
	default:
		return evaluator.evalGuestShellScript(name, commandArguments, result)
	}
}

// runGuestCommandIfPresent gives a linkable executable already installed in the guest PATH
// precedence over a bounded Go applet. If the profile cannot link that applet's ELF, the modeled
// Go command remains available for bootstrap; other external ELFs report their link failure.
func (evaluator *virtualShellEvaluator) runGuestCommandIfPresent(name string, arguments []string,
	result *virtualShellResult) (int, virtualShellFlow, bool) {
	_, found, hasNonExecutable, err := evaluator.resolveVirtualShellPATH(name)
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: "+err.Error()+"\n"))
		return 124, virtualShellExit, true
	}
	if found {
		stdoutLen, stderrLen, steps, missingLen :=
			len(result.stdout), len(result.stderr), result.steps, len(result.missing)
		status, flow := evaluator.evalGuestShellScript(name, arguments, result)
		newErrors := string(result.stderr[stderrLen:])
		if status == 126 && strings.Contains(newErrors, "guest ELF link failed:") {
			result.stdout = result.stdout[:stdoutLen]
			result.stderr = result.stderr[:stderrLen]
			result.steps = steps
			result.missing = result.missing[:missingLen]
			return 0, virtualShellContinue, false
		}
		return status, flow, true
	}
	if hasNonExecutable {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(name+": permission denied\n"))
		return 126, virtualShellContinue, true
	}
	return 0, virtualShellContinue, false
}

func (evaluator *virtualShellEvaluator) evalShift(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) > 1 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: shift: only one numeric argument is supported\n"))
		return 2, virtualShellContinue
	}
	count := 1
	if len(arguments) == 1 {
		parsed, err := strconv.Atoi(arguments[0])
		if err != nil || parsed < 0 {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: shift: numeric argument required\n"))
			return 2, virtualShellContinue
		}
		count = parsed
	}
	if count > len(evaluator.positional) {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: shift: count exceeds positional parameters\n"))
		return 1, virtualShellContinue
	}
	evaluator.positional = append([]string(nil), evaluator.positional[count:]...)
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalCommandBuiltin(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) == 0 {
		return 0, virtualShellContinue
	}
	if arguments[0] == "--" {
		arguments = arguments[1:]
		if len(arguments) == 0 {
			return 0, virtualShellContinue
		}
	}
	if arguments[0] == "-v" || arguments[0] == "-V" {
		verbose := arguments[0] == "-V"
		if len(arguments) == 1 {
			return 0, virtualShellContinue
		}
		status := 0
		for _, name := range arguments[1:] {
			if isVirtualShellBuiltin(name) {
				if verbose {
					result.stdout = appendBoundedShellOutput(result.stdout, []byte(name+" is a shell builtin\n"))
				} else {
					result.stdout = appendBoundedShellOutput(result.stdout, []byte(name+"\n"))
				}
				continue
			}
			resolved, found, _, err := evaluator.resolveVirtualShellPATH(name)
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("command: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			if !found {
				status = 1
				continue
			}
			if verbose {
				result.stdout = appendBoundedShellOutput(result.stdout, []byte(name+" is "+resolved+"\n"))
			} else {
				result.stdout = appendBoundedShellOutput(result.stdout, []byte(resolved+"\n"))
			}
		}
		return status, virtualShellContinue
	}
	if strings.HasPrefix(arguments[0], "-") {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("command: unsupported option "+arguments[0]+"\n"))
		return 2, virtualShellContinue
	}
	return evaluator.evalGuestShellScript(arguments[0], arguments[1:], result)
}

func (evaluator *virtualShellEvaluator) evalSource(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) == 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: .: filename argument required\n"))
		return 2, virtualShellContinue
	}
	if evaluator.sourceDepth >= maxVirtualShellScriptExecDepth {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("apkc: nested sourced script depth exceeds %d\n", maxVirtualShellScriptExecDepth)))
		return 124, virtualShellExit
	}
	filesystem := evaluator.session.filesystem
	if filesystem == nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(arguments[0]+": guest filesystem is unavailable\n"))
		return 1, virtualShellContinue
	}
	sourcePath := arguments[0]
	if !path.IsAbs(sourcePath) {
		sourcePath = path.Join(evaluator.session.workingDir, sourcePath)
	}
	sourcePath = path.Clean(sourcePath)
	if len(sourcePath) > maxVirtualShellPathBytes || strings.IndexByte(sourcePath, 0) >= 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: .: invalid guest path\n"))
		return 1, virtualShellContinue
	}
	source, err := filesystem.ReadFile(sourcePath)
	if errors.Is(err, ErrVirtualShellSourceTooLarge) || len(source) > MaxVirtualShellSourceBytes {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("%s: sourced script exceeds %d-byte limit\n", sourcePath, MaxVirtualShellSourceBytes)))
		return 2, virtualShellContinue
	}
	if err != nil {
		message := "cannot open"
		if errors.Is(err, fs.ErrNotExist) {
			message = "No such file"
		} else if errors.Is(err, fs.ErrPermission) {
			message = "Permission denied"
		}
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: .: "+sourcePath+": "+message+"\n"))
		return 1, virtualShellContinue
	}
	parsed, err := ParseVirtualShellScript(source, sourcePath)
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(sourcePath+": "+err.Error()+"\n"))
		return 2, virtualShellContinue
	}
	for _, statement := range parsed.File.Stmts {
		if function, ok := statement.Cmd.(*syntax.FuncDecl); ok && function.Name != nil {
			evaluator.functions[function.Name.Value] = function
		}
	}
	previousPositionals := evaluator.positional
	if len(arguments) > 1 {
		evaluator.positional = append([]string(nil), arguments[1:]...)
	}
	evaluator.sourceDepth++
	status, flow := evaluator.evalStatements(parsed.File.Stmts, result)
	evaluator.sourceDepth--
	evaluator.positional = previousPositionals
	if flow == virtualShellReturn {
		return status, virtualShellContinue
	}
	return status, flow
}

func isVirtualShellBuiltin(name string) bool {
	switch name {
	case ":", "[", "[[", "break", "cd", "command", "echo", "eval", "exec", "exit", "false",
		"printf", "return", "shift", "test", "true", "unset", "export", "local", "read", "source":
		return true
	default:
		return false
	}
}

func (evaluator *virtualShellEvaluator) evalUnset(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) > 32 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("unset: too many variable names\n"))
		return 2, virtualShellContinue
	}
	for _, name := range arguments {
		if !validVirtualShellVariableName(name) {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("unset: invalid variable name\n"))
			return 2, virtualShellContinue
		}
	}
	for _, name := range arguments {
		delete(evaluator.session.environment, name)
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalMkdir(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	filesystem, ok := evaluator.session.filesystem.(VirtualMkdirFileSystem)
	if !ok {
		return evaluator.evalGuestShellScript("mkdir", arguments, result)
	}
	if len(arguments) != 2 || arguments[0] != "-p" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("mkdir: only mkdir -p PATH is supported\n"))
		return 2, virtualShellContinue
	}
	ruta, err := evaluator.resolveVirtualShellMutationPath(arguments[1])
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("mkdir: invalid guest path\n"))
		return 2, virtualShellContinue
	}
	if err := filesystem.MkdirAll(ruta); err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("mkdir: cannot create guest directory\n"))
		return 1, virtualShellContinue
	}
	setVirtualShellTracePath(result, "mkdir", ruta)
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalRemove(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	filesystem, ok := evaluator.session.filesystem.(VirtualRemoveFileSystem)
	if !ok {
		return evaluator.evalGuestShellScript("rm", arguments, result)
	}
	if len(arguments) != 2 || arguments[0] != "-f" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("rm: only rm -f PATH is supported\n"))
		return 2, virtualShellContinue
	}
	ruta, err := evaluator.resolveVirtualShellMutationPath(arguments[1])
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("rm: invalid guest path\n"))
		return 2, virtualShellContinue
	}
	if err := filesystem.RemoveFile(ruta); err != nil && !errors.Is(err, fs.ErrNotExist) {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("rm: cannot remove guest file\n"))
		return 1, virtualShellContinue
	}
	setVirtualShellTracePath(result, "rm", ruta)
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalCopy(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	filesystem, ok := evaluator.session.filesystem.(VirtualCopyFileSystem)
	if !ok {
		return evaluator.evalGuestShellScript("cp", arguments, result)
	}
	if len(arguments) != 3 || arguments[0] != "-a" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cp: only cp -a SOURCE DESTINATION is supported\n"))
		return 2, virtualShellContinue
	}
	source, err := evaluator.resolveVirtualShellMutationPath(arguments[1])
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cp: invalid guest source path\n"))
		return 2, virtualShellContinue
	}
	destination, err := evaluator.resolveVirtualShellMutationPath(arguments[2])
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cp: invalid guest destination path\n"))
		return 2, virtualShellContinue
	}
	if err := filesystem.CopyFile(source, destination); err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cp: cannot copy guest file\n"))
		return 1, virtualShellContinue
	}
	setVirtualShellTracePath(result, "cp", destination)
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalCat(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 1 || arguments[0] == "" || len(arguments[0]) > maxVirtualShellPathBytes {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cat: only one bounded guest path is supported\n"))
		return 2, virtualShellContinue
	}
	ruta := arguments[0]
	if strings.IndexByte(ruta, 0) >= 0 {
		return 2, virtualShellContinue
	}
	if pseudo, ok := evaluator.session.filesystem.(VirtualPseudoFileSystem); ok {
		contenido, found, err := pseudo.ReadPseudoFile(ruta)
		if found {
			if err != nil || len(contenido) > maxVirtualShellASTOutput {
				return 1, virtualShellContinue
			}
			result.stdout = appendBoundedShellOutput(result.stdout, contenido)
			return 0, virtualShellContinue
		}
	}
	filesystem := evaluator.session.filesystem
	if filesystem == nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cat: guest filesystem is unavailable\n"))
		return 126, virtualShellContinue
	}
	if !path.IsAbs(ruta) {
		ruta = path.Join(evaluator.session.workingDir, ruta)
	}
	contenido, err := filesystem.ReadFile(path.Clean(ruta))
	if err != nil || len(contenido) > maxVirtualShellASTOutput {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cat: cannot read guest file\n"))
		return 1, virtualShellContinue
	}
	result.stdout = appendBoundedShellOutput(result.stdout, contenido)
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) resolveVirtualShellMutationPath(value string) (string, error) {
	if value == "" || len(value) > maxVirtualShellPathBytes || strings.IndexByte(value, 0) >= 0 {
		return "", fs.ErrInvalid
	}
	if !path.IsAbs(value) {
		value = path.Join(evaluator.session.workingDir, value)
	}
	value = path.Clean(value)
	if len(value) > maxVirtualShellPathBytes {
		return "", fs.ErrInvalid
	}
	return value, nil
}

func setVirtualShellTracePath(result *virtualShellResult, name, guestPath string) {
	if result != nil && result.traceIndex >= 0 && result.traceIndex == len(result.dispatched)-1 &&
		result.dispatched[result.traceIndex].Name == name {
		result.dispatched[result.traceIndex].Path = guestPath
	}
}

// evalBoundedAssignment handles the indirect variable-copy assignment used by Termux's real
// termux-exec shell library. It deliberately accepts one plain assignment AST and rejects command
// execution, redirections, substitutions, and multi-statement eval input.
func (evaluator *virtualShellEvaluator) evalBoundedAssignment(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 1 || len(arguments[0]) == 0 || len(arguments[0]) > 4096 || strings.IndexByte(arguments[0], 0) >= 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("eval: only one bounded variable assignment is supported\n"))
		return 2, virtualShellContinue
	}
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxSourceBytes = 4096
	limits.MaxASTNodes = 64
	limits.MaxNesting = 16
	limits.MaxParserNesting = 8
	parsed, err := ParseVirtualShellScriptWithLimits([]byte(arguments[0]), "<guest-eval>", limits)
	if err != nil || parsed == nil || parsed.File == nil || len(parsed.File.Stmts) != 1 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("eval: unsupported assignment syntax\n"))
		return 2, virtualShellContinue
	}
	statement := parsed.File.Stmts[0]
	call, ok := statement.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) != 0 || len(call.Assigns) != 1 || len(statement.Redirs) != 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("eval: only a single variable assignment is supported\n"))
		return 2, virtualShellContinue
	}
	assignment := call.Assigns[0]
	if assignment == nil || assignment.Name == nil || !validVirtualShellVariableName(assignment.Name.Value) ||
		assignment.Value == nil || !safeVirtualShellEvalWord(assignment.Value, 0) {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("eval: assignment contains unsupported expansion\n"))
		return 2, virtualShellContinue
	}
	return evaluator.evalCall(call, result)
}

func validVirtualShellVariableName(name string) bool {
	if name == "" || len(name) > 128 || !(name[0] == '_' || name[0] >= 'a' && name[0] <= 'z' || name[0] >= 'A' && name[0] <= 'Z') {
		return false
	}
	for index := 1; index < len(name); index++ {
		char := name[index]
		if !(char == '_' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9') {
			return false
		}
	}
	return true
}

func safeVirtualShellEvalWord(word *syntax.Word, depth int) bool {
	if word == nil || depth > 16 || len(word.Parts) > 64 {
		return false
	}
	for _, part := range word.Parts {
		switch node := part.(type) {
		case *syntax.Lit, *syntax.SglQuoted:
			continue
		case *syntax.DblQuoted:
			if node == nil || len(node.Parts) > 64 {
				return false
			}
			for _, child := range node.Parts {
				if !safeVirtualShellEvalPart(child, depth+1) {
					return false
				}
			}
		case *syntax.ParamExp:
			if !safeVirtualShellEvalPart(node, depth+1) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func safeVirtualShellEvalPart(part syntax.WordPart, depth int) bool {
	if depth > 16 {
		return false
	}
	switch node := part.(type) {
	case *syntax.Lit, *syntax.SglQuoted:
		return true
	case *syntax.DblQuoted:
		if node == nil || len(node.Parts) > 64 {
			return false
		}
		for _, child := range node.Parts {
			if !safeVirtualShellEvalPart(child, depth+1) {
				return false
			}
		}
		return true
	case *syntax.ParamExp:
		if node == nil || node.Param == nil || node.Excl {
			return false
		}
		if node.Exp == nil {
			return true
		}
		switch node.Exp.Op.String() {
		case "-", ":-", "#", "##", "%", "%%":
			return node.Exp.Word == nil || safeVirtualShellEvalWord(node.Exp.Word, depth+1)
		default:
			return false
		}
	default:
		return false
	}
}

func (evaluator *virtualShellEvaluator) evalCase(clause *syntax.CaseClause, result *virtualShellResult) (int, virtualShellFlow) {
	if clause == nil || clause.Word == nil || len(clause.Items) > maxVirtualShellCaseItems {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: case clause exceeds supported form or item limit\n"))
		return 124, virtualShellExit
	}
	value, _, _, err := evaluator.evalWord(clause.Word, result)
	if err != nil || len(value) != 1 || len(value[0]) > maxVirtualShellPathBytes {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: unsupported case value expansion\n"))
		return 2, virtualShellContinue
	}
	for _, item := range clause.Items {
		if item == nil || item.Op != syntax.Break || len(item.Patterns) == 0 || len(item.Patterns) > maxVirtualShellCaseItems {
			return evaluator.unsupported(result, "case item operator or pattern count")
		}
		for _, word := range item.Patterns {
			patterns, _, _, err := evaluator.evalWord(word, result)
			if err != nil || len(patterns) != 1 || len(patterns[0]) > maxVirtualShellPathBytes {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: unsupported case pattern expansion\n"))
				return 2, virtualShellContinue
			}
			matched, err := matchVirtualShellCasePattern(value[0], patterns[0])
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: invalid case pattern\n"))
				return 2, virtualShellContinue
			}
			if matched {
				return evaluator.evalStatements(item.Stmts, result)
			}
		}
	}
	return 0, virtualShellContinue
}

func matchVirtualShellCasePattern(value, pattern string) (bool, error) {
	// Bash uses [!...] for a negated character class; Go's path.Match spells it [^...].
	if strings.IndexByte(value, 0) >= 0 || strings.IndexByte(pattern, 0) >= 0 {
		return false, fmt.Errorf("NUL in shell pattern")
	}
	pattern = strings.ReplaceAll(pattern, "[!", "[^")
	// path.Match reserves slash as a path separator; Bash case/parameter patterns treat it like
	// any other character. NUL cannot occur in a shell word, so it is a safe temporary sentinel.
	value = strings.ReplaceAll(value, "/", "\x00")
	pattern = strings.ReplaceAll(pattern, "/", "\x00")
	return path.Match(pattern, value)
}

func (evaluator *virtualShellEvaluator) evalGetprop(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	properties, ok := evaluator.session.filesystem.(VirtualSystemPropertyFileSystem)
	if !ok {
		return evaluator.evalGuestShellScript("getprop", arguments, result)
	}
	if len(arguments) != 1 || arguments[0] == "" || len(arguments[0]) > 256 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("getprop: only one bounded property name is supported\n"))
		return 2, virtualShellContinue
	}
	value, found := properties.GetSystemProperty(arguments[0])
	if !found || len(value) > maxVirtualShellPathBytes || strings.ContainsAny(value, "\x00\r\n") {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("getprop: property is unsupported by the virtual device\n"))
		return 2, virtualShellContinue
	}
	result.stdout = appendBoundedShellOutput(result.stdout, []byte(value+"\n"))
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalGuestShellScript(name string, arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if evaluator.scriptDepth >= maxVirtualShellScriptExecDepth {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("apkc: nested guest shell depth exceeds %d\n", maxVirtualShellScriptExecDepth)))
		return 124, virtualShellExit
	}
	scriptPath := name
	if !strings.Contains(name, "/") {
		resolved, found, hasNonExecutable, err := evaluator.resolveVirtualShellPATH(name)
		if err != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: "+err.Error()+"\n"))
			return 124, virtualShellExit
		}
		if !found {
			if hasNonExecutable {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte(name+": permission denied\n"))
				return 126, virtualShellContinue
			}
			result.stderr = appendBoundedShellOutput(result.stderr, []byte(name+": command not found\n"))
			return 127, virtualShellContinue
		}
		scriptPath = resolved
	}
	if len(arguments) > 256 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: guest script exceeds argument limit\n"))
		return 124, virtualShellExit
	}
	for _, argument := range arguments {
		if len(argument) > maxVirtualShellPathBytes || strings.IndexByte(argument, 0) >= 0 {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: guest script argument exceeds byte limit\n"))
			return 124, virtualShellExit
		}
	}
	if evaluator.session.filesystem == nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(name+": guest filesystem is unavailable\n"))
		return 126, virtualShellContinue
	}
	if !path.IsAbs(scriptPath) {
		scriptPath = path.Join(evaluator.session.workingDir, scriptPath)
	}
	scriptPath = path.Clean(scriptPath)
	if len(scriptPath) > maxVirtualShellPathBytes {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: guest script path exceeds byte limit\n"))
		return 126, virtualShellContinue
	}
	stat, supported := evaluator.session.filesystem.(VirtualStatFileSystem)
	if !supported {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(scriptPath+": guest filesystem does not provide executable metadata\n"))
		return 126, virtualShellContinue
	}
	info, err := stat.Stat(scriptPath)
	if errors.Is(err, fs.ErrNotExist) {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": command not found\n"))
		return 127, virtualShellContinue
	}
	if err != nil {
		message := "cannot execute guest file"
		if errors.Is(err, fs.ErrPermission) {
			message = "permission denied"
		}
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": "+message+"\n"))
		return 126, virtualShellContinue
	}
	if info.IsDir {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": is a directory\n"))
		return 126, virtualShellContinue
	}
	if !info.IsExecutable {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": permission denied\n"))
		return 126, virtualShellContinue
	}
	source, err := readVirtualExecutable(evaluator.session.filesystem, scriptPath)
	if errors.Is(err, ErrVirtualShellSourceTooLarge) {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("%s: script exceeds %d-byte limit\n", scriptPath, MaxVirtualShellSourceBytes)))
		return 2, virtualShellContinue
	}
	if errors.Is(err, fs.ErrNotExist) {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": command not found\n"))
		return 127, virtualShellContinue
	}
	if err != nil {
		message := "cannot execute guest file"
		if errors.Is(err, fs.ErrPermission) {
			message = "permission denied"
		}
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": "+message+"\n"))
		return 126, virtualShellContinue
	}
	if isELF(source) {
		if evaluator.session.processLink == nil {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte(scriptPath+": guest ELF execution is not implemented\n"))
			return 126, virtualShellContinue
		}
		parentPID, _ := virtualShellProcessIdentity(evaluator.session)
		childPID := virtualShellChildPID(parentPID)
		childRequest := VirtualSubprocessRequest{
			Executable: scriptPath, WorkingDirectory: evaluator.session.workingDir,
			Arguments:   append([]string{name}, arguments...),
			Environment: environmentEntries(evaluator.session.environment),
			GuestUID:    evaluator.session.guestUID, GuestPID: childPID,
			GuestPPID: parentPID, Filesystem: evaluator.session.filesystem,
			Terminal: evaluator.session.terminal, TerminalRows: evaluator.session.terminalRows,
			TerminalColumns:    evaluator.session.terminalColumns,
			ProcessLinkOptions: evaluator.session.processLink,
		}
		child := runLinkedVirtualExecutableBytes(childRequest, scriptPath, childRequest.Arguments, source)
		result.stdout = appendBoundedShellOutput(result.stdout, child.stdout)
		result.stderr = appendBoundedShellOutput(result.stderr, child.stderr)
		appendVirtualProcessMetadata(result, child)
		if child.running && child.session != nil {
			evaluator.session.linkedExecution = child.session.linkedExecution
			result.running = true
			result.session = evaluator.session
			return child.exitCode, virtualShellSuspend
		}
		return child.exitCode, virtualShellContinue
	}
	if len(source) > MaxVirtualShellSourceBytes {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("%s: script exceeds %d-byte limit\n", scriptPath, MaxVirtualShellSourceBytes)))
		return 2, virtualShellContinue
	}
	lineEnd := bytes.IndexByte(source, '\n')
	if lineEnd < 0 {
		lineEnd = len(source)
	}
	firstLine := strings.TrimSuffix(string(source[:lineEnd]), "\r")
	if !strings.HasPrefix(firstLine, "#!") {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(scriptPath+": cannot execute guest file\n"))
		return 126, virtualShellContinue
	}
	interpreter := strings.Fields(strings.TrimSpace(strings.TrimPrefix(firstLine, "#!")))
	if len(interpreter) != 1 || !path.IsAbs(interpreter[0]) || path.Base(interpreter[0]) != "sh" ||
		!strings.HasSuffix(path.Clean(interpreter[0]), "/bin/sh") {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(scriptPath+": unsupported guest script interpreter\n"))
		return 126, virtualShellContinue
	}
	if len(evaluator.session.environment) > maxVirtualShellChildEnvEntries {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: guest script environment exceeds entry limit\n"))
		return 124, virtualShellExit
	}
	environmentBytes := 0
	for key, value := range evaluator.session.environment {
		if len(key)+len(value) > maxVirtualShellChildEnvBytes-environmentBytes {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("apkc: guest script environment exceeds byte limit\n"))
			return 124, virtualShellExit
		}
		environmentBytes += len(key) + len(value)
	}
	childEnvironment := make(map[string]string, len(evaluator.session.environment)+1)
	for key, value := range evaluator.session.environment {
		childEnvironment[key] = value
	}
	childEnvironment["0"] = scriptPath
	parentPID, _ := virtualShellProcessIdentity(evaluator.session)
	childPID := virtualShellChildPID(parentPID)
	child := &virtualShellSession{
		name: "sh", environment: childEnvironment, workingDir: evaluator.session.workingDir,
		filesystem: evaluator.session.filesystem, processLink: evaluator.session.processLink,
		guestUID: evaluator.session.guestUID, guestPID: childPID, guestPPID: parentPID,
		terminal: evaluator.session.terminal, terminalRows: evaluator.session.terminalRows,
		terminalColumns: evaluator.session.terminalColumns,
		positional:      append([]string(nil), arguments...), scriptDepth: evaluator.scriptDepth + 1,
	}
	childResult := child.executeASTScript(string(source), scriptPath, false)
	result.stdout = appendBoundedShellOutput(result.stdout, childResult.stdout)
	result.stderr = appendBoundedShellOutput(result.stderr, childResult.stderr)
	appendVirtualShellTrace(result, childResult.dispatched)
	appendVirtualProcessMetadata(result, childResult)
	return childResult.exitCode, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) resolveVirtualShellPATH(command string) (string, bool, bool, error) {
	if command == "" || len(command) > maxVirtualShellPathBytes || strings.IndexByte(command, 0) >= 0 {
		return "", false, false, fmt.Errorf("invalid guest command name")
	}
	filesystem, ok := evaluator.session.filesystem.(VirtualStatFileSystem)
	if !ok {
		return "", false, false, nil
	}
	searchPath := evaluator.session.environment["PATH"]
	if len(searchPath) > maxVirtualShellPATHBytes || strings.IndexByte(searchPath, 0) >= 0 {
		return "", false, false, fmt.Errorf("guest PATH exceeds %d-byte limit", maxVirtualShellPATHBytes)
	}
	entries := strings.Split(searchPath, ":")
	if len(entries) > maxVirtualShellPATHEntries {
		return "", false, false, fmt.Errorf("guest PATH exceeds %d-entry limit", maxVirtualShellPATHEntries)
	}
	hasNonExecutable := false
	for _, directory := range entries {
		if directory == "" {
			directory = evaluator.session.workingDir
		} else if !path.IsAbs(directory) {
			directory = path.Join(evaluator.session.workingDir, directory)
		}
		candidate := path.Clean(path.Join(directory, command))
		if len(candidate) > maxVirtualShellPathBytes {
			continue
		}
		info, err := filesystem.Stat(candidate)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
			continue
		}
		if err != nil {
			return "", false, false, fmt.Errorf("stat guest PATH candidate: %w", err)
		}
		if info.IsDir || !info.IsExecutable {
			hasNonExecutable = true
			continue
		}
		return candidate, true, hasNonExecutable, nil
	}
	return "", false, hasNonExecutable, nil
}

func (evaluator *virtualShellEvaluator) evalChmod(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 2 || arguments[0] != "u+x" || arguments[1] == "" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("chmod: only chmod u+x PATH is supported\n"))
		return 2, virtualShellContinue
	}
	filesystem, ok := evaluator.session.filesystem.(VirtualOwnerExecuteFileSystem)
	if !ok {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte("chmod: guest filesystem does not support owner execute mode\n"))
		return 127, virtualShellContinue
	}
	ruta := arguments[1]
	if len(ruta) > maxVirtualShellPathBytes || strings.IndexByte(ruta, 0) >= 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("chmod: invalid guest path\n"))
		return 1, virtualShellContinue
	}
	if !path.IsAbs(ruta) {
		ruta = path.Join(evaluator.session.workingDir, ruta)
	}
	ruta = path.Clean(ruta)
	if err := filesystem.ChmodOwnerExecute(ruta); err != nil {
		message := "Operation not permitted"
		switch {
		case errors.Is(err, fs.ErrNotExist):
			message = "No such file or directory"
		case errors.Is(err, fs.ErrPermission):
			message = "Permission denied"
		case errors.Is(err, fs.ErrInvalid):
			message = "Invalid argument"
		case errors.Is(err, syscall.EISDIR):
			message = "Is a directory"
		}
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("chmod: %q: %s\n", ruta, message)))
		return 1, virtualShellContinue
	}
	if len(result.dispatched) != 0 && result.dispatched[len(result.dispatched)-1].Name == "chmod" {
		result.dispatched[len(result.dispatched)-1].Path = ruta
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalCD(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 1 || arguments[0] == "" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cd: only cd PATH is supported\n"))
		return 2, virtualShellContinue
	}
	stat, ok := evaluator.session.filesystem.(VirtualStatFileSystem)
	if !ok {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte("cd: guest filesystem does not support directory checks\n"))
		return 127, virtualShellContinue
	}
	target := arguments[0]
	if len(target) > maxVirtualShellPathBytes || strings.IndexByte(target, 0) >= 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("cd: invalid guest path\n"))
		return 1, virtualShellContinue
	}
	if !path.IsAbs(target) {
		target = path.Join(evaluator.session.workingDir, target)
	}
	target = path.Clean(target)
	info, err := stat.Stat(target)
	if err != nil {
		message := "Operation not permitted"
		switch {
		case errors.Is(err, fs.ErrNotExist):
			message = "No such file or directory"
		case errors.Is(err, fs.ErrPermission):
			message = "Permission denied"
		case errors.Is(err, fs.ErrInvalid):
			message = "Invalid argument"
		}
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("cd: %q: %s\n", target, message)))
		return 1, virtualShellContinue
	}
	if !info.IsDir {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("cd: %q: Not a directory\n", target)))
		return 1, virtualShellContinue
	}
	evaluator.session.workingDir = target
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalLN(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 3 || arguments[0] != "-s" || arguments[1] == "" || arguments[2] == "" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("ln: usage: ln -s TARGET LINK_NAME\n"))
		return 2, virtualShellContinue
	}
	filesystem, ok := evaluator.session.filesystem.(VirtualSymlinkFileSystem)
	if !ok {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("ln: guest filesystem does not support symbolic links\n"))
		return 127, virtualShellContinue
	}
	linkpath := arguments[2]
	if !path.IsAbs(linkpath) {
		linkpath = path.Join(evaluator.session.workingDir, linkpath)
	}
	err := filesystem.Symlink(arguments[1], path.Clean(linkpath))
	if err == nil {
		return 0, virtualShellContinue
	}
	message := "Operation not permitted"
	switch {
	case errors.Is(err, fs.ErrExist):
		message = "File exists"
	case errors.Is(err, fs.ErrNotExist):
		message = "No such file or directory"
	case errors.Is(err, fs.ErrPermission):
		message = "Permission denied"
	case errors.Is(err, fs.ErrInvalid):
		message = "Invalid argument"
	case errors.Is(err, syscall.ENOTDIR):
		message = "Not a directory"
	case errors.Is(err, fs.ErrClosed):
		message = "Bad file descriptor"
	}
	result.stderr = appendBoundedShellOutput(result.stderr,
		[]byte(fmt.Sprintf("ln: failed to create symbolic link %q: %s\n", linkpath, message)))
	return 1, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalUpdateAlternatives(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	filesystem, supported := evaluator.session.filesystem.(VirtualAlternativeFileSystem)
	if !supported {
		return evaluator.evalGuestShellScript("update-alternatives", arguments, result)
	}
	if len(arguments) != 5 || arguments[0] != "--install" {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte("update-alternatives: only --install LINK NAME TARGET PRIORITY is supported\n"))
		return 2, virtualShellContinue
	}
	link, name, target := arguments[1], arguments[2], arguments[3]
	if len(link) == 0 || len(link) > maxVirtualShellPathBytes || !path.IsAbs(link) || path.Clean(link) != link ||
		len(target) == 0 || len(target) > maxVirtualShellPathBytes || !path.IsAbs(target) || path.Clean(target) != target ||
		len(name) == 0 || len(name) > 128 || name != path.Base(name) || strings.IndexByte(name, 0) >= 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("update-alternatives: invalid --install paths or name\n"))
		return 2, virtualShellContinue
	}
	for _, char := range name {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' ||
			char == '+' || char == '_' || char == '.' || char == '-') {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("update-alternatives: invalid --install name\n"))
			return 2, virtualShellContinue
		}
	}
	if name != path.Base(link) {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("update-alternatives: alternative name must match the link basename\n"))
		return 2, virtualShellContinue
	}
	priority, err := strconv.ParseInt(arguments[4], 10, 32)
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("update-alternatives: invalid priority\n"))
		return 2, virtualShellContinue
	}
	if err := filesystem.InstallAlternative(name, link, target, int32(priority)); err != nil {
		message := "operation not permitted"
		switch {
		case errors.Is(err, fs.ErrExist):
			message = "alternative group conflicts with existing ROM state"
		case errors.Is(err, fs.ErrNotExist):
			message = "target or state parent does not exist"
		case errors.Is(err, fs.ErrPermission):
			message = "path is outside the app ROM or target is not executable"
		case errors.Is(err, fs.ErrInvalid):
			message = "alternative state limit exceeded or invalid guest path"
		case errors.Is(err, syscall.ENOTDIR):
			message = "state parent is not a directory"
		}
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("update-alternatives: cannot install %s: %s\n", link, message)))
		return 1, virtualShellContinue
	}
	if len(result.dispatched) != 0 && result.dispatched[len(result.dispatched)-1].Name == "update-alternatives" {
		result.dispatched[len(result.dispatched)-1].Path = link
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) callFunction(function *syntax.FuncDecl, arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if evaluator.functionDepth >= maxVirtualShellASTFunctionDepth {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte("bash: virtual shell function depth exceeded\n"))
		return 124, virtualShellContinue
	}
	previousPositionals := evaluator.positional
	evaluator.positional = append([]string(nil), arguments...)
	evaluator.functionDepth++
	evaluator.localScopes = append(evaluator.localScopes, make(map[string]virtualShellScopeValue))
	status, flow := evaluator.evalStmt(function.Body, result)
	scope := evaluator.localScopes[len(evaluator.localScopes)-1]
	evaluator.localScopes = evaluator.localScopes[:len(evaluator.localScopes)-1]
	for name, previous := range scope {
		if previous.existed {
			evaluator.session.environment[name] = previous.value
		} else {
			delete(evaluator.session.environment, name)
		}
	}
	evaluator.functionDepth--
	evaluator.positional = previousPositionals
	if flow == virtualShellReturn {
		flow = virtualShellContinue
	}
	return status, flow
}

func (evaluator *virtualShellEvaluator) declareLocal(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if evaluator.functionDepth == 0 || len(evaluator.localScopes) == 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: local: can only be used in a function\n"))
		return 1, virtualShellContinue
	}
	for _, argument := range arguments {
		name, value, hasValue := strings.Cut(argument, "=")
		if name == "" {
			return 1, virtualShellContinue
		}
		scope := evaluator.localScopes[len(evaluator.localScopes)-1]
		if _, alreadyLocal := scope[name]; !alreadyLocal {
			previous, existed := evaluator.session.environment[name]
			scope[name] = virtualShellScopeValue{value: previous, existed: existed}
		}
		if hasValue {
			evaluator.session.environment[name] = value
		} else if _, exists := evaluator.session.environment[name]; !exists {
			evaluator.session.environment[name] = ""
		}
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) exportVariables(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	for _, argument := range arguments {
		name, value, hasValue := strings.Cut(argument, "=")
		if name == "" {
			return 1, virtualShellContinue
		}
		if hasValue {
			evaluator.session.environment[name] = value
		} else if _, exists := evaluator.session.environment[name]; !exists {
			evaluator.session.environment[name] = ""
		}
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalEcho(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	result.stdout = appendBoundedShellOutput(result.stdout, []byte(strings.Join(arguments, " ")))
	result.stdout = appendBoundedShellOutput(result.stdout, []byte("\n"))
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalID(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) == 1 && arguments[0] == "-u" {
		result.stdout = appendBoundedShellOutput(result.stdout, []byte(strconv.FormatInt(int64(evaluator.session.guestUID), 10)+"\n"))
		return 0, virtualShellContinue
	}
	result.stderr = appendBoundedShellOutput(result.stderr, []byte("id: unsupported arguments\n"))
	return 2, virtualShellContinue
}

// evalDpkg implements only the version query needed by the Termux bootstrap. Its version comes
// from the guest dpkg status database; it never attempts to load or execute the ARM64 ELF.
func (evaluator *virtualShellEvaluator) evalDpkg(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) == 4 && arguments[0] == "--compare-versions" {
		comparison, err := compareDebianVersions(arguments[1], arguments[3])
		if err != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("dpkg: "+err.Error()+"\n"))
			return 2, virtualShellContinue
		}
		matched := false
		switch arguments[2] {
		case "lt", "<<":
			matched = comparison < 0
		case "le", "<=":
			matched = comparison <= 0
		case "eq", "=":
			matched = comparison == 0
		case "ne", "!=":
			matched = comparison != 0
		case "ge", ">=":
			matched = comparison >= 0
		case "gt", ">>":
			matched = comparison > 0
		default:
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("dpkg: invalid version comparison operator "+arguments[2]+"\n"))
			return 2, virtualShellContinue
		}
		if matched {
			return 0, virtualShellContinue
		}
		return 1, virtualShellContinue
	}
	if len(arguments) != 1 || (arguments[0] != "--version" && arguments[0] != "--print-architecture") {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("dpkg: unsupported arguments in virtual shell: %q\n", arguments)))
		return 2, virtualShellContinue
	}
	if len(evaluator.session.environment["TERMUX_PREFIX"]) == 0 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("dpkg: TERMUX_PREFIX is not set\n"))
		return 1, virtualShellContinue
	}
	filesystem := evaluator.session.filesystem
	if filesystem == nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("dpkg: guest filesystem is unavailable\n"))
		return 1, virtualShellContinue
	}
	statusPath := path.Join(evaluator.session.environment["TERMUX_PREFIX"], "var/lib/dpkg/status")
	status, err := filesystem.ReadFile(statusPath)
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("dpkg: cannot read guest package status\n"))
		return 1, virtualShellContinue
	}
	if len(status) > maxVirtualShellASTOutput {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("dpkg: guest package status exceeds byte limit\n"))
		return 1, virtualShellContinue
	}
	version, architecture, found := virtualDpkgVersionFromStatus(status)
	if !found {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("dpkg: package status has no installed dpkg version\n"))
		return 1, virtualShellContinue
	}
	if arguments[0] == "--print-architecture" {
		result.stdout = appendBoundedShellOutput(result.stdout, []byte(architecture+"\n"))
		return 0, virtualShellContinue
	}
	output := fmt.Sprintf("Debian 'dpkg' package management program version %s (%s).\n", version, architecture) +
		"This is free software; see the GNU General Public License version 2 or later for copying conditions.\n" +
		"There is NO warranty.\n"
	result.stdout = appendBoundedShellOutput(result.stdout, []byte(output))
	return 0, virtualShellContinue
}

func compareDebianVersions(left, right string) (int, error) {
	const maximumVersionBytes = 256
	if len(left) == 0 || len(right) == 0 || len(left) > maximumVersionBytes || len(right) > maximumVersionBytes {
		return 0, fmt.Errorf("version operands must contain 1..%d bytes", maximumVersionBytes)
	}
	for _, value := range []string{left, right} {
		for index := 0; index < len(value); index++ {
			character := value[index]
			if !(character >= '0' && character <= '9' || character >= 'A' && character <= 'Z' ||
				character >= 'a' && character <= 'z' || strings.ContainsRune(".+:~-", rune(character))) {
				return 0, fmt.Errorf("version operand contains unsupported byte")
			}
		}
	}
	leftEpoch, leftUpstream, leftRevision, err := splitDebianVersion(left)
	if err != nil {
		return 0, err
	}
	rightEpoch, rightUpstream, rightRevision, err := splitDebianVersion(right)
	if err != nil {
		return 0, err
	}
	if comparison := compareDecimalStrings(leftEpoch, rightEpoch); comparison != 0 {
		return comparison, nil
	}
	if comparison := compareDebianVersionPart(leftUpstream, rightUpstream); comparison != 0 {
		return comparison, nil
	}
	return compareDebianVersionPart(leftRevision, rightRevision), nil
}

func splitDebianVersion(version string) (epoch, upstream, revision string, err error) {
	epoch, rest := "0", version
	if index := strings.IndexByte(version, ':'); index >= 0 {
		if index == 0 {
			return "", "", "", fmt.Errorf("version operand has an empty epoch")
		}
		epoch = version[:index]
		for index := range epoch {
			if epoch[index] < '0' || epoch[index] > '9' {
				return "", "", "", fmt.Errorf("version epoch must be numeric")
			}
		}
		rest = version[index+1:]
	}
	if index := strings.LastIndexByte(rest, '-'); index >= 0 {
		upstream, revision = rest[:index], rest[index+1:]
		if upstream == "" || revision == "" {
			return "", "", "", fmt.Errorf("version operand has an empty upstream or revision")
		}
	} else {
		upstream, revision = rest, "0"
	}
	return epoch, upstream, revision, nil
}

func compareDecimalStrings(left, right string) int {
	left = strings.TrimLeft(left, "0")
	right = strings.TrimLeft(right, "0")
	if len(left) < len(right) {
		return -1
	}
	if len(left) > len(right) {
		return 1
	}
	return strings.Compare(left, right)
}

func compareDebianVersionPart(left, right string) int {
	for left != "" || right != "" {
		for len(left) > 0 && (left[0] < '0' || left[0] > '9') ||
			len(right) > 0 && (right[0] < '0' || right[0] > '9') {
			leftOrder, rightOrder := 0, 0
			if len(left) > 0 && (left[0] < '0' || left[0] > '9') {
				leftOrder = debianVersionCharacterOrder(left[0])
			}
			if len(right) > 0 && (right[0] < '0' || right[0] > '9') {
				rightOrder = debianVersionCharacterOrder(right[0])
			}
			if leftOrder < rightOrder {
				return -1
			}
			if leftOrder > rightOrder {
				return 1
			}
			if len(left) > 0 && (left[0] < '0' || left[0] > '9') {
				left = left[1:]
			}
			if len(right) > 0 && (right[0] < '0' || right[0] > '9') {
				right = right[1:]
			}
		}
		leftDigits := strings.TrimLeftFunc(left, func(character rune) bool { return character >= '0' && character <= '9' })
		rightDigits := strings.TrimLeftFunc(right, func(character rune) bool { return character >= '0' && character <= '9' })
		leftNumber := left[:len(left)-len(leftDigits)]
		rightNumber := right[:len(right)-len(rightDigits)]
		leftNumber = strings.TrimLeft(leftNumber, "0")
		rightNumber = strings.TrimLeft(rightNumber, "0")
		if len(leftNumber) < len(rightNumber) {
			return -1
		}
		if len(leftNumber) > len(rightNumber) {
			return 1
		}
		if comparison := strings.Compare(leftNumber, rightNumber); comparison != 0 {
			return comparison
		}
		left, right = leftDigits, rightDigits
	}
	return 0
}

func debianVersionCharacterOrder(character byte) int {
	switch {
	case character == '~':
		return -1
	case character == 0:
		return 0
	case character >= 'A' && character <= 'Z', character >= 'a' && character <= 'z':
		return int(character)
	default:
		return int(character) + 256
	}
}

func virtualDpkgVersionFromStatus(status []byte) (string, string, bool) {
	packageName, version, architecture, installed := "", "", "", false
	finishRecord := func() (string, string, bool) {
		if packageName != "dpkg" || version == "" || architecture == "" || !installed {
			return "", "", false
		}
		if epoch := strings.IndexByte(version, ':'); epoch >= 0 {
			version = version[epoch+1:]
		}
		if revision := strings.LastIndexByte(version, '-'); revision > 0 {
			version = version[:revision]
		}
		if matched, _ := regexp.MatchString(`^[0-9][A-Za-z0-9.+~:_-]*$`, version); !matched {
			return "", "", false
		}
		if matched, _ := regexp.MatchString(`^[A-Za-z0-9_-]+$`, architecture); !matched {
			return "", "", false
		}
		return version, architecture, true
	}
	for _, line := range strings.Split(string(status), "\n") {
		if line == "" {
			if foundVersion, foundArchitecture, found := finishRecord(); found {
				return foundVersion, foundArchitecture, true
			}
			packageName, version, architecture, installed = "", "", "", false
			continue
		}
		field, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch field {
		case "Package":
			packageName = value
		case "Version":
			version = value
		case "Architecture":
			architecture = value
		case "Status":
			installed = value == "install ok installed"
		}
	}
	if foundVersion, foundArchitecture, found := finishRecord(); found {
		return foundVersion, foundArchitecture, true
	}
	return "", "", false
}

func (evaluator *virtualShellEvaluator) evalHead(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 2 || arguments[0] != "-n" || arguments[1] != "1" {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("head: only -n 1 is supported by the virtual shell\n"))
		return 2, virtualShellContinue
	}
	input := evaluator.pipelineInput
	if len(input) > maxVirtualShellASTOutput {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("head: pipeline input exceeds byte limit\n"))
		return 124, virtualShellContinue
	}
	if end := strings.IndexByte(string(input), '\n'); end >= 0 {
		input = input[:end+1]
	}
	result.stdout = appendBoundedShellOutput(result.stdout, input)
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalSed(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) != 2 || arguments[0] != "-E" || len(arguments[1]) > 4096 {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("sed: only bounded -E substitutions are supported by the virtual shell\n"))
		return 2, virtualShellContinue
	}
	pattern, replacement, global, err := parseVirtualSedSubstitution(arguments[1])
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("sed: "+err.Error()+"\n"))
		return 2, virtualShellContinue
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("sed: invalid expression\n"))
		return 2, virtualShellContinue
	}
	replacement, err = virtualSedReplacement(replacement)
	if err != nil {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("sed: invalid replacement\n"))
		return 2, virtualShellContinue
	}
	input := evaluator.pipelineInput
	if len(input) > maxVirtualShellASTOutput {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("sed: pipeline input exceeds byte limit\n"))
		return 124, virtualShellContinue
	}
	output := virtualSedApply(compiled, replacement, global, string(input))
	if len(output) > maxVirtualShellASTOutput {
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("sed: output exceeds byte limit\n"))
		return 124, virtualShellContinue
	}
	result.stdout = appendBoundedShellOutput(result.stdout, []byte(output))
	return 0, virtualShellContinue
}

func parseVirtualSedSubstitution(expression string) (pattern, replacement string, global bool, err error) {
	if !strings.HasPrefix(expression, "s/") {
		return "", "", false, fmt.Errorf("only s/pattern/replacement/ is supported")
	}
	parts := strings.SplitN(expression[2:], "/", 3)
	if len(parts) != 3 || parts[0] == "" || (parts[2] != "" && parts[2] != "g") {
		return "", "", false, fmt.Errorf("only bounded s/pattern/replacement/ is supported")
	}
	return parts[0], parts[1], parts[2] == "g", nil
}

func virtualSedReplacement(replacement string) (string, error) {
	var converted strings.Builder
	for index := 0; index < len(replacement); index++ {
		switch replacement[index] {
		case '\\':
			if index+1 >= len(replacement) {
				return "", fmt.Errorf("trailing escape")
			}
			index++
			next := replacement[index]
			if next >= '1' && next <= '9' {
				converted.WriteString("${")
				converted.WriteByte(next)
				converted.WriteByte('}')
			} else if next == '&' || next == '/' || next == '\\' {
				converted.WriteByte(next)
			} else {
				return "", fmt.Errorf("unsupported escape")
			}
		case '&':
			converted.WriteString("$0")
		case '$':
			converted.WriteString("$$")
		default:
			converted.WriteByte(replacement[index])
		}
	}
	return converted.String(), nil
}

func virtualSedApply(expression *regexp.Regexp, replacement string, global bool, input string) string {
	if input == "" {
		return ""
	}
	var output strings.Builder
	for input != "" {
		newline := strings.IndexByte(input, '\n')
		line := input
		hadNewline := false
		if newline >= 0 {
			line = input[:newline]
			input = input[newline+1:]
			hadNewline = true
		} else {
			input = ""
		}
		if global {
			line = expression.ReplaceAllString(line, replacement)
		} else if match := expression.FindStringSubmatchIndex(line); match != nil {
			line = string(expression.ExpandString(nil, replacement, line, match)) + line[match[1]:]
		}
		output.WriteString(line)
		if hadNewline || input == "" {
			output.WriteByte('\n')
		}
	}
	return output.String()
}

func (evaluator *virtualShellEvaluator) evalWord(word *syntax.Word, result *virtualShellResult) ([]string, int, bool, error) {
	if word == nil {
		return []string{""}, 0, false, nil
	}
	if len(word.Parts) == 1 {
		if quoted, ok := word.Parts[0].(*syntax.DblQuoted); ok && len(quoted.Parts) == 1 {
			if parameter, ok := quoted.Parts[0].(*syntax.ParamExp); ok && parameter.Param != nil && parameter.Param.Value == "@" {
				return append([]string(nil), evaluator.positional...), 0, false, nil
			}
		}
	}
	var value strings.Builder
	lastStatus, hadSubstitution := 0, false
	for index, part := range word.Parts {
		if index == 0 {
			if literal, ok := part.(*syntax.Lit); ok && (literal.Value == "~" || strings.HasPrefix(literal.Value, "~/")) {
				if home := evaluator.session.environment["HOME"]; home != "" {
					value.WriteString(home)
					value.WriteString(unescapeVirtualShellLiteral(strings.TrimPrefix(literal.Value, "~"), false))
					continue
				}
			}
		}
		text, status, substituted, err := evaluator.evalWordPart(part, result)
		if err != nil {
			return nil, status, substituted, err
		}
		value.WriteString(text)
		if substituted {
			lastStatus, hadSubstitution = status, true
		}
	}
	return []string{value.String()}, lastStatus, hadSubstitution, nil
}

func (evaluator *virtualShellEvaluator) evalWordPart(part syntax.WordPart, result *virtualShellResult) (string, int, bool, error) {
	return evaluator.evalWordPartContext(part, result, false)
}

func (evaluator *virtualShellEvaluator) evalWordPartContext(part syntax.WordPart, result *virtualShellResult, inDoubleQuotes bool) (string, int, bool, error) {
	switch node := part.(type) {
	case *syntax.Lit:
		return unescapeVirtualShellLiteral(node.Value, inDoubleQuotes), 0, false, nil
	case *syntax.SglQuoted:
		return node.Value, 0, false, nil
	case *syntax.DblQuoted:
		var value strings.Builder
		lastStatus, hadSubstitution := 0, false
		for _, child := range node.Parts {
			text, status, substituted, err := evaluator.evalWordPartContext(child, result, true)
			if err != nil {
				return "", status, substituted, err
			}
			value.WriteString(text)
			if substituted {
				lastStatus, hadSubstitution = status, true
			}
		}
		return value.String(), lastStatus, hadSubstitution, nil
	case *syntax.ParamExp:
		value, err := evaluator.expandParameter(node, result)
		return value, 0, false, err
	case *syntax.CmdSubst:
		var nested virtualShellResult
		status, flow := evaluator.evalStatements(node.Stmts, &nested)
		if flow == virtualShellExit {
			status = nested.exitCode
		}
		result.stderr = appendBoundedShellOutput(result.stderr, nested.stderr)
		appendVirtualShellTrace(result, nested.dispatched)
		appendVirtualProcessMetadata(result, nested)
		return strings.TrimRight(string(nested.stdout), "\n"), status, true, nil
	default:
		return "", 2, false, fmt.Errorf("expansion %T not implemented", part)
	}
}

func unescapeVirtualShellLiteral(value string, inDoubleQuotes bool) string {
	runes := []rune(value)
	var output strings.Builder
	output.Grow(len(value))
	for index := 0; index < len(runes); index++ {
		if runes[index] != '\\' || index+1 >= len(runes) {
			output.WriteRune(runes[index])
			continue
		}
		next := runes[index+1]
		if next == '\n' {
			index++
			continue
		}
		if !inDoubleQuotes || next == '$' || next == '`' || next == '"' || next == '\\' {
			output.WriteRune(next)
			index++
			continue
		}
		output.WriteRune('\\')
		output.WriteRune(next)
		index++
	}
	return output.String()
}

func (evaluator *virtualShellEvaluator) expandParameter(parameter *syntax.ParamExp, result *virtualShellResult) (string, error) {
	if parameter == nil || parameter.Param == nil {
		return "", nil
	}
	name := parameter.Param.Value
	value, exists := evaluator.parameterValue(name)
	if parameter.Excl {
		value, exists = evaluator.session.environment[value]
	}
	if parameter.Slice != nil {
		if parameter.Slice.Offset != nil {
			return "", fmt.Errorf("parameter slice offset not implemented")
		}
		length, ok := parameter.Slice.Length.(*syntax.UnaryArithm)
		if !ok || length.Op.String() != "-" {
			return "", fmt.Errorf("parameter slice form not implemented")
		}
		word, ok := length.X.(*syntax.Word)
		if !ok || len(word.Parts) != 1 {
			return "", fmt.Errorf("parameter slice length not implemented")
		}
		literal, ok := word.Parts[0].(*syntax.Lit)
		if !ok {
			return "", fmt.Errorf("parameter slice length not implemented")
		}
		trim, err := strconv.Atoi(literal.Value)
		if err != nil || trim < 0 || trim > len([]rune(value)) {
			return "", fmt.Errorf("parameter slice length out of bounds")
		}
		runes := []rune(value)
		return string(runes[:len(runes)-trim]), nil
	}
	if parameter.Exp != nil {
		switch parameter.Exp.Op.String() {
		case ":-", "-":
			if !exists || value == "" {
				if parameter.Exp.Word == nil {
					return "", nil
				}
				values, _, _, err := evaluator.evalWord(parameter.Exp.Word, result)
				if err != nil {
					return "", err
				}
				return strings.Join(values, " "), nil
			}
		case "#", "##", "%", "%%":
			if parameter.Exp.Word == nil {
				return "", fmt.Errorf("parameter trim pattern is missing")
			}
			patterns, _, _, err := evaluator.evalWord(parameter.Exp.Word, result)
			if err != nil {
				return "", err
			}
			if len(patterns) != 1 || len(patterns[0]) > 256 || len(value) > maxVirtualShellPathBytes {
				return "", fmt.Errorf("parameter trim pattern exceeds limits")
			}
			trimmed, err := trimVirtualShellParameter(value, patterns[0], parameter.Exp.Op.String())
			if err != nil {
				return "", err
			}
			value = trimmed
		default:
			return "", fmt.Errorf("parameter expansion %s not implemented", parameter.Exp.Op.String())
		}
	}
	return value, nil
}

func trimVirtualShellParameter(value, pattern, operation string) (string, error) {
	runes := []rune(value)
	removePrefix := operation == "#" || operation == "##"
	longest := operation == "##" || operation == "%%"
	match := func(candidate string) (bool, error) {
		return matchVirtualShellCasePattern(candidate, pattern)
	}
	if removePrefix {
		if longest {
			for cut := len(runes); cut >= 0; cut-- {
				matched, err := match(string(runes[:cut]))
				if err != nil {
					return "", fmt.Errorf("invalid parameter prefix pattern")
				}
				if matched {
					return string(runes[cut:]), nil
				}
			}
		} else {
			for cut := 0; cut <= len(runes); cut++ {
				matched, err := match(string(runes[:cut]))
				if err != nil {
					return "", fmt.Errorf("invalid parameter prefix pattern")
				}
				if matched {
					return string(runes[cut:]), nil
				}
			}
		}
		return value, nil
	}
	if longest {
		for cut := 0; cut <= len(runes); cut++ {
			matched, err := match(string(runes[cut:]))
			if err != nil {
				return "", fmt.Errorf("invalid parameter suffix pattern")
			}
			if matched {
				return string(runes[:cut]), nil
			}
		}
	} else {
		for cut := len(runes); cut >= 0; cut-- {
			matched, err := match(string(runes[cut:]))
			if err != nil {
				return "", fmt.Errorf("invalid parameter suffix pattern")
			}
			if matched {
				return string(runes[:cut]), nil
			}
		}
	}
	return value, nil
}

func (evaluator *virtualShellEvaluator) parameterValue(name string) (string, bool) {
	switch name {
	case "?":
		return strconv.Itoa(evaluator.session.lastStatus), true
	case "#":
		return strconv.Itoa(len(evaluator.positional)), true
	case "@":
		return strings.Join(evaluator.positional, " "), len(evaluator.positional) != 0
	case "0":
		value, exists := evaluator.session.environment["0"]
		return value, exists
	default:
		if index, err := strconv.Atoi(name); err == nil && index > 0 {
			if index <= len(evaluator.positional) {
				return evaluator.positional[index-1], true
			}
			return "", false
		}
		value, exists := evaluator.session.environment[name]
		return value, exists
	}
}

func (evaluator *virtualShellEvaluator) evalTestExpression(expression syntax.TestExpr, result *virtualShellResult) (bool, error) {
	switch node := expression.(type) {
	case *syntax.UnaryTest:
		if node.Op.String() == "!" {
			value, err := evaluator.evalTestExpression(node.X, result)
			return !value, err
		}
		value, err := evaluator.evalTestOperand(node.X, result)
		if err != nil {
			return false, err
		}
		switch node.Op.String() {
		case "-n":
			return value != "", nil
		case "-z":
			return value == "", nil
		case "-d":
			return evaluator.virtualPathIsDirectory(value)
		case "-x":
			return evaluator.virtualPathIsExecutable(value)
		default:
			return false, fmt.Errorf("test operator %s not implemented", node.Op.String())
		}
	case *syntax.BinaryTest:
		left, err := evaluator.evalTestOperand(node.X, result)
		if err != nil {
			return false, err
		}
		right, err := evaluator.evalTestOperand(node.Y, result)
		if err != nil {
			return false, err
		}
		switch node.Op.String() {
		case "=", "==":
			return left == right, nil
		case "!=":
			return left != right, nil
		case "=~":
			matched, err := regexp.MatchString(right, left)
			return matched, err
		case "-eq", "-ne", "-gt", "-ge", "-lt", "-le":
			return compareVirtualShellIntegers(node.Op.String(), left, right)
		default:
			return false, fmt.Errorf("test operator %s not implemented", node.Op.String())
		}
	default:
		value, err := evaluator.evalTestOperand(expression, result)
		return value != "", err
	}
}

func (evaluator *virtualShellEvaluator) evalTestOperand(operand syntax.TestExpr, result *virtualShellResult) (string, error) {
	word, ok := operand.(*syntax.Word)
	if !ok {
		return "", fmt.Errorf("test operand %T not implemented", operand)
	}
	values, _, _, err := evaluator.evalWord(word, result)
	if err != nil {
		return "", err
	}
	return strings.Join(values, " "), nil
}

func (evaluator *virtualShellEvaluator) evalLegacyVirtualShellTest(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) > 0 && arguments[len(arguments)-1] == "]" {
		arguments = arguments[:len(arguments)-1]
	}
	if len(arguments) == 0 {
		return 1, virtualShellContinue
	}
	if arguments[0] == "!" {
		status, flow := evaluator.evalLegacyVirtualShellTest(arguments[1:], result)
		if flow != virtualShellContinue || status > 1 {
			return status, flow
		}
		if status == 0 {
			return 1, virtualShellContinue
		}
		return 0, virtualShellContinue
	}
	if len(arguments) == 1 {
		if arguments[0] != "" {
			return 0, virtualShellContinue
		}
		return 1, virtualShellContinue
	}
	if len(arguments) == 2 {
		switch arguments[0] {
		case "-e", "-a", "-f", "-r", "-s", "-w", "-G", "-O":
			info, exists, err := evaluator.statVirtualTestPath(arguments[1], false)
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			matched := exists
			switch arguments[0] {
			case "-f":
				matched = exists && !info.IsDir
			case "-s":
				matched = exists && info.Size > 0
			case "-w":
				_, writable := evaluator.session.filesystem.(VirtualProcessWriteFileSystem)
				matched = exists && writable
			case "-G":
				matched = exists && info.GID == uint32(evaluator.session.guestUID)
			case "-O":
				matched = exists && info.UID == uint32(evaluator.session.guestUID)
			}
			if matched {
				return 0, virtualShellContinue
			}
			return 1, virtualShellContinue
		case "-L", "-h":
			info, exists, err := evaluator.statVirtualTestPath(arguments[1], true)
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			if exists && info.Mode&0xf000 == 0xa000 {
				return 0, virtualShellContinue
			}
			return 1, virtualShellContinue
		case "-d":
			isDirectory, err := evaluator.virtualPathIsDirectory(arguments[1])
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			if isDirectory {
				return 0, virtualShellContinue
			}
			return 1, virtualShellContinue
		case "-x":
			isExecutable, err := evaluator.virtualPathIsExecutable(arguments[1])
			if err != nil {
				result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: "+err.Error()+"\n"))
				return 2, virtualShellContinue
			}
			if isExecutable {
				return 0, virtualShellContinue
			}
			return 1, virtualShellContinue
		case "-n":
			if arguments[1] != "" {
				return 0, virtualShellContinue
			}
			return 1, virtualShellContinue
		case "-z":
			if arguments[1] == "" {
				return 0, virtualShellContinue
			}
			return 1, virtualShellContinue
		}
	}
	if len(arguments) != 3 {
		result.stderr = appendBoundedShellOutput(result.stderr,
			[]byte(fmt.Sprintf("bash: [: unsupported test expression %q\n", arguments)))
		return 2, virtualShellContinue
	}
	left, operator, right := arguments[0], arguments[1], arguments[2]
	switch operator {
	case "=", "==":
		if left == right {
			return 0, virtualShellContinue
		}
	case "!=":
		if left != right {
			return 0, virtualShellContinue
		}
	case "-eq", "-ne", "-gt", "-ge", "-lt", "-le":
		matched, err := compareVirtualShellIntegers(operator, left, right)
		if err != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: integer expression expected\n"))
			return 2, virtualShellContinue
		}
		if matched {
			return 0, virtualShellContinue
		}
	case "-a":
		if left != "" && right != "" {
			return 0, virtualShellContinue
		}
	case "-o":
		if left != "" || right != "" {
			return 0, virtualShellContinue
		}
	case "-n":
		if left != "" {
			return 0, virtualShellContinue
		}
	case "-z":
		if left == "" {
			return 0, virtualShellContinue
		}
	default:
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: unsupported test operator "+operator+"\n"))
		return 2, virtualShellContinue
	}
	return 1, virtualShellContinue
}

func compareVirtualShellIntegers(operator, left, right string) (bool, error) {
	leftNumber, leftErr := strconv.ParseInt(left, 10, 64)
	rightNumber, rightErr := strconv.ParseInt(right, 10, 64)
	if leftErr != nil || rightErr != nil {
		return false, fmt.Errorf("numeric test received non-integer operands")
	}
	switch operator {
	case "-eq":
		return leftNumber == rightNumber, nil
	case "-ne":
		return leftNumber != rightNumber, nil
	case "-gt":
		return leftNumber > rightNumber, nil
	case "-ge":
		return leftNumber >= rightNumber, nil
	case "-lt":
		return leftNumber < rightNumber, nil
	case "-le":
		return leftNumber <= rightNumber, nil
	default:
		return false, fmt.Errorf("unsupported numeric test operator %s", operator)
	}
}

func (evaluator *virtualShellEvaluator) statVirtualTestPath(candidate string, noFollow bool) (VirtualPathInfo, bool, error) {
	if candidate == "" || len(candidate) > maxVirtualShellPathBytes || strings.IndexByte(candidate, 0) >= 0 {
		return VirtualPathInfo{}, false, fmt.Errorf("invalid guest path")
	}
	filesystem, ok := evaluator.session.filesystem.(VirtualStatFileSystem)
	if !ok {
		return VirtualPathInfo{}, false, fmt.Errorf("test operator requires guest filesystem stat")
	}
	if !path.IsAbs(candidate) {
		candidate = path.Join(evaluator.session.workingDir, candidate)
	}
	candidate = path.Clean(candidate)
	var info VirtualPathInfo
	var err error
	if noFollow {
		lstat, supported := evaluator.session.filesystem.(VirtualLstatFileSystem)
		if !supported {
			return VirtualPathInfo{}, false, fmt.Errorf("test operator requires guest lstat")
		}
		info, err = lstat.Lstat(candidate)
	} else {
		info, err = filesystem.Stat(candidate)
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		return VirtualPathInfo{}, false, nil
	}
	if err != nil {
		return VirtualPathInfo{}, false, err
	}
	return info, true, nil
}

func (evaluator *virtualShellEvaluator) virtualPathIsDirectory(candidate string) (bool, error) {
	if candidate == "" || len(candidate) > 4096 || strings.IndexByte(candidate, 0) >= 0 {
		return false, fmt.Errorf("invalid guest path")
	}
	filesystem, ok := evaluator.session.filesystem.(VirtualStatFileSystem)
	if !ok {
		return false, fmt.Errorf("test operator -d requires guest filesystem stat")
	}
	if !path.IsAbs(candidate) {
		candidate = path.Join(evaluator.session.workingDir, candidate)
	}
	info, err := filesystem.Stat(path.Clean(candidate))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir, nil
}

func (evaluator *virtualShellEvaluator) virtualPathIsExecutable(candidate string) (bool, error) {
	if candidate == "" || len(candidate) > maxVirtualShellPathBytes || strings.IndexByte(candidate, 0) >= 0 {
		return false, fmt.Errorf("invalid guest path")
	}
	filesystem, ok := evaluator.session.filesystem.(VirtualStatFileSystem)
	if !ok {
		return false, fmt.Errorf("test operator -x requires guest filesystem stat")
	}
	if !path.IsAbs(candidate) {
		candidate = path.Join(evaluator.session.workingDir, candidate)
	}
	info, err := filesystem.Stat(path.Clean(candidate))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsExecutable, nil
}

func applyVirtualShellASTRedirections(redirections []*syntax.Redirect, result *virtualShellResult) error {
	for _, redirection := range redirections {
		if redirection == nil {
			continue
		}
		fd := "1"
		if redirection.N != nil {
			fd = redirection.N.Value
		}
		target := ""
		if redirection.Word != nil {
			target = redirection.Word.Lit()
		}
		switch {
		case redirection.Op.String() == ">&" && fd == "2" && target == "1":
			result.stdout = appendBoundedShellOutput(result.stdout, result.stderr)
			result.stderr = nil
		case redirection.Op.String() == ">&" && fd == "1" && target == "2":
			result.stderr = appendBoundedShellOutput(result.stderr, result.stdout)
			result.stdout = nil
		case (redirection.Op.String() == ">" || redirection.Op.String() == ">>" || redirection.Op.String() == ">|") &&
			(fd == "1" || fd == "2") && target == "/dev/null":
			if fd == "1" {
				result.stdout = nil
			} else {
				result.stderr = nil
			}
		default:
			return fmt.Errorf("redirection %s%s%s not implemented", fd, redirection.Op.String(), target)
		}
	}
	return nil
}

func traceVirtualShellCommand(result *virtualShellResult, name string, arguments []string) {
	if result == nil || len(result.dispatched) >= maxVirtualShellTraceEntries ||
		(name != "id" && name != "ln" && name != "chmod" && name != "mkdir" && name != "rm" && name != "cp" &&
			name != "dpkg" && name != "head" && name != "sed" && name != "update-alternatives") {
		return
	}
	trace := VirtualShellCommandTrace{Name: name}
	if name == "update-alternatives" {
		trace.Arguments = append([]string(nil), arguments...)
	}
	if len(arguments) > 0 {
		option := ""
		switch name {
		case "id":
			if arguments[0] == "-u" {
				option = arguments[0]
			}
		case "ln":
			if arguments[0] == "-s" {
				option = arguments[0]
			}
		case "chmod":
			if arguments[0] == "u+x" {
				option = arguments[0]
			}
		case "dpkg":
			if arguments[0] == "--version" {
				option = arguments[0]
			}
		case "head":
			if arguments[0] == "-n" {
				option = arguments[0]
			}
		case "sed":
			if arguments[0] == "-E" {
				option = arguments[0]
			}
		case "update-alternatives":
			if arguments[0] == "--install" {
				option = arguments[0]
			}
		case "mkdir":
			if arguments[0] == "-p" {
				option = arguments[0]
			}
		case "rm":
			if arguments[0] == "-f" {
				option = arguments[0]
			}
		case "cp":
			if arguments[0] == "-a" {
				option = arguments[0]
			}
		}
		if option != "" {
			trace.Options = append(trace.Options, option)
		}
	}
	result.traceIndex = len(result.dispatched)
	result.dispatched = append(result.dispatched, trace)
}

func appendVirtualShellTrace(result *virtualShellResult, trace []VirtualShellCommandTrace) {
	if result == nil {
		return
	}
	for _, entry := range trace {
		if len(result.dispatched) >= maxVirtualShellTraceEntries {
			return
		}
		entry.Options = append([]string(nil), entry.Options...)
		entry.Arguments = append([]string(nil), entry.Arguments...)
		result.dispatched = append(result.dispatched, entry)
	}
}

func cloneVirtualShellTrace(trace []VirtualShellCommandTrace) []VirtualShellCommandTrace {
	if len(trace) == 0 {
		return nil
	}
	copyTrace := make([]VirtualShellCommandTrace, len(trace))
	for index, entry := range trace {
		copyTrace[index] = entry
		copyTrace[index].Options = append([]string(nil), entry.Options...)
		copyTrace[index].Arguments = append([]string(nil), entry.Arguments...)
	}
	return copyTrace
}

func appendBoundedShellOutput(destination, source []byte) []byte {
	if len(source) == 0 || len(destination) >= maxVirtualShellASTOutput {
		return destination
	}
	remaining := maxVirtualShellASTOutput - len(destination)
	if len(source) > remaining {
		source = source[:remaining]
	}
	return append(destination, source...)
}

func appendVirtualShellResult(destination *virtualShellResult, source virtualShellResult) {
	if destination == nil {
		return
	}
	destination.stdout = appendBoundedShellOutput(destination.stdout, source.stdout)
	destination.stderr = appendBoundedShellOutput(destination.stderr, source.stderr)
	appendVirtualShellTrace(destination, source.dispatched)
	appendVirtualProcessMetadata(destination, source)
}

func appendVirtualProcessMetadata(destination *virtualShellResult, source virtualShellResult) {
	if destination == nil {
		return
	}
	destination.steps += source.steps
	if len(destination.guestELFs) < maxVirtualShellGuestELFAttempts {
		remaining := maxVirtualShellGuestELFAttempts - len(destination.guestELFs)
		if len(source.guestELFs) > remaining {
			source.guestELFs = source.guestELFs[:remaining]
		}
		destination.guestELFs = append(destination.guestELFs, source.guestELFs...)
	}
	if len(destination.guestLogs) < maxVirtualShellGuestSystemLogs {
		remaining := maxVirtualShellGuestSystemLogs - len(destination.guestLogs)
		if len(source.guestLogs) > remaining {
			source.guestLogs = source.guestLogs[:remaining]
		}
		destination.guestLogs = append(destination.guestLogs, source.guestLogs...)
	}
	if len(destination.missing) >= processMaxMissingPaths {
		return
	}
	remaining := processMaxMissingPaths - len(destination.missing)
	if len(source.missing) > remaining {
		source.missing = source.missing[:remaining]
	}
	destination.missing = append(destination.missing, source.missing...)
}

func (evaluator *virtualShellEvaluator) unsupported(result *virtualShellResult, operation string) (int, virtualShellFlow) {
	result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+operation+" not implemented\n"))
	return 2, virtualShellExit
}
