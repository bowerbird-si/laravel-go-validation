package laravelvalidation_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	core "github.com/bowerbird-si/laravel-go-validation"
	"github.com/bowerbird-si/laravel-go-validation/laravelvalidation"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type releaseForm struct {
	Version string   `json:"version"`
	Codes   []string `json:"codes"`
}

// Rules implements Laravel for Go's form rule convention.
func (f *releaseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, laravelvalidation.SemVer()),
		rule.Field(&f.Codes, rule.Each(laravelvalidation.EAN(8)).Label("product code :position")),
	)
}

func TestPackageHTTPValidation(t *testing.T) {
	messages := map[string]string{"EAN": "Check :attribute."}
	pkg := laravelvalidation.New(laravelvalidation.WithLocale("de"), laravelvalidation.WithMessages(messages))
	messages["EAN"] = "Mutated template."
	app := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/releases", validateRelease)
				route.Post("/previews", func(r *web.Request) *web.Response {
					ctx := laravelvalidation.WithContext(r.Context(), laravelvalidation.WithLocale("fr"))
					return validateRelease(r.WithContext(ctx))
				})
			},
		},
	})

	app.PostJSON("/api/releases", releaseForm{Version: "1.2.3", Codes: []string{"10000007"}}).
		AssertOK().AssertJSONPath("version", "1.2.3")

	invalid := releaseForm{Version: "submitted-version", Codes: []string{"10000007", "10000008"}}
	for _, tc := range []struct{ path, locale string }{
		{"/api/releases", "de"},
		{"/api/previews", "fr"},
	} {
		res := app.PostJSON(tc.path, invalid)
		res.AssertStatus(http.StatusUnprocessableEntity).
			AssertJSONPath("errors", map[string][]string{
				"version": {strings.ReplaceAll(core.Message("semver", tc.locale), ":attribute", "version")},
				"codes.1": {"Check product code 2."},
			})
		for _, submitted := range []string{invalid.Version, invalid.Codes[1]} {
			if strings.Contains(string(res.Body), submitted) {
				t.Errorf("validation response contains submitted value %q", submitted)
			}
		}
	}
}

func validateRelease(r *web.Request) *web.Response {
	form, err := r.Validate[releaseForm]()
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(form)
}

func TestWithContext(t *testing.T) {
	messages := map[string]string{"EAN": "Verify :attribute."}
	opt := laravelvalidation.WithMessages(messages)
	delete(messages, "EAN")

	form := releaseForm{Version: "1.2", Codes: []string{"10000008"}}
	ctx := laravelvalidation.WithContext(t.Context(), opt, laravelvalidation.WithLocale("de"))
	errs, err := validation.Validate(ctx, &form)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Der Wert version ist keine Versionsnummer im Sinne der Semantic Versioning Spezifikation."}; !slices.Equal(errs.Messages("version"), want) {
		t.Errorf("version errors = %v, want %v", errs.Messages("version"), want)
	}
	if want := []string{"Verify product code 1."}; !slices.Equal(errs.Messages("codes.0"), want) {
		t.Errorf("product code errors = %v, want %v", errs.Messages("codes.0"), want)
	}
}
