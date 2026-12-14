# Cookbook

End-to-end recipes for checkout forms, publishing catalogs, localized error responses, and schema-driven validation with `laravel-go-validation`.

## Validate a SEPA checkout form with cross-field postal codes

**Goal:** Validate an IBAN, BIC, ISO 3166-1 country code, and a country-dependent postal code in one Laravel for Go API endpoint.

**Setup:** Import `laravelvalidation`, `go.laravel.com/validation`, and `go.laravel.com/validation/rule`.

```go
type checkoutForm struct {
	IBAN       string `json:"iban"`
	BIC        string `json:"bic"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code"`
}

func (f *checkoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IBAN, rule.Required, laravelvalidation.IBAN()),
		rule.Field(&f.BIC, rule.Required, laravelvalidation.BIC()),
		rule.Field(&f.Country, rule.Required, laravelvalidation.CountryCode()),
		rule.Field(&f.PostalCode, rule.Required, laravelvalidation.PostalCodeReference("country")),
	)
}
```

Wire the form into a route handler with `r.Validate[checkoutForm]()`:

```go
route.Post("/checkout", func(r *web.Request) *web.Response {
	if _, err := r.Validate[checkoutForm](); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"valid": true})
})
```

**How it works and pitfalls:** Submitting `Country: "BE"` with `PostalCode: "0000"` passes, while `Country: "DE"` with `PostalCode: "0000"` returns HTTP 422 because German postal codes require 5 digits. Ensure the path passed to `PostalCodeReference` matches the JSON tag of the sibling field (`"country"`).

## Validate a publication catalog entry

**Goal:** Enforce ISBN-13, EAN-13, ISSN, and Semantic Versioning on a catalog submission form.

```go
type publicationForm struct {
	ISBN    string `json:"isbn"`
	EAN     string `json:"ean"`
	ISSN    string `json:"issn"`
	Version string `json:"version"`
}

func (f *publicationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ISBN, rule.Required, laravelvalidation.ISBN(13)),
		rule.Field(&f.EAN, rule.Required, laravelvalidation.EAN(13)),
		rule.Field(&f.ISSN, rule.Required, laravelvalidation.ISSN()),
		rule.Field(&f.Version, rule.Required, laravelvalidation.SemVer()),
	)
}
```

**How it works and pitfalls:** `ISBN(13)` strips bytes outside `0-9`, `x`, and `X`, checks for 13 retained characters beginning with `978` or `979`, and verifies the EAN checksum (note that `x`/`X` is treated as `0` in 13-digit checksums). `EAN(13)` requires 13 ASCII digits with no separators.

## Return localized validation messages

**Goal:** Serve German validation messages for all HTTP forms in an app, or for a single background validation call.

Register `laravelvalidation.New(laravelvalidation.WithLocale("de"))` in `laravel.Options.Packages`:

```go
app := laraveltest.New(t, laravel.Options{
	Packages: []laravel.Package{laravelvalidation.New(laravelvalidation.WithLocale("de"))},
	Routes:   routes,
})
```

For standalone validation outside HTTP handlers, attach the locale to the context:

```go
ctx := laravelvalidation.WithContext(context.Background(), laravelvalidation.WithLocale("de"))
form := struct {
	BIC string `json:"bic"`
}{BIC: "invalid"}
errs, err := validation.Validate(ctx, &form, rule.Field(&form.BIC, laravelvalidation.BIC()))
// errs.Messages("bic") == ["Der Wert bic muss einen gültigen Business Identifier Code (BIC) enthalten."]
```

**How it works and pitfalls:** Locale tags with region suffixes (such as `"de-DE"` or `"de_AT"`) normalize to `"de"`. Rules missing from a partial catalog fall back to English automatically.

## Construct rules dynamically by short name

**Goal:** Load rule names and parameters from configuration or form schemas at runtime.

```go
check, err := laravelvalidation.ByName("ean", "8")
if err != nil {
	return err
}
// check.Name() == "ean"
// check.Validate(ctx, validation.Field{Value: "10000007"}) == nil
```

**How it works and pitfalls:** Check `errors.Is(err, core.ErrUnknownRule)`, `errors.Is(err, core.ErrInvalidFormat)`, and `errors.Is(err, core.ErrInvalidOption)` when validating user-managed or config-driven rule definitions.
