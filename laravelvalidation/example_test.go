package laravelvalidation_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-validation/laravelvalidation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func ExampleSemVer() {
	form := struct {
		Version string `json:"version"`
	}{Version: "1.2"}
	errs, err := validation.Validate(context.Background(), &form,
		rule.Field(&form.Version, rule.Required,
			laravelvalidation.SemVer().Message("Enter a semantic version for :attribute.")),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(errs.Messages("version"))
	// Output:
	// [Enter a semantic version for version.]
}

func ExampleWithContext() {
	ctx := laravelvalidation.WithContext(context.Background(), laravelvalidation.WithLocale("de"))
	form := struct {
		BIC string `json:"bic"`
	}{BIC: "invalid"}
	errs, err := validation.Validate(ctx, &form, rule.Field(&form.BIC, laravelvalidation.BIC()))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(errs.Messages("bic"))
	// Output:
	// [Der Wert bic muss einen gültigen Business Identifier Code (BIC) enthalten.]
}

func ExampleByName() {
	check, err := laravelvalidation.ByName("ean", "8")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(check.Name())
	fmt.Println(check.Validate(context.Background(), validation.Field{Value: "10000007"}))
	// Output:
	// ean
	// <nil>
}
