package validation_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	validation "github.com/bowerbird-si/laravel-go-validation"
)

type fixtureFile struct {
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID      string          `json:"id"`
	Fn      string          `json:"fn"`
	In      json.RawMessage `json:"in"`
	Out     json.RawMessage `json:"out"`
	Ability string          `json:"ability"`
}

func loadFixtureFile(t *testing.T, name string) []fixtureCase {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return f.Cases
}

type ruleValidInput struct {
	Rule    string         `json:"rule"`
	Value   any            `json:"value"`
	Options map[string]any `json:"options"`
	Data    map[string]any `json:"data"`
}

type ruleValidOutput struct {
	Valid bool `json:"valid"`
}

func buildCoreChecker(t *testing.T, ruleName string, opts map[string]any) (validation.Checker, error) {
	t.Helper()
	switch ruleName {
	case "austrianinsurancenumber":
		return validation.AustrianInsuranceNumber(), nil
	case "base64":
		return validation.Base64(), nil
	case "bic":
		return validation.BIC(), nil
	case "camelcase":
		return validation.CamelCase(), nil
	case "cidr":
		return validation.CIDR(), nil
	case "countrycode":
		var o []validation.CountryCodeOption
		if f, ok := opts["format"].(string); ok {
			o = append(o, validation.WithCountryCodeFormat(validation.CountryCodeFormat(f)))
		}
		if s, ok := opts["strict"].(bool); ok {
			o = append(o, validation.WithCountryCodeStrict(s))
		}
		return validation.NewCountryCode(o...)
	case "creditcard":
		return validation.CreditCard(), nil
	case "currencycode":
		var o []validation.CurrencyCodeOption
		if f, ok := opts["format"].(string); ok {
			o = append(o, validation.WithCurrencyCodeFormat(validation.CurrencyCodeFormat(f)))
		}
		if s, ok := opts["strict"].(bool); ok {
			o = append(o, validation.WithCurrencyCodeStrict(s))
		}
		return validation.NewCurrencyCode(o...)
	case "datauri":
		if raw, exists := opts["media_types"]; exists && raw != nil {
			types := toStringSlice(t, raw)
			return validation.DataURIMediaTypes(types...), nil
		}
		return validation.DataURI(), nil
	case "domainname":
		return validation.DomainName(), nil
	case "ean":
		if raw, exists := opts["lengths"]; exists {
			return validation.EANWithLengths(toIntSlice(t, raw)), nil
		}
		return validation.EAN(), nil
	case "grid":
		return validation.GRid(), nil
	case "gtin":
		if raw, exists := opts["lengths"]; exists {
			return validation.GTINWithLengths(toIntSlice(t, raw)), nil
		}
		return validation.GTIN(), nil
	case "hexadecimalcolor":
		if raw, exists := opts["lengths"]; exists {
			return validation.HexadecimalColorWithLengths(toIntSlice(t, raw)), nil
		}
		return validation.HexadecimalColor(), nil
	case "hslcolor":
		return validation.HSLColor(), nil
	case "hsvcolor":
		return validation.HSVColor(), nil
	case "htmlclean":
		return validation.HTMLClean(), nil
	case "iban":
		return validation.IBAN(), nil
	case "imei":
		return validation.IMEI(), nil
	case "isbn":
		if raw, exists := opts["lengths"]; exists {
			return validation.ISBNWithLengths(toIntSlice(t, raw)), nil
		}
		return validation.ISBN(), nil
	case "isin":
		return validation.ISIN(), nil
	case "isrc":
		return validation.ISRC(), nil
	case "issn":
		return validation.ISSN(), nil
	case "jwt":
		return validation.JWT(), nil
	case "kebabcase":
		return validation.KebabCase(), nil
	case "languagecode":
		var o []validation.LanguageCodeOption
		if s, ok := opts["strict"].(bool); ok {
			o = append(o, validation.WithLanguageCodeStrict(s))
		}
		return validation.LanguageCode(o...), nil
	case "languagetag":
		var o []validation.LanguageTagOption
		if d, ok := opts["delimiter"].(string); ok {
			o = append(o, validation.WithLanguageTagDelimiter(d))
		}
		if b, ok := opts["allow_script"].(bool); ok {
			o = append(o, validation.WithAllowScript(b))
		}
		if b, ok := opts["allow_region"].(bool); ok {
			o = append(o, validation.WithAllowRegion(b))
		}
		if b, ok := opts["allow_variants"].(bool); ok {
			o = append(o, validation.WithAllowVariants(b))
		}
		if b, ok := opts["allow_extensions"].(bool); ok {
			o = append(o, validation.WithAllowExtensions(b))
		}
		if b, ok := opts["allow_private_use"].(bool); ok {
			o = append(o, validation.WithAllowPrivateUse(b))
		}
		if b, ok := opts["strict"].(bool); ok {
			o = append(o, validation.WithLanguageTagStrict(b))
		}
		return validation.LanguageTag(o...), nil
	case "latitude":
		return validation.Latitude(), nil
	case "latlng":
		return validation.LatLng(), nil
	case "longitude":
		return validation.Longitude(), nil
	case "lowercase":
		return validation.Lowercase(), nil
	case "luhn":
		return validation.Luhn(), nil
	case "mimetype":
		return validation.MimeType(), nil
	case "postalcode":
		if raw, exists := opts["countrycodes"]; exists {
			return validation.PostalCode(toStringSlice(t, raw)...), nil
		}
		return validation.PostalCode(), nil
	case "semver":
		return validation.SemVer(), nil
	case "slug":
		return validation.Slug(), nil
	case "snakecase":
		return validation.SnakeCase(), nil
	case "titlecase":
		return validation.TitleCase(), nil
	case "ulid":
		return validation.ULID(), nil
	case "uppercase":
		return validation.Uppercase(), nil
	case "username":
		return validation.Username(), nil
	case "vin":
		var o []validation.VINOption
		if b, ok := opts["check_digit"].(bool); ok {
			o = append(o, validation.WithVINCheckDigit(b))
		}
		return validation.VIN(o...), nil
	default:
		t.Fatalf("unsupported rule in fixture: %q", ruleName)
		return validation.Checker{}, nil
	}
}

