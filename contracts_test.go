package htmldiff

import (
	"errors"
	"math"
	"reflect"
	"regexp/syntax"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"
)

func requireError(t *testing.T, err error, kind error) *Error {
	t.Helper()
	var detail *Error
	if !errors.Is(err, kind) || !errors.As(err, &detail) {
		t.Fatalf("got %v, want *Error with kind %s", err, kind)
	}
	return detail
}

func requireBuild(t *testing.T, d *Diff, expected string) {
	t.Helper()
	got, err := d.Build()
	if err != nil || got != expected {
		t.Errorf("Build() = %q, %v; want %q", got, err, expected)
	}
}

func requireSplit(t *testing.T, text string, expressions []string, expected ...string) {
	t.Helper()
	got, err := ConvertHTMLToListOfWords(text, expressions)
	if err != nil || !slices.Equal(got, expected) {
		t.Fatalf("split(%q, %q) = %q, %v; want %q", text, expressions, got, err, expected)
	}
}

func TestBuildReusableAndConcurrent(t *testing.T) {
	diff := New("x 1 Jan 2026", "x 2 Jan 2026").AddBlockExpression(`/\d+ Jan \d+/`)
	const expected = `x<del class="diffmod"> 1 Jan 2026</del><ins class="diffmod"> 2 Jan 2026</ins>`
	requireBuild(t, diff, expected)
	requireBuild(t, diff.Clone(), expected)
	var workers sync.WaitGroup
	for range 16 {
		workers.Go(func() {
			requireBuild(t, diff, expected)
			requireBuild(t, diff, expected)
		})
	}
	workers.Wait()

	// Start with a spare slot so a shallow slice copy would also alias appends.
	base := New("x", "y")
	base.blockExpressions = make([]string, 0, 1)
	clone := base.Clone().AddBlockExpression("[")
	base.AddBlockExpression("y")
	_, err := clone.Build()
	requireError(t, err, ErrInvalidBlockExpression)
	requireBuild(t, base, `<del class="diffmod">x</del><ins class="diffmod">y</ins>`)
}

func TestValidationOrderOnEqualInputs(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxInputBytes, limits.MaxBlockExpressions = 1, 0
	diff := New("é", "é").Limits(limits).AddBlockExpression("[").OrphanMatchThreshold(2)

	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.01, 1.01} {
		_, err := diff.RepeatingWordsAccuracy(value).Build()
		if e := requireError(t, err, ErrInvalidOption); e.Name != "repeating_words_accuracy" {
			t.Fatal(e)
		}
		_, err = diff.RepeatingWordsAccuracy(1).OrphanMatchThreshold(value).Build()
		if e := requireError(t, err, ErrInvalidOption); e.Name != "orphan_match_threshold" {
			t.Fatal(e)
		}
	}
	_, err := diff.OrphanMatchThreshold(0).Build()
	if e := requireError(t, err, ErrTooManyBlockExpressions); e.Actual != 1 || e.Max != 0 {
		t.Fatal(e)
	}
	limits.MaxBlockExpressions, limits.MaxTokens = 1, 0
	_, err = diff.Limits(limits).Build()
	requireError(t, err, ErrInvalidBlockExpression)
	for _, test := range []struct{ old, new, side string }{
		{"é", "é", "old"}, {"a", "é", "new"},
	} {
		_, err := New(test.old, test.new).Limits(limits).Build()
		if e := requireError(t, err, ErrInputTooLarge); e.Side != test.side || e.Actual != 2 || e.Max != 1 {
			t.Fatal(e)
		}
	}
	requireBuild(t, New("a", "a").Limits(limits), "a")
	limits.MaxMatchComparisons, limits.MaxBlockExpressions = 0, 2
	requireBuild(t, New("a", "a").Limits(limits).AddBlockExpression("a").AddBlockExpression("[a]"), "a")
	requireBuild(t, New("", "").Limits(Limits{}), "")
}

