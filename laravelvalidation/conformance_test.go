package laravelvalidation_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	core "github.com/bowerbird-si/laravel-go-validation"
	"github.com/bowerbird-si/laravel-go-validation/laravelvalidation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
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
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return f.Cases
}

func TestConformancePostalCodeReference(t *testing.T) {
	cases := loadFixtureFile(t, "locale-and-postal.json")
	ran := 0
	for _, tc := range cases {
		if tc.Ability != "rule.postalcode.reference" {
			continue
		}
		var in struct {
			Value   string         `json:"value"`
			Options map[string]any `json:"options"`
			Data    map[string]any `json:"data"`
		}
		var out struct {
			Valid bool `json:"valid"`
		}
		if err := json.Unmarshal(tc.In, &in); err != nil {
			t.Fatalf("%s: unmarshal in: %v", tc.ID, err)
		}
		if err := json.Unmarshal(tc.Out, &out); err != nil {
			t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
		}
		refKey, _ := in.Options["reference"].(string)
		if refKey == "" {
			t.Fatalf("%s: missing reference option", tc.ID)
		}
		countryVal, hasCountry := in.Data[refKey]
		var countryPtr *string
		if hasCountry {
			if s, ok := countryVal.(string); ok {
				countryPtr = &s
			}
		}
		form := struct {
			Country    *string `json:"country"`
			PostalCode string  `json:"postal_code"`
		}{
			Country:    countryPtr,
			PostalCode: in.Value,
		}
		errs, err := validation.Validate(context.Background(), &form,
			rule.Field(&form.PostalCode, laravelvalidation.PostalCodeReference(refKey)),
		)
		if err != nil {
			t.Fatalf("%s: Validate error: %v", tc.ID, err)
		}
		got := errs == nil || len(errs.Messages("postal_code")) == 0
		if got != out.Valid {
			t.Errorf("%s (value=%q data=%v): got valid=%v, want %v", tc.ID, in.Value, in.Data, got, out.Valid)
		}
		ran++
	}
	if ran == 0 {
		t.Fatal("expected at least one rule.postalcode.reference fixture case")
	}
}

func TestConformanceProviderAndTranslationsAdapter(t *testing.T) {
	cases := loadFixtureFile(t, "provider-and-translations.json")
	for _, tc := range cases {
		switch tc.Fn {
		case "provider.shortnames":
			var out struct {
				Rules []string `json:"rules"`
			}
			if err := json.Unmarshal(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			if !slices.Equal(core.RuleNames(), out.Rules) {
				t.Errorf("%s: core.RuleNames() mismatch", tc.ID)
			}
			for _, name := range out.Rules {
				r, err := laravelvalidation.ByName(name)
				if err != nil || r.Name() != name {
					t.Errorf("%s: laravelvalidation.ByName(%q) = (%q, %v)", tc.ID, name, r.Name(), err)
				}
			}
		case "provider.unknown_rule":
			var in struct {
				Rule string `json:"rule"`
			}
			if err := json.Unmarshal(tc.In, &in); err != nil {
				t.Fatalf("%s: unmarshal in: %v", tc.ID, err)
			}
			_, err := laravelvalidation.ByName(in.Rule)
			if !errors.Is(err, core.ErrUnknownRule) {
				t.Errorf("%s: laravelvalidation.ByName(%q) err = %v, want ErrUnknownRule", tc.ID, in.Rule, err)
			}
		case "translations.catalog":
			var out struct {
				Locale   string            `json:"locale"`
				Messages map[string]string `json:"messages"`
			}
			if err := json.Unmarshal(tc.Out, &out); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			ctx := laravelvalidation.WithContext(context.Background(), laravelvalidation.WithLocale(out.Locale))
			// Verify adapter failure messages match the PHP catalog for representative rules in every locale.
			if want, ok := out.Messages["iban"]; ok {
				err := laravelvalidation.IBAN().Validate(ctx, validation.Field{Value: "invalid"})
				var failure *validation.Failure
				if !errors.As(err, &failure) || failure.Message != want {
					t.Errorf("%s [%s.iban]: got %v, want %q", tc.ID, out.Locale, err, want)
				}
			}
		}
	}
}
