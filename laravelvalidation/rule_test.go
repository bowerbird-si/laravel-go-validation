package laravelvalidation_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	iban "github.com/bowerbird-si/laravel-go-iban"
	core "github.com/bowerbird-si/laravel-go-validation"
	adapter "github.com/bowerbird-si/laravel-go-validation/laravelvalidation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestAdapterRules(t *testing.T) {
	cases := []struct {
		name           string
		rule           adapter.Rule
		valid, invalid string
		params         []string
	}{
		{"austrianinsurancenumber", adapter.AustrianInsuranceNumber(), "1002112000", "1003112000", nil},
		{"base64", adapter.Base64(), "AA==", "AA", nil},
		{"bic", adapter.BIC(), "ZZZZZZ00", "ZZZZ-ZZ-00", nil},
		{"camelcase", adapter.CamelCase(), "sampleValue", "sample_value", nil},
		{"cidr", adapter.CIDR(), "192.0.2.0/24", "192.0.2.0/33", nil},
		{"countrycode", adapter.CountryCode(), "BE", "be", nil},
		{"creditcard", adapter.CreditCard(), "4111111111111111", "4111111111111112", nil},
		{"currencycode", adapter.CurrencyCode(), "EUR", "eur", nil},
		{"datauri", adapter.DataURI(), "data:,sample", "DATA:,sample", nil},
		{"domainname", adapter.DomainName(), "example.test", "example", nil},
		{"ean", adapter.EAN(), "10000007", "10000008", nil},
		{"grid", adapter.GRid(), "A1-00000-0000000000-X", "A1-00000-0000000000-0", nil},
		{"gtin", adapter.GTIN(), "90000000000000", "90000000000003", nil},
		{"hexadecimalcolor", adapter.HexadecimalColor(), "#ABC", "#AB", nil},
		{"hslcolor", adapter.HSLColor(), "hsl(0,0,0)", "hsl(361,0,0)", nil},
		{"hsvcolor", adapter.HSVColor(), "hsv(0,0,0)", "hsv(361,0,0)", nil},
		{"htmlclean", adapter.HTMLClean(), "one < two", "<b>sample</b>", nil},
		{"iban", adapter.IBAN(), "BE54000000000000", "BE55000000000000", nil},
		{"imei", adapter.IMEI(), "000000000000000", "000000000000001", nil},
		{"isbn", adapter.ISBN(), "9780000000002", "9780000000003", nil},
		{"isin", adapter.ISIN(), "A9", "A8", nil},
		{"isrc", adapter.ISRC(), "ZZ-000-00-00000", "ZZ000000000X", nil},
		{"issn", adapter.ISSN(), "0000-0000", "0000-0001", nil},
		{"jwt", adapter.JWT(), "aaa.bbb.ccc", "a..c", nil},
		{"kebabcase", adapter.KebabCase(), "sample-value", "sample--value", nil},
		{"languagecode", adapter.LanguageCode(), "en", "EN", nil},
		{"languagetag", adapter.LanguageTag(), "en-US", "en-us", nil},
		{"latitude", adapter.Latitude(), "90.0", "90.1", nil},
		{"latlng", adapter.LatLng(), "0, 0", "91, 0", nil},
		{"longitude", adapter.Longitude(), "180.0", "180.1", nil},
		{"lowercase", adapter.Lowercase(), "sample", "Sample", nil},
		{"luhn", adapter.Luhn(), "18", "19", nil},
		{"mimetype", adapter.MimeType(), "image/svg+xml", "text/", nil},
		{"postalcode", adapter.PostalCode("BE"), "0000", "00000", []string{"BE"}},
		{"semver", adapter.SemVer(), "1.2.3", "1.2", nil},
		{"slug", adapter.Slug(), "sample-42", "sample_42", nil},
		{"snakecase", adapter.SnakeCase(), "sample_value", "sample__value", nil},
		{"titlecase", adapter.TitleCase(), "Sample Value", "Sample value", nil},
		{"ulid", adapter.ULID(), strings.Repeat("0", 26), strings.Repeat("0", 25), nil},
		{"uppercase", adapter.Uppercase(), "SAMPLE", "Sample", nil},
		{"username", adapter.Username(), "sample_42", "0sample", nil},
		{"vin", adapter.VIN(), strings.Repeat("0", 17), strings.Repeat("0", 16), nil},
	}

	var names []string
	for _, tc := range cases {
		names = append(names, tc.name)
		t.Run(tc.name, func(t *testing.T) {
			named, err := adapter.ByName(strings.ToUpper(tc.name), tc.params...)
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range []adapter.Rule{tc.rule, named} {
				if r.Name() != tc.name {
					t.Errorf("Name() = %q, want %q", r.Name(), tc.name)
				}
				if err := r.Validate(t.Context(), validation.Field{Value: tc.valid}); err != nil {
					t.Errorf("valid field rejected: %v", err)
				}
				assertFailure(t, r.Validate(t.Context(), validation.Field{Value: tc.invalid}),
					tc.name, core.DefaultMessage(tc.name))
			}
		})
	}
	slices.Sort(names)
	if len(names) != 42 || !slices.Equal(names, core.RuleNames()) {
		t.Errorf("tested rules %v differ from catalog %v", names, core.RuleNames())
	}
}