func TestNegativeLimits(t *testing.T) {
	fields := reflect.VisibleFields(reflect.TypeFor[Limits]())
	for _, field := range fields {
		t.Run(field.Name, func(t *testing.T) {
			limits := DefaultLimits()
			reflect.ValueOf(&limits).Elem().FieldByIndex(field.Index).SetInt(-1)
			_, err := New("", "").OrphanMatchThreshold(math.NaN()).AddBlockExpression("[").Limits(limits).Build()
			if e := requireError(t, err, ErrInvalidOption); e.Name != field.Name {
				t.Fatal(e)
			}
			_, err = ConvertHTMLToListOfWordsWithLimits("", []string{"["}, limits)
			if e := requireError(t, err, ErrInvalidOption); e.Name != field.Name {
				t.Fatal(e)
			}
		})
	}
	limits := UnlimitedLimits()
	for _, field := range fields {
		if got := reflect.ValueOf(limits).FieldByIndex(field.Index).Int(); got != math.MaxInt {
			t.Errorf("%s = %d, want MaxInt", field.Name, got)
		}
	}
}

func TestTokenLimitsInInputOrder(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxTokens = 2
	got, err := ConvertHTMLToListOfWordsWithLimits("x &nbsp;", nil, limits)
	if err != nil || !slices.Equal(got, []string{"x", " &nbsp;"}) {
		t.Fatalf("split = %q, %v", got, err)
	}

	check := func(err error, side string, actual, max int) {
		t.Helper()
		if e := requireError(t, err, ErrTooManyTokens); e.Side != side || e.Actual != actual || e.Max != max {
			t.Fatal(e)
		}
	}
	_, err = ConvertHTMLToListOfWordsWithLimits("a b", nil, limits)
	check(err, "text", 3, 2)
	_, err = New("a b", "a c").Limits(limits).Build()
	check(err, "old", 3, 2)
	_, err = New("a", "a c").Limits(limits).Build()
	check(err, "new", 3, 2)
	limits.MaxTokens = 0
	_, err = ConvertHTMLToListOfWordsWithLimits("a", nil, limits)
	check(err, "text", 1, 0)
}

func TestBoundsMatchWorkPerBuild(t *testing.T) {
	repetitive := strings.Repeat("repeat ", 1_000)
	limits := DefaultLimits()
	limits.MaxMatchComparisons = 100
	diff := New(repetitive+"left", repetitive+"right").Limits(limits)
	_, err := diff.Build()
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Max != 100 {
		t.Fatal(e)
	}
	got, err := diff.RepeatingWordsAccuracy(0).Build()
	if err != nil || !strings.Contains(got, `<del class="diffmod">repeat`) {
		t.Fatalf("pruned result length = %d, err = %v", len(got), err)
	}

	limits.MaxMatchComparisons = 1
	diff = New("a", "a b").Limits(limits)
	requireBuild(t, diff, `a<ins class="diffins">&nbsp;b</ins>`)
	requireBuild(t, diff, `a<ins class="diffins">&nbsp;b</ins>`)
	limits.MaxMatchComparisons = 0
	_, err = diff.Limits(limits).Build()
	requireError(t, err, ErrWorkBudgetExceeded)
	requireBuild(t, New("", "a").Limits(limits), `<ins class="diffins">a</ins>`)

	limits = UnlimitedLimits()
	limits.MaxMatchComparisons = 2
	diff = New("a<old>b", "a<new>b").Limits(limits)
	_, err = diff.Build()
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Max != 2 {
		t.Fatal(e)
	}
	requireBuild(t, diff.Limits(UnlimitedLimits()), "a<old><new>b")
}

func TestBlockSpansAndZeroWidth(t *testing.T) {
	requireSplit(t, "a b", []string{"^"}, "a", " ", "b")
	requireSplit(t, "a été b", []string{"été"}, "a", " été", " ", "b")
	requireSplit(t, "aéx", []string{"/aé/u"}, "aé", "x")
	_, err := ConvertHTMLToListOfWords("a été", []string{"été", "é"})
	if e := requireError(t, err, ErrOverlappingBlockExpression); e.Expression != "é" || e.Offset != 2 || e.Side != "text" {
		t.Fatal(e)
	}
}

