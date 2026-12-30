package validation

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestByNameOptions(t *testing.T) {
	tests := []struct {
		name           string
		params         []string
		valid, invalid string
	}{
		{"countrycode", []string{"alpha3", "false"}, "bel", "be"},
		{"countrycode", []string{"numeric"}, "056", "56"},
		{"currencycode", []string{"alpha", "false"}, "eur", "zzzz"},
		{"currencycode", []string{"numeric"}, "008", "8"},
		{"datauri", []string{"text/plain", "image/png"}, "data:image/png;base64,AA==", "data:TEXT/plain,x"},
		{"ean", []string{"8"}, "00000000", "0000000000000"},
		{"gtin", []string{"14"}, "90000000000000", "0000000000000"},
		{"hexadecimalcolor", []string{"4", "8"}, "#abcd", "#abc"},
		{"isbn", []string{"10"}, "0000000000", "9780000000002"},
		{"languagecode", []string{"false"}, "EN", "ZZ"},
		{"languagetag", []string{".", "true", "true", "true", "true", "true", "false"}, "en.latn.us.variant.u.ca.x.sample", "en/latn/us"},
		{"postalcode", []string{"NL", "CA"}, "0000 AA", "00000"},
		{"vin", []string{"true"}, "00000000000000000", "00000000100000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checker, err := ByName(tc.name, tc.params...)
			if err != nil {
				t.Fatal(err)
			}
			if !checker.IsValid(tc.valid) || checker.IsValid(tc.invalid) {
				t.Errorf("validating %q and %q with %v", tc.valid, tc.invalid, tc.params)
			}
		})
	}
}

func TestRegistryErrors(t *testing.T) {
	tests := []struct {
		name   string
		params []string
		want   error
	}{
		{"macaddress", nil, ErrUnknownRule},
		{"", nil, ErrUnknownRule},
		{"bic", []string{"extra"}, ErrInvalidOption},
		{"countrycode", []string{"alpha"}, ErrInvalidFormat},
		{"countrycode", []string{"alpha2", "maybe"}, ErrInvalidOption},
		{"countrycode", []string{"alpha2", "true", "true"}, ErrInvalidOption},
		{"currencycode", []string{"alpha2"}, ErrInvalidFormat},
		{"currencycode", []string{"alpha", "maybe"}, ErrInvalidOption},
		{"ean", []string{"8.0"}, ErrInvalidOption},
		{"gtin", []string{"0"}, ErrInvalidOption},
		{"isbn", []string{"-13"}, ErrInvalidOption},
		{"hexadecimalcolor", []string{"999999999999999999999999"}, ErrInvalidOption},
		{"languagecode", []string{"strict"}, ErrInvalidOption},
		{"languagetag", []string{"-", "maybe"}, ErrInvalidOption},
		{"languagetag", []string{"-", "1", "1", "1", "1", "1", "1", "1"}, ErrInvalidOption},
		{"vin", []string{"0", "1"}, ErrInvalidOption},
	}
	for _, tc := range tests {
		if checker, err := ByName(tc.name, tc.params...); !errors.Is(err, tc.want) || checker.IsValid("anything") {
			t.Errorf("ByName(%q, %v) = %q, %v, want %v", tc.name, tc.params, checker.Name(), err, tc.want)
		}
	}
}

func TestTypedOptions(t *testing.T) {
	if _, err := NewCountryCode(WithCountryCodeFormat("bad")); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("country format error = %v", err)
	}
	if _, err := NewCurrencyCode(WithCurrencyCodeFormat("bad")); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("currency format error = %v", err)
	}
	if _, err := NewCountryCode(nil); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("nil country option error = %v", err)
	}
	if _, err := NewCurrencyCode(nil); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("nil currency option error = %v", err)
	}

	tests := []struct {
		label string
		valid bool
	}{
		{"country alpha2 relaxed", IsCountryCode("be", WithCountryCodeStrict(false))},
		{"country alpha3", IsCountryCode("BEL", WithCountryCodeFormat(CountryCodeAlpha3))},
		{"currency relaxed", IsCurrencyCode("eur", WithCurrencyCodeStrict(false))},
		{"currency numeric", IsCurrencyCode("978", WithCurrencyCodeFormat(CurrencyCodeNumeric))},
		{"data URI with explicit MIME type", IsDataURIMediaTypes("data:text/plain,x", "text/plain")},
		{"data URI empty allowlist", !DataURIMediaTypes().IsValid("data:text/plain,x")},
		{"data URI media required", !IsDataURIMediaTypes("data:,", "text/plain")},
		{"data URI case-sensitive allowlist", !IsDataURIMediaTypes("data:TEXT/plain,x", "text/plain")},
		{"EAN explicit empty lengths", !EANWithLengths(nil).IsValid("00000000")},
		{"GTIN explicit empty lengths", !GTINWithLengths([]int{}).IsValid("00000000")},
		{"ISBN explicit empty lengths", !ISBNWithLengths([]int{}).IsValid("0000000000")},
		{"hex explicit empty lengths", !HexadecimalColorWithLengths(nil).IsValid("#abc")},
		{"empty postal countries", !IsPostalCode("0000")},
		{"unknown postal countries", !IsPostalCode("0000", "ZZ")},
		{"postal country ignored when known country matches", IsPostalCode("0000", "ZZ", "be")},
		{"VIN with expected checksum", IsVIN("00000000000000000", WithVINCheckDigit(true))},
		{"VIN checksum 10 represented by X", IsVIN("00000000X60000000", WithVINCheckDigit(true))},
		{"VIN with bad checksum", !IsVIN("00000000100000000", WithVINCheckDigit(true))},
	}
	for _, tc := range tests {
		if !tc.valid {
			t.Error(tc.label)
		}
	}
}

