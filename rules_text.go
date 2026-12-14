// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var (
	camelPattern  = regexp.MustCompile(`^\p{Lu}?\p{Ll}+(?:\p{Lu}\p{Ll}+)*$`)
	kebabPattern  = regexp.MustCompile(`^\p{Ll}+(?:-\p{Ll}+)*$`)
	snakePattern  = regexp.MustCompile(`^\p{Ll}+(?:_\p{Ll}+)*$`)
	semverPattern = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-(?:` + prereleaseIdentifier + `)(?:\.(?:` + prereleaseIdentifier + `))*)?` +
		`(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)
	slugPattern     = regexp.MustCompile(`^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*$`)
	usernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*(?:[_-][A-Za-z0-9]+)*$`)
)

const prereleaseIdentifier = `0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*`

func isLowercase(value string) bool {
	if isASCII(value) {
		for i := range len(value) {
			if value[i] >= 'A' && value[i] <= 'Z' {
				return false
			}
		}
		return true
	}
	return utf8.ValidString(value) && cases.Lower(language.Und).String(value) == value
}

func isUppercase(value string) bool {
	if isASCII(value) {
		for i := range len(value) {
			if value[i] >= 'a' && value[i] <= 'z' {
				return false
			}
		}
		return true
	}
	return utf8.ValidString(value) && cases.Upper(language.Und).String(value) == value
}

func isTitleCase(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}
	for word := range strings.SplitSeq(value, " ") {
		r, _ := utf8.DecodeRuneInString(word)
		if !unicode.IsUpper(r) && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// CamelCase constructs a rule for values such as "sampleValue".
// PHP equivalent: Intervention\Validation\Rules\Camelcase.
func CamelCase() Checker { return regexChecker("camelcase", camelPattern) }

// IsCamelCase reports whether value satisfies CamelCase.
// PHP equivalent: Intervention\Validation\Rules\Camelcase::isValid().
// For example, IsCamelCase("sample_value") returns false.
func IsCamelCase(value string) bool { return camelPattern.MatchString(value) }

// KebabCase constructs a rule for values such as "sample-value".
// PHP equivalent: Intervention\Validation\Rules\Kebabcase.
func KebabCase() Checker { return regexChecker("kebabcase", kebabPattern) }

// IsKebabCase reports whether value satisfies KebabCase.
// PHP equivalent: Intervention\Validation\Rules\Kebabcase::isValid().
// For example, IsKebabCase("Sample-Value") returns false.
func IsKebabCase(value string) bool { return kebabPattern.MatchString(value) }

// Lowercase constructs a rule for values such as "sample".
// PHP equivalent: Intervention\Validation\Rules\Lowercase.
func Lowercase() Checker { return Checker{"lowercase", IsLowercase} }

// IsLowercase reports whether value satisfies Lowercase.
// PHP equivalent: Intervention\Validation\Rules\Lowercase::isValid().
// For example, IsLowercase("Sample") returns false.
func IsLowercase(value string) bool { return isLowercase(value) }

// SemVer constructs a rule for values such as "1.2.3".
// PHP equivalent: Intervention\Validation\Rules\Semver.
func SemVer() Checker { return regexChecker("semver", semverPattern) }

// IsSemVer reports whether value satisfies SemVer.
// PHP equivalent: Intervention\Validation\Rules\Semver::isValid().
// For example, IsSemVer("1.02.3") returns false.
func IsSemVer(value string) bool { return semverPattern.MatchString(value) }

// Slug constructs a rule for values such as "sample-42".
// PHP equivalent: Intervention\Validation\Rules\Slug.
func Slug() Checker { return regexChecker("slug", slugPattern) }

// IsSlug reports whether value satisfies Slug.
// PHP equivalent: Intervention\Validation\Rules\Slug::isValid().
// For example, IsSlug("sample_42") returns false.
func IsSlug(value string) bool { return slugPattern.MatchString(value) }

// SnakeCase constructs a rule for values such as "sample_value".
// PHP equivalent: Intervention\Validation\Rules\Snakecase.
func SnakeCase() Checker { return regexChecker("snakecase", snakePattern) }

// IsSnakeCase reports whether value satisfies SnakeCase.
// PHP equivalent: Intervention\Validation\Rules\Snakecase::isValid().
// For example, IsSnakeCase("sample-value") returns false.
func IsSnakeCase(value string) bool { return snakePattern.MatchString(value) }

// TitleCase constructs a rule for values such as "Sample Value".
// PHP equivalent: Intervention\Validation\Rules\Titlecase.
func TitleCase() Checker { return Checker{"titlecase", IsTitleCase} }

// IsTitleCase reports whether value satisfies TitleCase.
// PHP equivalent: Intervention\Validation\Rules\Titlecase::isValid().
// For example, IsTitleCase("Sample value") returns false.
func IsTitleCase(value string) bool { return isTitleCase(value) }

// Uppercase constructs a rule for values such as "SAMPLE".
// PHP equivalent: Intervention\Validation\Rules\Uppercase.
func Uppercase() Checker { return Checker{"uppercase", IsUppercase} }

// IsUppercase reports whether value satisfies Uppercase.
// PHP equivalent: Intervention\Validation\Rules\Uppercase::isValid().
// For example, IsUppercase("Sample") returns false.
func IsUppercase(value string) bool { return isUppercase(value) }

// Username constructs a rule for values such as "example_user".
// PHP equivalent: Intervention\Validation\Rules\Username.
func Username() Checker { return regexChecker("username", usernamePattern) }

// IsUsername reports whether value satisfies Username.
// PHP equivalent: Intervention\Validation\Rules\Username::isValid().
// For example, IsUsername("_example") returns false.
func IsUsername(value string) bool { return usernamePattern.MatchString(value) }
