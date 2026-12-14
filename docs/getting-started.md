# Getting started

Install `laravel-go-validation`, run standalone checks from the core package, and attach typed rules to a Laravel for Go form.

## Prerequisites

- Go 1.27 or newer
- Laravel for Go (`go.laravel.com`) v0.3.0 when using the `laravelvalidation` adapter

## Install

```sh
go get github.com/bowerbird-si/laravel-go-validation
```

## Validate values in plain Go

Import the root package directly when you do not need HTTP form binding. Every rule has both a boolean helper (`IsIBAN`, `IsISBN`) and an immutable `Checker` constructor (`SemVer()`, `HexadecimalColor(6)`):

```go
package validation_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-validation"
)

func Example() {
	fmt.Println(validation.IsIBAN("BE54 0000 0000 0000"))
	fmt.Println(validation.IsISBN("978-0-000000-00-2"))
	fmt.Println(validation.SemVer().IsValid("1.2.3-rc.1"))
	fmt.Println(validation.HexadecimalColor(6).IsValid("#336699"))
	// Output:
	// true
	// true
	// true
	// true
}
```

## Validate a Laravel for Go form

Import `laravelvalidation` alongside `go.laravel.com/validation` and `go.laravel.com/validation/rule`. Attach rules to struct fields with `rule.Field`:

```go
form := struct {
	Version string `json:"version"`
}{Version: "1.2"}

errs, err := validation.Validate(context.Background(), &form,
	rule.Field(&form.Version, rule.Required,
		laravelvalidation.SemVer().Message("Enter a semantic version for :attribute.")),
)
```

When validation fails, `errs.Messages("version")` returns `["Enter a semantic version for version."]`.

## Next

- [Rules reference](rules.md) for all 42 rules and their options
- [Laravel integration](laravel.md) for HTTP middleware, bundled locales, and cross-field postal codes
- [Cookbook](cookbook.md) for end-to-end checkout and catalog form recipes
