# Laravel integration

Use `package laravelvalidation` to attach any of the 42 rules to Laravel for Go forms, cross-reference postal code countries, and localize error messages.

## Importing the adapter

```go
import (
	"github.com/bowerbird-si/laravel-go-validation/laravelvalidation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)
```

Every core rule has a matching constructor in `laravelvalidation` that returns a `laravelvalidation.Rule` implementing `go.laravel.com/validation.Rule`. You can also wrap any core `Checker` with `laravelvalidation.Wrap(checker)` or look up rules dynamically with `laravelvalidation.ByName(name, params...)`.

## Optional and required fields

`laravelvalidation.Rule` is non-implicit, matching Laravel's built-in rules. Missing, `nil`, or empty (`""`) fields are skipped unless paired with `rule.Required`:

```go
rule.Field(&f.IBAN, rule.Required, laravelvalidation.IBAN())
```

## Input types and `laravel-go-iban`

Rules accept `string`, non-nil `*string`, and named `string` types. Non-string values (numbers, booleans, slices, maps, structs), `json.Number`, and types implementing `encoding.TextUnmarshaler` fail validation cleanly.

`laravelvalidation.IBAN()` also accepts typed `iban.IBAN` and `*iban.IBAN` values from [laravel-go-iban](https://oss.bowerbird.si/go-iban/). Note the two contracts:

- **On a `string` field:** `IBAN()` strips ASCII spaces only, checks the 111-country length table, rejects other non-alphanumeric characters (such as hyphens or an `IBAN` prefix), and verifies mod-97 (without country-specific BBAN layout checks).
- **On a typed `iban.IBAN` field:** Laravel's binder parses the incoming text with `laravel-go-iban` (which strips formatting punctuation and verifies country BBAN layout) before `IBAN()` checks `!value.IsZero()`. Bind to a `string` field first if you need to reject original formatting characters on the raw HTTP input.

## Cross-field postal code validation

Use `laravelvalidation.PostalCodeReference("country")` to validate a postal code against a sibling country field on the same form struct:

```go
rule.Field(&f.Country, rule.Required, laravelvalidation.CountryCode())
rule.Field(&f.PostalCode, rule.Required, laravelvalidation.PostalCodeReference("country"))
```

The path is resolved relative to the struct whose `Rules()` method declares the rule using `field.Other(fieldPath)`. If the referenced field is missing, non-string, or an unknown country code, validation fails closed.

## Bundled locales and custom messages

The module bundles all 11 upstream translation catalogs (`ar`, `bn`, `de`, `en`, `es`, `fa`, `fi`, `fr`, `id`, `nl`, `uk`). Locale tags such as `"de-DE"` or `"de_DE"` normalize to `"de"`. When a key is missing in a partial locale, lookup falls back to English.

Configure defaults across HTTP requests by registering `laravelvalidation.Package` in `laravel.Options.Packages`:

```go
laravel.Options{
	Packages: []laravel.Package{
		laravelvalidation.New(
			laravelvalidation.WithLocale("de"),
			laravelvalidation.WithMessages(map[string]string{
				"iban": "Bitte eine gueltige IBAN fuer :attribute eingeben.",
			}),
		),
	},
}
```

For standalone `validation.Validate(ctx, &form)` calls outside an HTTP server, attach settings to a context with `laravelvalidation.WithContext`:

```go
ctx := laravelvalidation.WithContext(context.Background(), laravelvalidation.WithLocale("de"))
errs, err := validation.Validate(ctx, &form, rule.Field(&form.BIC, laravelvalidation.BIC()))
```

You can also override one rule inline with `.Message(...)` or `.Locale(...)`:

```go
laravelvalidation.SemVer().Message("Enter a semantic version for :attribute.")
laravelvalidation.IBAN().Locale("fr")
```

### Message resolution precedence

1. Per-rule `.Message(...)`
2. Context override map from `WithContext(..., WithMessages(...))`
3. Package map from `New(WithMessages(...))`
4. Per-rule `.Locale(...)`
5. Context locale from `WithContext(..., WithLocale(...))`
6. Package locale from `New(WithLocale(...))`
7. Default English message (`validation.DefaultMessage`)
