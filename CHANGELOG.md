# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the versioning policy is in the kit's `STANDARDS.md`.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0) and `github.com/bowerbird-si/laravel-go-iban` v0.4.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).
- Updated `github.com/bowerbird-si/laravel-go-iban` to v0.4.0.

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-validation v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-validation@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-validation v0.3.0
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
    github.com/bowerbird-si/laravel-go-validation v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-validation@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-validation v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-14

Requires Go 1.27 (`laravelvalidation` requires `go.laravel.com` v0.3.0).

### Added

- Framework-free core package (`github.com/bowerbird-si/laravel-go-validation`) porting all 42 standalone validation rules from `intervention/validation` v4.7.0 (MIT, commit `ee0d1c3de8c30e685c8ff7fae05ca8d537d828ab`), with immutable `Checker` constructors, `Is*` helpers, `NormalizeISIN`, `RuleNames`, case-insensitive `ByName`, and all 11 upstream locale message catalogs (`ar`, `bn`, `de`, `en`, `es`, `fa`, `fi`, `fr`, `id`, `nl`, `uk`).
- IBAN country registry and mod-97 checksum reuse via `github.com/bowerbird-si/laravel-go-iban` v0.2.0 plus the 22 experimental partial-IBAN prefixes.
- Laravel for Go v0.3.0 adapter (`github.com/bowerbird-si/laravel-go-validation/laravelvalidation`) with typed rules for `rule.Field` / `rule.Each`, cross-field `PostalCodeReference`, typed `iban.IBAN` support, `Package` middleware (`WithLocale`, `WithMessages`), and `WithContext`.
- Full PHP parity conformance test suite synced against 445 PHP 8.5 fixtures (`parity.toml`: 39 covered, 8 diverged, 0 planned), threat model (`design/threat-model.md`), nine Go fuzz targets with committed seed corpora, and user documentation including [Migrating from PHP](docs/migrating-from-php.md).
