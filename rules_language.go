// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"regexp"
	"strings"
)

// LanguageCodeOption configures LanguageCode. PHP equivalent: Intervention\Validation\Rules\LanguageCode::$strict.
// For example, LanguageCode(WithLanguageCodeStrict(false)) accepts "EN".
type LanguageCodeOption func(*bool)

// WithLanguageCodeStrict controls whether language codes must be lowercase.
// PHP equivalent: Intervention\Validation\Rules\LanguageCode::__construct($strict).
// For example, WithLanguageCodeStrict(false) allows "EN".
func WithLanguageCodeStrict(strict bool) LanguageCodeOption {
	return func(option *bool) { *option = strict }
}

// LanguageCode constructs a rule for two-letter language codes.
// PHP equivalent: Intervention\Validation\Rules\LanguageCode.
// For example, LanguageCode().IsValid("en") returns true.
func LanguageCode(opts ...LanguageCodeOption) Checker {
	strict := true
	for _, opt := range opts {
		if opt != nil {
			opt(&strict)
		}
	}
	return codeChecker("languagecode", 2, languageCodes, strict, strings.ToLower)
}

// IsLanguageCode reports whether value satisfies LanguageCode.
// PHP equivalent: Intervention\Validation\Rules\LanguageCode::isValid().
// For example, IsLanguageCode("eng") returns false.
func IsLanguageCode(value string, opts ...LanguageCodeOption) bool {
	return LanguageCode(opts...).IsValid(value)
}

type languageTagOptions struct {
	delimiter                                                                         string
	allowScript, allowRegion, allowVariants, allowExtensions, allowPrivateUse, strict bool
}

// LanguageTagOption configures LanguageTag. PHP equivalent: Intervention\Validation\Rules\LanguageTag constructor arguments.
// For example, LanguageTag(WithAllowScript(true)) accepts "en-Latn".
type LanguageTagOption func(*languageTagOptions)

// WithLanguageTagDelimiter sets the literal subtag separator.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($delimiter).
// For example, WithLanguageTagDelimiter("_") allows "en_US".
func WithLanguageTagDelimiter(delimiter string) LanguageTagOption {
	return func(options *languageTagOptions) { options.delimiter = delimiter }
}

// WithAllowScript controls script subtags.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($allowScript).
// For example, WithAllowScript(true) enables this subtag.
func WithAllowScript(enabled bool) LanguageTagOption {
	return func(options *languageTagOptions) { options.allowScript = enabled }
}

// WithAllowRegion controls region subtags.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($allowRegion).
// For example, WithAllowRegion(true) enables this subtag.
func WithAllowRegion(enabled bool) LanguageTagOption {
	return func(options *languageTagOptions) { options.allowRegion = enabled }
}

// WithAllowVariants controls variants subtags.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($allowVariants).
// For example, WithAllowVariants(true) enables this subtag.
func WithAllowVariants(enabled bool) LanguageTagOption {
	return func(options *languageTagOptions) { options.allowVariants = enabled }
}

// WithAllowExtensions controls extensions subtags.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($allowExtensions).
// For example, WithAllowExtensions(true) enables this subtag.
func WithAllowExtensions(enabled bool) LanguageTagOption {
	return func(options *languageTagOptions) { options.allowExtensions = enabled }
}

// WithAllowPrivateUse controls private-use subtags.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($allowPrivateUse).
// For example, WithAllowPrivateUse(true) enables this subtag.
func WithAllowPrivateUse(enabled bool) LanguageTagOption {
	return func(options *languageTagOptions) { options.allowPrivateUse = enabled }
}

// WithLanguageTagStrict controls strict casing.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::__construct($strict).
// For example, WithLanguageTagStrict(true) requires canonical casing.
func WithLanguageTagStrict(enabled bool) LanguageTagOption {
	return func(options *languageTagOptions) { options.strict = enabled }
}

var defaultLanguageTag = makeLanguageTag(languageTagOptions{delimiter: "-", allowRegion: true, strict: true})

// LanguageTag constructs a language tag rule. By default it accepts a
// lowercase language and an optional uppercase region separated by a hyphen.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag.
// For example, LanguageTag().IsValid("en-US") returns true.
func LanguageTag(opts ...LanguageTagOption) Checker {
	if len(opts) == 0 {
		return defaultLanguageTag
	}
	options := languageTagOptions{delimiter: "-", allowRegion: true, strict: true}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}
	return makeLanguageTag(options)
}

// IsLanguageTag reports whether value satisfies the configured rule.
// PHP equivalent: Intervention\Validation\Rules\LanguageTag::isValid().
// For example, IsLanguageTag("en_US", WithLanguageTagDelimiter("_")) returns true.
func IsLanguageTag(value string, opts ...LanguageTagOption) bool {
	return LanguageTag(opts...).IsValid(value)
}

func makeLanguageTag(options languageTagOptions) Checker {
	separator := regexp.QuoteMeta(options.delimiter)
	lower, upper, private := "[a-z]", "[A-Z]", "x"
	if !options.strict {
		lower, upper, private = "[A-Za-z]", "[A-Za-z]", "[Xx]"
	}
	pattern := "^(" + lower + "{2})"
	if options.allowScript {
		pattern += "(?:" + separator + upper + lower + "{3})?"
	}
	if options.allowRegion {
		pattern += "(?:" + separator + "(" + upper + "{2}))?"
	}
	if options.allowVariants {
		pattern += "(?:" + separator + "(?:[A-Za-z0-9]{5,8}|[0-9][A-Za-z0-9]{3}))*"
	}
	if options.allowExtensions {
		pattern += "(?:" + separator + "[0-9A-WY-Za-wy-z](?:" + separator + "[A-Za-z0-9]{2,8})+)?"
	}
	if options.allowPrivateUse {
		pattern += "(?:" + separator + private + "(?:" + separator + "[A-Za-z0-9]{1,8})+)?"
	}
	re, err := regexp.Compile(pattern + "$")
	if err != nil {
		return Checker{"languagetag", nil}
	}
	return Checker{"languagetag", func(value string) bool {
		m := re.FindStringSubmatch(value)
		if m == nil {
			return false
		}
		if _, ok := languageCodes[strings.ToLower(m[1])]; !ok {
			return false
		}
		if options.allowRegion && m[2] != "" {
			_, ok := alpha2Codes[strings.ToUpper(m[2])]
			return ok
		}
		return true
	}}
}
