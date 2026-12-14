// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"regexp"
	"slices"
	"strings"
)

const colorComponents = `\(([0-9.]+), ?([0-9.]+%?), ?([0-9.]+%?)?\)$`

var (
	hexPattern = regexp.MustCompile(`^#?[A-Fa-f\d]{3}(?:[A-Fa-f\d]?|[A-Fa-f\d]{3}(?:[A-Fa-f\d]{2})?)$`)
	hslPattern = regexp.MustCompile("^" + "[Hh][Ss][Ll]" + colorComponents)
	hsvPattern = regexp.MustCompile("^" + "[Hh][Ss][VvBb]" + colorComponents)
)

func validateHexadecimalColor(value string, lengths []int) bool {
	return slices.Contains(lengths, len(strings.Trim(value, "#"))) &&
		hexPattern.MatchString(value)
}

func colorInRange(component string, limit int) bool {
	n := 0
	for i := range len(component) {
		if !isDigit(component[i]) {
			break
		}
		n = n*10 + int(component[i]-'0')
		if n > limit {
			return false
		}
	}
	return true
}

func matchesColor(value string, pattern *regexp.Regexp) bool {
	parts := pattern.FindStringSubmatch(value)
	return parts != nil && colorInRange(parts[1], 360) &&
		colorInRange(parts[2], 100) && colorInRange(parts[3], 100)
}

func isHSLColor(value string) bool { return matchesColor(value, hslPattern) }
func isHSVColor(value string) bool { return matchesColor(value, hsvPattern) }

// HSLColor constructs a rule for values such as "hsl(360, 100%, 50%)".
// PHP equivalent: Intervention\Validation\Rules\Hslcolor.
func HSLColor() Checker { return Checker{"hslcolor", IsHSLColor} }

// IsHSLColor reports whether value satisfies HSLColor.
// PHP equivalent: Intervention\Validation\Rules\Hslcolor::isValid().
// For example, IsHSLColor("hsl(361, 100%, 50%)") returns false.
func IsHSLColor(value string) bool { return isHSLColor(value) }

// HSVColor constructs a rule for values such as "hsb(360, 100%, 50%)".
// PHP equivalent: Intervention\Validation\Rules\Hsvcolor.
func HSVColor() Checker { return Checker{"hsvcolor", IsHSVColor} }

// IsHSVColor reports whether value satisfies HSVColor.
// PHP equivalent: Intervention\Validation\Rules\Hsvcolor::isValid().
// For example, IsHSVColor("hsv(0, 101%, 0%)") returns false.
func IsHSVColor(value string) bool { return isHSVColor(value) }