func TestSlashDelimitersAndFlags(t *testing.T) {
	requireSplit(t, "a #abc# x", []string{"#abc#"}, "a", " #abc#", " ", "x")
	requireSplit(t, "a ABC/def z", []string{`/abc\/def/i`}, "a", " ABC/def", " ", "z")
	requireSplit(t, "a A\nB z", []string{"/a . b/isx"}, "a", " A\nB", " ", "z")
	requireSplit(t, "a\nB C", []string{"/^b c/im"}, "a", "\nB C")
	requireSplit(t, "a /z/2 x", []string{"/z/2"}, "a", " /z/2", " ", "x")
	requireSplit(t, "a \\ z", []string{`/\\/`}, "a", " \\", " ", "z")
	requireSplit(t, "a /a/ z", []string{`/a\/`}, "a", " /a/", " ", "z")
	requireSplit(t, "x éé", []string{`/\w+/u`}, "x", " ", "éé")
	for _, pattern := range []string{"/x/A", "(?=x)", `(x)\1`} {
		_, err := ConvertHTMLToListOfWords("x", []string{pattern})
		if e := requireError(t, err, ErrInvalidBlockExpression); e.Expression != pattern {
			t.Fatal(e)
		}
	}
}

func TestExtendedMode(t *testing.T) {
	for _, test := range []struct{ pattern, match string }{
		{"/a # comment\r\n b/x", "ab"},
		{`/a\ \# b/x`, "a #b"},
		{`/a [# ] b/x`, "a#b"},
		{`/a []# ] b/x`, "a]b"},
		{`/a [^]# ] b/x`, "azb"},
		{`/a [[:digit:] #] b/x`, "a b"},
		{`/a [[:^digit:] #] b/x`, "a#b"},
		{`/a [\]#] b/x`, "a]b"},
		{`/a \Q[# ]\E b/x`, "a[# ]b"},
		{`/a \Q x#\E b/x`, "a x#b"},
		{`/a \Q x#/x`, "a x#"},
	} {
		t.Run(test.pattern, func(t *testing.T) {
			re, err := compileExpression(test.pattern, DefaultLimits().MaxRegexNodes)
			if err != nil {
				t.Fatal(err)
			}
			if got := re.FindString(test.match); got != test.match {
				t.Errorf("matched %q in %q", got, test.match)
			}
		})
	}
}

func TestRawBlockExpressionByteLimit(t *testing.T) {
	const defaultMax = 4 * 1024
	if DefaultLimits().MaxBlockExpressionBytes != defaultMax {
		t.Fatal("unexpected default pattern byte limit")
	}
	atLimit := "/" + strings.Repeat("a", defaultMax-3) + "/i"
	requireSplit(t, "", []string{atLimit})
	overLimit := "/" + strings.Repeat("a", defaultMax-2) + "/Q"

	check := func(err error, actual, max int) {
		t.Helper()
		if e := requireError(t, err, ErrBlockExpressionTooLong); e.Actual != actual || e.Max != max {
			t.Fatal(e)
		}
	}
	_, err := ConvertHTMLToListOfWords("", []string{overLimit})
	check(err, defaultMax+1, defaultMax)
	_, err = New("", "").AddBlockExpression(overLimit).Build()
	check(err, defaultMax+1, defaultMax)
	limits := DefaultLimits()
	limits.MaxBlockExpressionBytes = 4
	requireBuild(t, New("", "").Limits(limits).AddBlockExpression("/é/"), "")
	_, err = New("", "").Limits(limits).AddBlockExpression("/é/i").Build()
	check(err, 5, 4)
}

