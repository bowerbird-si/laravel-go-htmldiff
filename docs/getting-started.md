# Getting started

Install the module for Go or Laravel for Go, compare two HTML revisions, and receive annotated HTML with `<ins>` and `<del>` markup.

Use Go 1.27 or later. The optional `laravelhtmldiff` adapter works with `go.laravel.com` v0.3.0, while the root `htmldiff` package imports only the Go standard library.

```sh
go get github.com/bowerbird-si/laravel-go-htmldiff
```

Compare two revisions directly with `htmldiff.Execute`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-htmldiff"
)

func main() {
	oldHTML := "<p>Submit the report on Tuesday.</p>"
	newHTML := "<p>Submit the report on Friday.</p>"

	diff, err := htmldiff.Execute(oldHTML, newHTML)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(diff)
}
```

Output:

```html
<p>Submit the report on <del class="diffmod">Tuesday.</del><ins class="diffmod">Friday.</ins></p>
```

Style `ins.diffins` for additions, `del.diffdel` for removals, and `del.diffmod` plus `ins.diffmod` for replacements. Selected formatting-only changes emit `ins.mod`.

## Register the Laravel for Go package

Register `laravelhtmldiff.New()` in `laravel.Options.Packages` to configure defaults via `HTMLDIFF_*` environment variables and optional Go callbacks, then diff from any request or application context.

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelhtmldiff.New(func(cfg *laravelhtmldiff.Config) {
			cfg.IgnoreWhitespaceDifferences = false
		}),
	},
})
if err != nil {
	return err
}
defer app.Close()

ctx := app.Context(context.Background())
html, err := laravelhtmldiff.Diff(ctx, "tom jerry", "tom&nbsp;jerry")
```

Startup validates every environment override, option range, resource limit, and block expression before serving traffic. Blank environment values (and Laravel's `null`/`empty` spellings) are treated as unset and select defaults; malformed nonblank values fail startup. One concurrency-safe `*laravelhtmldiff.Differ` is shared across the application. For one-off options, construct a separate `htmldiff.New(oldHTML, newHTML)` builder.

## Group a date as a single change

In a revision history, you may want a date to replace as one span instead of separate day and month changes. Add a block expression before calling `Build`:

```go
annotated, err := htmldiff.New("<p>Due 1 Jan 2026</p>", "<p>Due 12 Feb 2026</p>").
	AddBlockExpression(`/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`).
	Build()
```

This groups the preceding space with each date and produces one `del.diffmod` and one `ins.diffmod`. Filter the resulting HTML before displaying revisions from untrusted users.

| Option | Default | Effect |
| --- | --- | --- |
| `RepeatingWordsAccuracy` | `1.0` | Lower values discard matching keys that repeat too often. At `0.0`, no keys are kept. |
| `IgnoreWhitespaceDifferences` | `true` | Treats whitespace-only tokens as equal, including literal `&nbsp;`. |
| `OrphanMatchThreshold` | `0.0` | Higher values discard small isolated matches. |
| `AddBlockExpression` | None | Groups regex matches into a single diff token. |
| `Limits` | `DefaultLimits()` | Bounds input bytes, tokens, block expressions and match spans, compiled regex nodes, candidate comparisons, matcher windows, and key bytes. |

## If a diff fails

- `errors.Is(err, htmldiff.ErrInvalidOption)` means a numeric ratio is not finite or outside `[0, 1]`, or a limit field is negative.
- `errors.Is(err, htmldiff.ErrInvalidBlockExpression)` means the pattern, its flags, or its compiled size is unsupported.
- `errors.Is(err, htmldiff.ErrOverlappingBlockExpression)` means two block matches start at the same byte offset. Narrow the patterns so their start offsets do not collide.
- For `ErrInputTooLarge`, `ErrTooManyTokens`, or `ErrWorkBudgetExceeded`, diff smaller sections or adjust `Limits` for trusted inputs.

## Next steps

- [Cookbook](cookbook.md) — tested recipes for CSS styling, block expressions, whitespace options, Laravel defaults, and resource limits.
- [Security and limits](security.md) — default resource caps and sanitizing untrusted revision diffs.
- [Troubleshooting](troubleshooting.md) — full sentinel error reference and fixes for regex, overlap, and budget errors.
- [Migrating from PHP](migrating-from-php.md) — side-by-side PHP mapping, pattern syntax, and deliberate differences.
