# Rules reference

Reference for all 42 validation rules in `package validation`, their constructor options, and dynamic lookup by short name.

Every rule returns an immutable `Checker` that implements `Rule` (`IsValid(string) bool`) and also exposes `Name() string` and `Message(locale string) string`. Each rule has a matching `Is<Rule>(value, ...)` boolean helper.

## Financial and payment rules

| Rule | Helper | Description |
| --- | --- | --- |
| `AustrianInsuranceNumber()` | `IsAustrianInsuranceNumber` | 10-digit Austrian social insurance number with birthday range and mod-11 check digit; strips ASCII spaces |
| `BIC()` | `IsBIC` | 8- or 11-character ISO 9362 Business Identifier Code with optional single ASCII space separators |
| `CreditCard()` | `IsCreditCard` | 13- to 19-digit payment card number passing the Luhn check |
| `IBAN()` | `IsIBAN` | International Bank Account Number across 89 SWIFT registry countries (via `laravel-go-iban`) plus 22 experimental country lengths: strips ASCII spaces, requires ASCII alphanumerics, and checks mod-97 (without country BBAN layout checks) |
| `ISIN()` | `IsISIN` | International Securities Identification Number verified by letter-to-digit expansion (`NormalizeISIN`) and Luhn check |
| `Luhn()` | `IsLuhn` | ASCII digit string passing the Luhn checksum (empty string passes, matching PHP 8.2+) |

## Book, media, product, and hardware identifiers

| Rule | Helper | Description |
| --- | --- | --- |
| `EAN(lengths...)` | `IsEAN` | European Article Number (default lengths 8 and 13; use `EANWithLengths` to pass an explicit slice) |
| `GRid()` | `IsGRid` | Global Release Identifier with optional `GRID:` prefix and dashes, verified with ISO 7064 Mod 37,36 |
| `GTIN(lengths...)` | `IsGTIN` | Global Trade Item Number (default lengths 8, 12, 13, 14; use `GTINWithLengths` for an explicit slice) |
| `IMEI()` | `IsIMEI` | 15-digit International Mobile Equipment Identity passing the Luhn check |
| `ISBN(lengths...)` | `IsISBN` | ISBN-10 (mod-11 with `X`/`x`) and ISBN-13 (`978`/`979` prefix + EAN checksum); strips bytes outside `0-9`, `x`, `X` before checking (`x`/`X` counts as `0` in 13-digit checksums); use `ISBNWithLengths` for an explicit slice |
| `ISRC()` | `IsISRC` | 12-character International Standard Recording Code after stripping non-alphanumeric separators |
| `ISSN()` | `IsISSN` | `NNNN-NNNC` International Standard Serial Number with mod-11 check digit (`0-9`, `X`, or `x`) |
| `ULID()` | `IsULID` | 26-character Crockford Base32 identifier (case-insensitive) rejecting leading `8` and `9` |
| `VIN(opts...)` | `IsVIN` | 17-character uppercase Vehicle Identification Number excluding `I`, `O`, `Q`; pass `WithVINCheckDigit(true)` for North American position-9 verification |

## Web, network, and token rules

| Rule | Helper | Description |
| --- | --- | --- |
| `Base64()` | `IsBase64` | Canonical standard Base64 encoding (including empty string) with strict padding and zeroed trailing bits |
| `CIDR()` | `IsCIDR` | IPv4 or IPv6 address (without zone ID) followed by `/` and an unsigned base-10 prefix length in `0..32` (no leading `+`, leading zeros, or whitespace) |
| `DataURI()` | `IsDataURI` | `data:` URI header check (optional MIME type and `;key=value` parameters); with `;base64`, validates the full payload after `,` as non-empty canonical Base64; without `;base64`, treats payload bytes after `,` as opaque text |
| `DataURIMediaTypes(types...)` | `IsDataURIMediaTypes` | `DataURI` requiring a declared media type in an explicit allowlist; an empty allowlist rejects all inputs |
| `DomainName()` | `IsDomainName` | Internationalized domain name via UTS #46 IDNA with at least two labels, valid ASCII LDH or A-labels, no ASCII control bytes, and a 4,096-byte input bound |
| `HTMLClean()` | `IsHTMLClean` | Rejects NUL bytes and `<` followed by any non-ASCII-whitespace byte or end of string |
| `JWT()` | `IsJWT` | Three non-empty base64url-character segments separated by dots (syntax only; see [Security](security.md)) |
| `MimeType()` | `IsMimeType` | Internet Media Type matching a top-level discrete or composite type and subtype token |

