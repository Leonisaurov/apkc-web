package nativearm64

import (
	"strings"
	"testing"
)

func TestParseVirtualShellScriptParsesBashWithoutExecutingIt(t *testing.T) {
	source := []byte("#!/usr/bin/env bash\n" +
		"items=(alpha beta)\n" +
		"function greet() {\n" +
		"  local name=\"${1:-world}\"\n" +
		"  if [[ -n \"$name\" ]]; then printf 'hello %s\\n' \"$name\"; fi\n" +
		"}\n" +
		"greet \"$(printf '%s' guest)\" <<'EOF'\n" +
		"payload\n" +
		"EOF\n")
	parsed, err := ParseVirtualShellScript(source, "synthetic-termux.sh")
	if err != nil {
		t.Fatalf("parse Bash fixture: %v", err)
	}
	if parsed.File == nil || parsed.Statements < 5 || parsed.Nodes <= parsed.Statements || parsed.MaxNesting < 5 {
		t.Fatalf("parsed Bash AST counts = %+v; expected file, statements, nested nodes", parsed)
	}
	if len(parsed.File.Stmts) != 3 {
		t.Fatalf("top-level statement count = %d, want 3", len(parsed.File.Stmts))
	}
}

func TestParseVirtualShellScriptSyntaxErrorHasLineAndColumn(t *testing.T) {
	_, err := ParseVirtualShellScript([]byte("echo ok\nif then\n"), "bad-script.sh")
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok {
		t.Fatalf("parse error = %T(%v), want VirtualShellScriptParseError", err, err)
	}
	if parseErr.Filename != "bad-script.sh" || parseErr.Line != 2 || parseErr.Column < 1 || !strings.Contains(parseErr.Error(), "bad-script.sh:2:") {
		t.Fatalf("parse error location = %+v (%q), want line 2 with a 1-based column", parseErr, parseErr.Error())
	}
}

func TestParseVirtualShellScriptEnforcesIndependentLimits(t *testing.T) {
	limits := VirtualShellScriptParseLimits{MaxSourceBytes: 5, MaxASTNodes: 100, MaxNesting: 100, MaxParserNesting: 100}
	_, err := ParseVirtualShellScriptWithLimits([]byte("echo 123"), "source.sh", limits)
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok || parseErr.Line != 1 || parseErr.Column != 6 || !strings.Contains(parseErr.Message, "5-byte") {
		t.Fatalf("source limit error = %#v (%v), want source.sh:1:6", err, err)
	}
	limits.MaxSourceBytes = 1
	_, err = ParseVirtualShellScriptWithLimits([]byte("é"), "utf8.sh", limits)
	parseErr, ok = err.(*VirtualShellScriptParseError)
	if !ok || parseErr.Line != 1 || parseErr.Column != 2 {
		t.Fatalf("UTF-8 source limit position = %#v (%v), want byte-column 2", err, err)
	}

	source := []byte("echo one\necho two\n")
	parsed, err := ParseVirtualShellScript(source, "nodes.sh")
	if err != nil {
		t.Fatal(err)
	}
	limits = VirtualShellScriptParseLimits{MaxSourceBytes: len(source), MaxASTNodes: parsed.Nodes - 1, MaxNesting: parsed.MaxNesting + 1, MaxParserNesting: 100}
	_, err = ParseVirtualShellScriptWithLimits(source, "nodes.sh", limits)
	parseErr, ok = err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "node limit") || parseErr.Line < 1 || parseErr.Column < 1 {
		t.Fatalf("AST node limit error = %#v (%v), want a located node-limit error", err, err)
	}

	deep := []byte("if true; then if true; then :; fi; fi\n")
	parsed, err = ParseVirtualShellScript(deep, "depth.sh")
	if err != nil {
		t.Fatal(err)
	}
	limits = VirtualShellScriptParseLimits{MaxSourceBytes: len(deep), MaxASTNodes: parsed.Nodes + 1, MaxNesting: parsed.MaxNesting - 1, MaxParserNesting: 100}
	_, err = ParseVirtualShellScriptWithLimits(deep, "depth.sh", limits)
	parseErr, ok = err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "nesting") || parseErr.Line < 1 || parseErr.Column < 1 {
		t.Fatalf("AST nesting limit error = %#v (%v), want a located nesting error", err, err)
	}
}

