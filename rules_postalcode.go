// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"regexp"
	"strings"
)

var postalPatterns = buildPostalPatterns()

func buildPostalPatterns() map[string]*regexp.Regexp {
	groups := [...]struct{ countries, pattern string }{
		{"dz as ad de ba ic mp hr cu ee fi fr gf gp gu id it kr kv lt my mh mq yt fm mc me ma nc pk pw pr re sm rs es xy th tr ua us vi", `^[0-9]{5}$`},
		{"fo is mg pg", `^[0-9]{3}$`},
		{"cz gr sk se", `^[0-9]{3} [0-9]{2}$`},
		{"il", `^[0-9]{5}([0-9]{2})?$`},
		{"br", `^[0-9]{5}(-?[0-9]{3})?$`},
		{"gg je", `(?i)^[a-z]{2}[0-9][0-9]? [0-9][a-z]{2}$`},
		{"bn", `(?i)^[a-z]{2}[0-9]{4}$`},
		{"jp", `^[0-9]{3}-[0-9]{4}$`},
		{"nl", `(?i)^[0-9]{4}[ \t\r\n\v\f]?[a-z]{2}$`},
		{"ar am au at bd be bg cy dk ge gl hu lv li lu mk md nz no ph si za ch tn", `^[0-9]{4}$`},
		{"mv mx", `^[0-9]{4}[0-9]?$`},
		{"mn", `^[0-9]{5}[0-9]?$`},
		{"pl", `^[0-9]{2}-[0-9]{3}$`},
		{"pt", `^[0-9]{4}(-[0-9]{3})?$`},
		{"by cn ec in kz kg ro ru sg tj zu", `^[0-9]{6}$`},
		{"ca", `(?i)^[a-z][0-9][a-z] [0-9][a-z]([0-9])?$`},
		{"az", `^[0-9]{4}([0-9]{2})?$`},
		{"sz", `(?i)^[a-z]{1}[0-9]{3}$`},
		{"tw", `^[0-9]{3}([0-9]{2})?$`},
		{"gb", `(?i)^(([a-z][0-9])|([a-z][0-9]{2})|([a-z][0-9][a-z])|([a-z]{2}[0-9])|([a-z]{2}[0-9]{2})|([a-z]{2}[0-9][a-z])) [0-9][a-z]{2}$`},
		{"ie", `(?i)^[A-Za-z][A-Za-z0-9]{2} [A-Za-z0-9]{4}$`},
	}
	patterns := make(map[string]*regexp.Regexp)
	for _, group := range groups {
		pattern := regexp.MustCompile(group.pattern)
		for code := range strings.FieldsSeq(group.countries) {
			patterns[code] = pattern
		}
	}
	return patterns
}

// PostalCode constructs a rule accepting the formats of the given countries.
// PHP equivalent: Intervention\Validation\Rules\Postalcode::countrycode().
// For example, PostalCode("BE", "US") allows four- or five-digit values.
func PostalCode(countryCodes ...string) Checker {
	patterns := make([]*regexp.Regexp, 0, len(countryCodes))
	for _, code := range countryCodes {
		if p := postalPattern(code); p != nil {
			patterns = append(patterns, p)
		}
	}
	return Checker{"postalcode", func(value string) bool {
		if isASCII(value) {
			for _, pattern := range patterns {
				if pattern.MatchString(value) {
					return true
				}
			}
		}
		return false
	}}
}

func postalPattern(code string) *regexp.Regexp {
	if len(code) != 2 || !isASCII(code) {
		return nil
	}
	return postalPatterns[strings.ToLower(code)]
}

// IsPostalCode reports whether value satisfies one of the country formats.
// PHP equivalent: Intervention\Validation\Rules\Postalcode::isValid().
// For example, IsPostalCode("0000", "BE") returns true.
func IsPostalCode(value string, countryCodes ...string) bool {
	return PostalCode(countryCodes...).IsValid(value)
}
