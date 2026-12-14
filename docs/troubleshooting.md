# Troubleshooting

Diagnose common validation failures, configuration errors, and localization issues in `laravel-go-validation`.

## `ByName` returns `ErrUnknownRule`

- **Symptom:** `validation.ByName(name, ...)` or `laravelvalidation.ByName(name, ...)` returns an error matching `errors.Is(err, validation.ErrUnknownRule)`.
- **Cause:** `name` is not one of the 42 supported rule short names (for example `"macaddress"`, which exists only as a legacy translation key, or `"postal_code"` with an underscore).
- **Fix:** Pass the exact short name without underscores (such as `"postalcode"`, `"hexadecimalcolor"`, `"austrianinsurancenumber"`). Call `validation.RuleNames()` to inspect every supported name.

## `NewCountryCode` or `NewCurrencyCode` returns `ErrInvalidFormat`

- **Symptom:** Constructing a country or currency rule fails with `validation.ErrInvalidFormat`, or `IsCountryCode` / `IsCurrencyCode` always returns `false`.
- **Cause:** An unsupported format string was passed to `WithCountryCodeFormat` or `WithCurrencyCodeFormat`.
- **Fix:** Use the typed constants: `CountryCodeAlpha2`, `CountryCodeAlpha3`, `CountryCodeNumeric`, `CurrencyCodeAlpha`, or `CurrencyCodeNumeric`.

## `PostalCode()` or `DataURIMediaTypes()` rejects every value

- **Symptom:** `PostalCode()` rejects valid postal codes, or `DataURIMediaTypes()` rejects valid data URIs.
- **Cause:** Passing zero country codes to `PostalCode()` leaves an empty country list, which matches nothing. Passing zero media types to `DataURIMediaTypes()` sets an empty allowlist, which rejects all data URIs.
- **Fix:** Pass one or more ISO 3166-1 alpha-2 country codes to `PostalCode("BE", "DE")`, or use `PostalCodeReference("country")` in Laravel forms. Use `DataURI()` (not `DataURIMediaTypes()`) when any valid or omitted media type should be accepted.

## `PostalCodeReference` always fails

- **Symptom:** `laravelvalidation.PostalCodeReference("country")` rejects valid postal codes even when the country field is set.
- **Cause:** The field path does not match the sibling field's JSON tag (for example `"Country"` instead of `"country"`), the sibling field is absent, or its bound type is not a string.
- **Fix:** Pass the exact JSON field name relative to the struct whose `Rules()` method declares the rule, and bind the country field as a `string`.

## Numeric JSON fields fail `Luhn`, `EAN`, or `CreditCard`

- **Symptom:** Sending `{"ean": 10000007}` in JSON fails validation even though the digits are valid.
- **Cause:** `laravelvalidation` accepts only string values (and `iban.IBAN` for `IBAN()`), rejecting JSON numbers and `json.Number` to prevent precision loss and leading-zero stripping.
- **Fix:** Send identifiers as JSON strings (`{"ean": "10000007"}`) and bind them to `string` struct fields.

## Localized messages fall back to English

- **Symptom:** Setting `WithLocale("ar")` or `WithLocale("id")` returns an English message for some rules (such as `vin`, `countrycode`, or `languagetag`).
- **Cause:** Those upstream locale catalogs omit newer keys; `Message` falls back to English whenever a locale does not define a key.
- **Fix:** Supply explicit overrides for missing keys with `laravelvalidation.WithMessages(...)` or per-rule `.Message(...)`.

## 32-bit `GOARCH=386` tests fail on `laravelvalidation`

- **Symptom:** Running `GOARCH=386 go test ./...` fails inside `go.laravel.com/pagination`.
- **Cause:** `go.laravel.com` v0.3.0 has an integer overflow on 32-bit targets in its `pagination` package.
- **Fix:** Test the framework-free core on 32-bit targets with `GOARCH=386 go test .`, and run `laravelvalidation` tests on 64-bit targets.
