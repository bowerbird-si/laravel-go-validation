package validation

import (
	"maps"
	"slices"
	"strings"
)

// SupportedLocales returns the sorted locale keys from the PHP validation catalogs.
// For example, the result contains "de" and "en".
func SupportedLocales() []string { return slices.Sorted(maps.Keys(messageCatalogs)) }

// DefaultMessage returns the English validation template from the PHP catalog.
// For example, DefaultMessage("missing") returns "validation.missing".
func DefaultMessage(ruleName string) string { return Message(ruleName, "en") }

// Message returns a localized validation template, falling back to English and
// then to the PHP translation key. PHP equivalent: AbstractRule::message().
// For example, Message("iban", "de_DE") uses the German catalog.
func Message(ruleName, locale string) string {
	name := strings.ToLower(ruleName)
	locale = strings.TrimSpace(locale)
	if i := strings.IndexAny(locale, "-_"); i >= 0 {
		locale = locale[:i]
	}
	if message, ok := messageCatalogs[strings.ToLower(locale)][name]; ok {
		return message
	}
	if message, ok := messageCatalogs["en"][name]; ok {
		return message
	}
	return "validation." + ruleName
}
