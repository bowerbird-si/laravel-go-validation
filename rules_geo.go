// Ported from intervention/validation v4.7.0 (MIT).

package validation

import "regexp"

const (
	latitudeExpression  = `[+-]?(90(\.0+)?|[1-8]?\d(\.\d+)?)`
	longitudeExpression = `[+-]?(180(\.0+)?|1[0-7]\d(\.\d+)?|\d{1,2}(\.\d+)?)`
)

var (
	latPattern    = regexp.MustCompile("^" + latitudeExpression + "$")
	lngPattern    = regexp.MustCompile("^" + longitudeExpression + "$")
	latLngPattern = regexp.MustCompile("^" + latitudeExpression + ", ?" + longitudeExpression + "$")
)

// Latitude constructs a rule for values such as "90.0".
// PHP equivalent: Intervention\Validation\Rules\Latitude.
func Latitude() Checker { return regexChecker("latitude", latPattern) }

// IsLatitude reports whether value satisfies Latitude.
// PHP equivalent: Intervention\Validation\Rules\Latitude::isValid().
// For example, IsLatitude("90.1") returns false.
func IsLatitude(value string) bool { return latPattern.MatchString(value) }

// Longitude constructs a rule for values such as "180.0".
// PHP equivalent: Intervention\Validation\Rules\Longitude.
func Longitude() Checker { return regexChecker("longitude", lngPattern) }

// IsLongitude reports whether value satisfies Longitude.
// PHP equivalent: Intervention\Validation\Rules\Longitude::isValid().
// For example, IsLongitude("180.1") returns false.
func IsLongitude(value string) bool { return lngPattern.MatchString(value) }

// LatLng constructs a rule for values such as "0, 0".
// PHP equivalent: Intervention\Validation\Rules\LatLng.
func LatLng() Checker { return regexChecker("latlng", latLngPattern) }

// IsLatLng reports whether value satisfies LatLng.
// PHP equivalent: Intervention\Validation\Rules\LatLng::isValid().
// For example, IsLatLng("0, 181") returns false.
func IsLatLng(value string) bool { return latLngPattern.MatchString(value) }
