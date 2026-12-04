package nativearm64

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

const (
	virtualBashVersion              = "5.2.15(1)-release"
	maxVirtualShellASTSteps         = 100_000
	maxVirtualShellASTFunctionDepth = 64
	maxVirtualShellASTOutput        = 1 << 20
	maxVirtualShellTraceEntries     = 256
)

type virtualShellFlow uint8

const (
	virtualShellContinue virtualShellFlow = iota
	virtualShellReturn
	virtualShellExit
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
	steps         int
}

func (session *virtualShellSession) executeBashScript(script, filename string) virtualShellResult {
	parsed, err := ParseVirtualShellScript([]byte(script), filename)
	if err != nil {
		return virtualShellResult{stderr: []byte("bash: " + err.Error() + "\n"), exitCode: 2}
	}
	if session.environment["BASH_VERSION"] == "" {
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
	evaluator := &virtualShellEvaluator{session: session, functions: functions,
		positional: append([]string(nil), session.positional...)}
	var result virtualShellResult
	for _, statement := range parsed.File.Stmts {
		if _, ok := statement.Cmd.(*syntax.FuncDecl); ok {
			continue
		}
		evaluator.steps++
		if evaluator.steps > maxVirtualShellASTSteps {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: virtual shell statement budget exceeded\n"))
			result.exitCode = 124
			break
		}
		status, flow := evaluator.evalStmt(statement, &result)
		result.exitCode = status
		if flow == virtualShellExit {
			break
		}
		if flow == virtualShellReturn {
			result.stderr = appendBoundedShellOutput(result.stderr,
				[]byte("bash: return: can only `return' from a function or sourced script\n"))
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
				[]byte("bash: virtual shell statement budget exceeded\n"))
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
	case *syntax.BinaryCmd:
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
	default:
		return evaluator.unsupported(result, fmt.Sprintf("syntax node %T", command))
	}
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
			return condition, virtualShellContinue
		}
		if len(current.Else.Cond) == 0 {
			return evaluator.evalStatements(current.Else.Then, result)
		}
	}
	return 0, virtualShellContinue
}

func (evaluator *virtualShellEvaluator) evalSubshell(node *syntax.Subshell, result *virtualShellResult) (int, virtualShellFlow) {
	previousEnvironment := evaluator.session.environment
	copyEnvironment := make(map[string]string, len(previousEnvironment))
	for name, value := range previousEnvironment {
		copyEnvironment[name] = value
	}
	evaluator.session.environment = copyEnvironment
	status, flow := evaluator.evalStatements(node.Stmts, result)
	evaluator.session.environment = previousEnvironment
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
	traceVirtualShellCommand(result, name, commandArguments)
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
		if evaluator.functionDepth == 0 {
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
	case "[":
		return evalLegacyVirtualShellTest(commandArguments, result)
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
	default:
		result.stderr = appendBoundedShellOutput(result.stderr, []byte(name+": command not found\n"))
		return 127, virtualShellContinue
	}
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
	for _, part := range word.Parts {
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
	switch node := part.(type) {
	case *syntax.Lit:
		return node.Value, 0, false, nil
	case *syntax.SglQuoted:
		return node.Value, 0, false, nil
	case *syntax.DblQuoted:
		var value strings.Builder
		lastStatus, hadSubstitution := 0, false
		for _, child := range node.Parts {
			text, status, substituted, err := evaluator.evalWordPart(child, result)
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
		return strings.TrimRight(string(nested.stdout), "\n"), status, true, nil
	default:
		return "", 2, false, fmt.Errorf("expansion %T not implemented", part)
	}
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
		default:
			return "", fmt.Errorf("parameter expansion %s not implemented", parameter.Exp.Op.String())
		}
	}
	return value, nil
}

func (evaluator *virtualShellEvaluator) parameterValue(name string) (string, bool) {
	switch name {
	case "?":
		return strconv.Itoa(evaluator.session.lastStatus), true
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
		case "-eq", "-ne":
			leftNumber, leftErr := strconv.ParseInt(left, 10, 64)
			rightNumber, rightErr := strconv.ParseInt(right, 10, 64)
			if leftErr != nil || rightErr != nil {
				return false, fmt.Errorf("numeric test received non-integer operands")
			}
			return (node.Op.String() == "-eq") == (leftNumber == rightNumber), nil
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

func evalLegacyVirtualShellTest(arguments []string, result *virtualShellResult) (int, virtualShellFlow) {
	if len(arguments) > 0 && arguments[len(arguments)-1] == "]" {
		arguments = arguments[:len(arguments)-1]
	}
	if len(arguments) == 1 {
		if arguments[0] != "" {
			return 0, virtualShellContinue
		}
		return 1, virtualShellContinue
	}
	if len(arguments) == 2 {
		switch arguments[0] {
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
		result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: unsupported test expression\n"))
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
	case "-eq", "-ne":
		leftNumber, leftErr := strconv.ParseInt(left, 10, 64)
		rightNumber, rightErr := strconv.ParseInt(right, 10, 64)
		if leftErr != nil || rightErr != nil {
			result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: [: integer expression expected\n"))
			return 2, virtualShellContinue
		}
		matched := (operator == "-eq") == (leftNumber == rightNumber)
		if matched {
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
		case redirection.Op.String() == ">" && fd == "2" && target == "/dev/null":
			result.stderr = nil
		default:
			return fmt.Errorf("redirection %s%s%s not implemented", fd, redirection.Op.String(), target)
		}
	}
	return nil
}

func traceVirtualShellCommand(result *virtualShellResult, name string, arguments []string) {
	if result == nil || len(result.dispatched) >= maxVirtualShellTraceEntries || (name != "id" && name != "ln") {
		return
	}
	trace := VirtualShellCommandTrace{Name: name}
	if len(arguments) > 0 && ((name == "id" && arguments[0] == "-u") || (name == "ln" && arguments[0] == "-s")) {
		trace.Options = append(trace.Options, arguments[0])
	}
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
}

func (evaluator *virtualShellEvaluator) unsupported(result *virtualShellResult, operation string) (int, virtualShellFlow) {
	result.stderr = appendBoundedShellOutput(result.stderr, []byte("bash: "+operation+" not implemented\n"))
	return 2, virtualShellContinue
}
