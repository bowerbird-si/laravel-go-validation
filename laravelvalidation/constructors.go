// Ported from intervention/validation v4.7.0 (MIT).

package laravelvalidation

import (
	core "github.com/bowerbird-si/laravel-go-validation"
	"go.laravel.com/validation"
)

// AustrianInsuranceNumber constructs a rule for values such as "1002112000".
// PHP equivalent: Intervention\Validation\Rules\AustrianInsuranceNumber.
func AustrianInsuranceNumber() Rule { return Wrap(core.AustrianInsuranceNumber()) }

// Base64 constructs a rule for values such as "c2FtcGxl".
// PHP equivalent: Intervention\Validation\Rules\Base64.
func Base64() Rule { return Wrap(core.Base64()) }

// BIC constructs a rule for values such as "ZZZZ ZZ 00".
// PHP equivalent: Intervention\Validation\Rules\Bic.
func BIC() Rule { return Wrap(core.BIC()) }

// CamelCase constructs a rule for values such as "sampleValue".
// PHP equivalent: Intervention\Validation\Rules\Camelcase.
func CamelCase() Rule { return Wrap(core.CamelCase()) }

// CIDR constructs a rule for values such as "192.0.2.0/24".
// PHP equivalent: Intervention\Validation\Rules\Cidr.
func CIDR() Rule { return Wrap(core.CIDR()) }

// CountryCode constructs a strict alpha-2 rule. PHP equivalent: Intervention\Validation\Rules\CountryCode.
// For example, use it for a field containing "BE".
func CountryCode() Rule { return Wrap(core.CountryCode()) }

// NewCountryCode constructs a configurable country code rule.
// PHP equivalent: Intervention\Validation\Rules\CountryCode.
// For example, NewCountryCode(core.WithCountryCodeFormat(core.CountryCodeAlpha3)) accepts "BEL".
func NewCountryCode(opts ...core.CountryCodeOption) (Rule, error) {
	checker, err := core.NewCountryCode(opts...)
	return Wrap(checker), err
}

// CreditCard constructs a rule for values such as "4111111111111111".
// PHP equivalent: Intervention\Validation\Rules\Creditcard.
func CreditCard() Rule { return Wrap(core.CreditCard()) }

// CurrencyCode constructs a strict alphabetic rule. PHP equivalent: Intervention\Validation\Rules\CurrencyCode.
// For example, use it for a field containing "EUR".
func CurrencyCode() Rule { return Wrap(core.CurrencyCode()) }

// NewCurrencyCode constructs a configurable currency code rule.
// PHP equivalent: Intervention\Validation\Rules\CurrencyCode.
// For example, NewCurrencyCode(core.WithCurrencyCodeFormat(core.CurrencyCodeNumeric)) accepts "978".
func NewCurrencyCode(opts ...core.CurrencyCodeOption) (Rule, error) {
	checker, err := core.NewCurrencyCode(opts...)
	return Wrap(checker), err
}

// DataURI constructs a rule for values such as "data:,sample".
// PHP equivalent: Intervention\Validation\Rules\DataUri.
func DataURI() Rule { return Wrap(core.DataURI()) }

// DataURIMediaTypes constructs a data URI rule with an explicit media-type allowlist.
// PHP equivalent: Intervention\Validation\Rules\DataUri::__construct($media_types).
// For example, DataURIMediaTypes("text/plain") accepts "data:text/plain,sample".
func DataURIMediaTypes(mediaTypes ...string) Rule { return Wrap(core.DataURIMediaTypes(mediaTypes...)) }

// DomainName constructs a rule for values such as "example.com".
// PHP equivalent: Intervention\Validation\Rules\Domainname.
func DomainName() Rule { return Wrap(core.DomainName()) }

// EAN constructs a rule using the given lengths, or the PHP defaults (8, 13).
// PHP equivalent: Intervention\Validation\Rules\Ean.
// For example, EAN(8) restricts validation to length 8.
func EAN(lengths ...int) Rule { return Wrap(core.EAN(lengths...)) }

// EANWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Ean::__construct($lengths).
// For example, EANWithLengths([]int{8}) requires length 8.
func EANWithLengths(lengths []int) Rule { return Wrap(core.EANWithLengths(lengths)) }

