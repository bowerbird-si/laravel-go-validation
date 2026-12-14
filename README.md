# laravel-go-validation

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-validation/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-validation/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/laravel-go-validation/blob/main/docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20445%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`intervention/validation`](https://github.com/Intervention/validation): 42 standalone validation rules (IBAN, BIC, ISBN, EAN, GTIN, hex/HSL/HSV colors, SemVer, ULID, postal codes, VIN, JWT, CIDR and more) for Go and Laravel for Go. Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-validation
```

```go
package validation_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-validation"
)

func Example() {
	fmt.Println(validation.IsIBAN("BE54 0000 0000 0000"))
	fmt.Println(validation.IsISBN("978-0-000000-00-2"))
	fmt.Println(validation.SemVer().IsValid("1.2.3-rc.1"))
	fmt.Println(validation.HexadecimalColor(6).IsValid("#336699"))
	// Output:
	// true
	// true
	// true
	// true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [intervention/validation](https://github.com/Intervention/validation) 4.7.0 (commit `ee0d1c3de8c3`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 47 | 46 | 1 | 0 | 445 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-validation/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Typed rules instead of global string registration:** Laravel for Go attaches typed `laravelvalidation` rules via `rule.Field(...)` or `rule.Each(...)` instead of registering global string rules on a shared validator. Use `ByName` when you need dynamic lookup by rule short name.
- **Typed field inputs:** `laravelvalidation` accepts `string`, `*string`, and named string types (plus typed `iban.IBAN` / `*iban.IBAN` values on `IBAN()`), rejecting numbers, booleans, slices, maps, `json.Number`, and `encoding.TextUnmarshaler` types cleanly instead of coercing arbitrary types to strings.
- **Strict full-string matching:** Regex-backed rules anchor strictly to the full string without accepting a trailing line feed (`\n`), and `DataURI` validates the full base64 payload after the comma.
- **Coordinate syntax:** `Longitude` and `LatLng` reject a trailing `)` character.
- **Domain name input bound:** `DomainName` rejects inputs longer than 4,096 bytes before invoking IDNA conversion.
- **Escaped language-tag delimiters:** `WithLanguageTagDelimiter` escapes the delimiter literally with `regexp.QuoteMeta`.
- **IBAN character validation:** `IBAN` rejects non-ASCII-alphanumeric bytes (other than stripped ASCII spaces) instead of coercing them to zero during checksum calculation.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-validation
```

Import `github.com/bowerbird-si/laravel-go-validation` directly for standalone validation without framework dependencies, or import `github.com/bowerbird-si/laravel-go-validation/laravelvalidation` and register `laravelvalidation.New(laravelvalidation.WithLocale("en"))` in `laravel.Options.Packages` for Laravel for Go v0.3.0. See the [guide](https://github.com/bowerbird-si/laravel-go-validation/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-validation` | `go.laravel.com` v0.3.0 | v0.3.0 | v0.3.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
32 tests · 445 PHP fixtures · 9 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-validation`](https://github.com/bowerbird-si/laravel-rust-validation): the Rust version of this package.
- [`laravel-go-iban`](https://github.com/bowerbird-si/laravel-go-iban) ([docs](https://oss.bowerbird.si/go-iban/)): IBAN registry, BBAN parsing and formatting reused by this module.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [intervention/validation](https://github.com/Intervention/validation). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