func TestParseVirtualShellScriptRejectsInvalidLimits(t *testing.T) {
	_, err := ParseVirtualShellScriptWithLimits([]byte(":"), "invalid-limits.sh", VirtualShellScriptParseLimits{})
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok || parseErr.Line != 1 || parseErr.Column != 1 || !strings.Contains(parseErr.Message, "positive") {
		t.Fatalf("invalid limits error = %#v (%v), want line 1 column 1", err, err)
	}
}

func TestParseVirtualShellScriptPreflightsRecursiveBashNesting(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 8

	deepIf := strings.Repeat("if true; then ", 9) + ":" + strings.Repeat("; fi", 9)
	_, err := ParseVirtualShellScriptWithLimits([]byte(deepIf), "deep-if.sh", limits)
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") || parseErr.Line < 1 || parseErr.Column < 1 {
		t.Fatalf("nested if preflight error = %#v (%v), want a located parser-nesting error", err, err)
	}

	deepCommandSubstitution := strings.Repeat("$(", 9) + ":" + strings.Repeat(")", 9)
	_, err = ParseVirtualShellScriptWithLimits([]byte("echo "+deepCommandSubstitution), "deep-substitution.sh", limits)
	parseErr, ok = err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
		t.Fatalf("nested command substitution preflight error = %#v (%v), want a parser-nesting error", err, err)
	}
}

func TestParseVirtualShellScriptPreflightSkipsQuotedCommentsAndHereDocs(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 1
	source := []byte("printf '%s' 'if if if $( $( $( ))))'\n" +
		"printf '%s' \"if if if $(echo ok)\"\n" +
		"# if if if $( $( $( ))))\n" +
		"cat <<'EOF'\n" +
		"if if if $( $( $( ))))\n" +
		"EOF\n" +
		"cat <<\"DOUBLE\"\n" +
		"if if if $( $( $( ))))\n" +
		"DOUBLE\n" +
		"cat <<PLAIN\n" +
		"if if if\n" +
		"PLAIN\n")
	if _, err := ParseVirtualShellScriptWithLimits(source, "lookalikes.sh", limits); err != nil {
		t.Fatalf("quoted/comment/here-document lookalikes must not consume parser nesting: %v", err)
	}
}

func TestParseVirtualShellScriptPreflightsParameterArithmeticAndExpandedHereDoc(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 3
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "nested parameter expansion",
			source: "echo ${x:-${x:-${x:-${x:-value}}}}\n",
		},
		{
			name:   "nested arithmetic expansion",
			source: "echo $((1 + $((1 + $((1 + $((1)))))))\n",
		},
		{
			name:   "expanded here document command substitution",
			source: "cat <<EOF\n$( $( $( $(printf x))))\nEOF\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseVirtualShellScriptWithLimits([]byte(test.source), "nested-expansion.sh", limits)
			parseErr, ok := err.(*VirtualShellScriptParseError)
			if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
				t.Fatalf("preflight error = %#v (%v), want a parser-nesting error", err, err)
			}
		})
	}
}

func TestParseVirtualShellScriptPreflightDoesNotCountCasePatternsAsCommands(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 1
	var source strings.Builder
	source.WriteString("case value in\n")
	for range 80 {
		source.WriteString("if) : ;;\n")
	}
	source.WriteString("*) : ;;\nesac\n")
	if _, err := ParseVirtualShellScriptWithLimits([]byte(source.String()), "case-patterns.sh", limits); err != nil {
		t.Fatalf("case pattern words must not consume parser nesting: %v", err)
	}
}

