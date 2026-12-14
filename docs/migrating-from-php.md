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

- **Typed rules instead of global string registration:** Laravel for Go validates structs with typed `validation.Rule` values passed to `rule.Field` or `rule.Each` rather than mutating a global string validator registry. Use `ByName` when you need dynamic name lookup.
- **Typed field inputs:** `laravelvalidation` accepts `string`, `*string`, and named string types (plus `iban.IBAN` / `*iban.IBAN` on `IBAN()`), rejecting JSON numbers, booleans, slices, and maps instead of coercing arbitrary types to strings.
- **Strict full-string matching:** Every regex-backed rule matches the entire string without permitting a trailing line feed (`\n`), and `DataURI` validates the full base64 payload after the comma.
- **Coordinate syntax:** `Longitude` and `LatLng` reject a trailing `)` character.
- **Domain name input bound:** `DomainName` rejects inputs longer than 4,096 bytes before invoking IDNA conversion.
- **Escaped language-tag delimiters:** `WithLanguageTagDelimiter` escapes the delimiter literally using `regexp.QuoteMeta`.
- **IBAN character check:** `IBAN` rejects non-ASCII-alphanumeric characters (other than stripped ASCII spaces) instead of coercing them to zero during checksum calculation.
