# Migrating from PHP

Replace `ssddanbrown/htmldiff` calls with the Go builder, and check regex syntax, resource limits, and error handling before switching.

## Replace calls

```php
use Ssddanbrown\HtmlDiff\Diff;

$html = Diff::excecute($old, $new);
$diff = new Diff($old, $new);
$diff->ignoreWhitespaceDifferences = false;
$configured = $diff->build();
```

```go
import "github.com/bowerbird-si/laravel-go-htmldiff"

html, err := htmldiff.Execute(oldHTML, newHTML)
configured, err := htmldiff.New(oldHTML, newHTML).
	IgnoreWhitespaceDifferences(false).
	Build()
```

| PHP (`ssddanbrown/htmldiff`) | Go (`htmldiff`) |
| --- | --- |
| `Diff::excecute($old, $new)` | `htmldiff.Execute(oldHTML, newHTML)` |
| `new Diff($old, $new)` | `htmldiff.New(oldHTML, newHTML)` |
| `$diff->repeatingWordsAccuracy = 0.5` | `diff.RepeatingWordsAccuracy(0.5)` |
| `$diff->ignoreWhitespaceDifferences = false` | `diff.IgnoreWhitespaceDifferences(false)` |
| `$diff->orphanMatchThreshold = 0.2` | `diff.OrphanMatchThreshold(0.2)` |
| `$diff->addBlockExpression($pattern)` | `diff.AddBlockExpression(pattern)` |
| `$diff->build()` | `diff.Build()` |
| `WordSplitter::convertHtmlToListOfWords($text, $patterns)` | `htmldiff.ConvertHTMLToListOfWords(text, patterns)` |

## Deliberate differences

- **Spelling, reusability, and upfront validation:** Go spells the helper `htmldiff.Execute`, keeps `Diff.Build()` reusable and concurrency-safe without clearing inputs, returns typed `*htmldiff.Error` values, and validates limits, numeric ranges, block expressions, and input byte sizes before returning equal inputs unchanged. Token and comparison limits apply when inputs differ.
- **RE2 block expressions:** Accepted patterns are raw Go regexes or `/pattern/flags` with `i`, `m`, `s`, `u`, and `x`. Only slash delimiters are recognized. Rewrite lookarounds and backreferences as supported RE2 patterns, or pre-group spans before diffing. Shorthand classes (`\d`, `\s`, `\w`) are ASCII in Go's `regexp`, matching PHP without `/u`; use `\p{...}` for Unicode classes.
- **UTF-8 block offsets and zero-width matches:** Grouping uses exact UTF-8 start and end byte offsets and ignores zero-width matches so multibyte characters are never split mid-rune and empty matches cannot group the rest of the input.
- **Unicode version:** Word splitting uses the Go 1.27 standard library's Unicode 17.0 category tables rather than the pinned PHP 8.4 oracle's PCRE2 10.44 (Unicode 15.1). Newly assigned code points such as `U+1C89` and `U+0897` classify as word characters in Go.
- **Private algorithm internals:** PHP's `Action`, `Mode`, `DiffMatch`, `Operation`, `MatchOptions`, `MatchFinder`, and `Utils` classes are unexported implementation details in Go. Use `Diff`, `Execute`, and `ConvertHTMLToListOfWords`.
- **No stdout debug printers:** PHP's `@codeCoverageIgnore` echo helpers (`debug_printWordsFromOld`, `debug_printWordsFromNew`, `debug_printDebugInfo`) are omitted in favor of `ConvertHTMLToListOfWords` and structured `*htmldiff.Error` values.

Both versions preserve input markup. If your application displays a diff of untrusted HTML, filter the output through an allowlist HTML sanitizer before rendering it.

## Next steps

- Review resource bounds and HTML sanitization in [Security and limits](security.md).
- Copy tested Go and Laravel recipes from the [Cookbook](cookbook.md).
- Look up every sentinel error in [Troubleshooting](troubleshooting.md).