func TestAdapterOptions(t *testing.T) {
	country, err := adapter.NewCountryCode(core.WithCountryCodeFormat(core.CountryCodeAlpha3))
	if err != nil {
		t.Fatal(err)
	}
	currency, err := adapter.NewCurrencyCode(core.WithCurrencyCodeFormat(core.CurrencyCodeNumeric))
	if err != nil {
		t.Fatal(err)
	}
	named, err := adapter.ByName("eAn", "8")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		rule           adapter.Rule
		valid, invalid string
	}{
		{country, "BEL", "BE"},
		{currency, "978", "EUR"},
		{named, "10000007", "0000000000000"},
		{adapter.Wrap(core.SemVer()), "1.2.3", "1.2"},
		{adapter.DataURIMediaTypes("image/png"), "data:image/png;base64,AA==", "data:text/plain,sample"},
		{adapter.EAN(8), "10000007", "0000000000000"},
		{adapter.EANWithLengths([]int{8}), "10000007", "0000000000000"},
		{adapter.GTIN(14), "90000000000000", "0000000000000"},
		{adapter.GTINWithLengths([]int{14}), "90000000000000", "0000000000000"},
		{adapter.HexadecimalColor(6), "#aabbcc", "#abc"},
		{adapter.HexadecimalColorWithLengths([]int{6}), "#aabbcc", "#abc"},
		{adapter.ISBN(13), "9780000000002", "0000000000"},
		{adapter.ISBNWithLengths([]int{13}), "9780000000002", "0000000000"},
		{adapter.LanguageCode(core.WithLanguageCodeStrict(false)), "EN", "eng"},
		{adapter.LanguageTag(core.WithLanguageTagDelimiter("_")), "en_US", "en-US"},
		{adapter.VIN(core.WithVINCheckDigit(true)), strings.Repeat("0", 17), "ZZZZZZZZ1ZZZZZZZZ"},
	}
	for _, tc := range cases {
		if err := tc.rule.Validate(t.Context(), validation.Field{Value: tc.valid}); err != nil {
			t.Errorf("%s rejected a valid field: %v", tc.rule.Name(), err)
		}
		assertFailure(t, tc.rule.Validate(t.Context(), validation.Field{Value: tc.invalid}),
			tc.rule.Name(), core.DefaultMessage(tc.rule.Name()))
	}

	if _, err := adapter.ByName("missing"); !errors.Is(err, core.ErrUnknownRule) {
		t.Errorf("unknown rule: %v", err)
	}
	if _, err := adapter.ByName("EAN", "invalid"); !errors.Is(err, core.ErrInvalidOption) {
		t.Errorf("invalid length: %v", err)
	}
	if _, err := adapter.NewCountryCode(core.WithCountryCodeFormat("invalid")); !errors.Is(err, core.ErrInvalidFormat) {
		t.Errorf("invalid country code format: %v", err)
	}
	if _, err := adapter.NewCurrencyCode(core.WithCurrencyCodeFormat("invalid")); !errors.Is(err, core.ErrInvalidFormat) {
		t.Errorf("invalid currency code format: %v", err)
	}
}

