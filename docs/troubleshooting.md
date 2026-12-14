# Troubleshooting

Look up every `htmldiff` error sentinel and fix block-expression syntax, overlapping matches, resource limits, whitespace diffs, and HTML sanitization issues.

## Error reference (`*htmldiff.Error`)

All errors returned by `htmldiff` match a sentinel via `errors.Is` and expose structured details via `errors.As(err, &e)` on `*htmldiff.Error`:

| Sentinel | Fields populated | Cause | Fix |
| --- | --- | --- | --- |
| `ErrInvalidOption` | `Name`, `Message` | `RepeatingWordsAccuracy` or `OrphanMatchThreshold` is `NaN`, infinite, or outside `[0, 1]`, or a `Limits` field is negative | Pass a finite `float64` in `[0, 1]` and nonnegative limits |
| `ErrBlockExpressionTooLong` | `Actual`, `Max` | Raw pattern (including `/.../` delimiters and flags) exceeds `MaxBlockExpressionBytes` (default 4 KiB) | Shorten the pattern or raise `Limits.MaxBlockExpressionBytes` for trusted config |
| `ErrInvalidBlockExpression` | `Expression`, `Message`, `Err` | Unsupported PCRE syntax (lookarounds, backreferences), unknown flag, RE2 syntax error, or AST/program exceeds `MaxRegexNodes` | Use Go RE2 syntax or `/pattern/imsux` within `Limits.MaxRegexNodes` |
| `ErrOverlappingBlockExpression` | `Side`, `Expression`, `Offset` | Two block expression matches start at the exact same byte offset | Narrow or combine the competing patterns so they never start at the same offset |
| `ErrInputTooLarge` | `Side`, `Actual`, `Max` | `old`, `new`, or `text` exceeds `MaxInputBytes` (default 4 MiB) | Diff smaller document sections or raise `MaxInputBytes` for trusted inputs |
| `ErrTooManyTokens` | `Side`, `Actual`, `Max` | Tokenization reached `MaxTokens + 1` (default 500,000 per revision) | Split large revisions by section or raise `MaxTokens` for trusted inputs |
| `ErrTooManyBlockExpressions` | `Actual`, `Max` | More than `MaxBlockExpressions` patterns configured (default 64) | Consolidate patterns or raise `MaxBlockExpressions` |
| `ErrWorkBudgetExceeded` | `Max` (plus `Name`, `Message`, and for block matches `Side`, `Expression` when applicable) | Matcher or block-expression scan exceeded `MaxMatchComparisons` (10,000,000), `MaxMatchWindows` (10,000,000), `MaxMatchKeyBytes` (64 MiB), or `MaxBlockMatches` (500,000) | Lower `RepeatingWordsAccuracy`, narrow block expressions, split repetitive inputs, or fall back to a non-diff view |

## Common symptoms and fixes

### `ErrInvalidBlockExpression` when porting a PHP PCRE block expression

- **Cause:** `laravel-go-htmldiff` compiles block patterns with Go's standard `regexp` (RE2). It accepts raw Go regexes or slash-delimited `/pattern/flags` with only `i`, `m`, `s`, `u`, and `x`. Other PCRE delimiters (`#...#`, `~...~`) are treated as literal characters, unsupported flags (such as `/A`) and backtracking features such as lookarounds (`(?=...)`) or backreferences (`\1`) are rejected, and patterns expanding past `MaxRegexNodes` (default 65,536) fail compilation.
- **Fix:** Rewrite patterns using slash delimiters (`/pattern/imsux`) or plain Go RE2 syntax without lookarounds or backreferences.

### `ErrOverlappingBlockExpression` at a shared byte offset

- **Cause:** Two block expressions matched spans starting at the exact same byte offset (for example, adding both `"été"` and `"é"` against `"a été"` reports `Offset: 2`).
- **Fix:** Merge overlapping patterns into one alternation or anchor them so no two patterns match starting at the same byte offset. Empty zero-width matches (such as `"^"`) are ignored rather than causing overlaps.

### Validation errors fire even when `oldHTML == newHTML`

- **Cause:** `Diff.Build()` validates `Limits`, numeric options, block expression count/length/compilation, and both input byte lengths **before** checking `oldHTML == newHTML`. Token limits (`ErrTooManyTokens`) and comparison budgets (`ErrWorkBudgetExceeded`) apply only when the two revisions differ.
- **Fix:** Treat option and pattern errors as configuration bugs and validate them at startup (`laravelhtmldiff.Package.Register` runs `Config.Validate()` automatically).

### `ErrWorkBudgetExceeded` on long or repetitive HTML pages

- **Cause:** Highly repetitive tokens, long unmatched suffixes across subranges, or broad/empty-matching block expressions can hit `MaxMatchComparisons` (10,000,000), `MaxMatchWindows` (10,000,000), `MaxMatchKeyBytes` (64 MiB), or `MaxBlockMatches` (500,000). No partial diff is returned.
- **Fix:** Lower `RepeatingWordsAccuracy` to prune overly frequent keys, narrow block expressions that match many empty spans, split long pages into smaller sections before diffing, or check `errors.Is(err, htmldiff.ErrWorkBudgetExceeded)` and fall back to a non-diff view. See [Cookbook recipe 5](cookbook.md#5-bound-untrusted-revisions-and-handle-errworkbudgetexceeded).

### Changes between spaces and `&nbsp;` are ignored (or unexpectedly highlighted)

- **Cause:** `IgnoreWhitespaceDifferences` defaults to `true`, treating whitespace-only tokens—including literal `&nbsp;`—as equal.
- **Fix:** Call `.IgnoreWhitespaceDifferences(false)` on `htmldiff.Diff` (or set `HTMLDIFF_IGNORE_WHITESPACE_DIFFERENCES=false` / `cfg.IgnoreWhitespaceDifferences = false` in `laravelhtmldiff`).

### Multibyte text or newly assigned Unicode characters split differently from PHP

- **Cause:** Go groups block spans on exact UTF-8 byte boundaries and uses the Go 1.27 standard library's Unicode 17.0 tables, whereas the pinned PHP 8.4 oracle uses PCRE2 10.44 with Unicode 15.1 (so characters such as `U+1C89` or `U+0897` split differently).
- **Fix:** Inspect exact token boundaries on real inputs with `htmldiff.ConvertHTMLToListOfWords` before shipping custom block expressions.

### Rendered diff includes unsafe user HTML or scripts from a deleted revision

- **Cause:** `laravel-go-htmldiff` can emit active HTML markup from **both** revisions (deleted tags such as `<hr>` or `<script>` appear directly outside `<del>`, removed non-tag content and `<img` tokens appear inside `<del>`, and ordinary attribute-only edits emit the new tag). It is not an HTML sanitizer.
- **Fix:** Pass the final diff HTML through an allowlist HTML sanitizer configured to allow `ins` and `del` elements and the diff CSS classes (`diffins`, `diffdel`, `diffmod`, `mod`) before rendering untrusted revisions. See [Security and limits](security.md).

## Next steps

- Review all resource caps and sanitization rules in [Security and limits](security.md).
- Copy tested builder and Laravel recipes from the [Cookbook](cookbook.md).
- Compare PHP calls and regex behavior in [Migrating from PHP](migrating-from-php.md).
