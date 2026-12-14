// Ported from ssddanbrown/htmldiff v2.0.0 (src/Diff.php, b7bc848b, MIT License).
// Ported from ssddanbrown/htmldiff v2.0.0 (src/Action.php, b7bc848b, MIT License).
// Ported from ssddanbrown/htmldiff v2.0.0 (src/Operation.php, b7bc848b, MIT License).

package htmldiff

import "strings"

func render(old, newWords []string, matches []diffMatch) string {
	var r renderer
	oldPos, newPos := 0, 0
	for _, found := range matches {
		removed, added := old[oldPos:found.old], newWords[newPos:found.new]
		switch {
		case len(removed) != 0 && len(added) != 0:
			r.wrap(removed, `<del class="diffmod">`, "</del>")
			r.wrap(added, `<ins class="diffmod">`, "</ins>")
		case len(removed) != 0:
			r.wrap(removed, `<del class="diffdel">`, "</del>")
		case len(added) != 0:
			r.wrap(added, `<ins class="diffins">`, "</ins>")
		}
		oldPos, newPos = found.endOld(), found.endNew()
		r.writeWords(newWords[found.new:newPos])
	}
	return r.out.String()
}

type renderer struct {
	out        strings.Builder
	formatting []string
}

func (r *renderer) writeWords(words []string) {
	for _, word := range words {
		r.out.WriteString(word)
	}
}

func (r *renderer) wrap(words []string, open, close string) {
	for len(words) > 0 {
		nonTags := runLength(words, func(word string) bool { return !isTag(word) })
		before, after := "", ""
		switch {
		case nonTags != 0:
			r.out.WriteString(open)
			run := words[:nonTags]
			if run[0] == " " {
				r.out.WriteString("&nbsp;")
				run = run[1:]
			}
			r.writeWords(run)
			r.out.WriteString(close)
			words = words[nonTags:]
		case isOpenFormatting(words[0]):
			r.formatting = append(r.formatting, words[0])
			after = `<ins class="mod">`
			if close == "</del>" {
				words = words[runLength(words, isOpenFormatting):]
			}
		case isCloseFormatting(words[0]):
			if index := len(r.formatting) - 1; index >= 0 {
				openingTag := r.formatting[index]
				r.formatting = r.formatting[:index]
				if openingTag == strings.ReplaceAll(words[len(words)-1], "/", "") {
					before = "</ins>"
				}
			}
			if close == "</del>" {
				words = words[runLength(words, isCloseFormatting):]
			}
		}
		tags := runLength(words, isTag)
		r.out.WriteString(before)
		r.writeWords(words[:tags])
		r.out.WriteString(after)
		words = words[tags:]
	}
}

func runLength(words []string, condition func(string) bool) int {
	for i, word := range words {
		if !condition(word) {
			return i
		}
	}
	return len(words)
}