func TestParseVirtualShellScriptPreflightCountsNestedFunctionBody(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 8
	source := "function f() { " + strings.Repeat("if true; then ", 9) + ":" + strings.Repeat("; fi", 9) + "; }\n"
	_, err := ParseVirtualShellScriptWithLimits([]byte(source), "deep-function.sh", limits)
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
		t.Fatalf("nested function body preflight error = %#v (%v), want parser-nesting error", err, err)
	}
}

func TestParseVirtualShellScriptPreflightCountsKeywordsAcrossLineContinuation(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 8
	continuationIf := strings.Repeat("i\\\nf true; then ", 9) + ":" + strings.Repeat("; fi", 9) + "\n"
	_, err := ParseVirtualShellScriptWithLimits([]byte(continuationIf), "continued-if.sh", limits)
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
		t.Fatalf("continued nested if preflight error = %#v (%v), want parser-nesting error", err, err)
	}
}

func TestParseVirtualShellScriptPreflightKeepsCasePatternParensInsideCommandSubstitution(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 8
	nestedSubstitutions := strings.Repeat("$(", 9) + "printf x" + strings.Repeat(")", 9)
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "case arm closer",
			source: "echo $(case x in x) printf %s " + nestedSubstitutions + " ;; esac)\n",
		},
		{
			name:   "extglob closer",
			source: "echo $(case x in @(x|y)) printf %s " + nestedSubstitutions + " ;; esac)\n",
		},
		{
			name:   "POSIX bracket class containing right paren",
			source: "echo $(case x in [[:punct:])] printf %s " + nestedSubstitutions + " ;; esac)\n",
		},
		{
			name:   "bare esac after an alternative pattern",
			source: "echo $(case x in x|esac) printf %s " + nestedSubstitutions + " ;; esac)\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseVirtualShellScriptWithLimits([]byte(test.source), "case-command-substitution.sh", limits)
			parseErr, ok := err.(*VirtualShellScriptParseError)
			if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
				t.Fatalf("case command substitution preflight error = %#v (%v), want parser-nesting error", err, err)
			}
		})
	}
}

func TestParseVirtualShellScriptPreflightsExpansionsAfterCaseBracketPatterns(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 8
	nestedSubstitutions := strings.Repeat("$(", 9) + "printf x" + strings.Repeat(")", 9)
	tests := []struct {
		name    string
		pattern string
	}{
		{name: "literal opening bracket", pattern: "[[]*"},
		{name: "literal closing bracket first", pattern: "[]]*"},
		{name: "negated closing bracket first", pattern: "[!]]*"},
		{name: "POSIX character class", pattern: "[[:alpha:]]*"},
		{name: "POSIX collating symbol", pattern: "[[.ch.]]*"},
		{name: "POSIX equivalence class", pattern: "[[=a=]]*"},
		{name: "reserved word inside bracket pattern", pattern: "[esac]"},
		{name: "reserved word prefix", pattern: "esac*"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := "case '[' in " + test.pattern + ") printf %s " + nestedSubstitutions + ";; esac\n"
			_, err := ParseVirtualShellScriptWithLimits([]byte(source), "case-expansion.sh", limits)
			parseErr, ok := err.(*VirtualShellScriptParseError)
			if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
				t.Fatalf("case-arm expansion preflight error = %#v (%v), want parser-nesting error", err, err)
			}
		})
	}
}

func TestParseVirtualShellScriptPreflightResumesAfterCaseEndingCommandSubstitution(t *testing.T) {
	limits := DefaultVirtualShellScriptParseLimits()
	limits.MaxParserNesting = 2
	source := "echo $(case x in x) : ;; esac)\necho $( $( $(printf x)))\n"
	_, err := ParseVirtualShellScriptWithLimits([]byte(source), "case-command-substitution-end.sh", limits)
	parseErr, ok := err.(*VirtualShellScriptParseError)
	if !ok || !strings.Contains(parseErr.Message, "shell parser nesting") {
		t.Fatalf("post-case command substitution preflight error = %#v (%v), want parser-nesting error", err, err)
	}
}
