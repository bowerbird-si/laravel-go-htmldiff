// Ported from ssddanbrown/htmldiff v2.0.0 (src/Utils.php, b7bc848b, MIT License).

package htmldiff

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func asciiWhitespace(ch rune) bool {
	return ch == ' ' || (ch >= '\t' && ch <= '\r')
}

func asciiLetter(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func isWhitespace(text string) bool {
	if text == "" {
		return false
	}
	for {
		text = strings.TrimLeftFunc(text, asciiWhitespace)
		rest, found := strings.CutPrefix(text, "&nbsp;")
		if !found {
			return text == ""
		}
		text = rest
	}
}

func isWordChar(ch rune) bool {
	if ch < utf8.RuneSelf {
		return asciiLetter(byte(ch)) || ch >= '0' && ch <= '9' || ch == '_' || ch == '#' || ch == '@'
	}
	return unicode.Is(unicode.L, ch) || unicode.Is(unicode.N, ch) ||
		unicode.Is(unicode.Mn, ch) || unicode.Is(unicode.Pc, ch)
}

func trailingSuffixIsWord(word string, lastCharBytes int) bool {
	if lastCharBytes != 0 {
		word = word[max(0, len(word)-lastCharBytes):]
	}
	if len(word) == 1 && word[0] < utf8.RuneSelf {
		return isWordChar(rune(word[0]))
	}
	return utf8.ValidString(word) && strings.ContainsFunc(word, isWordChar)
}

func isTag(word string) bool {
	if strings.HasPrefix(word, "<img") {
		return false
	}
	trimmed := strings.TrimFunc(word, asciiWhitespace)
	return len(trimmed) > 2 && trimmed[0] == '<' && trimmed[len(trimmed)-1] == '>' &&
		!strings.Contains(trimmed[1:len(trimmed)-1], ">")
}

func stripAnyAttributes(word string) string {
	if !isTag(word) {
		return word
	}
	tag := ""
	for i := 0; i < len(word); i++ {
		if word[i] != '<' {
			continue
		}
		tail := word[i+1:]
		end := strings.IndexFunc(tail, func(ch rune) bool { return ch == '>' || asciiWhitespace(ch) })
		if end < 0 {
			end = len(tail)
		}
		if end != 0 {
			tag = word[i : i+1+end]
			break
		}
	}
	suffix := ">"
	if strings.HasSuffix(word, "/>") && !strings.HasSuffix(tag, "/") {
		suffix = "/>"
	}
	if len(word) == len(tag)+len(suffix) && strings.HasPrefix(word, tag) && strings.HasSuffix(word, suffix) {
		return word
	}
	return tag + suffix
}

var formattingTags = [...]string{"strong", "b", "i", "em", "big", "small", "u", "sub", "sup", "strike", "s"}

func equalFoldASCII(text, lower string) bool {
	if len(text) != len(lower) {
		return false
	}
	for i := range len(text) {
		ch := text[i]
		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		if ch != lower[i] {
			return false
		}
	}
	return true
}

func isOpenFormatting(word string) bool {
	for i := 0; i < len(word); i++ {
		if word[i] != '<' {
			continue
		}
		tail := word[i+1:]
		for _, name := range formattingTags {
			if len(tail) > len(name) && equalFoldASCII(tail[:len(name)], name) {
				next := tail[len(name)]
				if next == '>' || asciiWhitespace(rune(next)) {
					return true
				}
			}
		}
	}
	return false
}

func isCloseFormatting(word string) bool {
	if !strings.HasPrefix(word, "</") || !strings.HasSuffix(word, ">") {
		return false
	}
	name := word[2 : len(word)-1]
	for _, tag := range formattingTags {
		if equalFoldASCII(name, tag) {
			return true
		}
	}
	return false
}