func toStringSlice(t *testing.T, raw any) []string {
	t.Helper()
	items, ok := raw.([]any)
	if !ok {
		t.Fatalf("expected string slice, got %T", raw)
	}
	out := make([]string, len(items))
	for i, item := range items {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("expected string element at %d, got %T", i, item)
		}
		out[i] = s
	}
	return out
}

func toIntSlice(t *testing.T, raw any) []int {
	t.Helper()
	items, ok := raw.([]any)
	if !ok {
		t.Fatalf("expected int slice, got %T", raw)
	}
	out := make([]int, len(items))
	for i, item := range items {
		switch n := item.(type) {
		case json.Number:
			v, err := strconv.Atoi(n.String())
			if err != nil {
				t.Fatalf("expected integer element at %d, got %q: %v", i, n, err)
			}
			out[i] = v
		case float64:
			out[i] = int(n)
		default:
			t.Fatalf("expected numeric element at %d, got %T", i, item)
		}
	}
	return out
}

func fixtureValueToString(t *testing.T, v any) string {
	t.Helper()
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	default:
		t.Fatalf("unexpected fixture value type %T", v)
		return ""
	}
}

func decodeFixtureJSON(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return dec.Decode(dst)
}

func runCoreFixtureSuite(t *testing.T, file string) int {
	t.Helper()
	cases := loadFixtureFile(t, file)
	ran := 0
	for _, tc := range cases {
		switch tc.Fn {
		case "rule.is_valid":
			var in ruleValidInput
			var out ruleValidOutput
			if err := decodeFixtureJSON(tc.In, &in); err != nil {
				t.Fatalf("%s: unmarshal in: %v", tc.ID, err)
			}
			if err := decodeFixtureJSON(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			if in.Rule == "postalcode" && in.Options != nil {
				if _, isRef := in.Options["reference"]; isRef {
					// Reference-based postal codes are exercised in laravelvalidation/conformance_test.go.
					continue
				}
			}
			checker, err := buildCoreChecker(t, in.Rule, in.Options)
			if err != nil {
				t.Fatalf("%s: unexpected constructor error: %v", tc.ID, err)
			}
			got := checker.IsValid(fixtureValueToString(t, in.Value))
			if got != out.Valid {
				t.Errorf("%s (%s value=%v opts=%v): got %v, want %v", tc.ID, in.Rule, in.Value, in.Options, got, out.Valid)
			}
			ran++
		case "rule.construct_error":
			var in ruleValidInput
			if err := json.Unmarshal(tc.In, &in); err != nil {
				t.Fatalf("%s: unmarshal in: %v", tc.ID, err)
			}
			_, err := buildCoreChecker(t, in.Rule, in.Options)
			if !errors.Is(err, validation.ErrInvalidFormat) {
				t.Errorf("%s: got err %v, want ErrInvalidFormat", tc.ID, err)
			}
			ran++
		case "isin.normalize":
			var in struct {
				Value string `json:"value"`
			}
			var out struct {
				Normalized string `json:"normalized"`
			}
			if err := json.Unmarshal(tc.In, &in); err != nil {
				t.Fatalf("%s: unmarshal in: %v", tc.ID, err)
			}
			if err := json.Unmarshal(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			if got := validation.NormalizeISIN(in.Value); got != out.Normalized {
				t.Errorf("%s: NormalizeISIN(%q) = %q, want %q", tc.ID, in.Value, got, out.Normalized)
			}
			ran++
		default:
			t.Fatalf("%s: unexpected fn %q in %s", tc.ID, tc.Fn, file)
		}
	}
	return ran
}

func TestConformanceIdentifiers(t *testing.T) {
	if n := runCoreFixtureSuite(t, "identifiers.json"); n != 142 {
		t.Fatalf("ran %d identifier cases, want 142", n)
	}
}

func TestConformanceNetworkAndFormats(t *testing.T) {
	if n := runCoreFixtureSuite(t, "network-and-formats.json"); n != 108 {
		t.Fatalf("ran %d network-and-formats cases, want 108", n)
	}
}

func TestConformanceColorsAndGeo(t *testing.T) {
	if n := runCoreFixtureSuite(t, "colors-and-geo.json"); n != 51 {
		t.Fatalf("ran %d colors-and-geo cases, want 51", n)
	}
}

func TestConformanceTextCases(t *testing.T) {
	if n := runCoreFixtureSuite(t, "text-cases.json"); n != 65 {
		t.Fatalf("ran %d text-cases cases, want 65", n)
	}
}

func TestConformanceLocaleAndPostal(t *testing.T) {
	if n := runCoreFixtureSuite(t, "locale-and-postal.json"); n != 61 {
		t.Fatalf("ran %d locale-and-postal cases, want 61 core cases (plus 4 reference cases in laravelvalidation)", n)
	}
}

func TestConformanceProviderAndTranslations(t *testing.T) {
	cases := loadFixtureFile(t, "provider-and-translations.json")
	if len(cases) != 14 {
		t.Fatalf("loaded %d provider-and-translations cases, want 14", len(cases))
	}
	for _, tc := range cases {
		switch tc.Fn {
		case "provider.shortnames":
			var out struct {
				Count int      `json:"count"`
				Rules []string `json:"rules"`
			}
			if err := json.Unmarshal(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			got := validation.RuleNames()
			if len(got) != out.Count || !slices.Equal(got, out.Rules) {
				t.Errorf("%s: RuleNames() = %v (len %d), want %v (len %d)", tc.ID, got, len(got), out.Rules, out.Count)
			}
		case "provider.unknown_rule":
			var in struct {
				Rule string `json:"rule"`
			}
			if err := json.Unmarshal(tc.In, &in); err != nil {
				t.Fatalf("%s: unmarshal in: %v", tc.ID, err)
			}
			_, err := validation.ByName(in.Rule)
			if !errors.Is(err, validation.ErrUnknownRule) {
				t.Errorf("%s: ByName(%q) err = %v, want ErrUnknownRule", tc.ID, in.Rule, err)
			}
		case "translations.locales":
			var out struct {
				Locales []string `json:"locales"`
			}
			if err := json.Unmarshal(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			if got := validation.SupportedLocales(); !slices.Equal(got, out.Locales) {
				t.Errorf("%s: SupportedLocales() = %v, want %v", tc.ID, got, out.Locales)
			}
		case "translations.catalog":
			var out struct {
				Locale   string            `json:"locale"`
				Messages map[string]string `json:"messages"`
			}
			if err := json.Unmarshal(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			for key, want := range out.Messages {
				if got := validation.Message(key, out.Locale); got != want {
					t.Errorf("%s [%s.%s]: got %q, want %q", tc.ID, out.Locale, key, got, want)
				}
			}
		default:
			t.Fatalf("%s: unexpected fn %q", tc.ID, tc.Fn)
		}
	}
}