// GRid constructs a rule for values such as "A1-00000-0000000000-X".
// PHP equivalent: Intervention\Validation\Rules\Grid.
func GRid() Rule { return Wrap(core.GRid()) }

// GTIN constructs a rule using the given lengths, or the PHP defaults (8, 12, 13, 14).
// PHP equivalent: Intervention\Validation\Rules\Gtin.
// For example, GTIN(14) restricts validation to length 14.
func GTIN(lengths ...int) Rule { return Wrap(core.GTIN(lengths...)) }

// GTINWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Gtin::__construct($lengths).
// For example, GTINWithLengths([]int{14}) requires length 14.
func GTINWithLengths(lengths []int) Rule { return Wrap(core.GTINWithLengths(lengths)) }

// HexadecimalColor constructs a rule using the given lengths, or the PHP defaults (3, 4, 6, 8).
// PHP equivalent: Intervention\Validation\Rules\Hexadecimalcolor.
// For example, HexadecimalColor(6) restricts validation to length 6.
func HexadecimalColor(lengths ...int) Rule { return Wrap(core.HexadecimalColor(lengths...)) }

// HexadecimalColorWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Hexadecimalcolor::__construct($lengths).
// For example, HexadecimalColorWithLengths([]int{6}) requires length 6.
func HexadecimalColorWithLengths(lengths []int) Rule {
	return Wrap(core.HexadecimalColorWithLengths(lengths))
}

// HSLColor constructs a rule for values such as "hsl(360, 100%, 50%)".
// PHP equivalent: Intervention\Validation\Rules\Hslcolor.
func HSLColor() Rule { return Wrap(core.HSLColor()) }

// HSVColor constructs a rule for values such as "hsb(360, 100%, 50%)".
// PHP equivalent: Intervention\Validation\Rules\Hsvcolor.
func HSVColor() Rule { return Wrap(core.HSVColor()) }

// HTMLClean constructs a rule requiring text to survive PHP's strip_tags unchanged.
// PHP equivalent: Intervention\Validation\Rules\Htmlclean.
// For example, use it for plain text such as "one < two".
func HTMLClean() Rule { return Wrap(core.HTMLClean()) }

// IBAN constructs a rule for values such as "BE54 0000 0000 0000".
// PHP equivalent: Intervention\Validation\Rules\Iban.
// It also accepts non-zero iban.IBAN values and pointers to them.
func IBAN() Rule { return Wrap(core.IBAN()) }

// IMEI constructs a rule for values such as "000000000000000".
// PHP equivalent: Intervention\Validation\Rules\Imei.
func IMEI() Rule { return Wrap(core.IMEI()) }

// ISBN constructs a rule using the given lengths, or the PHP defaults (10, 13).
// PHP equivalent: Intervention\Validation\Rules\Isbn.
// For example, ISBN(13) restricts validation to length 13.
func ISBN(lengths ...int) Rule { return Wrap(core.ISBN(lengths...)) }

// ISBNWithLengths constructs a rule using exactly lengths, including an empty list.
// PHP equivalent: Intervention\Validation\Rules\Isbn::__construct($lengths).
// For example, ISBNWithLengths([]int{13}) requires length 13.
func ISBNWithLengths(lengths []int) Rule { return Wrap(core.ISBNWithLengths(lengths)) }

// ISIN constructs a rule for values such as "A9".
// PHP equivalent: Intervention\Validation\Rules\Isin.
func ISIN() Rule { return Wrap(core.ISIN()) }

// ISRC constructs a rule for values such as "ZZ-000-00-00000".
// PHP equivalent: Intervention\Validation\Rules\Isrc.
func ISRC() Rule { return Wrap(core.ISRC()) }

// ISSN constructs a rule for values such as "0000-0000".
// PHP equivalent: Intervention\Validation\Rules\Issn.
func ISSN() Rule { return Wrap(core.ISSN()) }

// JWT constructs a rule for values such as "aaa.bbb.ccc".
// PHP equivalent: Intervention\Validation\Rules\Jwt.
func JWT() Rule { return Wrap(core.JWT()) }

// KebabCase constructs a rule for values such as "sample-value".
// PHP equivalent: Intervention\Validation\Rules\Kebabcase.
func KebabCase() Rule { return Wrap(core.KebabCase()) }

