// Ported from ssddanbrown/htmldiff v2.0.0 (src/WordSplitter.php, b7bc848b, MIT License).

package htmldiff

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"strings"
)

type blockExpression struct {
	original string
	regex    *regexp.Regexp
}

func compileExpressions(expressions []string, limits Limits) ([]blockExpression, error) {
	if len(expressions) > limits.MaxBlockExpressions {
		return nil, &Error{Kind: ErrTooManyBlockExpressions, Actual: len(expressions), Max: limits.MaxBlockExpressions}
	}
	compiled := make([]blockExpression, 0, len(expressions))
	for _, original := range expressions {
		if len(original) > limits.MaxBlockExpressionBytes {
			return nil, &Error{Kind: ErrBlockExpressionTooLong, Actual: len(original), Max: limits.MaxBlockExpressionBytes}
		}
		re, err := compileExpression(original, limits.MaxRegexNodes)
		if err != nil {
			return nil, &Error{Kind: ErrInvalidBlockExpression, Expression: original, Message: err.Error(), Err: err}
		}
		compiled = append(compiled, blockExpression{original, re})
	}
	return compiled, nil
}

func compileExpression(original string, maxNodes int) (*regexp.Regexp, error) {
	body, flags := slashDelimited(original)
	var modifiers strings.Builder
	extended := false
	for _, flag := range flags {
		switch flag {
		case 'i', 'm', 's':
			modifiers.WriteRune(flag)
		case 'x':
			extended = true
		case 'u':
			// Go regexes use UTF-8 by default.
		default:
			return nil, fmt.Errorf("unsupported flag %q", flag)
		}
	}
	if extended {
		body = extendedPattern(body)
	}
	if modifiers.Len() != 0 {
		body = "(?" + modifiers.String() + ")" + body
	}

	parsed, err := syntax.Parse(body, syntax.Perl)
	if err != nil {
		return nil, err
	}
	if _, ok := expandedNodes(parsed, maxNodes); !ok {
		return nil, fmt.Errorf("expanded regex syntax exceeds %d nodes", maxNodes)
	}
	stripped := stripCaptures(parsed)
	prog, err := syntax.Compile(stripped.Simplify())
	if err != nil {
		return nil, err
	}
	if len(prog.Inst) > maxNodes {
		return nil, fmt.Errorf("compiled regex exceeds %d instructions", maxNodes)
	}
	return regexp.Compile(stripped.String())
}

// stripCaptures removes OpCapture wrappers from a validated RE2 syntax tree.
// Because RE2 has no backreferences and the splitter uses only whole-match
// offsets, stripping captures preserves match boundaries while preventing
// regexp.FindAllStringIndex from allocating per-match submatch slots.
func stripCaptures(re *syntax.Regexp) *syntax.Regexp {
	if re.Op == syntax.OpCapture && len(re.Sub) == 1 {
		return stripCaptures(re.Sub[0])
	}
	for i, sub := range re.Sub {
		re.Sub[i] = stripCaptures(sub)
	}
	return re
}

// expandedNodes charges repetitions without materializing their copies. Divide
// the remaining budget before descending so the arithmetic also works on 386.
func expandedNodes(re *syntax.Regexp, budget int) (int, bool) {
	cost := 1
	// A literal compiles to one instruction per rune. A character class
	// compiles to one instruction containing its rune ranges.
	if re.Op == syntax.OpLiteral {
		cost = max(1, len(re.Rune))
	}
	if cost > budget {
		return 0, false
	}
	copies := 1
	if re.Op == syntax.OpRepeat {
		copies = re.Max
		if copies < 0 {
			copies = re.Min + 1
		}
		copies = max(1, copies)
	}
	for _, sub := range re.Sub {
		n, ok := expandedNodes(sub, (budget-cost)/copies)
		if !ok {
			return 0, false
		}
		cost += n * copies
	}
	return cost, true
}

func slashDelimited(expression string) (body, flags string) {
	end := strings.LastIndexByte(expression, '/')
	if end <= 0 || expression[0] != '/' {
		return expression, ""
	}
	start := end
	for start > 0 && expression[start-1] == '\\' {
		start--
	}
	if (end-start)%2 != 0 {
		return expression, ""
	}
	flags = expression[end+1:]
	for i := range len(flags) {
		if !asciiLetter(flags[i]) {
			return expression, ""
		}
	}
	return strings.ReplaceAll(expression[1:end], `\/`, "/"), flags
}

// extendedPattern treats spaces and comments as syntax only outside classes,
// escapes, and quoted literals.
func extendedPattern(pattern string) string {
	var out strings.Builder
	inClass, quoted := false, false
	for i := 0; i < len(pattern); {
		ch := pattern[i]
		switch {
		case quoted:
			if strings.HasPrefix(pattern[i:], `\E`) {
				out.WriteString(`\E`)
				i += 2
				quoted = false
				continue
			}
		case ch == '\\' && i+1 < len(pattern):
			out.WriteString(pattern[i : i+2])
			quoted = pattern[i+1] == 'Q'
			i += 2
			continue
		case inClass:
			if ch == ']' {
				inClass = false
			} else if end := posixClassEnd(pattern, i); end != i {
				out.WriteString(pattern[i:end])
				i = end
				continue
			}
		case ch == '[':
			start := i
			i++
			if i < len(pattern) && pattern[i] == '^' {
				i++
			}
			if i < len(pattern) && pattern[i] == ']' {
				i++
			}
			out.WriteString(pattern[start:i])
			inClass = true
			continue
		case asciiWhitespace(rune(ch)):
			i++
			continue
		case ch == '#':
			for i < len(pattern) && pattern[i] != '\n' {
				i++
			}
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return out.String()
}

func posixClassEnd(pattern string, start int) int {
	if !strings.HasPrefix(pattern[start:], "[:") {
		return start
	}
	i := start + 2
	if i < len(pattern) && pattern[i] == '^' {
		i++
	}
	for i < len(pattern) && asciiLetter(pattern[i]) {
		i++
	}
	if strings.HasPrefix(pattern[i:], ":]") {
		return i + 2
	}
	return start
}