func TestRegexBudgets(t *testing.T) {
	for _, test := range []struct {
		pattern string
		budget  int
		message string
	}{
		{"[a-z]{500}", 1, "expanded regex syntax"},
		{"a{1000}{1000}", 65_536, ""},   // Rejected by the Go parser.
		{"(a{1000}){1000}", 65_536, ""}, // Rejected by the Go parser's nesting check.
		{"a{1000}b{1000}", 1_500, "expanded regex syntax"},
		{"abc", 3, "compiled regex"},
		{"", 0, "expanded regex syntax"},
	} {
		limits := DefaultLimits()
		limits.MaxRegexNodes = test.budget
		_, err := ConvertHTMLToListOfWordsWithLimits("x", []string{test.pattern}, limits)
		e := requireError(t, err, ErrInvalidBlockExpression)
		if !strings.Contains(e.Message, test.message) {
			t.Errorf("%q: %v", test.pattern, e)
		}
	}

	// Go rejects nested counts over 1000 during parsing. Exercise the
	// pre-simplification arithmetic independently on that expansion shape.
	literal := &syntax.Regexp{Op: syntax.OpLiteral, Rune: []rune{'a'}}
	inner := &syntax.Regexp{Op: syntax.OpRepeat, Min: 1000, Max: 1000, Sub: []*syntax.Regexp{literal}}
	outer := &syntax.Regexp{Op: syntax.OpRepeat, Min: 1000, Max: 1000, Sub: []*syntax.Regexp{inner}}
	if _, ok := expandedNodes(outer, 65_536); ok {
		t.Fatal("expanded node budget accepted a million copies")
	}
	requireSplit(t, "a x y b", []string{"x y"}, "a", " x y", " ", "b")
	_, err := ConvertHTMLToListOfWords("x", []string{"["})
	var parseError *syntax.Error
	if !errors.As(err, &parseError) {
		t.Fatalf("expected wrapped regexp parser error, got %v", err)
	}
}

func TestJoinsFiftyThousandNBSP(t *testing.T) {
	whitespace := strings.Repeat(" &nbsp;", 50_000)
	start := time.Now()
	words, err := ConvertHTMLToListOfWords("x"+whitespace+"end", nil)
	elapsed := time.Since(start)
	if err != nil || !slices.Equal(words, []string{"x", whitespace, "end"}) {
		t.Fatalf("got %d tokens, err = %v, want 3 including joined whitespace", len(words), err)
	}
	if elapsed >= time.Second {
		t.Fatalf("split took %v", elapsed)
	}
}

func TestLargeAttributesWithSmallMatchBudget(t *testing.T) {
	attribute := strings.Repeat("cat", 65_536)
	old := `<p data-test="` + attribute + `">draft</p>`
	newHTML := `<p data-test="` + attribute + `x">final</p>`
	want := `<p data-test="` + attribute + `x"><del class="diffmod">draft</del><ins class="diffmod">final</ins></p>`
	limits := DefaultLimits()
	limits.MaxMatchComparisons = 3
	got, err := New(old, newHTML).Limits(limits).Build()
	if err != nil || got != want {
		t.Fatalf("large attribute output length = %d, want %d; err = %v", len(got), len(want), err)
	}
}

func TestGranularityFourVersusOne(t *testing.T) {
	const oldHTML, newHTML = "A X B Z A B Q", " A B "
	old, err := ConvertHTMLToListOfWords(oldHTML, nil)
	if err != nil {
		t.Fatal(err)
	}
	newWords, err := ConvertHTMLToListOfWords(newHTML, nil)
	if err != nil {
		t.Fatal(err)
	}
	finder := newMatchFinder(old, newWords, 0.5, true, UnlimitedLimits())
	if finder.granularity != 4 {
		t.Fatalf("granularity = %d, want 4", finder.granularity)
	}
	const full = `<del class="diffdel">A X B Z</del> A B <del class="diffdel">Q</del>`
	requireBuild(t, New(oldHTML, newHTML).RepeatingWordsAccuracy(0.5), full)
	finder.granularity = 1
	matches, err := finder.findMatchingBlocks()
	if err != nil {
		t.Fatal(err)
	}
	if one := render(old, newWords, removeOrphans(old, newWords, matches, 0)); one == full {
		t.Fatalf("granularity one unexpectedly matched granularity four: %q", one)
	}
}

func TestInvalidUTF8PreservesRawBytes(t *testing.T) {
	requireSplit(t, "a\xffb", nil, "a\xff", "b")
	requireSplit(t, "a \xff\xfeb", []string{`/\x{FFFD}+/u`}, "a", " \xff\xfe", "b")
	requireSplit(t, "aéx", []string{"aé"}, "aé", "x")
	requireBuild(t, New("\xff", "\xfe"), "<del class=\"diffmod\">\xff</del><ins class=\"diffmod\">\xfe</ins>")
	requireBuild(t, New("\xff", "\xff"), "\xff")
	for _, test := range []struct {
		text   string
		length int
		want   bool
	}{
		{"aé", 1, false}, {"aé", 2, true}, {"aé", 0, true}, {"aé", 100, true},
		{"", 0, false}, {"a\xff", 0, false}, {"\xffa", 1, true},
	} {
		if got := trailingSuffixIsWord(test.text, test.length); got != test.want {
			t.Errorf("word suffix (%q, %d) = %v, want %v", test.text, test.length, got, test.want)
		}
	}
}

