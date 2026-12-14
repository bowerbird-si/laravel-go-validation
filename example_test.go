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
