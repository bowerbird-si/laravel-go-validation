// Ported from intervention/validation v4.7.0 (MIT).

package validation

import "slices"

// EAN constructs a rule using the given lengths, or the PHP defaults (8, 13).
// PHP equivalent: Intervention\Validation\Rules\Ean.
// For example, EAN(8) restricts validation to length 8.
func EAN(lengths ...int) Checker {
	if len(lengths) == 0 {
		lengths = []int{8, 13}
	}
	return EANWithLengths(lengths)
}

// EANWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Ean::__construct($lengths).
// For example, EANWithLengths([]int{8}) requires length 8.
func EANWithLengths(lengths []int) Checker {
	allowed := slices.Clone(lengths)
	return Checker{"ean", func(value string) bool { return validateEAN(value, allowed) }}
}

// IsEAN reports whether value satisfies EAN.
// PHP equivalent: Intervention\Validation\Rules\Ean::isValid().
// For example, IsEAN("?", 8) returns false.
func IsEAN(value string, lengths ...int) bool {
	if len(lengths) == 0 {
		lengths = []int{8, 13}
	}
	return validateEAN(value, lengths)
}

// GTIN constructs a rule using the given lengths, or the PHP defaults (8, 12, 13, 14).
// PHP equivalent: Intervention\Validation\Rules\Gtin.
// For example, GTIN(14) restricts validation to length 14.
func GTIN(lengths ...int) Checker {
	if len(lengths) == 0 {
		lengths = []int{8, 12, 13, 14}
	}
	return GTINWithLengths(lengths)
}

// GTINWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Gtin::__construct($lengths).
// For example, GTINWithLengths([]int{14}) requires length 14.
func GTINWithLengths(lengths []int) Checker {
	allowed := slices.Clone(lengths)
	return Checker{"gtin", func(value string) bool { return validateGTIN(value, allowed) }}
}

// IsGTIN reports whether value satisfies GTIN.
// PHP equivalent: Intervention\Validation\Rules\Gtin::isValid().
// For example, IsGTIN("?", 14) returns false.
func IsGTIN(value string, lengths ...int) bool {
	if len(lengths) == 0 {
		lengths = []int{8, 12, 13, 14}
	}
	return validateGTIN(value, lengths)
}

// ISBN constructs a rule using the given lengths, or the PHP defaults (10, 13).
// PHP equivalent: Intervention\Validation\Rules\Isbn.
// For example, ISBN(13) restricts validation to length 13.
func ISBN(lengths ...int) Checker {
	if len(lengths) == 0 {
		lengths = []int{10, 13}
	}
	return ISBNWithLengths(lengths)
}

// ISBNWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Isbn::__construct($lengths).
// For example, ISBNWithLengths([]int{13}) requires length 13.
func ISBNWithLengths(lengths []int) Checker {
	allowed := slices.Clone(lengths)
	return Checker{"isbn", func(value string) bool { return validateISBN(value, allowed) }}
}

// IsISBN reports whether value satisfies ISBN.
// PHP equivalent: Intervention\Validation\Rules\Isbn::isValid().
// For example, IsISBN("?", 13) returns false.
func IsISBN(value string, lengths ...int) bool {
	if len(lengths) == 0 {
		lengths = []int{10, 13}
	}
	return validateISBN(value, lengths)
}

// HexadecimalColor constructs a rule using the given lengths, or the PHP defaults (3, 4, 6, 8).
// PHP equivalent: Intervention\Validation\Rules\Hexadecimalcolor.
// For example, HexadecimalColor(6) restricts validation to length 6.
func HexadecimalColor(lengths ...int) Checker {
	if len(lengths) == 0 {
		lengths = []int{3, 4, 6, 8}
	}
	return HexadecimalColorWithLengths(lengths)
}

// HexadecimalColorWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Hexadecimalcolor::__construct($lengths).
// For example, HexadecimalColorWithLengths([]int{6}) requires length 6.
func HexadecimalColorWithLengths(lengths []int) Checker {
	allowed := slices.Clone(lengths)
	return Checker{"hexadecimalcolor", func(value string) bool { return validateHexadecimalColor(value, allowed) }}
}

// IsHexadecimalColor reports whether value satisfies HexadecimalColor.
// PHP equivalent: Intervention\Validation\Rules\Hexadecimalcolor::isValid().
// For example, IsHexadecimalColor("?", 6) returns false.
func IsHexadecimalColor(value string, lengths ...int) bool {
	if len(lengths) == 0 {
		lengths = []int{3, 4, 6, 8}
	}
	return validateHexadecimalColor(value, lengths)
}