## Color rules

| Rule | Helper | Description |
| --- | --- | --- |
| `HexadecimalColor(lengths...)` | `IsHexadecimalColor` | Optional `#` prefix plus 3, 4, 6, or 8 hex digits by default; use `HexadecimalColorWithLengths` for an explicit slice |
| `HSLColor()` | `IsHSLColor` | `hsl(h, s, l)` syntax with integer component bounds `0..360`, `0..100`, `0..100` |
| `HSVColor()` | `IsHSVColor` | `hsv(h, s, v)` or `hsb(h, s, b)` syntax with integer component bounds `0..360`, `0..100`, `0..100` |

## Geographic coordinate rules

| Rule | Helper | Description |
| --- | --- | --- |
| `Latitude()` | `IsLatitude` | Signed decimal latitude between `-90` and `+90` |
| `Longitude()` | `IsLongitude` | Signed decimal longitude between `-180` and `+180` |
| `LatLng()` | `IsLatLng` | Comma-separated latitude and longitude pair with optional single space after the comma |

## ISO codes, language tags, and postal codes

| Rule | Helper | Description |
| --- | --- | --- |
| `CountryCode()` / `NewCountryCode(opts...)` | `IsCountryCode` | ISO 3166-1 country codes: `WithCountryCodeFormat(CountryCodeAlpha2 \| CountryCodeAlpha3 \| CountryCodeNumeric)` and `WithCountryCodeStrict(bool)` |
| `CurrencyCode()` / `NewCurrencyCode(opts...)` | `IsCurrencyCode` | ISO 4217 currency codes: `WithCurrencyCodeFormat(CurrencyCodeAlpha \| CurrencyCodeNumeric)` and `WithCurrencyCodeStrict(bool)` |
| `LanguageCode(opts...)` | `IsLanguageCode` | ISO 639-1 two-letter language codes; `WithLanguageCodeStrict(false)` allows uppercase |
| `LanguageTag(opts...)` | `IsLanguageTag` | BCP 47-style subtag format check (2-letter ISO 639-1 language, optional 4-letter script, 2-letter ISO 3166-1 alpha-2 region, variants, single-char extensions, `x-` private use, literal custom delimiter, strictness) |
| `PostalCode(countryCodes...)` | `IsPostalCode` | Postal code formats for 103 country codes (case-insensitive); unknown codes are ignored and passing no known country codes rejects all inputs |

`NewCountryCode` and `NewCurrencyCode` return `ErrInvalidFormat` when given an unknown format value, and `ErrInvalidOption` when given a `nil` option.

## Text, casing, and versioning rules

| Rule | Helper | Description |
| --- | --- | --- |
| `CamelCase()` | `IsCamelCase` | Unicode camelCase or PascalCase words (`\p{Lu}?\p{Ll}+` segments) |
| `KebabCase()` | `IsKebabCase` | Unicode lowercase words joined by single hyphens |
| `Lowercase()` | `IsLowercase` | Valid UTF-8 string unchanged by full Unicode lowercasing (`golang.org/x/text/cases`) |
| `SemVer()` | `IsSemVer` | Semantic Versioning 2.0.0 (`major.minor.patch` with optional pre-release and build metadata) |
| `Slug()` | `IsSlug` | ASCII alphanumeric segments separated by single hyphens |
| `SnakeCase()` | `IsSnakeCase` | Unicode lowercase words joined by single underscores |
| `TitleCase()` | `IsTitleCase` | Space-separated words each starting with an uppercase Unicode letter or ASCII digit |
| `Uppercase()` | `IsUppercase` | Valid UTF-8 string unchanged by full Unicode uppercasing (`golang.org/x/text/cases`) |
| `Username()` | `IsUsername` | Starts with an ASCII letter, followed by ASCII alphanumerics with single non-adjacent `_` or `-` separators |

## Dynamic lookup by short name

Use `RuleNames()` to list all 42 lowercase short names and `ByName(name, params...)` to construct any rule from configuration or schema strings:

```go
checker, err := validation.ByName("hexadecimalcolor", "3", "6")
```

- Unknown names return an error wrapping `ErrUnknownRule`.
- Invalid formats for `countrycode` or `currencycode` return `ErrInvalidFormat`.
- Unexpected parameter counts or malformed integers/booleans return `ErrInvalidOption`.
