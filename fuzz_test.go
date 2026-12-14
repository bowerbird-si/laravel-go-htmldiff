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
		MaxBlockMatches: 512, MaxRegexNodes: 256,
		MaxMatchComparisons: 5_000, MaxMatchWindows: 5_000,
		MaxMatchKeyBytes: 65_536,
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
				ErrInputTooLarge, ErrTooManyTokens, ErrOverlappingBlockExpression, ErrWorkBudgetExceeded)
			return
		}
		if strings.Join(words, "") != text {
			t.Fatalf("grouping changed input bytes: %q", words)
		}
	})
}

func FuzzDiffWithBlockExpressions(f *testing.F) {
	for _, seed := range [][4]string{
		{"<p>Due 1 Jan 2026</p>", "<p>Due 12 Feb 2026</p>", `/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`, ""},
		{"<strong>a &amp; b</strong>", "<b>a &nbsp; c</b>", `/&[a-z]+;/`, `<b>`},
		{"<img src=\"a\"><b>x</b>", "<img src=\"b\"><i>x</i>", `<img[^>]*>`, `(?:)`},
		{"&x<b>&amp", "&&amp;&y<i>", `&[a-z]+`, `<b>`},
		{"<\xff>a\xfe", "<\xfe>b\xff", `\x{FFFD}+`, `/a . b/isx`},
	} {
		f.Add(seed[0], seed[1], seed[2], seed[3], byte(0))
		f.Add(seed[0], seed[1], seed[2], seed[3], byte(255))
	}
	f.Fuzz(func(t *testing.T, oldHTML, newHTML, first, second string, options byte) {
		diff := New(oldHTML, newHTML).Limits(fuzzLimits()).
			IgnoreWhitespaceDifferences(options&1 == 0).
			RepeatingWordsAccuracy(float64((options>>1)&7) / 7).
			OrphanMatchThreshold(float64(options>>4) / 15)
		if first != "" {
			diff.AddBlockExpression(first)
		}
		if second != "" {
			diff.AddBlockExpression(second)
		}
		got, err := diff.Build()
		if err != nil {
			checkFuzzError(t, err, ErrBlockExpressionTooLong, ErrInvalidBlockExpression,
				ErrInputTooLarge, ErrTooManyTokens, ErrOverlappingBlockExpression, ErrWorkBudgetExceeded)
			return
		}
		if oldHTML == newHTML && got != newHTML {
			t.Fatal("identical inputs changed")
		}
		requireBuild(t, diff.Clone(), got)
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
