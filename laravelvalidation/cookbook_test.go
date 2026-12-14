package laravelvalidation_test

import (
	"net/http"
	"testing"

	"github.com/bowerbird-si/laravel-go-validation/laravelvalidation"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type checkoutForm struct {
	IBAN       string `json:"iban"`
	BIC        string `json:"bic"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code"`
}

// Rules implements Laravel for Go's form rule convention.
func (f *checkoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IBAN, rule.Required, laravelvalidation.IBAN()),
		rule.Field(&f.BIC, rule.Required, laravelvalidation.BIC()),
		rule.Field(&f.Country, rule.Required, laravelvalidation.CountryCode()),
		rule.Field(&f.PostalCode, rule.Required, laravelvalidation.PostalCodeReference("country")),
	)
}

type publicationForm struct {
	ISBN    string `json:"isbn"`
	EAN     string `json:"ean"`
	ISSN    string `json:"issn"`
	Version string `json:"version"`
}

// Rules implements Laravel for Go's form rule convention.
func (f *publicationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ISBN, rule.Required, laravelvalidation.ISBN(13)),
		rule.Field(&f.EAN, rule.Required, laravelvalidation.EAN(13)),
		rule.Field(&f.ISSN, rule.Required, laravelvalidation.ISSN()),
		rule.Field(&f.Version, rule.Required, laravelvalidation.SemVer()),
	)
}

func TestCookbookCheckoutAndPublishing(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelvalidation.New(laravelvalidation.WithLocale("de"))},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/checkout", func(r *web.Request) *web.Response {
					if _, err := r.Validate[checkoutForm](); err != nil {
						return web.Fail(err)
					}
					return web.JSON(map[string]bool{"valid": true})
				})
				route.Post("/publications", func(r *web.Request) *web.Response {
					if _, err := r.Validate[publicationForm](); err != nil {
						return web.Fail(err)
					}
					return web.JSON(map[string]bool{"valid": true})
				})
			},
		},
	})

	checkout := checkoutForm{
		IBAN: "BE54000000000000", BIC: "ZZZZZZ00", Country: "BE", PostalCode: "0000",
	}
	app.PostJSON("/api/checkout", checkout).AssertOK().AssertJSONPath("valid", true)

	checkout.Country = "DE"
	app.PostJSON("/api/checkout", checkout).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.postal_code.0", "Der Wert postal code muss eine gültige Postleitzahl sein.")

	publication := publicationForm{
		ISBN: "9780000000002", EAN: "0000000000000", ISSN: "0000-0000", Version: "1.2.3",
	}
	app.PostJSON("/api/publications", publication).AssertOK().AssertJSONPath("valid", true)

	publication.Version = "1.2"
	app.PostJSON("/api/publications", publication).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.version.0", "Der Wert version ist keine Versionsnummer im Sinne der Semantic Versioning Spezifikation.")
}
