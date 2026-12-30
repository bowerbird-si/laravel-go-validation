# Migrating from PHP

Guide for moving from PHP `intervention/validation` v4.7.0 to `laravel-go-validation` in Go and Laravel for Go.

## Before and after

In PHP Laravel:

```php
use Illuminate\Support\Facades\Validator;
use Intervention\Validation\Rules\Hexadecimalcolor;
use Intervention\Validation\Rules\Postalcode;

$validator = Validator::make($request->all(), [
    'color'   => ['required', new Hexadecimalcolor([3, 6])],
    'iban'    => ['required', 'iban'],
    'country' => ['required', 'countrycode'],
    'zip'     => ['required', Postalcode::reference('country')],
]);
```

In Laravel for Go:

```go
type SettingsForm struct {
	Color   string `json:"color"`
	IBAN    string `json:"iban"`
	Country string `json:"country"`
	Zip     string `json:"zip"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Color, rule.Required, laravelvalidation.HexadecimalColor(3, 6)),
		rule.Field(&f.IBAN, rule.Required, laravelvalidation.IBAN()),
		rule.Field(&f.Country, rule.Required, laravelvalidation.CountryCode()),
		rule.Field(&f.Zip, rule.Required, laravelvalidation.PostalCodeReference("country")),
	)
}
```

## API mapping

| PHP (`Intervention\Validation\...`) | Core Go (`validation`) | Laravel for Go (`laravelvalidation`) |
| --- | --- | --- |
| `Rule::isValid($value)` | `Checker.IsValid(value)` / `Is<Rule>(value)` | `Rule.Validate(ctx, field)` |
| `Rules\AustrianInsuranceNumber` | `AustrianInsuranceNumber()` | `AustrianInsuranceNumber()` |
| `Rules\Base64` | `Base64()` | `Base64()` |
| `Rules\Bic` | `BIC()` | `BIC()` |
| `Rules\Camelcase` | `CamelCase()` | `CamelCase()` |
| `Rules\Cidr` | `CIDR()` | `CIDR()` |
| `Rules\CountryCode($format, $strict)` | `NewCountryCode(opts...)` / `CountryCode()` | `NewCountryCode(opts...)` / `CountryCode()` |
| `Rules\Creditcard` | `CreditCard()` | `CreditCard()` |
| `Rules\CurrencyCode($format, $strict)` | `NewCurrencyCode(opts...)` / `CurrencyCode()` | `NewCurrencyCode(opts...)` / `CurrencyCode()` |
| `Rules\DataUri($media_types)` | `DataURI()` / `DataURIMediaTypes(types...)` | `DataURI()` / `DataURIMediaTypes(types...)` |
| `Rules\Domainname` | `DomainName()` | `DomainName()` |
| `Rules\Ean($lengths)` | `EAN(lengths...)` / `EANWithLengths(s)` | `EAN(lengths...)` / `EANWithLengths(s)` |
| `Rules\Grid` | `GRid()` | `GRid()` |
| `Rules\Gtin($lengths)` | `GTIN(lengths...)` / `GTINWithLengths(s)` | `GTIN(lengths...)` / `GTINWithLengths(s)` |
| `Rules\Hexadecimalcolor($lengths)` | `HexadecimalColor(lengths...)` | `HexadecimalColor(lengths...)` |
| `Rules\Hslcolor` | `HSLColor()` | `HSLColor()` |
| `Rules\Hsvcolor` | `HSVColor()` | `HSVColor()` |
| `Rules\Htmlclean` | `HTMLClean()` | `HTMLClean()` |
| `Rules\Iban` | `IBAN()` | `IBAN()` |
| `Rules\Imei` | `IMEI()` | `IMEI()` |
| `Rules\Isbn($lengths)` | `ISBN(lengths...)` / `ISBNWithLengths(s)` | `ISBN(lengths...)` / `ISBNWithLengths(s)` |
| `Rules\Isin` | `ISIN()` | `ISIN()` |
| `Rules\Isrc` | `ISRC()` | `ISRC()` |
| `Rules\Issn` | `ISSN()` | `ISSN()` |
| `Rules\Jwt` | `JWT()` | `JWT()` |
| `Rules\Kebabcase` | `KebabCase()` | `KebabCase()` |
| `Rules\LanguageCode($strict)` | `LanguageCode(opts...)` | `LanguageCode(opts...)` |
| `Rules\LanguageTag(...)` | `LanguageTag(opts...)` | `LanguageTag(opts...)` |
| `Rules\Latitude` | `Latitude()` | `Latitude()` |
| `Rules\LatLng` | `LatLng()` | `LatLng()` |
| `Rules\Longitude` | `Longitude()` | `Longitude()` |
| `Rules\Lowercase` | `Lowercase()` | `Lowercase()` |
| `Rules\Luhn` | `Luhn()` | `Luhn()` |
| `Rules\MimeType` | `MimeType()` | `MimeType()` |
| `Rules\Postalcode::countrycode($codes)` | `PostalCode(codes...)` | `PostalCode(codes...)` |
| `Rules\Postalcode::reference($key)` | — | `PostalCodeReference(fieldPath)` |
| `Rules\Semver` | `SemVer()` | `SemVer()` |
| `Rules\Slug` | `Slug()` | `Slug()` |
| `Rules\Snakecase` | `SnakeCase()` | `SnakeCase()` |
| `Rules\Titlecase` | `TitleCase()` | `TitleCase()` |
| `Rules\Ulid` | `ULID()` | `ULID()` |
| `Rules\Uppercase` | `Uppercase()` | `Uppercase()` |
| `Rules\Username` | `Username()` | `Username()` |
| `Rules\Vin($checkDigit)` | `VIN(opts...)` | `VIN(opts...)` |
| `ValidationServiceProvider` | `ByName` + `Message` | `New(WithLocale, WithMessages)` + `ByName` |

## Deliberate differences

Every ability with a deliberate difference is marked `diverged` in `parity.toml`:

- **Typed rules instead of global string registration (`provider.string_rule_registration`):** Laravel for Go attaches typed `laravelvalidation` rules via `rule.Field(...)` or `rule.Each(...)` instead of registering global string rules on a shared validator. Use `ByName` when you need dynamic lookup by rule short name.
- **Null sibling fields (`adapter.null_handling`)** — A null country produces a postal validation failure. PHP throws `TypeError`.
- **Validator binding (`provider.provides_validator`)** — The package registers settings. Laravel for Go supplies the validator.
- **Typed field inputs (`laravelvalidation`):** Adapter rules accept `string`, `*string`, and named string types (plus typed `iban.IBAN` / `*iban.IBAN` values on `IBAN()`), rejecting JSON numbers, booleans, slices, maps, `json.Number`, and `encoding.TextUnmarshaler` types instead of coercing arbitrary types to strings.
- **IBAN string vs typed field validation (`rule.iban`):** String IBAN validation strips ASCII spaces only, checks the 111-country length table, accepts only ASCII letters and digits, and verifies the mod-97 checksum (without country-specific BBAN layout checks). Typed `iban.IBAN` fields in `laravelvalidation` are parsed during binding by `laravel-go-iban` before `IBAN()` checks `!value.IsZero()`; bind a `string` field first if you need to reject hyphens or prefixes on the original HTTP text.
- **CIDR mask syntax (`rule.cidr`):** Requires an unsigned base-10 prefix length in `0..32` with no leading `+`, leading zeros, or surrounding whitespace.
- **Data URI base64 payloads (`rule.datauri`):** Validates the entire `;base64` payload after the comma without stopping at a line feed. Non-base64 payloads remain opaque after the header.
- **Domain name bounds and empty input (`rule.domainname`):** Returns `false` on empty input instead of raising a runtime error, rejects inputs over 4,096 bytes and ASCII control bytes before IDNA conversion, and validates ASCII label syntax on every converted label including A-labels (`xn--`).
- **Coordinate syntax (`rule.longitude`, `rule.latlng`):** Rejects a trailing `)` character and trailing line feeds.
- **Escaped language-tag delimiters (`rule.languagetag`):** `WithLanguageTagDelimiter` escapes the delimiter literally with `regexp.QuoteMeta` and rejects trailing line feeds.
- **Full-string regex anchoring (`rule.strict_line_endings`):** Go's RE2 `$` anchor matches only the end of the string presented to the regex, so regex-backed rules without input filtering do not accept a trailing line feed (`\n`); `ISRC` strips non-alphanumeric bytes before matching its format regex.
