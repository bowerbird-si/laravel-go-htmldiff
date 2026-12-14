# laravel-go-htmldiff specification

The root package, `htmldiff`, implements the visual HTML diff of
[ssddanbrown/htmldiff](https://codeberg.org/danb/HtmlDiff) v2.0.0
(commit `b7bc848b01ae6e26a3e4ad4f07cd816e6faa8fe8`, MIT).
It uses the Go 1.27 standard library and runs independently of the Laravel
framework. Algorithm types and helpers are package-private.

## Public API

| Entry point | Contract |
| --- | --- |
| `Execute(oldHTML, newHTML string) (string, error)` | PHP `Diff::excecute` with default options and limits. |
| `New(oldHTML, newHTML string) *Diff` | PHP `Diff` constructor with default options and limits. |
| `(*Diff).Clone() *Diff` | Copies the configuration, including an independent block expression list. |
| `(*Diff).RepeatingWordsAccuracy(float64) *Diff` | PHP `repeatingWordsAccuracy`. Default 1.0. |
| `(*Diff).IgnoreWhitespaceDifferences(bool) *Diff` | PHP `ignoreWhitespaceDifferences`. Default true. |
| `(*Diff).OrphanMatchThreshold(float64) *Diff` | PHP `orphanMatchThreshold`. Default 0.0. |
| `(*Diff).AddBlockExpression(string) *Diff` | PHP `addBlockExpression`. Appends a pattern in evaluation order. |
| `(*Diff).Limits(Limits) *Diff` | Replaces the resource bounds. |
| `(*Diff).Build() (string, error)` | PHP `Diff::build`. Returns annotated HTML. Safe for repeated and concurrent calls after configuration. |
| `ConvertHTMLToListOfWords(string, []string) ([]string, error)` | PHP `WordSplitter::convertHtmlToListOfWords` with default limits. |
| `ConvertHTMLToListOfWordsWithLimits(string, []string, Limits) ([]string, error)` | The same token stream with caller-supplied limits. |

Builder setters mutate the receiving builder. Callers may clone a builder to
reuse its inputs with different settings. Each build owns its compiled patterns,
token streams, work counter, and output. A successful direct split of empty
input returns an empty slice.

### Resource limits

| Field | Default | Scope |
| --- | ---: | --- |
| `MaxInputBytes` | 4,194,304 | Raw bytes per input, including malformed UTF-8. |
| `MaxTokens` | 500,000 | Tokens emitted per input. |
| `MaxBlockExpressions` | 64 | Configured patterns per call. |
| `MaxBlockExpressionBytes` | 4,096 | Raw bytes per pattern, including delimiters and flags. |
| `MaxBlockMatches` | 500,000 | Cumulative regex match spans (including empty matches) per input. |
| `MaxRegexNodes` | 65,536 | Estimated expanded syntax nodes and compiled program instructions per pattern. |
| `MaxMatchComparisons` | 10,000,000 | Candidate occurrence checks across all matching passes in one build. |
| `MaxMatchWindows` | 10,000,000 | Cumulative window index builds and probes across all subrange searches in one build. |
| `MaxMatchKeyBytes` | 67,108,864 | Cumulative window key bytes concatenated across all subrange searches in one build. |

`DefaultLimits()` returns these values. `UnlimitedLimits()` sets every field
to `math.MaxInt`. The regex engine still applies its own limits. Zero is an
explicit bound. Negative limits return `ErrInvalidOption`.

### Validation and errors

`Build` checks the following in order and returns the first failure.

1. Validate every limit is nonnegative.
2. Validate repeating-word accuracy and orphan threshold are finite and in
   `[0, 1]`, in that order.
3. Validate expression count. In insertion order, check each raw byte length
   and then parse and compile the pattern.
4. Check raw input bytes, old first, then new.
5. For byte-identical inputs, return the new input verbatim.
6. Tokenize old, then new. On each side, find block spans and reject duplicate
   starts before enforcing the token count during splitting.
7. Find matching blocks within the per-build comparison budget, filter orphans,
   and render the result.

Direct splitting validates limits, then patterns, then input bytes before
tokenization. It labels the input side `text`. Failed calls return an error
with no partial output. Use `errors.Is` with the sentinel and `errors.As`
with `*Error` for context. `Unwrap` exposes the underlying regex error
when available.

| Error kind | Details |
| --- | --- |
| `ErrInvalidOption` | Field or option in `Name`, explanation in `Message`. |
| `ErrTooManyBlockExpressions`, `ErrBlockExpressionTooLong` | Supplied count or byte length in `Actual` and configured `Max`. |
| `ErrInvalidBlockExpression` | Original `Expression`, explanation in `Message`, and underlying `Err`. |
| `ErrOverlappingBlockExpression` | `Side`, second `Expression` at that start, and byte `Offset`. |
| `ErrInputTooLarge`, `ErrTooManyTokens` | `Side` (`old`, `new`, or `text`), `Actual` and `Max`. |
| `ErrWorkBudgetExceeded` | Configured budget in `Max`, optional `Name`, `Side`, `Expression`, and `Message`. |

## Laravel for Go integration

The `laravelhtmldiff` subpackage supports Laravel for Go v0.3.0. Add
`laravelhtmldiff.New()` to `laravel.Options.Packages` to install one
`*Differ` per application. The zero value of `Package` also installs
the defaults with environment overrides.

| `Config` field | Environment variable | Default |
| --- | --- | --- |
| `RepeatingWordsAccuracy` | `HTMLDIFF_REPEATING_WORDS_ACCURACY` | 1.0 |
| `IgnoreWhitespaceDifferences` | `HTMLDIFF_IGNORE_WHITESPACE_DIFFERENCES` | true |
| `OrphanMatchThreshold` | `HTMLDIFF_ORPHAN_MATCH_THRESHOLD` | 0.0 |
| `BlockExpressions` | Set in code | Empty list |
| `Limits.MaxInputBytes` | `HTMLDIFF_MAX_INPUT_BYTES` | `DefaultLimits().MaxInputBytes` |
| `Limits.MaxTokens` | `HTMLDIFF_MAX_TOKENS` | `DefaultLimits().MaxTokens` |
| `Limits.MaxBlockExpressions` | `HTMLDIFF_MAX_BLOCK_EXPRESSIONS` | `DefaultLimits().MaxBlockExpressions` |
| `Limits.MaxBlockExpressionBytes` | `HTMLDIFF_MAX_BLOCK_EXPRESSION_BYTES` | `DefaultLimits().MaxBlockExpressionBytes` |
| `Limits.MaxBlockMatches` | `HTMLDIFF_MAX_BLOCK_MATCHES` | `DefaultLimits().MaxBlockMatches` |
| `Limits.MaxRegexNodes` | `HTMLDIFF_MAX_REGEX_NODES` | `DefaultLimits().MaxRegexNodes` |
| `Limits.MaxMatchComparisons` | `HTMLDIFF_MAX_MATCH_COMPARISONS` | `DefaultLimits().MaxMatchComparisons` |
| `Limits.MaxMatchWindows` | `HTMLDIFF_MAX_MATCH_WINDOWS` | `DefaultLimits().MaxMatchWindows` |
| `Limits.MaxMatchKeyBytes` | `HTMLDIFF_MAX_MATCH_KEY_BYTES` | `DefaultLimits().MaxMatchKeyBytes` |

`DefaultConfig()` returns the settings above. `Package.Register` rejects nil
receivers, nil registrars, and registrars with a nil environment, then reads
environment overrides and rejects invalid values before running the non-nil
callbacks passed to `New`, in order. The numeric ratios must be finite and in
`[0, 1]`. Limits must be nonnegative base-10 integers. Blank or unset
environment variables (and Laravel's `null`/`empty` spellings) fall back to
their defaults via `go.laravel.com/config`, while malformed nonblank values
fail startup. Startup also fails when the resulting settings
violate the core build's option or pattern validation.

`Config.Validate()` uses the core builder on two empty inputs to apply its
configuration checks. `Config.Diff(oldHTML, newHTML)` runs the configured build
on the supplied inputs. `Config.Differ()` and `NewDiffer(cfg)` validate and
copy the configuration into a concurrency-safe service. `Config.Clone()` and
`(*Differ).Config()` copy the block expression slice (`(*Differ).Config()`
returns the zero `Config` on a nil receiver). `(*Differ).Diff` returns
an error on a nil receiver.

`From(ctx)`, `ConfigFrom(ctx)`, and `Diff(ctx, oldHTML, newHTML)` retrieve the
registered service, return a copy of its configuration, and build a diff,
respectively. They require a context carrying an application that registered
the service and panic if that scope or service is missing.

## Block expressions

A slash-delimited expression starts with `/` and ends at the last slash
when that slash follows an even number of backslashes and its suffix contains
only ASCII letters. The body replaces each escaped slash `\/` with `/`.
Other strings compile directly as raw Go regex syntax. For example, `#abc#`
matches literal hash characters.

Supported flags are `i` (case-insensitive), `m` (multiline anchors), `s`
(dot matches newline), `u` (accepted since Go regexes already use UTF-8),
and `x` (extended mode). Extended mode strips unescaped ASCII whitespace and
hash comments through the end of the line, preserving character classes
(including leading `]`, negated and POSIX classes), escapes and
`\Q...\E` spans. Unknown flags, backreferences and lookarounds return
`ErrInvalidBlockExpression`. Go's RE2 shorthand classes such as `\w`,
`\s` and `\d` are ASCII. Unicode properties such as `\p{L}` support
Unicode matching.

The compiler parses through `regexp/syntax` with `syntax.Perl` and estimates
the expanded syntax cost before simplifying repetitions. The estimator charges
each repeated child for its copies using bounded integer arithmetic. After
simplification, the compiler checks the length of the resulting
`syntax.Prog.Inst` before compiling the accepted pattern for matching.

## Tokenization

The splitter walks the input by byte offset using `utf8.DecodeRuneInString`.
A valid multibyte rune consumes its full encoded width. An invalid byte
consumes one byte and classifies as a non-word rune. Tokens are slices of
the original string, so even malformed UTF-8 is preserved. Joining all tokens
in order reconstructs the input bytes.

Before splitting, the tokenizer collects nonempty matches with exact start and
end byte offsets. A second nonempty match at the same offset returns an error.
At each rune start, the splitter leaves grouping if it reached the current
end, then enters a span starting at that position. A later start can replace
an active span's end with a shorter end. Within a group the splitter keeps
appending to the current token in character mode, leaving the previous
character's recorded byte width as-is. Entering or leaving a group does
not flush the current token.

The tokenizer starts in character mode with a previous character width of
one byte. Outside grouped spans it uses the following transitions.

| Mode | Transitions |
| --- | --- |
| Character | `<` starts a tag, `&` starts an entity, and ASCII whitespace starts a whitespace run. Otherwise a word rune may begin a token, and any rune can extend a token when its trailing suffix contains a word rune. In other cases the previous token ends and the new rune starts a token. |
| Tag | Consumes through the first `>`, including one inside an attribute quote. Flushes the tag and resets the recorded width to zero. |
| Whitespace | Extends a run for ASCII whitespace, or starts a tag, entity, or character token on the corresponding next rune. |
| Entity | `<` starts a tag and ASCII whitespace starts a whitespace run. Word runes extend the entity. A semicolon ends it and resets the recorded width unless the entity joins a preceding whitespace token. Other characters, including a second ampersand, start a character token. |

The trailing suffix uses the previous byte width, clamped to the token
length. A zero width tests the entire token. A suffix with invalid UTF-8,
including a suffix starting mid-rune, fails the word test. This allows one
trailing punctuation character to attach to a word. The splitter flushes
any remaining token at end of input, including unfinished tags and entities.

Whitespace means a nonempty run of ASCII space, tab, LF, VT, FF, CR or
literal `&nbsp;` segments. An entity joins a previous whitespace token only
if the combined stream would otherwise contain more than two tokens when
the entity ends. The splitter caches the classified whitespace prefix and
rewinds its starting offset on each join, so repeated joins process only
the new suffix. For example:

| Input | Tokens |
| --- | --- |
| `<p>Hello!</p>` | `["<p>", "Hello!", "</p>"]` |
| `&&amp;` | `["&", "&", "amp;"]` |
| ` &nbsp;` | `[" ", "&nbsp;"]` |
| `x &nbsp;` | `["x", " &nbsp;"]` |
| `a été b` with pattern `été` | `["a", " été", " ", "b"]` |
| `aéx` with pattern `aé` | `["aé", "x"]` |

Word characters are Unicode letters, numbers, nonspacing marks (`Mn`),
connector punctuation (`Pc`), `#`, and `@`. Go 1.27 uses Unicode 17.0
tables. The PHP 8.4 fixtures were generated with PCRE2 10.44 (Unicode 15.1).
Newly assigned characters such as U+1C89 and U+0897 can affect token
boundaries.

## Match finding

A tag token has one enclosing angle-bracket pair with a nonempty body and
no inner `>`, after trimming ASCII whitespace. The exact lowercase
prefix `<img` exempts image-like tokens from tag handling. The normalizer
strips ordinary tag attributes by retaining the first `<` followed by
non-whitespace bytes up to the first ASCII whitespace or `>`. It preserves
case and closing slashes. Thus `<br />` and `<br/>` share a key,
`<IMG src=x>` becomes `<IMG>`, and `<img src=x>` retains its attributes.
Unnamed tokens such as `< >` and `< />` normalize to `>` and `/>`.
When whitespace equivalence is enabled, whitespace keys normalize to one space.
The renderer uses original tokens.

1. Start at granularity `min(4, len(old), len(new))`. In each pair of
   search ranges, start at that width or the shorter range size and try
   smaller widths through one until a match is found.
2. Index each new-side sliding window by the concatenation of its normalized
   tokens, without a separator, storing the end positions in order. Discard
   keys whose occurrence count strictly exceeds the full new token count
   multiplied by repeating-word accuracy.
3. Scan the old windows in order and charge every candidate new occurrence
   check, including checks that extend a run. A candidate extends the
   preceding old window's run at the preceding new position, or starts a
   run of length one. Visit the previous row in order. Update the best
   candidate only on a strict improvement, keeping earlier ties.
4. A run of `k` matching windows of width `g` covers `k + g - 1` tokens.
   Split the search at the longest block from the first successful width.
   An explicit stack processes left, match, then right for each split.

### Orphan filtering

Append a zero-length sentinel at the end of both token streams. Keep
matches contiguous on both sides with their previous or next match.
Otherwise keep a match only when its new-side rune count is strictly
greater than the larger old- or new-side rune distance between its
neighbors multiplied by the threshold. Count runes with
`utf8.RuneCountInString`, which counts each malformed byte separately.
Always advance the previous match even if the current match is discarded.
Threshold zero keeps all matches. Always emit the sentinel.

## Rendering

Copy equal tokens from the new input. For changed content, wrap non-tag
runs in literal `<del class="diffdel">` or `<ins class="diffins">` tags
for deletion or insertion, or emit both with `diffmod` for replacement
in old-then-new order. An exact single ASCII space as the first token of a
wrapped run becomes `&nbsp;`. Other token bytes are copied verbatim.

Ordinary tag runs are emitted outside diff wrappers. Formatting tag
inspection happens only when an operation iteration begins with a tag
run. The recognized names are `strong`, `b`, `i`, `em`, `big`,
`small`, `u`, `sub`, `sup`, `strike`, and `s`. Opening names
use ASCII case folding and require `>` or ASCII whitespace immediately
after the name. An opening tag pushes the entire token onto the formatting
stack and places `<ins class="mod">` after the tag run. An exact closing
formatting token under ASCII case folding pops the opening token and emits
`</ins>` before the tag run only when the original opening token equals
the final token of the remaining operation slice with all slashes removed.
During deletion, skip the consecutive recognized opening or closing
formatting tokens before emitting the rest of the tag run.

## Compatibility and scope

The synced PHP 8.4 oracle contains 75 cases. Five record both the PHP
output and the intended shared Rust/Go output. The tests verify both sides
of those differences and compare the other 70 outputs exactly.
`parity.toml` records all supported abilities and deliberate divergences.

Diff output preserves active HTML and may incorporate tags or tag
combinations from both inputs. Callers must sanitize untrusted output
before rendering it. The API covers visual diffs, with ordinary tag
attributes excluded from match keys. Algorithm internals and PHP's stdout
debug helpers are outside the public Go API.