type namedText string

type pointerText string

func (*pointerText) UnmarshalText([]byte) error { return nil }

type valueText string

func (valueText) UnmarshalText([]byte) error { return nil }

func TestFieldTypes(t *testing.T) {
	r := adapter.EAN()
	code := "10000007"
	for _, value := range []any{code, &code, namedText(code)} {
		if err := r.Validate(t.Context(), validation.Field{Value: value}); err != nil {
			t.Errorf("rejected %T: %v", value, err)
		}
	}
	for _, value := range []any{
		nil, (*string)(nil), 10000007, 10000007.0, true, []byte(code), []string{code},
		map[string]string{"code": code}, struct{ Code string }{code}, json.Number(code),
		pointerText(code), new(pointerText(code)), valueText(code),
	} {
		assertFailure(t, r.Validate(t.Context(), validation.Field{Value: value}),
			"ean", core.DefaultMessage("ean"))
	}
}

func TestTypedIBAN(t *testing.T) {
	account, err := iban.Parse("BE54000000000000")
	if err != nil {
		t.Fatal(err)
	}
	named, err := adapter.ByName("iban")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []adapter.Rule{adapter.IBAN(), named, adapter.Wrap(core.IBAN())} {
		for _, value := range []any{account, &account} {
			if err := r.Validate(t.Context(), validation.Field{Value: value}); err != nil {
				t.Errorf("rejected %T: %v", value, err)
			}
		}
		for _, value := range []any{iban.IBAN{}, new(iban.IBAN), (*iban.IBAN)(nil)} {
			assertFailure(t, r.Validate(t.Context(), validation.Field{Value: value}),
				"iban", core.DefaultMessage("iban"))
		}
	}
	assertFailure(t, adapter.Uppercase().Validate(t.Context(), validation.Field{Value: account}),
		"uppercase", core.DefaultMessage("uppercase"))
}

func TestRuleMessages(t *testing.T) {
	base := adapter.SemVer()
	localized := base.Locale("de-DE")
	custom := localized.Message("Check :attribute.")
	field := validation.Field{Value: "submitted-version"}
	ctx := t.Context()

	assertFailure(t, custom.Validate(ctx, field), "semver", "Check :attribute.")
	assertFailure(t, localized.Validate(ctx, field), "semver", core.Message("semver", "de"))
	assertFailure(t, base.Validate(ctx, field), "semver", core.DefaultMessage("semver"))
	assertFailure(t, custom.Message("").Validate(ctx, field), "semver", core.Message("semver", "de"))
	assertFailure(t, localized.Locale("").Validate(ctx, field), "semver", core.DefaultMessage("semver"))

	for _, locale := range core.SupportedLocales() {
		assertFailure(t, base.Locale(locale).Validate(ctx, field), "semver", core.Message("semver", locale))
	}
	ctx = adapter.WithContext(ctx, adapter.WithLocale("fr"))
	assertFailure(t, base.Validate(ctx, field), "semver", core.Message("semver", "fr"))
	assertFailure(t, localized.Validate(ctx, field), "semver", core.Message("semver", "de"))
	ctx = adapter.WithContext(ctx, adapter.WithMessages(map[string]string{"SEMVER": "Override :attribute."}))
	assertFailure(t, localized.Validate(ctx, field), "semver", "Override :attribute.")
	assertFailure(t, custom.Validate(ctx, field), "semver", "Check :attribute.")
}

func TestZeroRule(t *testing.T) {
	for _, r := range []adapter.Rule{{}, adapter.Wrap(core.Checker{})} {
		err := r.Message("ignored").Locale("de").Validate(t.Context(), validation.Field{Value: "1.2.3"})
		assertFailure(t, err, "validation", "The :attribute validation rule is not configured.")
	}
}

