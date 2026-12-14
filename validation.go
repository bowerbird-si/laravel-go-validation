package validation

// Version is the version of this module, for example "0.1.0".
const Version = "0.1.0"

// Rule validates strings. PHP equivalent: Intervention\Validation\Rule.
// For example, IBAN() implements Rule.
type Rule interface {
	IsValid(value string) bool
}

// Checker is an immutable rule with a name and a localized message.
// PHP equivalent: Intervention\Validation\AbstractRule.
// For example, SemVer().IsValid("1.2.3") returns true.
type Checker struct {
	name     string
	validate func(string) bool
}

var _ Rule = Checker{}

// Name returns the lowercase rule name. PHP equivalent: AbstractRule::shortname().
// For example, HexadecimalColor().Name() returns "hexadecimalcolor".
func (c Checker) Name() string { return c.name }

// IsValid reports whether value satisfies the rule. PHP equivalent: Rule::isValid().
// For example, SemVer().IsValid("1.2") returns false.
func (c Checker) IsValid(value string) bool {
	return c.validate != nil && c.validate(value)
}

// Message returns the localized error template. PHP equivalent: AbstractRule::message().
// For example, IBAN().Message("de-DE") returns the German template.
func (c Checker) Message(locale string) string { return Message(c.name, locale) }
