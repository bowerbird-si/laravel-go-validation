// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"regexp"
	"strings"

	"github.com/bowerbird-si/laravel-go-iban"
)

var (
	bicPattern         = regexp.MustCompile(`^[A-Za-z]{4} ?[A-Za-z]{2} ?[A-Za-z0-9]{2} ?([A-Za-z0-9]{3})?$`)
	partialIBANLengths = map[string]int{
		"AO": 25, "BF": 28, "BJ": 28, "CF": 27, "CG": 27, "CI": 28, "CM": 27,
		"CV": 25, "DZ": 26, "GA": 27, "GQ": 27, "GW": 25, "IR": 26, "KM": 27,
		"MA": 28, "MG": 27, "ML": 28, "MZ": 25, "NE": 28, "SN": 28, "TD": 27, "TG": 28,
	}
)

func isIBAN(value string) bool {
	var buf [34]byte
	v, ok := collectBytes(buf[:], value, func(c byte) bool { return c != ' ' })
	if !ok || len(v) < 4 {
		return false
	}
	for i, c := range v {
		c = upperASCII(c)
		if !isUpperASCII(c) && !isDigit(c) {
			return false
		}
		v[i] = c
	}

	prefix := string(v[:2])
	country, found := iban.LookupCountry(prefix)
	length := partialIBANLengths[prefix]
	if found {
		length = country.IBANLength()
	}
	if len(v) != length {
		return false
	}
	rearranged := string(v[4:]) + string(v[:4])
	return iban.IsMod97One(iban.ChecksumStringReplace(rearranged))
}

func isLuhn(value string) bool {
	sum := 0
	double := false
	for i := len(value) - 1; i >= 0; i-- {
		if !isDigit(value[i]) {
			return false
		}
		sum = (sum + luhnDigit(int(value[i]-'0'), double)) % 10
		double = !double
	}
	return sum == 0
}

func luhnDigit(digit int, double bool) int {
	if !double {
		return digit
	}
	if digit > 4 {
		return digit*2 - 9
	}
	return digit * 2
}

func isCreditCard(value string) bool {
	return len(value) >= 13 && len(value) <= 19 && IsLuhn(value)
}

func isISIN(value string) bool {
	if value == "" || !isDigit(value[len(value)-1]) {
		return false
	}
	// Luhn consumes the expanded digits from right to left. Expand each
	// uppercase letter to its two decimal digits in that same order.
	sum := int(value[len(value)-1] - '0')
	double := true
	for i := len(value) - 2; i >= 0; i-- {
		c := value[i]
		switch {
		case isDigit(c):
			sum = (sum + luhnDigit(int(c-'0'), double)) % 10
			double = !double
		case isUpperASCII(c):
			n := int(c-'A') + 10
			sum = (sum + luhnDigit(n%10, double) + luhnDigit(n/10, !double)) % 10
		default:
			return false
		}
	}
	return sum == 0
}

func isAustrianInsuranceNumber(value string) bool {
	var buf [10]byte
	v, ok := collectBytes(buf[:], value, func(c byte) bool { return c != ' ' })
	if !ok || len(v) != len(buf) || !isDigits(string(v)) || v[0] == '0' {
		return false
	}
	day := 10*decimalDigit(v[4]) + decimalDigit(v[5])
	month := 10*decimalDigit(v[6]) + decimalDigit(v[7])
	if day < 1 || day > 31 || month < 1 || month > 20 {
		return false
	}

	weights := [...]int{3, 7, 9, 0, 5, 8, 4, 2, 1, 6}
	sum := 0
	for i, weight := range weights {
		sum += weight * decimalDigit(v[i])
	}
	return sum%11 == decimalDigit(v[3])
}

// AustrianInsuranceNumber constructs a rule for values such as "1002112000".
// PHP equivalent: Intervention\Validation\Rules\AustrianInsuranceNumber.
func AustrianInsuranceNumber() Checker {
	return Checker{"austrianinsurancenumber", IsAustrianInsuranceNumber}
}

// IsAustrianInsuranceNumber reports whether value satisfies AustrianInsuranceNumber.
// PHP equivalent: Intervention\Validation\Rules\AustrianInsuranceNumber::isValid().
// For example, IsAustrianInsuranceNumber("0000000000") returns false.
func IsAustrianInsuranceNumber(value string) bool { return isAustrianInsuranceNumber(value) }

// BIC constructs a rule for values such as "ZZZZ ZZ 00".
// PHP equivalent: Intervention\Validation\Rules\Bic.
func BIC() Checker { return regexChecker("bic", bicPattern) }

// IsBIC reports whether value satisfies BIC.
// PHP equivalent: Intervention\Validation\Rules\Bic::isValid().
// For example, IsBIC("12345678") returns false.
func IsBIC(value string) bool { return bicPattern.MatchString(value) }

// CreditCard constructs a rule for values such as "4111111111111111".
// PHP equivalent: Intervention\Validation\Rules\Creditcard.
func CreditCard() Checker { return Checker{"creditcard", IsCreditCard} }

// IsCreditCard reports whether value satisfies CreditCard.
// PHP equivalent: Intervention\Validation\Rules\Creditcard::isValid().
// For example, IsCreditCard("1234") returns false.
func IsCreditCard(value string) bool { return isCreditCard(value) }

// IBAN constructs a rule for values such as "BE54 0000 0000 0000".
// PHP equivalent: Intervention\Validation\Rules\Iban.
func IBAN() Checker { return Checker{"iban", IsIBAN} }

// IsIBAN reports whether value satisfies IBAN.
// PHP equivalent: Intervention\Validation\Rules\Iban::isValid().
// For example, IsIBAN("ZZ00 0000") returns false.
func IsIBAN(value string) bool { return isIBAN(value) }

// ISIN constructs a rule for values such as "A8".
// PHP equivalent: Intervention\Validation\Rules\Isin.
func ISIN() Checker { return Checker{"isin", IsISIN} }

// IsISIN reports whether value satisfies ISIN.
// PHP equivalent: Intervention\Validation\Rules\Isin::isValid().
// For example, IsISIN("AA") returns false.
func IsISIN(value string) bool { return isISIN(value) }

// NormalizeISIN replaces uppercase ASCII letters in all positions except the
// last byte with their two-digit numeric values (A=10 .. Z=35).
// PHP equivalent: Intervention\Validation\Rules\Isin::normalize().
// For example, NormalizeISIN("US0000000002") returns "30280000000002".
func NormalizeISIN(value string) string {
	if len(value) <= 1 {
		return value
	}
	var out strings.Builder
	out.Grow(len(value) + 4)
	for i := range len(value) - 1 {
		c := value[i]
		if isUpperASCII(c) {
			n := int(c-'A') + 10
			out.WriteByte(byte('0' + n/10))
			out.WriteByte(byte('0' + n%10))
		} else {
			out.WriteByte(c)
		}
	}
	out.WriteByte(value[len(value)-1])
	return out.String()
}

// Luhn constructs a rule for values such as "18".
// PHP equivalent: Intervention\Validation\Rules\Luhn.
func Luhn() Checker { return Checker{"luhn", IsLuhn} }

// IsLuhn reports whether value satisfies Luhn.
// PHP equivalent: Intervention\Validation\Rules\Luhn::isValid().
// For example, IsLuhn("abc") returns false.
func IsLuhn(value string) bool { return isLuhn(value) }
