// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"regexp"
	"slices"
	"strings"
)

var (
	gridPattern = regexp.MustCompile(`^(?:GRID:)?(A1-?[A-Z0-9]{5}-?[A-Z0-9]{10}-?[A-Z0-9])$`)
	isrcPattern = regexp.MustCompile(`^[A-Za-z]{2}[A-Za-z0-9]{3}\d{7}$`)
	issnPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{3}[0-9xX]$`)
	ulidPattern = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Za-hjkmnp-tv-z]{26}$`)
	vinPattern  = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)
)

func isIMEI(value string) bool {
	return len(value) == 15 && IsLuhn(value)
}

func isGRid(value string) bool {
	if len(value) < 18 || len(value) > 26 || !isASCII(value) {
		return false
	}
	parts := gridPattern.FindStringSubmatch(strings.ToUpper(value))
	if parts == nil {
		return false
	}
	digits := strings.ReplaceAll(parts[1], "-", "")
	product := 36
	for i := range len(digits) - 1 {
		sum := (product + base36Digit(digits[i])) % 36
		if sum == 0 {
			sum = 36
		}
		product = (sum * 2) % 37
	}
	return 37-product == base36Digit(digits[len(digits)-1])
}

func base36Digit(c byte) int {
	if isDigit(c) {
		return int(c - '0')
	}
	return int(c-'A') + 10
}

func isISRC(value string) bool {
	var buf [12]byte
	v, ok := collectBytes(buf[:], value, func(c byte) bool {
		return isDigit(c) || isUpperASCII(upperASCII(c))
	})
	return ok && isrcPattern.Match(v)
}

func isISSN(value string) bool {
	if !issnPattern.MatchString(value) {
		return false
	}
	sum := 0
	weight := 8
	for i := range len(value) - 1 {
		if value[i] != '-' {
			sum += decimalDigit(value[i]) * weight
			weight--
		}
	}
	return (11-sum%11)%11 == isbnDigit(value[len(value)-1])
}

func isULID(value string) bool {
	// PHP converts the first character to an integer, treating letters as zero.
	return ulidPattern.MatchString(value) && value[0] != '8' && value[0] != '9'
}

type vinOptions struct{ checkDigit bool }

// VINOption configures a VIN rule. PHP equivalent: Intervention\Validation\Rules\Vin::$checkDigit.
// For example, VIN(WithVINCheckDigit(true)) enables checksum validation.
type VINOption func(*vinOptions)

// WithVINCheckDigit controls the optional North American checksum.
// PHP equivalent: Intervention\Validation\Rules\Vin::__construct($checkDigit).
// For example, WithVINCheckDigit(true) requires a valid ninth character.
func WithVINCheckDigit(enabled bool) VINOption {
	return func(options *vinOptions) { options.checkDigit = enabled }
}

// VIN constructs a VIN rule. PHP equivalent: Intervention\Validation\Rules\Vin.
// For example, VIN().IsValid("00000000000000000") returns true.
func VIN(opts ...VINOption) Checker {
	options := vinOptions{}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	checkDigit := options.checkDigit
	return Checker{"vin", func(value string) bool { return validateVIN(value, checkDigit) }}
}

// IsVIN reports whether value satisfies VIN. PHP equivalent: Intervention\Validation\Rules\Vin::isValid().
// For example, IsVIN("00000000000000000", WithVINCheckDigit(true)) returns true.
func IsVIN(value string, opts ...VINOption) bool { return VIN(opts...).IsValid(value) }

func validateVIN(value string, checkDigit bool) bool {
	if !vinPattern.MatchString(value) {
		return false
	}
	if !checkDigit {
		return true
	}

	const letterValues = "12345678012345070923456789"
	weights := [...]int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i, weight := range weights {
		c := value[i]
		if isUpperASCII(c) {
			c = letterValues[c-'A']
		}
		sum += decimalDigit(c) * weight
	}
	return value[8] == "0123456789X"[sum%11]
}