func TestUnicode17WordCharacter(t *testing.T) {
	if !isWordChar('\U00016EA0') {
		t.Fatalf("Beria Erfe letter should be a word character under Unicode %s", unicode.Version)
	}
	requireSplit(t, "\U00016EA0\U00016EA0!", nil, "\U00016EA0\U00016EA0!")
}

func TestTagNormalization(t *testing.T) {
	for before, after := range map[string]string{
		"<img src=x>": "<img src=x>", "<imgx src=x>": "<imgx src=x>",
		"<IMG src=x>": "<IMG>", "<p class=x>": "<p>", "</P>": "</P>",
		"<br />": "<br/>", "<br/>": "<br/>", "< >": ">", "< />": "/>",
	} {
		if got := stripAnyAttributes(before); got != after {
			t.Errorf("normalize(%q) = %q, want %q", before, got, after)
		}
	}
}

func TestHTMLTrustBoundary(t *testing.T) {
	const html = `<button onclick="doSomething()">"go"&amp;</button>`
	requireBuild(t, New("", html), `<button onclick="doSomething()"><ins class="diffins">"go"&amp;</ins></button>`)
}

func TestMultibyteOrphanDistanceUsesRuneCount(t *testing.T) {
	// " éé " is 4 runes (6 bytes) inside a 10-rune (12-byte) span.
	// At threshold 0.45, rune counting drops it (4 <= 4.5) while byte counting keeps it (6 > 5.4).
	const want = `<del class="diffmod">aaa éé bbb</del><ins class="diffmod">ccc éé ddd</ins>`
	requireBuild(t, New("aaa éé bbb", "ccc éé ddd").OrphanMatchThreshold(0.45), want)
}

func TestBoundsBlockExpressionMatchesIncludingEmpty(t *testing.T) {
	// Empty matches like `(?:)` must count toward MaxBlockMatches before full collection.
	limits := DefaultLimits()
	limits.MaxBlockMatches = 3
	_, err := ConvertHTMLToListOfWordsWithLimits("abc", []string{"(?:)"}, limits)
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Side != "text" || e.Name != "MaxBlockMatches" || e.Max != 3 {
		t.Fatal(e)
	}

	// Cumulative across multiple block expressions on one input.
	limits.MaxBlockMatches = 2
	_, err = ConvertHTMLToListOfWordsWithLimits("aa bb", []string{"a", "b"}, limits)
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Side != "text" || e.Name != "MaxBlockMatches" || e.Max != 2 {
		t.Fatal(e)
	}

	// Explicit zero rejects even a single empty match.
	limits.MaxBlockMatches = 0
	_, err = New("a", "b").AddBlockExpression("(?:)").Limits(limits).Build()
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Side != "old" || e.Name != "MaxBlockMatches" || e.Max != 0 {
		t.Fatal(e)
	}

	// UnlimitedLimits permits scanning without overflow on math.MaxInt.
	requireBuild(t, New("a b", "a c").AddBlockExpression("(?:)").Limits(UnlimitedLimits()), `a <del class="diffmod">b</del><ins class="diffmod">c</ins>`)
}

