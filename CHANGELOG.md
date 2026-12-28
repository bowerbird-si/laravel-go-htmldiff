# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-htmldiff v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-htmldiff@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-htmldiff v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-htmldiff v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-htmldiff@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-htmldiff v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-14

First public release of `laravel-go-htmldiff`, porting `ssddanbrown/htmldiff` `2.0.0` (`b7bc848b`, MIT) for Go 1.27+ and `go.laravel.com` v0.3.0.

### Added

- Standard-library-only root package `htmldiff` with `Execute`, reusable concurrency-safe `Diff` builder (`New`, `Clone`, `RepeatingWordsAccuracy`, `IgnoreWhitespaceDifferences`, `OrphanMatchThreshold`, `AddBlockExpression`, `Limits`, `Build`), `ConvertHTMLToListOfWords`, and `ConvertHTMLToListOfWordsWithLimits`.
- Explicit resource bounds (`Limits`, `DefaultLimits`, `UnlimitedLimits`) capping input bytes (4 MiB), emitted tokens (500,000), block expressions (64), raw expression bytes (4 KiB), block match spans (500,000, including empty matches), pre-simplify regex AST and compiled program nodes (65,536, with capture stripping), candidate comparisons (10,000,000), matcher windows (10,000,000), and matcher key bytes (64 MiB), plus typed `*Error` values with `errors.Is` sentinels.
- Laravel for Go v0.3.0 adapter subpackage `laravelhtmldiff` (`Package`, `New`, `Config`, `DefaultConfig`, `Differ`, `NewDiffer`, `From`, `ConfigFrom`, `Diff`) with `HTMLDIFF_*` environment loading and startup validation.
- Full differential parity verified against 75 PHP 8.4 fixtures synced from `laravel-rust-htmldiff` (`v0.2.0`), contract tests, runnable examples, and four fuzz targets (`FuzzDiffHTML`, `FuzzSplitWords`, `FuzzBlockExpressions`, `FuzzDiffWithBlockExpressions`).
- User documentation in `docs/` (getting started, cookbook, security and limits, troubleshooting, PHP migration guide, and `docs/home.toml`).