func TestImmutableOptions(t *testing.T) {
	lengths := []int{8}
	countries := []string{"BE"}
	media := []string{"text/plain"}
	ean := EANWithLengths(lengths)
	postal := PostalCode(countries...)
	data := DataURIMediaTypes(media...)
	lengths[0], countries[0], media[0] = 13, "US", "image/png"
	if !ean.IsValid("00000000") || !postal.IsValid("0000") || !data.IsValid("data:text/plain,x") {
		t.Fatal("configured checker changed after the caller updated its options")
	}
}

func TestLanguageTagOptions(t *testing.T) {
	tests := []struct {
		value string
		valid bool
		opts  []LanguageTagOption
	}{
		{"en-Latn-US", true, []LanguageTagOption{WithAllowScript(true)}},
		{"EN-latn-us", true, []LanguageTagOption{WithAllowScript(true), WithLanguageTagStrict(false)}},
		{"en-US", false, []LanguageTagOption{WithAllowRegion(false)}},
		{"en-1996-variant", true, []LanguageTagOption{WithAllowVariants(true)}},
		{"en-u-ca-gregory", true, []LanguageTagOption{WithAllowExtensions(true)}},
		{"en-x-ca", false, []LanguageTagOption{WithAllowExtensions(true)}},
		{"en-x-ca", true, []LanguageTagOption{WithAllowPrivateUse(true)}},
		{"en-X-ca", false, []LanguageTagOption{WithAllowPrivateUse(true)}},
		{"en-X-ca", true, []LanguageTagOption{WithAllowPrivateUse(true), WithLanguageTagStrict(false)}},
		{"en[.*]US", true, []LanguageTagOption{WithLanguageTagDelimiter("[.*]")}},
		{"en-any-US", false, []LanguageTagOption{WithLanguageTagDelimiter(".*")}},
		{"en💡US", true, []LanguageTagOption{WithLanguageTagDelimiter("💡")}},
		{"en/US", true, []LanguageTagOption{WithLanguageTagDelimiter("/")}},
		{"enUS", true, []LanguageTagOption{WithLanguageTagDelimiter("")}},
		{"en", false, []LanguageTagOption{WithLanguageTagDelimiter("\xff")}},
	}
	for _, tc := range tests {
		if got := IsLanguageTag(tc.value, tc.opts...); got != tc.valid {
			t.Errorf("IsLanguageTag(%q) = %t, want %t", tc.value, got, tc.valid)
		}
	}
}

func TestDomainNameLengths(t *testing.T) {
	domain := strings.Repeat(strings.Repeat("a", 63)+".", 3)
	if !IsDomainName(domain + strings.Repeat("b", 61)) {
		t.Fatal("rejected a valid 253-byte ASCII name")
	}
	if IsDomainName(domain + strings.Repeat("b", 62)) {
		t.Fatal("accepted a 254-byte ASCII name")
	}
	if IsDomainName("example" + strings.Repeat("\u00ad", 2100) + ".test") {
		t.Fatal("accepted an IDNA input above the pre-conversion limit")
	}
}

func TestMessages(t *testing.T) {
	wantLocales := []string{"ar", "bn", "de", "en", "es", "fa", "fi", "fr", "id", "nl", "uk"}
	if locales := SupportedLocales(); !slices.Equal(locales, wantLocales) {
		t.Fatalf("SupportedLocales() = %v", locales)
	}
	const english = "The :attribute must be a valid International Bank Account Number (IBAN)."
	if got := DefaultMessage("iban"); got != english {
		t.Errorf("English IBAN message = %q, want %q", got, english)
	}
	de := Message("iban", "de")
	if de == english || de != Message("IBAN", "de-DE") || de != IBAN().Message("DE_de") {
		t.Errorf("German message or locale normalization differs: %q", de)
	}
	if got := Message("iban", "missing"); got != english {
		t.Errorf("fallback locale message = %q", got)
	}
	if got := Message("isrc", "ar"); got != DefaultMessage("isrc") {
		t.Errorf("missing translation fallback = %q", got)
	}
	if got := Message("NoSuchRule", "de"); got != "validation.NoSuchRule" {
		t.Errorf("fallback rule message = %q", got)
	}
	for _, name := range RuleNames() {
		for _, locale := range wantLocales {
			if message := Message(name, locale); message == "" || strings.HasPrefix(message, "validation.") {
				t.Errorf("missing message for %s / %s", name, locale)
			}
		}
	}
	rules := RuleNames()
	rules[0] = "changed"
	locales := SupportedLocales()
	locales[0] = "changed"
	if RuleNames()[0] == "changed" || SupportedLocales()[0] == "changed" {
		t.Fatal("a caller changed subsequent catalog results")
	}
}

func TestStrictLineEndings(t *testing.T) {
	for _, tc := range []struct {
		value string
		valid func(string) bool
	}{
		{"ZZZZZZ00", IsBIC},
		{"1.2.3", IsSemVer},
		{"en-US", func(s string) bool { return IsLanguageTag(s) }},
	} {
		if !tc.valid(tc.value) || tc.valid(tc.value+"\n") {
			t.Errorf("unexpected line ending handling for %q", tc.value)
		}
	}
}
