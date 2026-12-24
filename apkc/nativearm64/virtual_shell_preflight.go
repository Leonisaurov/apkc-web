package nativearm64

import "fmt"

// This is a deliberately small lexical preflight, not a shell parser. It tracks
// the major compound and expansion forms that make mvdan's syntax parser
// recurse. The real parser remains the authority for Bash syntax; this pass
// gives those forms a separate stack bound before constructing an AST.
type shellNestingPreflight struct {
	source   []byte
	filename string
	maxDepth int
	depth    int
}

type shellControlEnd uint8

const (
	shellControlFi shellControlEnd = iota + 1
	shellControlDone
	shellControlEsac
	shellControlBrace
)

type shellHereDoc struct {
	delimiter string
	stripTabs bool
	expand    bool
}

type shellCaseState struct {
	awaitingIn              bool
	awaitingArm             bool
	inPattern               bool
	parenDepth              int
	bracketDepth            int
	bracketFirstCharacter   bool
	bracketCanNegate        bool
	bracketSpecialDelimiter byte
}

func preflightVirtualShellNesting(source []byte, filename string, maxDepth int) error {
	preflight := shellNestingPreflight{source: source, filename: filename, maxDepth: maxDepth}
	_, err := preflight.scanShell(0, 0)
	return err
}

func shellReservedWordAt(source []byte, offset int, word string) bool {
	if offset < 0 || offset+len(word) > len(source) {
		return false
	}
	for index := range len(word) {
		if source[offset+index] != word[index] {
			return false
		}
	}
	end := offset + len(word)
	if end == len(source) {
		return true
	}
	switch source[end] {
	case ' ', '\t', '\r', '\n', ';', '&', '|', '(', ')', '<', '>':
		return true
	default:
		return false
	}
}

func (p *shellNestingPreflight) enter(offset int, construct string) error {
	p.depth++
	if p.depth > p.maxDepth {
		line, column := shellSourcePosition(p.source, offset)
		return &VirtualShellScriptParseError{
			Filename: p.filename,
			Line:     line,
			Column:   column,
			Message:  fmt.Sprintf("shell parser nesting exceeds %d-level limit at %s", p.maxDepth, construct),
		}
	}
	return nil
}

func (p *shellNestingPreflight) leave() {
	if p.depth > 0 {
		p.depth--
	}
}

