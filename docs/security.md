# Security and limits

Bound HTML diff inputs and matching work, and sanitize output before displaying untrusted revisions.

## Filter the final HTML

`laravel-go-htmldiff` is a diff generator, not an HTML sanitizer. The output can contain active markup from either revision: removed non-tag text and `<img` tokens appear inside `<del>`, ordinary deleted tags such as `<hr>` are emitted directly outside `<del>`, some deleted formatting tags can be dropped, and ordinary attribute-only changes emit the new tag.

If either revision can contain untrusted HTML, filter the **final diff HTML** through an allowlist HTML sanitizer (such as `github.com/microcosm-cc/bluemonday`) before rendering it. Configure the sanitizer to allow the `ins` and `del` elements and the diff classes you use (`diffins`, `diffdel`, `diffmod`, `mod`). Treat content from both revisions—including deleted markup—as untrusted.

The wrapper tags emitted by this package use only fixed literal tag names (`ins`, `del`) and fixed literal CSS classes (`diffins`, `diffdel`, `diffmod`, `mod`), never interpolating caller input into tag names or attributes.

## Bound work

| Limit | Default | Environment variable (`laravelhtmldiff`) |
| --- | --- | --- |
| `MaxInputBytes` | 4 MiB per revision | `HTMLDIFF_MAX_INPUT_BYTES` |
| `MaxTokens` | 500,000 per revision | `HTMLDIFF_MAX_TOKENS` |
| `MaxBlockExpressions` | 64 | `HTMLDIFF_MAX_BLOCK_EXPRESSIONS` |
| `MaxBlockExpressionBytes` | 4 KiB per expression | `HTMLDIFF_MAX_BLOCK_EXPRESSION_BYTES` |
| `MaxBlockMatches` | 500,000 matches per revision | `HTMLDIFF_MAX_BLOCK_MATCHES` |
| `MaxRegexNodes` | 65,536 nodes / instructions per expression | `HTMLDIFF_MAX_REGEX_NODES` |
| `MaxMatchComparisons` | 10,000,000 candidate checks per build | `HTMLDIFF_MAX_MATCH_COMPARISONS` |
| `MaxMatchWindows` | 10,000,000 windows per build | `HTMLDIFF_MAX_MATCH_WINDOWS` |
| `MaxMatchKeyBytes` | 64 MiB key bytes per build | `HTMLDIFF_MAX_MATCH_KEY_BYTES` |

`MaxBlockExpressionBytes` caps the raw pattern, including `/.../` delimiters and flags, before parsing or compilation. `MaxRegexNodes` walks the parsed `regexp/syntax` AST before `Simplify()` so nested repetition patterns (such as `a{1000}{1000}`) fail without expanding into millions of states, and also caps the compiled `syntax.Prog` instruction count.

During tokenization, Go's `regexp.Regexp.FindAllStringIndex` requests at most the remaining `MaxBlockMatches` budget plus one span, counting empty matches against `MaxBlockMatches` before discarding them so patterns like `(?:)` cannot allocate millions of empty spans. Use trusted configuration for block expressions; if you accept user-supplied patterns, pair them with tight `MaxInputBytes`, `MaxBlockExpressions`, `MaxBlockMatches`, and `MaxRegexNodes` caps.

`MaxMatchComparisons` counts candidate occurrence checks in `matchFinder.findMatch`. `MaxMatchWindows` and `MaxMatchKeyBytes` independently bound cumulative window index builds, probes, and concatenated key bytes across all subrange searches before allocating each key. None of these counters measure elapsed wall-clock time. On `ErrWorkBudgetExceeded`, no partial diff is returned. Split large or repetitive revisions into smaller sections or fall back to a non-diff view. Reserve `htmldiff.UnlimitedLimits()` for trusted inputs.

Go strings can carry arbitrary invalid UTF-8 bytes. The tokenizer decodes by byte offset without panicking and preserves original bytes verbatim.

Report vulnerabilities using the [security policy](../SECURITY.md).

## Next steps

- Look up every sentinel error and `*htmldiff.Error` field in [Troubleshooting](troubleshooting.md).
- Copy bounded diff and fallback recipes from the [Cookbook](cookbook.md).
