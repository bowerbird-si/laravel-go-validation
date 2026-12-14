// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

var ruleFactories = map[string]func([]string) (Checker, error){
	"austrianinsurancenumber": withoutParams(AustrianInsuranceNumber),
	"base64":                  withoutParams(Base64),
	"bic":                     withoutParams(BIC),
	"camelcase":               withoutParams(CamelCase),
	"cidr":                    withoutParams(CIDR),
	"countrycode":             countryCodeByName,
	"creditcard":              withoutParams(CreditCard),
	"currencycode":            currencyCodeByName,
	"datauri": func(params []string) (Checker, error) {
		if len(params) == 0 {
			return DataURI(), nil
		}
		return DataURIMediaTypes(params...), nil
	},
	"domainname":       withoutParams(DomainName),
	"ean":              withLengths(EAN),
	"grid":             withoutParams(GRid),
	"gtin":             withLengths(GTIN),
	"hexadecimalcolor": withLengths(HexadecimalColor),
	"hslcolor":         withoutParams(HSLColor),
	"hsvcolor":         withoutParams(HSVColor),
	"htmlclean":        withoutParams(HTMLClean),
	"iban":             withoutParams(IBAN),
	"imei":             withoutParams(IMEI),
	"isbn":             withLengths(ISBN),
	"isin":             withoutParams(ISIN),
	"isrc":             withoutParams(ISRC),
	"issn":             withoutParams(ISSN),
	"jwt":              withoutParams(JWT),
	"kebabcase":        withoutParams(KebabCase),
	"languagecode": func(params []string) (Checker, error) {
		strict, err := singleBool(params, true)
		if err != nil {
			return Checker{}, err
		}
		return LanguageCode(WithLanguageCodeStrict(strict)), nil
	},
	"languagetag": languageTagByName,
	"latitude":    withoutParams(Latitude),
	"latlng":      withoutParams(LatLng),
	"longitude":   withoutParams(Longitude),
	"lowercase":   withoutParams(Lowercase),
	"luhn":        withoutParams(Luhn),
	"mimetype":    withoutParams(MimeType),
	"postalcode":  func(params []string) (Checker, error) { return PostalCode(params...), nil },
	"semver":      withoutParams(SemVer),
	"slug":        withoutParams(Slug),
	"snakecase":   withoutParams(SnakeCase),
	"titlecase":   withoutParams(TitleCase),
	"ulid":        withoutParams(ULID),
	"uppercase":   withoutParams(Uppercase),
	"username":    withoutParams(Username),
	"vin": func(params []string) (Checker, error) {
		checkDigit, err := singleBool(params, false)
		if err != nil {
			return Checker{}, err
		}
		return VIN(WithVINCheckDigit(checkDigit)), nil
	},
}

// RuleNames returns all registered rule short names in ascending order.
// PHP equivalent: the short names from AbstractRule::shortname().
// For example, the result contains "domainname".
func RuleNames() []string { return slices.Sorted(maps.Keys(ruleFactories)) }

// ByName constructs a rule by its case-insensitive short name.
// PHP equivalent: named rules registered by Intervention\Validation\Laravel\ValidationServiceProvider.
//
// Parameters follow the PHP constructors' positional order. Supply one string
// per length, media type, or postal country. Country and currency codes accept
// format followed by strictness. Language tag options are delimiter, script,
// region, variants, extensions, private use, and strictness. Language code and
// VIN accept a single boolean. Boolean parameters use strconv.ParseBool syntax.
//
// For example, ByName("HEXadecimalColor", "3", "6") permits RGB colors.
func ByName(name string, params ...string) (Checker, error) {
	factory, ok := ruleFactories[strings.ToLower(name)]
	if !ok {
		return Checker{}, fmt.Errorf("%w: %q", ErrUnknownRule, name)
	}
	return factory(params)
}

func withoutParams(makeRule func() Checker) func([]string) (Checker, error) {
	return func(params []string) (Checker, error) {
		if len(params) != 0 {
			return Checker{}, ErrInvalidOption
		}
		return makeRule(), nil
	}
}

func withLengths(makeRule func(...int) Checker) func([]string) (Checker, error) {
	return func(params []string) (Checker, error) {
		lengths := make([]int, len(params))
		for i, param := range params {
			length, err := strconv.Atoi(param)
			if err != nil || length <= 0 {
				return Checker{}, fmt.Errorf("%w: length at position %d", ErrInvalidOption, i+1)
			}
			lengths[i] = length
		}
		return makeRule(lengths...), nil
	}
}

func singleBool(params []string, fallback bool) (bool, error) {
	switch len(params) {
	case 0:
		return fallback, nil
	case 1:
		value, err := strconv.ParseBool(params[0])
		if err == nil {
			return value, nil
		}
	}
	return false, ErrInvalidOption
}

func countryCodeByName(params []string) (Checker, error) {
	if len(params) == 0 {
		return CountryCode(), nil
	}
	strict, err := singleBool(params[1:], true)
	if err != nil {
		return Checker{}, err
	}
	return NewCountryCode(WithCountryCodeFormat(CountryCodeFormat(params[0])), WithCountryCodeStrict(strict))
}

func currencyCodeByName(params []string) (Checker, error) {
	if len(params) == 0 {
		return CurrencyCode(), nil
	}
	strict, err := singleBool(params[1:], true)
	if err != nil {
		return Checker{}, err
	}
	return NewCurrencyCode(WithCurrencyCodeFormat(CurrencyCodeFormat(params[0])), WithCurrencyCodeStrict(strict))
}

func languageTagByName(params []string) (Checker, error) {
	if len(params) == 0 {
		return LanguageTag(), nil
	}
	setters := []func(bool) LanguageTagOption{
		WithAllowScript, WithAllowRegion, WithAllowVariants,
		WithAllowExtensions, WithAllowPrivateUse, WithLanguageTagStrict,
	}
	if len(params) > len(setters)+1 {
		return Checker{}, ErrInvalidOption
	}
	options := []LanguageTagOption{WithLanguageTagDelimiter(params[0])}
	for i, param := range params[1:] {
		flag, err := strconv.ParseBool(param)
		if err != nil {
			return Checker{}, fmt.Errorf("%w: boolean at position %d", ErrInvalidOption, i+2)
		}
		options = append(options, setters[i](flag))
	}
	checker := LanguageTag(options...)
	if checker.validate == nil {
		return Checker{}, ErrInvalidOption
	}
	return checker, nil
}