// LanguageCode constructs a rule for two-letter language codes.
// PHP equivalent: Intervention\Validation\Rules\LanguageCode.
// For example, use it for a language field containing "en".
func LanguageCode(opts ...core.LanguageCodeOption) Rule { return Wrap(core.LanguageCode(opts...)) }

// LanguageTag constructs a language tag rule. By default it accepts a
// lowercase language and an optional uppercase region separated by a hyphen.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag.
// For example, use it for a locale field containing "en-US".
func LanguageTag(opts ...core.LanguageTagOption) Rule { return Wrap(core.LanguageTag(opts...)) }

// Latitude constructs a rule for values such as "90.0".
// PHP equivalent: Intervention\Validation\Rules\Latitude.
func Latitude() Rule { return Wrap(core.Latitude()) }

// LatLng constructs a rule for values such as "0, 0".
// PHP equivalent: Intervention\Validation\Rules\LatLng.
func LatLng() Rule { return Wrap(core.LatLng()) }

// Longitude constructs a rule for values such as "180.0".
// PHP equivalent: Intervention\Validation\Rules\Longitude.
func Longitude() Rule { return Wrap(core.Longitude()) }

// Lowercase constructs a rule for values such as "sample".
// PHP equivalent: Intervention\Validation\Rules\Lowercase.
func Lowercase() Rule { return Wrap(core.Lowercase()) }

// Luhn constructs a rule for values such as "18".
// PHP equivalent: Intervention\Validation\Rules\Luhn.
func Luhn() Rule { return Wrap(core.Luhn()) }

// MimeType constructs a rule for values such as "text/plain".
// PHP equivalent: Intervention\Validation\Rules\MimeType.
func MimeType() Rule { return Wrap(core.MimeType()) }

// PostalCode constructs a rule accepting the formats of the given countries.
// PHP equivalent: Intervention\Validation\Rules\Postalcode::countrycode().
// For example, PostalCode("BE", "US") allows four- or five-digit values.
func PostalCode(countryCodes ...string) Rule { return Wrap(core.PostalCode(countryCodes...)) }

// PostalCodeReference checks a postal code against a sibling country code.
// PHP equivalent: Intervention\Validation\Rules\Postalcode::reference($reference).
// For example, PostalCodeReference("country") reads country relative to the
// struct whose Rules method declares the postal code rule.
func PostalCodeReference(fieldPath string) Rule {
	return Rule{name: "postalcode", check: func(field validation.Field) bool {
		value, ok := fieldText(field.Value)
		if !ok {
			return false
		}
		other := field.Other(fieldPath)
		country, ok := fieldText(other.Value)
		return other.Present && ok && core.IsPostalCode(value, country)
	}}
}

// SemVer constructs a rule for values such as "1.2.3".
// PHP equivalent: Intervention\Validation\Rules\Semver.
func SemVer() Rule { return Wrap(core.SemVer()) }

// Slug constructs a rule for values such as "sample-42".
// PHP equivalent: Intervention\Validation\Rules\Slug.
func Slug() Rule { return Wrap(core.Slug()) }

// SnakeCase constructs a rule for values such as "sample_value".
// PHP equivalent: Intervention\Validation\Rules\Snakecase.
func SnakeCase() Rule { return Wrap(core.SnakeCase()) }

// TitleCase constructs a rule for values such as "Sample Value".
// PHP equivalent: Intervention\Validation\Rules\Titlecase.
func TitleCase() Rule { return Wrap(core.TitleCase()) }

// ULID constructs a rule for values such as "00000000000000000000000000".
// PHP equivalent: Intervention\Validation\Rules\Ulid.
func ULID() Rule { return Wrap(core.ULID()) }

// Uppercase constructs a rule for values such as "SAMPLE".
// PHP equivalent: Intervention\Validation\Rules\Uppercase.
func Uppercase() Rule { return Wrap(core.Uppercase()) }

// Username constructs a rule for values such as "example_user".
// PHP equivalent: Intervention\Validation\Rules\Username.
func Username() Rule { return Wrap(core.Username()) }

// VIN constructs a VIN rule. PHP equivalent: Intervention\Validation\Rules\Vin.
// For example, VIN(core.WithVINCheckDigit(true)) requires a valid check digit.
func VIN(opts ...core.VINOption) Rule { return Wrap(core.VIN(opts...)) }
