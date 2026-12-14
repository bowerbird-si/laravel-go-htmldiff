package htmldiff

import (
	"errors"
	"strings"
	"testing"
)

func fuzzLimits() Limits {
	return Limits{
		MaxInputBytes: 2_048, MaxTokens: 256,
		MaxBlockExpressions: 4, MaxBlockExpressionBytes: 256,
		MaxRegexNodes: 256, MaxMatchComparisons: 5_000,
	}
}

func FuzzDiffHTML(f *testing.F) {
	for _, seed := range [][2]string{
		{"", ""}, {"", " x"}, {"x  ", "x &nbsp;"},
		{"<p>Draft</p>", "<p>Approved</p>"},
		{"<strong>a</strong>", "<b>a</b><i>x</i>"},
		{`<img src="a"><IMG src="b">`, `<imgx src="b"><IMG src="c">`},
		{`<p a="x>y">été</p>`, "<p>🙂 &amp; 中文"},
		{"<\xff>&#xff;", "<\xfe>&#xff;\xc0"},
		{strings.Repeat("a ", 70) + "b", strings.Repeat("a ", 70) + "c"},
	} {
		f.Add(seed[0], seed[1], byte(0))
		f.Add(seed[0], seed[1], byte(255))
	}
	f.Fuzz(func(t *testing.T, oldHTML, newHTML string, options byte) {
		diff := New(oldHTML, newHTML).Limits(fuzzLimits()).
			IgnoreWhitespaceDifferences(options&1 == 0).
			RepeatingWordsAccuracy(float64((options>>1)&7) / 7).
			OrphanMatchThreshold(float64(options>>4) / 15)
		got, err := diff.Build()
		if err != nil {
			checkFuzzError(t, err, ErrInputTooLarge, ErrTooManyTokens, ErrWorkBudgetExceeded)
			return
		}
		if oldHTML == newHTML && got != newHTML {
			t.Fatal("identical inputs changed")
		}
		requireBuild(t, diff.Clone(), got)
	})
}

func FuzzSplitWords(f *testing.F) {
	for _, text := range []string{
		"", "<", "</", "< >x< />", "&", "&&amp;", "&x;", "&x<b>", "x &nbsp; &nbsp;",
		"\t\n\v\f\r  ", "α٩é_\u0301\u203f@# © 中文!\u200d𖺠",
		"\xffx\xc0\xa0", "<\xff a=\xc3>&\xed\xa0\x80;",
	} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		words, err := ConvertHTMLToListOfWordsWithLimits(text, nil, fuzzLimits())
		if err != nil {
			checkFuzzError(t, err, ErrInputTooLarge, ErrTooManyTokens)
			return
		}
		if strings.Join(words, "") != text {
			t.Fatalf("tokenization changed input bytes: %q", words)
		}
	})
}

func FuzzBlockExpressions(f *testing.F) {
	for _, seed := range [][3]string{
		{"a b", "^", "$"},
		{"a été b", "été", "é"},
		{"ab def gh", "ab def gh", "def"},
		{"a A\nB z", "/a . b/isx", ""},
		{"a ABC/def z", `/abc\/def/i`, `\d+`},
		{"a ]# z", `/a [[:alpha:] #] \Q[# ]\E/x`, `/[^]# ]/x`},
		{"a\xffb", `\x{FFFD}`, "\xff"},
		{"xx", "a{1000}{1000}", "(a)\\1"},
		{"xyz", "(?=x)", "/x/Q"},
	} {
		f.Add(seed[0], seed[1], seed[2])
	}
	f.Fuzz(func(t *testing.T, text, first, second string) {
		words, err := ConvertHTMLToListOfWordsWithLimits(text, []string{first, second}, fuzzLimits())
		if err != nil {
			checkFuzzError(t, err, ErrBlockExpressionTooLong, ErrInvalidBlockExpression,
				ErrInputTooLarge, ErrTooManyTokens, ErrOverlappingBlockExpression)
			return
		}
		if strings.Join(words, "") != text {
			t.Fatalf("grouping changed input bytes: %q", words)
		}
	})
}

func checkFuzzError(t *testing.T, err error, allowed ...error) {
	t.Helper()
	var detail *Error
	if errors.As(err, &detail) {
		for _, kind := range allowed {
			if errors.Is(err, kind) {
				return
			}
		}
	}
	t.Fatalf("unexpected error %T: %v", err, err)
}