func eanChecksum(value string) bool {
	sum := 0
	weight := 3
	for i := len(value) - 2; i >= 0; i-- {
		sum = (sum + decimalDigit(value[i])*weight) % 10
		weight = 4 - weight
	}
	return (10-sum)%10 == decimalDigit(value[len(value)-1])
}

func validateEAN(value string, lengths []int) bool {
	return slices.Contains(lengths, len(value)) && isDigits(value) && eanChecksum(value)
}

func validateGTIN(value string, lengths []int) bool {
	if !slices.Contains(lengths, len(value)) || !isDigits(value) {
		return false
	}
	switch len(value) {
	case 8, 13:
		return eanChecksum(value)
	case 12:
		return eanChecksum("0" + value)
	case 14:
		return eanChecksum(value[1:])
	default:
		return false
	}
}

func isbnDigit(c byte) int {
	if c == 'x' || c == 'X' {
		return 10
	}
	return decimalDigit(c)
}

func validateISBN(value string, lengths []int) bool {
	var buf [13]byte
	v, ok := collectBytes(buf[:], value, func(c byte) bool { return isDigit(c) || c == 'x' || c == 'X' })
	if !ok || !slices.Contains(lengths, len(v)) {
		return false
	}
	switch len(v) {
	case 10:
		sum := 0
		for i, c := range v {
			sum += isbnDigit(c) * (10 - i)
		}
		return sum%11 == 0
	case 13:
		return (strings.HasPrefix(string(v), "978") || strings.HasPrefix(string(v), "979")) && eanChecksum(string(v))
	default:
		return false
	}
}

// GRid constructs a rule for values such as "A1-00000-0000000000-X".
// PHP equivalent: Intervention\Validation\Rules\Grid.
func GRid() Checker { return Checker{"grid", IsGRid} }

// IsGRid reports whether value satisfies GRid.
// PHP equivalent: Intervention\Validation\Rules\Grid::isValid().
// For example, IsGRid("A1-00000-0000000000-?") returns false.
func IsGRid(value string) bool { return isGRid(value) }

// IMEI constructs a rule for values such as "000000000000000".
// PHP equivalent: Intervention\Validation\Rules\Imei.
func IMEI() Checker { return Checker{"imei", IsIMEI} }

// IsIMEI reports whether value satisfies IMEI.
// PHP equivalent: Intervention\Validation\Rules\Imei::isValid().
// For example, IsIMEI("123") returns false.
func IsIMEI(value string) bool { return isIMEI(value) }

// ISRC constructs a rule for values such as "ZZ-000-00-00000".
// PHP equivalent: Intervention\Validation\Rules\Isrc.
func ISRC() Checker { return Checker{"isrc", IsISRC} }

// IsISRC reports whether value satisfies ISRC.
// PHP equivalent: Intervention\Validation\Rules\Isrc::isValid().
// For example, IsISRC("invalid") returns false.
func IsISRC(value string) bool { return isISRC(value) }

// ISSN constructs a rule for values such as "0000-0000".
// PHP equivalent: Intervention\Validation\Rules\Issn.
func ISSN() Checker { return Checker{"issn", IsISSN} }

// IsISSN reports whether value satisfies ISSN.
// PHP equivalent: Intervention\Validation\Rules\Issn::isValid().
// For example, IsISSN("0000-0001") returns false.
func IsISSN(value string) bool { return isISSN(value) }

// ULID constructs a rule for values such as "00000000000000000000000000".
// PHP equivalent: Intervention\Validation\Rules\Ulid.
func ULID() Checker { return Checker{"ulid", IsULID} }

// IsULID reports whether value satisfies ULID.
// PHP equivalent: Intervention\Validation\Rules\Ulid::isValid().
// For example, IsULID("80000000000000000000000000") returns false.
func IsULID(value string) bool { return isULID(value) }
