# laravel-go-validation

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-validation/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-validation/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-validation) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-validation/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20449%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`intervention/validation`](https://github.com/Intervention/validation): 42 standalone validation rules (IBAN, BIC, ISBN, EAN, GTIN, hex/HSL/HSV colors, SemVer, ULID, postal codes, VIN, JWT, CIDR and more) for Go and Laravel for Go. Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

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
| full | 60 | 43 | 17 | 0 | 449 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-validation/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Every deliberate difference is recorded as `diverged` in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-validation/blob/main/parity.toml):

- **Typed rules instead of global string registration (`provider.string_rule_registration`):** Laravel for Go attaches typed `laravelvalidation` rules via `rule.Field(...)` or `rule.Each(...)` instead of registering global string rules on a shared validator. Use `ByName` when you need dynamic lookup by rule short name.
- **Null sibling fields (`adapter.null_handling`)** — A null country produces a postal validation failure. PHP throws `TypeError`.
- **Validator binding (`provider.provides_validator`)** — The package registers settings. Laravel for Go supplies the validator.
- **Typed field inputs (`laravelvalidation`):** Adapter rules accept `string`, `*string`, and named string types (plus typed `iban.IBAN` / `*iban.IBAN` values on `IBAN()`), rejecting numbers, booleans, slices, maps, `json.Number`, and `encoding.TextUnmarshaler` types instead of coercing arbitrary types to strings.
- **IBAN string vs typed field validation (`rule.iban`):** String IBAN validation strips ASCII spaces only, checks the 111-country length table, accepts only ASCII letters and digits, and verifies the mod-97 checksum (without country-specific BBAN layout checks). Typed `iban.IBAN` fields in `laravelvalidation` are parsed during binding by `laravel-go-iban` before `IBAN()` checks `!value.IsZero()`; bind a `string` field first if you need to reject hyphens or prefixes on the original HTTP text.
- **CIDR mask syntax (`rule.cidr`):** Requires an unsigned base-10 prefix length in `0..32` with no leading `+`, leading zeros, or surrounding whitespace.
- **Data URI base64 payloads (`rule.datauri`):** Validates the entire `;base64` payload after the comma without stopping at a line feed. Non-base64 payloads remain opaque after the header.
- **Domain name bounds and empty input (`rule.domainname`):** Returns `false` on empty input instead of raising a runtime error, rejects inputs over 4,096 bytes and ASCII control bytes before IDNA conversion, and validates ASCII label syntax on every converted label including A-labels (`xn--`).
- **Coordinate syntax (`rule.longitude`, `rule.latlng`):** Rejects a trailing `)` character and trailing line feeds.
- **Escaped language-tag delimiters (`rule.languagetag`):** `WithLanguageTagDelimiter` escapes the delimiter literally with `regexp.QuoteMeta` and rejects trailing line feeds.
- **Full-string regex anchoring (`rule.strict_line_endings`):** Go's RE2 `$` anchor matches only the end of the string presented to the regex, so regex-backed rules without input filtering do not accept a trailing line feed (`\n`); `ISRC` strips non-alphanumeric bytes before matching its format regex.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-validation
```

Import `github.com/bowerbird-si/laravel-go-validation` directly for standalone validation without framework dependencies, or import `github.com/bowerbird-si/laravel-go-validation/laravelvalidation` and register `laravelvalidation.New(laravelvalidation.WithLocale("en"))` in `laravel.Options.Packages` for Laravel for Go v0.7.0. See the [guide](https://github.com/bowerbird-si/laravel-go-validation/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-validation` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
34 tests · 449 PHP fixtures · 11 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-validation`](https://github.com/bowerbird-si/laravel-rust-validation): the Rust version of this package.
- [`laravel-go-iban`](https://github.com/bowerbird-si/laravel-go-iban) ([docs](https://oss.bowerbird.si/go-iban/)): IBAN country registry and mod-97 checksum helpers reused by this module.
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