type postalAddress struct {
	Country any    `json:"country"`
	Postal  string `json:"postal"`
}

// Rules implements Laravel for Go's form rule convention.
func (a *postalAddress) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.Postal, adapter.PostalCodeReference("country")))
}

func TestPostalCodeReference(t *testing.T) {
	for _, tc := range []struct {
		name    string
		country any
		want    bool
	}{
		{"sibling", "BE", true},
		{"named string", namedText("be"), true},
		{"missing", nil, false},
		{"wrong country", "DE", false},
		{"unknown country", "ZZ", false},
		{"number", 56, false},
		{"text decoder", pointerText("BE"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			form := postalAddress{Country: tc.country, Postal: "0000"}
			errs, err := validation.Validate(t.Context(), &form)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(errs.Messages("postal")) == 0; got != tc.want {
				t.Errorf("postal accepted = %v, want %v, errors = %v", got, tc.want, errs)
			}
		})
	}

	t.Run("nested siblings", func(t *testing.T) {
		form := struct {
			Addresses []postalAddress `json:"addresses"`
		}{Addresses: []postalAddress{{Country: "BE", Postal: "0000"}, {Country: "DE", Postal: "0000"}}}
		errs, err := validation.Validate(t.Context(), &form)
		if err != nil {
			t.Fatal(err)
		}
		if len(errs) != 1 || len(errs.Messages("addresses.1.postal")) != 1 {
			t.Fatalf("unexpected nested errors: %v", errs)
		}
	})

	t.Run("absent path", func(t *testing.T) {
		r := adapter.PostalCodeReference("missing")
		assertFailure(t, r.Validate(t.Context(), validation.Field{Value: "0000"}),
			"postalcode", core.DefaultMessage("postalcode"))
	})
}

func assertFailure(t *testing.T, err error, name, message string) {
	t.Helper()
	failure, ok := err.(*validation.Failure)
	if !ok {
		t.Errorf("got %T (%v), want *validation.Failure", err, err)
		return
	}
	if failure.Rule != name || failure.Message != message {
		t.Errorf("failure = (%q, %q), want (%q, %q)", failure.Rule, failure.Message, name, message)
	}
}

func FuzzSubmittedFields(f *testing.F) {
	f.Add("true", " ", "de")
	for _, raw := range []string{`"BE54000000000000"`, `"BE"`, `null`, `true`, `123`, `[]`, `{}`} {
		f.Add(raw, "0000", "de")
	}
	f.Fuzz(func(t *testing.T, raw, postal, locale string) {
		var input any
		if json.Unmarshal([]byte(raw), &input) != nil {
			return
		}
		text, isText := input.(string)
		err := adapter.IBAN().Locale(locale).Validate(t.Context(), validation.Field{Value: input})
		if isText && core.IsIBAN(text) {
			if err != nil {
				t.Fatal(err)
			}
		} else {
			want := core.DefaultMessage("iban")
			if locale != "" {
				want = core.Message("iban", locale)
			}
			assertFailure(t, err, "iban", want)
		}
		typed, parseErr := iban.Parse(text)
		if got := adapter.IBAN().Validate(t.Context(), validation.Field{Value: &typed}); (got == nil) != (parseErr == nil) {
			t.Fatal("typed IBAN validation differed from parsing")
		}
		form := postalAddress{Country: input, Postal: postal}
		errs, err := validation.Validate(t.Context(), &form)
		if err != nil {
			t.Fatal(err)
		}
		messages := errs.Messages("postal")
		wantValid := strings.TrimSpace(postal) == "" || (isText && core.IsPostalCode(postal, text))
		if (len(messages) == 0) != wantValid {
			t.Fatal("postal lookup differed from sibling field")
		}
		if len(messages) > 0 && (messages[0] == "" || strings.Contains(messages[0], ":attribute")) {
			t.Fatal("unrendered failure")
		}
	})
}
