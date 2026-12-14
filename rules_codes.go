// Ported from intervention/validation v4.7.0 (MIT).

package validation

import "strings"

// CountryCodeFormat selects how a country code is represented.
// PHP equivalent: Intervention\Validation\Rules\CountryCode::$format.
// For example, CountryCodeAlpha2 accepts "BE".
type CountryCodeFormat string

const (
	// CountryCodeAlpha2 accepts two-letter codes such as "BE". PHP equivalent: CountryCode::ALPHA2.
	CountryCodeAlpha2 CountryCodeFormat = "alpha2"
	// CountryCodeAlpha3 accepts three-letter codes such as "BEL". PHP equivalent: CountryCode::ALPHA3.
	CountryCodeAlpha3 CountryCodeFormat = "alpha3"
	// CountryCodeNumeric accepts three-digit codes such as "056". PHP equivalent: CountryCode::NUMERIC.
	CountryCodeNumeric CountryCodeFormat = "numeric"
)

type countryCodeOptions struct {
	format CountryCodeFormat
	strict bool
}

// CountryCodeOption configures CountryCode. PHP equivalent: Intervention\Validation\Rules\CountryCode constructor arguments.
// For example, pass WithCountryCodeFormat(CountryCodeAlpha3) to NewCountryCode.
type CountryCodeOption func(*countryCodeOptions)

// WithCountryCodeFormat selects the code representation.
// PHP equivalent: Intervention\Validation\Rules\CountryCode::__construct($format).
// For example, WithCountryCodeFormat(CountryCodeNumeric) selects three-digit codes.
func WithCountryCodeFormat(format CountryCodeFormat) CountryCodeOption {
	return func(opts *countryCodeOptions) { opts.format = format }
}

// WithCountryCodeStrict controls whether alphabetic codes must be uppercase.
// PHP equivalent: Intervention\Validation\Rules\CountryCode::__construct($strict).
// For example, WithCountryCodeStrict(false) accepts "be" in alpha-2 mode.
func WithCountryCodeStrict(strict bool) CountryCodeOption {
	return func(opts *countryCodeOptions) { opts.strict = strict }
}

// NewCountryCode constructs a configurable country code rule.
// PHP equivalent: Intervention\Validation\Rules\CountryCode.
// For example, NewCountryCode(WithCountryCodeFormat(CountryCodeAlpha3)) accepts "BEL".
func NewCountryCode(opts ...CountryCodeOption) (Checker, error) {
	options := countryCodeOptions{CountryCodeAlpha2, true}
	for _, opt := range opts {
		if opt == nil {
			return Checker{}, ErrInvalidOption
		}
		opt(&options)
	}
	switch options.format {
	case CountryCodeAlpha2:
		return codeChecker("countrycode", 2, alpha2Codes, options.strict, strings.ToUpper), nil
	case CountryCodeAlpha3:
		return codeChecker("countrycode", 3, alpha3Codes, options.strict, strings.ToUpper), nil
	case CountryCodeNumeric:
		return codeChecker("countrycode", 3, numericCodes, true, nil), nil
	default:
		return Checker{}, ErrInvalidFormat
	}
}

// CountryCode constructs a strict alpha-2 rule. PHP equivalent: Intervention\Validation\Rules\CountryCode.
// For example, CountryCode().IsValid("BE") returns true.
func CountryCode() Checker {
	checker, _ := NewCountryCode()
	return checker
}

// IsCountryCode reports whether value satisfies the configured rule.
// PHP equivalent: Intervention\Validation\Rules\CountryCode::isValid().
// For example, IsCountryCode("BEL", WithCountryCodeFormat(CountryCodeAlpha3)) returns true.
func IsCountryCode(value string, opts ...CountryCodeOption) bool {
	checker, err := NewCountryCode(opts...)
	return err == nil && checker.IsValid(value)
}

// CurrencyCodeFormat selects the representation of a currency code.
// PHP equivalent: Intervention\Validation\Rules\CurrencyCode::$format.
// For example, CurrencyCodeAlpha accepts "EUR".
type CurrencyCodeFormat string

const (
	// CurrencyCodeAlpha accepts three-letter codes such as "EUR". PHP equivalent: CurrencyCode::ALPHA.
	CurrencyCodeAlpha CurrencyCodeFormat = "alpha"
	// CurrencyCodeNumeric accepts three-digit codes such as "978". PHP equivalent: CurrencyCode::NUMERIC.
	CurrencyCodeNumeric CurrencyCodeFormat = "numeric"
)

type currencyCodeOptions struct {
	format CurrencyCodeFormat
	strict bool
}

// CurrencyCodeOption configures CurrencyCode. PHP equivalent: Intervention\Validation\Rules\CurrencyCode constructor arguments.
// For example, pass WithCurrencyCodeStrict(false) to NewCurrencyCode.
type CurrencyCodeOption func(*currencyCodeOptions)

// WithCurrencyCodeFormat selects the code representation.
// PHP equivalent: Intervention\Validation\Rules\CurrencyCode::__construct($format).
// For example, WithCurrencyCodeFormat(CurrencyCodeNumeric) selects "978" for euros.
func WithCurrencyCodeFormat(format CurrencyCodeFormat) CurrencyCodeOption {
	return func(opts *currencyCodeOptions) { opts.format = format }
}

// WithCurrencyCodeStrict controls whether alphabetic codes must be uppercase.
// PHP equivalent: Intervention\Validation\Rules\CurrencyCode::__construct($strict).
// For example, WithCurrencyCodeStrict(false) allows "eur" in alpha mode.
func WithCurrencyCodeStrict(strict bool) CurrencyCodeOption {
	return func(opts *currencyCodeOptions) { opts.strict = strict }
}

// NewCurrencyCode constructs a configurable currency code rule.
// PHP equivalent: Intervention\Validation\Rules\CurrencyCode.
// For example, NewCurrencyCode(WithCurrencyCodeFormat(CurrencyCodeNumeric)) accepts "978".
func NewCurrencyCode(opts ...CurrencyCodeOption) (Checker, error) {
	options := currencyCodeOptions{CurrencyCodeAlpha, true}
	for _, opt := range opts {
		if opt == nil {
			return Checker{}, ErrInvalidOption
		}
		opt(&options)
	}
	switch options.format {
	case CurrencyCodeAlpha:
		return codeChecker("currencycode", 3, currencyAlphaCodes, options.strict, strings.ToUpper), nil
	case CurrencyCodeNumeric:
		return codeChecker("currencycode", 3, currencyNumericCodes, true, nil), nil
	default:
		return Checker{}, ErrInvalidFormat
	}
}

// CurrencyCode constructs a strict alphabetic rule. PHP equivalent: Intervention\Validation\Rules\CurrencyCode.
// For example, CurrencyCode().IsValid("EUR") returns true.
func CurrencyCode() Checker {
	checker, _ := NewCurrencyCode()
	return checker
}

// IsCurrencyCode reports whether value satisfies the configured rule.
// PHP equivalent: Intervention\Validation\Rules\CurrencyCode::isValid().
// For example, IsCurrencyCode("eur", WithCurrencyCodeStrict(false)) returns true.
func IsCurrencyCode(value string, opts ...CurrencyCodeOption) bool {
	checker, err := NewCurrencyCode(opts...)
	return err == nil && checker.IsValid(value)
}

func codeChecker(name string, length int, codes map[string]struct{}, strict bool, normalize func(string) string) Checker {
	return Checker{name, func(value string) bool {
		if len(value) != length || !isASCII(value) {
			return false
		}
		if !strict {
			value = normalize(value)
		}
		_, ok := codes[value]
		return ok
	}}
}
