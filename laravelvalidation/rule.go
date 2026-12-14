// Ported from intervention/validation v4.7.0 (MIT).

package laravelvalidation

import (
	"cmp"
	"context"
	"encoding"
	"encoding/json"
	"reflect"

	iban "github.com/bowerbird-si/laravel-go-iban"
	core "github.com/bowerbird-si/laravel-go-validation"
	"go.laravel.com/validation"
)

// Rule adapts a PHP Intervention\Validation\AbstractRule to Laravel for Go.
// For example, SemVer().Message("Enter a version for :attribute.") customizes
// a SemVer rule. Pair it with rule.Required when the field is mandatory.
type Rule struct {
	name    string
	check   func(validation.Field) bool
	message string
	locale  string
}

var _ validation.Rule = Rule{}

// Name returns the lowercase PHP rule name, like AbstractRule::shortname().
// For example, HexadecimalColor().Name() returns "hexadecimalcolor".
func (r Rule) Name() string { return r.name }

// Message returns a copy of r with a custom failure template, like the text
// returned by PHP's AbstractRule::message(). Laravel for Go replaces
// :attribute with the field label. An empty template clears the override.
// For example, IBAN().Message("Check the :attribute.") changes the IBAN error.
func (r Rule) Message(template string) Rule {
	r.message = template
	return r
}

// Locale returns a copy of r selecting a bundled translation for PHP's
// AbstractRule::message(). An empty locale clears the override.
// For example, IBAN().Locale("de-DE") selects German.
func (r Rule) Locale(locale string) Rule {
	r.locale = locale
	return r
}

// Validate checks a field and returns a *validation.Failure on rejection.
// PHP equivalents are Rule::isValid() and AbstractRule::message().
// For example, IBAN().Validate(ctx, field) fails for an invalid account number.
func (r Rule) Validate(ctx context.Context, field validation.Field) error {
	if r.check == nil {
		return &validation.Failure{
			Rule:    "validation",
			Message: "The :attribute validation rule is not configured.",
		}
	}
	if r.check(field) {
		return nil
	}
	return &validation.Failure{Rule: r.name, Message: r.failureMessage(ctx)}
}

func (r Rule) failureMessage(ctx context.Context) string {
	if r.message != "" {
		return r.message
	}
	var override, defaults settings
	if ctx != nil {
		override, _ = ctx.Value(overrideKey).(settings)
		defaults, _ = ctx.Value(packageKey).(settings)
	}
	if message := cmp.Or(override.messages[r.name], defaults.messages[r.name]); message != "" {
		return message
	}
	if locale := cmp.Or(r.locale, override.locale, defaults.locale); locale != "" {
		return core.Message(r.name, locale)
	}
	return core.DefaultMessage(r.name)
}

// Wrap adapts a core checker, the Go equivalent of a PHP AbstractRule.
// For example, Wrap(core.SemVer()) creates the same rule as SemVer().
func Wrap(checker core.Checker) Rule {
	name := checker.Name()
	if name == "" {
		return Rule{}
	}
	return Rule{name: name, check: func(field validation.Field) bool {
		if name == "iban" {
			switch value := field.Value.(type) {
			case iban.IBAN:
				return !value.IsZero()
			case *iban.IBAN:
				return value != nil && !value.IsZero()
			}
		}
		value, ok := fieldText(field.Value)
		return ok && checker.IsValid(value)
	}}
}

// ByName constructs a rule by its case-insensitive PHP short name, as
// registered by PHP's Intervention\Validation\Laravel\ValidationServiceProvider.
// Parameters are the same as in [core.ByName]. For example, ByName("EAN", "8")
// constructs an eight-digit EAN rule.
func ByName(name string, params ...string) (Rule, error) {
	checker, err := core.ByName(name, params...)
	return Wrap(checker), err
}

var (
	jsonNumberType      = reflect.TypeFor[json.Number]()
	textUnmarshalerType = reflect.TypeFor[encoding.TextUnmarshaler]()
)

func fieldText(value any) (string, bool) {
	switch text := value.(type) {
	case string:
		return text, true
	case *string:
		if text == nil {
			return "", false
		}
		return *text, true
	}

	typed := reflect.ValueOf(value)
	if typed.Kind() != reflect.String {
		return "", false
	}
	t := typed.Type()
	// The binder can pass non-string input through UnmarshalText.
	if t == jsonNumberType || reflect.PointerTo(t).Implements(textUnmarshalerType) {
		return "", false
	}
	return typed.String(), true
}
