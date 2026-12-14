// Ported from ssddanbrown/htmldiff v2.0.0 (src/WordSplitter.php, b7bc848b, MIT License).
// Ported from ssddanbrown/htmldiff v2.0.0 (src/Mode.php, b7bc848b, MIT License).

package htmldiff

import (
	"fmt"
	"math"
	"unicode/utf8"
)

// ConvertHTMLToListOfWords splits HTML like PHP's WordSplitter::convertHtmlToListOfWords,
// with default resource limits.
func ConvertHTMLToListOfWords(text string, blockExpressions []string) ([]string, error) {
	return ConvertHTMLToListOfWordsWithLimits(text, blockExpressions, DefaultLimits())
}

// ConvertHTMLToListOfWordsWithLimits splits HTML like PHP's
// WordSplitter::convertHtmlToListOfWords, with caller-supplied limits.
func ConvertHTMLToListOfWordsWithLimits(text string, blockExpressions []string, limits Limits) ([]string, error) {
	if err := limits.validate(); err != nil {
		return nil, err
	}
	expressions, err := compileExpressions(blockExpressions, limits)
	if err != nil {
		return nil, err
	}
	if err := limits.checkInput("text", text); err != nil {
		return nil, err
	}
	return split(text, expressions, limits, "text")
}

type mode uint8

const (
	character mode = iota
	tag
	whitespace
	entity
)

func split(text string, expressions []blockExpression, limits Limits, side string) ([]string, error) {
	var blocks map[int]int
	if len(expressions) > 0 {
		blocks = make(map[int]int)
	}
	totalMatches := 0
	for _, expression := range expressions {
		remaining := limits.MaxBlockMatches - totalMatches
		req := -1
		if remaining < math.MaxInt {
			req = remaining + 1
		}
		spans := expression.regex.FindAllStringIndex(text, req)
		if len(spans) > remaining {
			return nil, &Error{
				Kind:       ErrWorkBudgetExceeded,
				Side:       side,
				Name:       "MaxBlockMatches",
				Expression: expression.original,
				Max:        limits.MaxBlockMatches,
				Message:    fmt.Sprintf("%s block expression matching exceeded the work budget of %d matches", side, limits.MaxBlockMatches),
			}
		}
		totalMatches += len(spans)
		for _, span := range spans {
			start, end := span[0], span[1]
			if start == end {
				continue
			}
			if _, found := blocks[start]; found {
				return nil, &Error{Kind: ErrOverlappingBlockExpression, Side: side, Expression: expression.original, Offset: start}
			}
			blocks[start] = end
		}
	}

	s := tokenizer{text: text, words: []string{}, lastCharBytes: 1, side: side, maxTokens: limits.MaxTokens}
	groupingUntil := 0
	for offset := 0; offset < len(text); {
		ch, size := utf8.DecodeRuneInString(text[offset:])
		end := offset + size
		if blockEnd, found := blocks[offset]; found {
			groupingUntil = blockEnd
		}
		if offset < groupingUntil {
			s.mode = character
		} else if err := s.advance(ch, offset, end); err != nil {
			return nil, err
		}
		offset = end
	}
	if err := s.flush(len(text)); err != nil {
		return nil, err
	}
	return s.words, nil
}

type tokenizer struct {
	text                 string
	words                []string
	wordsIsWhitespace    []bool
	start                int
	knownWhitespaceBytes int
	mode                 mode
	lastCharBytes        int
	side                 string
	maxTokens            int
}

func (s *tokenizer) currentIsWhitespace(end int) bool {
	suffix := s.text[s.start+s.knownWhitespaceBytes : end]
	if suffix == "" {
		return s.knownWhitespaceBytes != 0
	}
	return isWhitespace(suffix)
}

func (s *tokenizer) flush(end int) error {
	if s.start == end {
		return nil
	}
	if len(s.words) == s.maxTokens {
		return &Error{Kind: ErrTooManyTokens, Side: s.side, Actual: len(s.words) + 1, Max: s.maxTokens}
	}
	s.words = append(s.words, s.text[s.start:end])
	s.wordsIsWhitespace = append(s.wordsIsWhitespace, s.currentIsWhitespace(end))
	s.start = end
	s.knownWhitespaceBytes = 0
	return nil
}

func (s *tokenizer) startToken(offset int, next mode) error {
	s.mode = next
	return s.flush(offset)
}

func (s *tokenizer) advance(ch rune, offset, end int) error {
	previousCharBytes := s.lastCharBytes
	s.lastCharBytes = end - offset

	switch {
	case s.mode == tag:
		if ch == '>' {
			s.lastCharBytes = 0
			return s.startToken(end, character)
		}
	case ch == '<':
		return s.startToken(offset, tag)
	case ch == '&' && (s.mode == character || s.mode == whitespace):
		return s.startToken(offset, entity)
	case asciiWhitespace(ch):
		if s.mode != whitespace {
			return s.startToken(offset, whitespace)
		}
	case s.mode == whitespace:
		return s.startToken(offset, character)
	case s.mode == character:
		if !(s.start == offset && isWordChar(ch)) &&
			!trailingSuffixIsWord(s.text[s.start:offset], previousCharBytes) {
			return s.flush(offset)
		}
	case ch == ';':
		// PHP checks for more than two tokens after appending the entity.
		if last := len(s.words) - 1; last >= 1 && s.wordsIsWhitespace[last] && s.currentIsWhitespace(end) {
			s.start -= len(s.words[last])
			s.words = s.words[:last]
			s.wordsIsWhitespace = s.wordsIsWhitespace[:last]
			s.knownWhitespaceBytes = end - s.start
			s.mode = whitespace
		} else {
			s.lastCharBytes = 0
			return s.startToken(end, character)
		}
	case !isWordChar(ch):
		return s.startToken(offset, character)
	}
	return nil
}
