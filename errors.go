package validation

import "errors"

var (
	// ErrUnknownRule indicates an unregistered rule, such as ByName("missing").
	// PHP equivalent: Intervention\Validation\Exceptions\NotExistingRuleException.
	ErrUnknownRule = errors.New("unknown validation rule")

	// ErrInvalidFormat indicates an unsupported country or currency code format.
	// PHP equivalent: InvalidArgumentException from CountryCode or CurrencyCode.
	// For example, ByName("countrycode", "alpha4") returns this error.
	ErrInvalidFormat = errors.New("invalid validation format")

	// ErrInvalidOption indicates an invalid rule argument, such as ByName("vin", "maybe").
	ErrInvalidOption = errors.New("invalid validation option")
)
