# laravel-go-htmldiff

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-htmldiff/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-htmldiff/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-htmldiff) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-htmldiff/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2075%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`ssddanbrown/htmldiff`](https://codeberg.org/danb/HtmlDiff): visual HTML diff generator for Laravel for Go.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** alpha.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-htmldiff
```

```go
package htmldiff_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-htmldiff"
)

func ExampleExecute() {
	html, err := htmldiff.Execute("<p>Draft</p>", "<p>Approved</p>")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: <p><del class="diffmod">Draft</del><ins class="diffmod">Approved</ins></p>
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

`htmldiff` preserves HTML markup from both revisions and is not an HTML sanitizer. Always sanitize the final diff HTML with an allowlist sanitizer before rendering untrusted revisions. See [Security and limits](docs/security.md).

## PHP parity

<!-- kit:parity -->
Follows [ssddanbrown/htmldiff](https://codeberg.org/danb/HtmlDiff) 2.0.0 (commit `b7bc848b01ae`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 18 | 12 | 6 | 0 | 75 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-htmldiff/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Call `htmldiff.Execute`, not PHP's `Diff::excecute`. Builders are reusable and concurrency-safe
  after configuration, returning typed `*htmldiff.Error` values with `errors.Is` sentinels.
  Limits, numeric options, block expressions, and input byte sizes are validated even for equal
  inputs. Token and comparison limits bound work when inputs differ.
- Block patterns use Go `regexp` (RE2) syntax or PHP-style `/pattern/imsux`. Other delimiters have
  no special meaning. Lookarounds, backreferences, unsupported flags, and oversized syntax trees
  return `ErrInvalidBlockExpression`. `/u` does not broaden RE2 shorthand classes (`\d`, `\s`, `\w`)
  beyond ASCII (unlike PHP `/u` or Rust's Unicode shorthand classes), though `/i` applies Unicode
  case folding (for example `/\w/iu` matches `K` and `ſ`). RE2 `\s` also excludes vertical tab
  `\x0b` (unlike PHP PCRE `\s` without `/u`). Use explicit Unicode properties (`\p{L}`, `\p{N}`) or
  `[\s\x0b]` where needed.
- Grouped matches use UTF-8 start and end byte offsets. Empty regex matches are ignored rather
  than grouping the rest of the input, and still count toward `Limits.MaxBlockMatches`. Invalid
  UTF-8 byte sequences in Go strings stay verbatim (unlike Rust's `&str`, which requires valid UTF-8).
- Word splitting uses the Go 1.27 standard library's Unicode 17.0 tables, while the Rust twin uses
  Unicode 16 and the pinned PHP 8.4 oracle uses PCRE2 10.44 with Unicode 15.1. Newly assigned code
  points such as `U+1C89`, `U+0897`, and `U+16EA0` can therefore change token boundaries.
- PHP's algorithm types (`Action`, `Mode`, `DiffMatch`, `Operation`, `MatchOptions`, `MatchFinder`,
  `Utils`) are unexported implementation details. Use `Diff`, `Execute`, or
  `ConvertHTMLToListOfWords`.
- PHP's stdout debug helpers are not exposed. Inspect tokens with `ConvertHTMLToListOfWords` and
  handle failures through `*htmldiff.Error`.

## Installation and configuration

Import `github.com/bowerbird-si/laravel-go-htmldiff` for the standard-library-only core package
with no framework dependency, or install the optional `laravelhtmldiff` adapter in
`laravel.Options.Packages` with `laravelhtmldiff.New()`. See [Getting started](docs/getting-started.md)
for Laravel setup, environment variables, and defaults.

`htmldiff` can emit active HTML markup from either revision (including deleted tags emitted outside
`<del>`, removed text/images inside `<del>`, and attributes from the new revision) and is not an
HTML sanitizer. Filter the final diff output with an allowlist sanitizer before displaying diffs of
untrusted HTML. See [Security and limits](docs/security.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-htmldiff` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

The root `htmldiff` package is tested on 64-bit (`amd64`) and 32-bit (`386`) targets. The optional
`laravelhtmldiff` adapter requires 64-bit targets because `go.laravel.com` v0.4.0's `pagination`
package overflows 32-bit `int`.

<!-- kit:counts -->
39 tests · 75 PHP fixtures · 4 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-htmldiff`](https://github.com/bowerbird-si/laravel-rust-htmldiff): the Rust version of this package.
- [`laravel-go-markdown`](https://github.com/bowerbird-si/laravel-go-markdown): render Markdown revisions to HTML before diffing them.
- [`laravel-go-html-to-markdown`](https://github.com/bowerbird-si/laravel-go-html-to-markdown): convert stored HTML revisions to Markdown.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [ssddanbrown/htmldiff](https://codeberg.org/danb/HtmlDiff). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
