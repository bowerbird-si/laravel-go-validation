// Ported from intervention/validation v4.7.0 (MIT).

package validation

// HTMLClean constructs a rule requiring text to survive PHP's strip_tags unchanged.
// PHP equivalent: Intervention\Validation\Rules\Htmlclean.
// For example, HTMLClean().IsValid("one < two") returns true.
func HTMLClean() Checker { return Checker{"htmlclean", IsHTMLClean} }

// IsHTMLClean reports whether strip_tags would leave value unchanged.
// PHP equivalent: Intervention\Validation\Rules\Htmlclean::isValid().
// For example, IsHTMLClean("<p>sample</p>") returns false.
func IsHTMLClean(value string) bool {
	for i := range len(value) {
		switch value[i] {
		case 0:
			return false
		case '<':
			// A tag opener already changes the result. Its closing state,
			// whether a comment, PHP block, or quoted tag, cannot undo that.
			if i+1 == len(value) || !asciiSpace(value[i+1]) {
				return false
			}
		}
	}
	return true
}