func TestBoundsMatcherWindowsAndKeyBytes(t *testing.T) {
	// Disjoint revisions probe zero candidate matches (MaxMatchComparisons=0),
	// yet still bound cumulative window builds/probes and key bytes.
	limits := DefaultLimits()
	limits.MaxMatchComparisons = 0
	limits.MaxMatchWindows = 5
	_, err := New("<a><b><c><d>", "<w><x><y><z>").Limits(limits).Build()
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Name != "MaxMatchWindows" || e.Max != 5 {
		t.Fatal(e)
	}

	limits = DefaultLimits()
	limits.MaxMatchComparisons = 0
	limits.MaxMatchKeyBytes = 10
	_, err = New("<a><b><c><d>", "<w><x><y><z>").Limits(limits).Build()
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Name != "MaxMatchKeyBytes" || e.Max != 10 {
		t.Fatal(e)
	}

	// Separated short matches leaving an unmatched suffix must accumulate window work across subranges.
	// Prove that the first findMatch call stays under 1,000 windows while cumulative subranges exceed 1,000.
	var oldB, newB strings.Builder
	for i := range 20 {
		if i%2 == 0 {
			oldB.WriteString("m ")
			newB.WriteString("m ")
		} else {
			oldB.WriteString("x ")
			newB.WriteString("y ")
		}
	}
	for range 25 {
		oldB.WriteString("left ")
		newB.WriteString("right ")
	}
	oldTokens, err := ConvertHTMLToListOfWords(oldB.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	newTokens, err := ConvertHTMLToListOfWords(newB.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	limits = DefaultLimits()
	limits.MaxMatchWindows = 1_000
	probe := newMatchFinder(oldTokens, newTokens, 1.0, true, limits)
	if _, err := probe.findMatch(search{oldEnd: len(oldTokens), newEnd: len(newTokens)}); err != nil {
		t.Fatalf("first search unexpectedly exceeded 1,000 windows: %v", err)
	}
	if probe.windows >= 1_000 {
		t.Fatalf("first search used %d windows, want < 1,000", probe.windows)
	}
	_, err = New(oldB.String(), newB.String()).Limits(limits).Build()
	if e := requireError(t, err, ErrWorkBudgetExceeded); e.Name != "MaxMatchWindows" || e.Max != 1_000 {
		t.Fatal(e)
	}
}

func TestBlockExpressionStripsCapturesAndPreservesBoundaries(t *testing.T) {
	manyCaptures := strings.Repeat("(a)", 100)
	re, err := compileExpression(manyCaptures, DefaultLimits().MaxRegexNodes)
	if err != nil {
		t.Fatal(err)
	}
	if re.NumSubexp() != 0 {
		t.Fatalf("NumSubexp() = %d, want 0", re.NumSubexp())
	}

	// Verify whole-match boundaries stay identical across flags, alternations, and non-greedy quantifiers.
	for _, tc := range []struct {
		pattern string
		text    string
		want    []string
	}{
		{`/(?i:(foo)|(bar))|baz/`, "a FOO b bar c baz", []string{"a", " FOO", " ", "b", " bar", " ", "c", " baz"}},
		{`/(a.+?)(b)/s`, "x a\nb y", []string{"x", " a\nb", " ", "y"}},
		{`/^((line) \d+)/m`, "x\nline 42\ny", []string{"x", "\nline 42", "\n", "y"}},
	} {
		requireSplit(t, tc.text, []string{tc.pattern}, tc.want...)
	}

	// Verify capture-heavy patterns do not inflate per-match allocations.
	captureHeavy := strings.Repeat("(", 200) + "a" + strings.Repeat(")", 200)
	reHeavy, err := compileExpression(captureHeavy, DefaultLimits().MaxRegexNodes)
	if err != nil {
		t.Fatal(err)
	}
	rePlain, err := compileExpression("a", DefaultLimits().MaxRegexNodes)
	if err != nil {
		t.Fatal(err)
	}
	if reHeavy.NumSubexp() != 0 {
		t.Fatalf("captureHeavy NumSubexp() = %d, want 0", reHeavy.NumSubexp())
	}
	input := strings.Repeat("a", 1_000)
	if !reflect.DeepEqual(reHeavy.FindAllStringIndex(input, -1), rePlain.FindAllStringIndex(input, -1)) {
		t.Fatal("capture stripping changed match boundaries")
	}
}

func BenchmarkBlockMatchOffsets(b *testing.B) {
	input := strings.Repeat("a", 1000)
	for name, pattern := range map[string]string{"plain": "a", "captures": strings.Repeat("(", 200) + "a" + strings.Repeat(")", 200)} {
		b.Run(name, func(b *testing.B) {
			re, err := compileExpression(pattern, DefaultLimits().MaxRegexNodes)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				re.FindAllStringIndex(input, -1)
			}
		})
	}
}