// scanShell recognizes just enough lexical structure to count compound
// commands, groups, and nested expansions. stop is ')' or '`' for a nested
// command context, and zero at the top level. Every recursive call is guarded
// by enter before the Go call stack grows.
func (p *shellNestingPreflight) scanShell(start int, stop byte) (int, error) {
	commandStart := true
	controls := make([]shellControlEnd, 0, 8)
	caseStates := make([]shellCaseState, 0, 2)
	var pending []shellHereDoc
	var word []byte
	wordBare, wordStarted := true, false
	wordOffset := start
	captureHereDoc, hereDocStripTabs := false, false
	pendingFunction := false

	flushWord := func() error {
		if !wordStarted {
			return nil
		}
		text := string(word)
		if captureHereDoc {
			pending = append(pending, shellHereDoc{delimiter: text, stripTabs: hereDocStripTabs, expand: wordBare})
			captureHereDoc = false
		}
		if wordBare && len(caseStates) > 0 {
			state := &caseStates[len(caseStates)-1]
			if state.awaitingArm {
				if text == "esac" && commandStart {
					state.awaitingArm = false
				} else {
					state.awaitingArm = false
					state.inPattern = true
					commandStart = false
					word = word[:0]
					wordBare, wordStarted = true, false
					wordOffset = start
					return nil
				}
			}
			if state.awaitingIn && text == "in" {
				state.awaitingIn = false
				state.inPattern = true
				commandStart = false
				word = word[:0]
				wordBare, wordStarted = true, false
				wordOffset = start
				return nil
			}
			if state.inPattern {
				commandStart = false
				word = word[:0]
				wordBare, wordStarted = true, false
				wordOffset = start
				return nil
			}
		}
		if wordBare {
			if commandStart {
				switch text {
				case "if":
					if err := p.enter(wordOffset, "if"); err != nil {
						return err
					}
					controls = append(controls, shellControlFi)
				case "for", "while", "until", "select":
					if err := p.enter(wordOffset, "loop"); err != nil {
						return err
					}
					controls = append(controls, shellControlDone)
				case "case":
					if err := p.enter(wordOffset, "case"); err != nil {
						return err
					}
					controls = append(controls, shellControlEsac)
					caseStates = append(caseStates, shellCaseState{awaitingIn: true})
					commandStart = false
				case "fi":
					if len(controls) > 0 && controls[len(controls)-1] == shellControlFi {
						controls = controls[:len(controls)-1]
						p.leave()
					}
					commandStart = true
				case "done":
					if len(controls) > 0 && controls[len(controls)-1] == shellControlDone {
						controls = controls[:len(controls)-1]
						p.leave()
					}
					commandStart = true
				case "esac":
					if len(controls) > 0 && controls[len(controls)-1] == shellControlEsac {
						controls = controls[:len(controls)-1]
						p.leave()
						if len(caseStates) > 0 {
							caseStates = caseStates[:len(caseStates)-1]
						}
					}
					commandStart = true
				case "then", "do", "else", "elif", "!", "time", "coproc":
					commandStart = true
				case "function":
					pendingFunction = true
					commandStart = true
				case "in":
					if len(controls) > 0 && controls[len(controls)-1] == shellControlEsac {
						commandStart = true
					} else {
						commandStart = false
					}
				default:
					commandStart = false
				}
			} else {
				commandStart = false
			}
		} else {
			commandStart = false
		}
		if pendingFunction && text != "function" {
			commandStart = false
		}
		word = word[:0]
		wordBare, wordStarted = true, false
		wordOffset = start
		return nil
	}

	for i := start; i < len(p.source); {
		c := p.source[i]
		if len(caseStates) > 0 && caseStates[len(caseStates)-1].awaitingArm {
			state := &caseStates[len(caseStates)-1]
			switch c {
			case ' ', '\t', '\r', '\n', '#':
				// Whitespace and comments can separate an arm from esac.
			default:
				if commandStart && shellReservedWordAt(p.source, i, "esac") {
					state.awaitingArm = false
				} else {
					state.awaitingArm = false
					state.inPattern = true
				}
			}
		}
		if len(caseStates) > 0 && caseStates[len(caseStates)-1].inPattern {
			state := &caseStates[len(caseStates)-1]
			if state.bracketDepth > 0 {
				if c == '\\' && i+1 < len(p.source) {
					i += 2
					continue
				}
				if state.bracketSpecialDelimiter != 0 {
					if c == state.bracketSpecialDelimiter && i+1 < len(p.source) && p.source[i+1] == ']' {
						state.bracketSpecialDelimiter = 0
						i += 2
						continue
					}
					i++
					continue
				}
				if c == '[' && i+1 < len(p.source) && (p.source[i+1] == ':' || p.source[i+1] == '.' || p.source[i+1] == '=') {
					state.bracketSpecialDelimiter = p.source[i+1]
					state.bracketFirstCharacter = false
					state.bracketCanNegate = false
					i += 2
					continue
				}
				if state.bracketFirstCharacter {
					if state.bracketCanNegate && (c == '!' || c == '^') {
						state.bracketCanNegate = false
						i++
						continue
					}
					if c == ']' {
						state.bracketFirstCharacter = false
						state.bracketCanNegate = false
						i++
						continue
					}
					state.bracketFirstCharacter = false
					state.bracketCanNegate = false
				}
				if c == ']' {
					state.bracketDepth = 0
				}
				i++
				continue
			}
			if c == '[' {
				if err := flushWord(); err != nil {
					return 0, err
				}
				state.bracketDepth = 1
				state.bracketFirstCharacter = true
				state.bracketCanNegate = true
				i++
				continue
			}
		}
		inCasePattern := len(caseStates) > 0 && caseStates[len(caseStates)-1].inPattern
		if stop != 0 && c == stop && !inCasePattern {
			if err := flushWord(); err != nil {
				return 0, err
			}
			for range controls {
				p.leave()
			}
			return i + 1, nil
		}

		switch c {
		case ' ', '\t', '\r':
			if err := flushWord(); err != nil {
				return 0, err
			}
			i++
		case '\n':
			if err := flushWord(); err != nil {
				return 0, err
			}
			commandStart = true
			i++
			if len(pending) != 0 {
				var err error
				i, err = p.scanHereDocs(i, pending)
				pending = nil
				if err != nil {
					return 0, err
				}
			}
		case '#':
			if !wordStarted {
				for i < len(p.source) && p.source[i] != '\n' {
					i++
				}
				continue
			}
			word = append(word, c)
			wordStarted = true
			i++
		case '\'':
			if !wordStarted {
				wordOffset = i
			}
			wordStarted, wordBare = true, false
			var err error
			i, err = p.scanSingleQuote(i+1, &word)
			if err != nil {
				return 0, err
			}
		case '"':
			if !wordStarted {
				wordOffset = i
			}
			wordStarted, wordBare = true, false
			var err error
			i, err = p.scanDoubleQuote(i+1, &word)
			if err != nil {
				return 0, err
			}
		case '\\':
			if i+1 < len(p.source) && p.source[i+1] == '\n' {
				// Bash removes backslash-newline before tokenization. Preserve the
				// current word and its bare/quoted state across the continuation.
				i += 2
				continue
			}
			if !wordStarted {
				wordOffset = i
			}
			wordStarted, wordBare = true, false
			if i+1 < len(p.source) {
				word = append(word, p.source[i+1])
				i += 2
			} else {
				i++
			}
		case '$':
			if !wordStarted {
				wordOffset = i
			}
			wordStarted, wordBare = true, false
			begin := i
			var next int
			var err error
			switch {
			case i+2 < len(p.source) && p.source[i+1] == '(' && p.source[i+2] == '(':
				if err = p.enter(i, "arithmetic expansion"); err == nil {
					next, err = p.scanArithmetic(i + 3)
					p.leave()
				}
			case i+1 < len(p.source) && p.source[i+1] == '(':
				if err = p.enter(i, "command substitution"); err == nil {
					next, err = p.scanShell(i+2, ')')
					p.leave()
				}
			case i+1 < len(p.source) && p.source[i+1] == '{':
				if err = p.enter(i, "parameter expansion"); err == nil {
					next, err = p.scanParameter(i + 2)
					p.leave()
				}
			default:
				word = append(word, c)
				i++
				continue
			}
			if err != nil {
				return 0, err
			}
			if next > begin {
				word = append(word, p.source[begin:next]...)
			}
			i = next
		case '`':
			if !wordStarted {
				wordOffset = i
			}
			wordStarted, wordBare = true, false
			if err := p.enter(i, "backtick substitution"); err != nil {
				return 0, err
			}
			begin := i
			var err error
			i, err = p.scanShell(i+1, '`')
			p.leave()
			if err != nil {
				return 0, err
			}
			word = append(word, p.source[begin:i]...)
		case '(':
			if err := flushWord(); err != nil {
				return 0, err
			}
			if len(caseStates) > 0 && caseStates[len(caseStates)-1].inPattern {
				if err := p.enter(i, "case pattern parentheses"); err != nil {
					return 0, err
				}
				caseStates[len(caseStates)-1].parenDepth++
				commandStart = false
				i++
				continue
			}
			if i+1 < len(p.source) && p.source[i+1] == '(' && commandStart {
				if err := p.enter(i, "arithmetic command"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanArithmetic(i + 2)
				p.leave()
				if err != nil {
					return 0, err
				}
				i, commandStart = next, false
				continue
			}
			if err := p.enter(i, "subshell"); err != nil {
				return 0, err
			}
			var next int
			next, err := p.scanShell(i+1, ')')
			p.leave()
			if err != nil {
				return 0, err
			}
			i, commandStart = next, true
		case ')':
			if err := flushWord(); err != nil {
				return 0, err
			}
			if len(caseStates) > 0 && caseStates[len(caseStates)-1].inPattern {
				state := &caseStates[len(caseStates)-1]
				if state.parenDepth > 0 {
					state.parenDepth--
					p.leave()
					commandStart = false
				} else {
					state.inPattern = false
					commandStart = true
				}
			} else {
				commandStart = true
			}
			i++
		case '{':
			if err := flushWord(); err != nil {
				return 0, err
			}
			if commandStart || pendingFunction {
				if err := p.enter(i, "brace group"); err != nil {
					return 0, err
				}
				controls = append(controls, shellControlBrace)
				pendingFunction = false
			}
			commandStart = true
			i++
		case '}':
			if err := flushWord(); err != nil {
				return 0, err
			}
			if commandStart && len(controls) > 0 && controls[len(controls)-1] == shellControlBrace {
				controls = controls[:len(controls)-1]
				p.leave()
			}
			commandStart = true
			i++
		case ';', '&', '|':
			if err := flushWord(); err != nil {
				return 0, err
			}
			caseArmSeparator := c == ';' && i+1 < len(p.source) && (p.source[i+1] == ';' || p.source[i+1] == '&')
			commandStart = true
			if i+1 < len(p.source) && p.source[i+1] == c {
				i += 2
			} else if c == ';' && i+1 < len(p.source) && (p.source[i+1] == '&' || p.source[i+1] == '|') {
				i += 2
			} else {
				i++
			}
			if caseArmSeparator && len(caseStates) > 0 && !caseStates[len(caseStates)-1].awaitingIn {
				state := &caseStates[len(caseStates)-1]
				state.inPattern = false
				state.awaitingArm = true
				state.parenDepth = 0
				state.bracketDepth = 0
			}
		case '<':
			if err := flushWord(); err != nil {
				return 0, err
			}
			if i+1 < len(p.source) && p.source[i+1] == '<' && (i+2 == len(p.source) || p.source[i+2] != '<') {
				captureHereDoc = true
				hereDocStripTabs = i+2 < len(p.source) && p.source[i+2] == '-'
				i += 2
				if hereDocStripTabs {
					i++
				}
				commandStart = false
			} else {
				i++
			}
		case '>':
			if err := flushWord(); err != nil {
				return 0, err
			}
			i++
			if i < len(p.source) && p.source[i] == '>' {
				i++
			}
		default:
			if !wordStarted {
				wordOffset = i
			}
			word = append(word, c)
			wordStarted = true
			i++
		}
	}

	if err := flushWord(); err != nil {
		return 0, err
	}
	for range controls {
		p.leave()
	}
	return len(p.source), nil
}

func (p *shellNestingPreflight) scanSingleQuote(start int, word *[]byte) (int, error) {
	for i := start; i < len(p.source); i++ {
		if p.source[i] == '\'' {
			return i + 1, nil
		}
		*word = append(*word, p.source[i])
	}
	return len(p.source), nil
}

func (p *shellNestingPreflight) scanDoubleQuote(start int, word *[]byte) (int, error) {
	for i := start; i < len(p.source); {
		switch p.source[i] {
		case '"':
			return i + 1, nil
		case '\\':
			if i+1 < len(p.source) {
				if word != nil {
					*word = append(*word, p.source[i+1])
				}
				i += 2
			} else {
				i++
			}
		case '$':
			begin := i
			if i+2 < len(p.source) && p.source[i+1] == '(' && p.source[i+2] == '(' {
				if err := p.enter(i, "arithmetic expansion"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanArithmetic(i + 3)
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else if i+1 < len(p.source) && p.source[i+1] == '(' {
				if err := p.enter(i, "command substitution"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanShell(i+2, ')')
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else if i+1 < len(p.source) && p.source[i+1] == '{' {
				if err := p.enter(i, "parameter expansion"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanParameter(i + 2)
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else {
				i++
			}
			if word != nil && i > begin {
				*word = append(*word, p.source[begin:i]...)
			}
		case '`':
			begin := i
			if err := p.enter(i, "backtick substitution"); err != nil {
				return 0, err
			}
			var next int
			next, err := p.scanShell(i+1, '`')
			p.leave()
			if err != nil {
				return 0, err
			}
			if word != nil {
				*word = append(*word, p.source[begin:next]...)
			}
			i = next
		default:
			if word != nil {
				*word = append(*word, p.source[i])
			}
			i++
		}
	}
	return len(p.source), nil
}

func (p *shellNestingPreflight) scanParameter(start int) (int, error) {
	for i := start; i < len(p.source); {
		if p.source[i] == '}' {
			return i + 1, nil
		}
		switch p.source[i] {
		case '\\':
			if i+1 < len(p.source) {
				i += 2
			} else {
				i++
			}
		case '$':
			if i+2 < len(p.source) && p.source[i+1] == '(' && p.source[i+2] == '(' {
				if err := p.enter(i, "arithmetic expansion"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanArithmetic(i + 3)
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else if i+1 < len(p.source) && p.source[i+1] == '(' {
				if err := p.enter(i, "command substitution"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanShell(i+2, ')')
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else if i+1 < len(p.source) && p.source[i+1] == '{' {
				if err := p.enter(i, "nested parameter expansion"); err != nil {
					return 0, err
				}
				var next int
				next, err := p.scanParameter(i + 2)
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else {
				i++
			}
		case '`':
			if err := p.enter(i, "backtick substitution"); err != nil {
				return 0, err
			}
			var next int
			next, err := p.scanShell(i+1, '`')
			p.leave()
			if err != nil {
				return 0, err
			}
			i = next
		default:
			i++
		}
	}
	return len(p.source), nil
}

func (p *shellNestingPreflight) scanArithmetic(start int) (int, error) {
	parenDepth := 0
	for i := start; i < len(p.source); {
		if parenDepth == 0 && i+1 < len(p.source) && p.source[i] == ')' && p.source[i+1] == ')' {
			return i + 2, nil
		}
		switch p.source[i] {
		case '(':
			if err := p.enter(i, "arithmetic parentheses"); err != nil {
				return 0, err
			}
			parenDepth++
			i++
		case ')':
			if parenDepth > 0 {
				parenDepth--
				p.leave()
			}
			i++
		case '\\':
			if i+1 < len(p.source) {
				i += 2
			} else {
				i++
			}
		case '$':
			if i+1 < len(p.source) && p.source[i+1] == '(' {
				if err := p.enter(i, "command substitution"); err != nil {
					return 0, err
				}
				var next int
				var err error
				if i+2 < len(p.source) && p.source[i+2] == '(' {
					next, err = p.scanArithmetic(i + 3)
				} else {
					next, err = p.scanShell(i+2, ')')
				}
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else if i+1 < len(p.source) && p.source[i+1] == '{' {
				if err := p.enter(i, "parameter expansion"); err != nil {
					return 0, err
				}
				var next int
				var err error
				next, err = p.scanParameter(i + 2)
				p.leave()
				if err != nil {
					return 0, err
				}
				i = next
			} else {
				i++
			}
		case '"':
			var err error
			i, err = p.scanDoubleQuote(i+1, nil)
			if err != nil {
				return 0, err
			}
		case '`':
			if err := p.enter(i, "backtick substitution"); err != nil {
				return 0, err
			}
			var next int
			var err error
			next, err = p.scanShell(i+1, '`')
			p.leave()
			if err != nil {
				return 0, err
			}
			i = next
		default:
			i++
		}
	}
	for ; parenDepth > 0; parenDepth-- {
		p.leave()
	}
	return len(p.source), nil
}

func (p *shellNestingPreflight) scanHereDocs(start int, docs []shellHereDoc) (int, error) {
	position := start
	for _, doc := range docs {
		for position < len(p.source) {
			lineStart := position
			lineEnd := lineStart
			for lineEnd < len(p.source) && p.source[lineEnd] != '\n' {
				lineEnd++
			}
			line := p.source[lineStart:lineEnd]
			if doc.stripTabs {
				for len(line) > 0 && line[0] == '\t' {
					line = line[1:]
				}
			}
			if string(line) == doc.delimiter {
				position = lineEnd
				if position < len(p.source) {
					position++
				}
				break
			}
			if doc.expand {
				var err error
				position, err = p.scanHereDocExpansions(lineStart, lineEnd)
				if err != nil {
					return 0, err
				}
			}
			if position <= lineEnd {
				position = lineEnd
			}
			if position < len(p.source) && p.source[position] == '\n' {
				position++
			}
		}
	}
	return position, nil
}

func (p *shellNestingPreflight) scanHereDocExpansions(start, end int) (int, error) {
	for i := start; i < end; {
		if p.source[i] == '\\' && i+1 < end && (p.source[i+1] == '$' || p.source[i+1] == '`' || p.source[i+1] == '\\') {
			i += 2
			continue
		}
		if p.source[i] == '$' && i+1 < end {
			if err := p.enter(i, "here-document expansion"); err != nil {
				return 0, err
			}
			var next int
			var err error
			switch {
			case i+2 < end && p.source[i+1] == '(' && p.source[i+2] == '(':
				next, err = p.scanArithmetic(i + 3)
			case p.source[i+1] == '(':
				next, err = p.scanShell(i+2, ')')
			case p.source[i+1] == '{':
				next, err = p.scanParameter(i + 2)
			default:
				p.leave()
				i++
				continue
			}
			p.leave()
			if err != nil {
				return 0, err
			}
			i = next
			continue
		}
		if p.source[i] == '`' {
			if err := p.enter(i, "here-document backtick expansion"); err != nil {
				return 0, err
			}
			var err error
			i, err = p.scanShell(i+1, '`')
			p.leave()
			if err != nil {
				return 0, err
			}
			continue
		}
		i++
	}
	return end, nil
}
