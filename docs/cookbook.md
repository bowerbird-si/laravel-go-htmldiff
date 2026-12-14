# Cookbook

Worked, test-backed recipes for revision diffs, block-expression grouping, whitespace options, Laravel for Go services, resource bounds, and tokenization.

Every Go recipe below is compiled and verified in [`laravelhtmldiff/cookbook_test.go`](../laravelhtmldiff/cookbook_test.go), [`example_test.go`](../example_test.go), and [`contracts_test.go`](../contracts_test.go).

## 1. Visual revision diff and CSS styling

`htmldiff.Execute` compares two HTML strings with default options and wraps changes in `<ins>` and `<del>` elements carrying `ssddanbrown/htmldiff`'s CSS classes:

```go
oldHTML := "<p>Submit the report on Tuesday.</p>"
newHTML := "<p>Submit the report on Friday.</p>"

html, err := htmldiff.Execute(oldHTML, newHTML)
if err != nil {
	return err
}
// <p>Submit the report on <del class="diffmod">Tuesday.</del><ins class="diffmod">Friday.</ins></p>
```

Pair the output with a stylesheet targeting the diff classes:

```css
ins.diffins, ins.diffmod { background: #dcfce7; text-decoration: none; }
del.diffdel, del.diffmod { background: #fee2e2; text-decoration: line-through; }
ins.mod { background: #fef9c3; text-decoration: none; }
```

- `ins.diffins` marks inserted text; `del.diffdel` marks removed text.
- `del.diffmod` and `ins.diffmod` mark an in-place replacement.
- `ins.mod` marks selected formatting-only changes.

## 2. Group dates or structured tokens with block expressions

Pass raw Go regexes (RE2) or slash-delimited `/pattern/flags` (`i`, `m`, `s`, `u`, `x`) to `AddBlockExpression` so structured spans replace as one unit. Because `Build()` never mutates the builder, you can call it repeatedly or clone it for variations:

```go
diff := htmldiff.New("x 1 Jan 2026", "x 2 Jan 2026").
	AddBlockExpression(`/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`)

first, err := diff.Build()
if err != nil {
	return err
}
second, err := diff.Build()
if err != nil {
	return err
}
// first == second == `x<del class="diffmod"> 1 Jan 2026</del><ins class="diffmod"> 2 Jan 2026</ins>`
```

Unlike PHP's backtracking PCRE, Go's `regexp` compiles linear-time RE2 patterns and rejects lookarounds and backreferences with `ErrInvalidBlockExpression`.

## 3. Show whitespace edits and tune noisy matches

By default `IgnoreWhitespaceDifferences` is `true`, so `"tom jerry"` and `"tom&nbsp;jerry"` match without diff markup. Disable it when spacing changes matter, or tune `RepeatingWordsAccuracy` and `OrphanMatchThreshold` on repetitive documents:

```go
strict, err := htmldiff.New("tom jerry", "tom&nbsp;jerry").
	IgnoreWhitespaceDifferences(false).
	Build()
if err != nil {
	return err
}
// tom<del class="diffmod">&nbsp;</del><ins class="diffmod">&nbsp;</ins>jerry

tuned, err := htmldiff.New("one match here", "a match there").
	RepeatingWordsAccuracy(0.5).
	OrphanMatchThreshold(0.2).
	Build()
```

Both `RepeatingWordsAccuracy` and `OrphanMatchThreshold` must be finite values in `[0, 1]`, or `Build()` returns `ErrInvalidOption`.

## 4. Share app-wide defaults in Laravel for Go

Register `laravelhtmldiff.New(...)` once in `laravel.Options.Packages`. Environment variables (`HTMLDIFF_*`) load first, followed by your Go callbacks. Call `laravelhtmldiff.Diff(ctx, oldHTML, newHTML)` from any route handler (this example returns the raw diff snippet as plain text via `web.Text`; sanitize before serving as `text/html`):

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelhtmldiff.New(func(cfg *laravelhtmldiff.Config) {
			cfg.IgnoreWhitespaceDifferences = false
			cfg.BlockExpressions = []string{`/[0-9]{1,2} (Jan|Feb) [0-9]{4}/`}
			cfg.Limits.MaxInputBytes = 512 * 1024
			cfg.Limits.MaxTokens = 100_000
		}),
	},
	Routes: laravel.Routes{
		API: func(route *routing.Router, _ *config.Config) {
			route.Get("/diff", func(r *web.Request) *web.Response {
				html, err := laravelhtmldiff.Diff(r.Context(), "<p>Due 1 Jan 2026</p>", "<p>Due 2 Jan 2026</p>")
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(html)
			})
		},
	},
})
```

You can also call `cfg.Diff(oldHTML, newHTML)` or `cfg.Differ()` directly outside the framework container.

## 5. Bound untrusted revisions and handle `ErrWorkBudgetExceeded`

For user-edited pages, start from `htmldiff.DefaultLimits()`, tighten the caps you need, and return a clear fallback signal (`diffAvailable == false`) instead of propagating an internal error when a repetitive revision hits a limit:

```go
func diffOrFallback(oldHTML, newHTML string) (html string, diffAvailable bool, err error) {
	limits := htmldiff.DefaultLimits()
	limits.MaxInputBytes = 256 * 1024
	limits.MaxTokens = 50_000
	limits.MaxMatchComparisons = 250_000

	html, err = htmldiff.New(oldHTML, newHTML).
		Limits(limits).
		Build()
	if errors.Is(err, htmldiff.ErrInputTooLarge) ||
		errors.Is(err, htmldiff.ErrTooManyTokens) ||
		errors.Is(err, htmldiff.ErrWorkBudgetExceeded) {
		return "", false, nil // Caller renders a plain side-by-side view without diff markup.
	}
	if err != nil {
		return "", false, err
	}
	return html, true, nil
}
```

Lowering `RepeatingWordsAccuracy` (for example to `0.5` or `0.0`) also reduces candidate comparisons on repetitive documents. Reserve `htmldiff.UnlimitedLimits()` strictly for trusted inputs.

## 6. Inspect tokenization and sanitize untrusted output

Use `ConvertHTMLToListOfWordsWithLimits` to inspect how a block expression splits real HTML before shipping it in a revision view:

```go
limits := htmldiff.DefaultLimits()
limits.MaxTokens = 100

tokens, err := htmldiff.ConvertHTMLToListOfWordsWithLimits("a été b", []string{"été"}, limits)
if err != nil {
	return err
}
// []string{"a", " été", " ", "b"}
```

Remember that `Diff.Build` can emit active HTML markup from **both** revisions—including deleted tags emitted outside `<del>`, removed text or `<img` tokens inside `<del>`, and attributes from the new revision. Before rendering diffs of untrusted HTML in a browser, pass the final HTML through an allowlist HTML sanitizer configured to permit `ins` and `del` elements and the diff classes (`diffins`, `diffdel`, `diffmod`, `mod`).

## Next steps

- Review trust boundaries and all default caps in [Security and limits](security.md).
- Look up every sentinel error and fix in [Troubleshooting](troubleshooting.md).
- Compare PHP calls and regex behavior in [Migrating from PHP](migrating-from-php.md).
