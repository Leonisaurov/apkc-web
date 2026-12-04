package nativearm64

import (
	"bytes"
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// VirtualShellScriptParseLimits bounds source bytes, the parsed AST, and the
// parser's recursive syntax depth independently.
type VirtualShellScriptParseLimits struct {
	MaxSourceBytes   int
	MaxASTNodes      int
	MaxNesting       int
	MaxParserNesting int
}

// The default bounds are independent so callers can tune each budget separately.
const (
	MaxVirtualShellSourceBytes = 1 << 20
	MaxVirtualShellASTNodes    = 100_000
	MaxVirtualShellASTNesting  = 256
	// Keep parser recursion below this independent bound. The source preflight
	// checks it before calling mvdan's recursive Bash parser.
	MaxVirtualShellParserNesting = 64
)

// DefaultVirtualShellScriptParseLimits returns the default guest-script bounds.
func DefaultVirtualShellScriptParseLimits() VirtualShellScriptParseLimits {
	return VirtualShellScriptParseLimits{
		MaxSourceBytes:   MaxVirtualShellSourceBytes,
		MaxASTNodes:      MaxVirtualShellASTNodes,
		MaxNesting:       MaxVirtualShellASTNesting,
		MaxParserNesting: MaxVirtualShellParserNesting,
	}
}

// VirtualShellScriptParseError reports a parser or limit error with a 1-based
// line and byte-column position in the source.
type VirtualShellScriptParseError struct {
	Filename string
	Line     int
	Column   int
	Message  string
}

func (err *VirtualShellScriptParseError) Error() string {
	if err == nil {
		return ""
	}
	filename := err.Filename
	if filename == "" {
		filename = "<shell>"
	}
	line, column := err.Line, err.Column
	if line < 1 {
		line = 1
	}
	if column < 1 {
		column = 1
	}
	return fmt.Sprintf("%s:%d:%d: %s", filename, line, column, err.Message)
}

// VirtualShellScriptAST contains a parsed Bash file and bounded structural counts.
type VirtualShellScriptAST struct {
	File       *syntax.File
	Statements int
	Nodes      int
	MaxNesting int
}

// ParseVirtualShellScript parses Bash source without evaluating it.
func ParseVirtualShellScript(source []byte, filename string) (*VirtualShellScriptAST, error) {
	return ParseVirtualShellScriptWithLimits(source, filename, DefaultVirtualShellScriptParseLimits())
}

// ParseVirtualShellScriptWithLimits parses Bash source without evaluating it,
// rejecting input that exceeds any of the independently configured bounds.
func ParseVirtualShellScriptWithLimits(source []byte, filename string, limits VirtualShellScriptParseLimits) (*VirtualShellScriptAST, error) {
	if filename == "" {
		filename = "<shell>"
	}
	if limits.MaxSourceBytes <= 0 || limits.MaxASTNodes <= 0 || limits.MaxNesting <= 0 || limits.MaxParserNesting <= 0 {
		return nil, &VirtualShellScriptParseError{
			Filename: filename,
			Line:     1,
			Column:   1,
			Message:  "parser limits must be positive",
		}
	}
	if len(source) > limits.MaxSourceBytes {
		line, column := shellSourcePosition(source, limits.MaxSourceBytes)
		return nil, &VirtualShellScriptParseError{
			Filename: filename,
			Line:     line,
			Column:   column,
			Message:  fmt.Sprintf("source exceeds %d-byte limit", limits.MaxSourceBytes),
		}
	}
	if err := preflightVirtualShellNesting(source, filename, limits.MaxParserNesting); err != nil {
		return nil, err
	}

	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(bytes.NewReader(source), filename)
	if err != nil {
		return nil, shellSyntaxParseError(filename, err)
	}

	parsed := &VirtualShellScriptAST{File: file}
	depth := 0
	var limitErr *VirtualShellScriptParseError
	syntax.Walk(file, func(node syntax.Node) bool {
		if node == nil {
			depth--
			return false
		}
		if limitErr != nil {
			return false
		}
		depth++
		parsed.Nodes++
		if _, ok := node.(*syntax.Stmt); ok {
			parsed.Statements++
		}
		if depth > parsed.MaxNesting {
			parsed.MaxNesting = depth
		}
		position := node.Pos()
		line, column := int(position.Line()), int(position.Col())
		if parsed.Nodes > limits.MaxASTNodes {
			limitErr = &VirtualShellScriptParseError{
				Filename: filename,
				Line:     line,
				Column:   column,
				Message:  fmt.Sprintf("AST exceeds %d-node limit", limits.MaxASTNodes),
			}
			return false
		}
		if depth > limits.MaxNesting {
			limitErr = &VirtualShellScriptParseError{
				Filename: filename,
				Line:     line,
				Column:   column,
				Message:  fmt.Sprintf("AST nesting exceeds %d-level limit", limits.MaxNesting),
			}
			return false
		}
		return true
	})
	if limitErr != nil {
		return nil, limitErr
	}
	return parsed, nil
}

func shellSyntaxParseError(filename string, err error) *VirtualShellScriptParseError {
	position := syntax.Pos{}
	message := err.Error()
	switch parseErr := err.(type) {
	case syntax.ParseError:
		position = parseErr.Pos
		message = parseErr.Text
	case *syntax.ParseError:
		position = parseErr.Pos
		message = parseErr.Text
	case syntax.LangError:
		position = parseErr.Pos
		message = shellLanguageErrorMessage(parseErr.Feature, parseErr.Langs, parseErr.LangUsed)
	case *syntax.LangError:
		position = parseErr.Pos
		message = shellLanguageErrorMessage(parseErr.Feature, parseErr.Langs, parseErr.LangUsed)
	}
	return &VirtualShellScriptParseError{
		Filename: filename,
		Line:     int(position.Line()),
		Column:   int(position.Col()),
		Message:  strings.TrimSpace(message),
	}
}

func shellSourcePosition(source []byte, offset int) (line, column int) {
	line, column = 1, 1
	if offset > len(source) {
		offset = len(source)
	}
	for index := 0; index < offset; index++ {
		if source[index] == '\n' {
			line++
			column = 1
		} else {
			column++
		}
	}
	return line, column
}

func shellLanguageErrorMessage(feature string, langs []syntax.LangVariant, used syntax.LangVariant) string {
	verb := " is a "
	if strings.HasSuffix(feature, "s") {
		verb = " are a "
	}
	var supported []string
	for _, lang := range langs {
		supported = append(supported, lang.String())
	}
	return feature + verb + strings.Join(supported, "/") + " feature; tried parsing as " + used.String()
}
