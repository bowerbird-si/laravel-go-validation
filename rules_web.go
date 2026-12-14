// Ported from intervention/validation v4.7.0 (MIT).

package validation

import (
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

var (
	domainASCII = idna.New(idna.MapForLookup(), idna.Transitional(true),
		idna.StrictDomainName(false), idna.CheckJoiners(false), idna.VerifyDNSLength(true))
	domainUnicode = idna.New(idna.MapForLookup(), idna.Transitional(false),
		idna.StrictDomainName(false), idna.CheckJoiners(false))
	domainLabelPattern = regexp.MustCompile(`^[a-z0-9-]{1,63}$`)
	domainTLDPattern   = regexp.MustCompile(`^[a-z]{2,63}$`)
	dataURIPattern     = regexp.MustCompile(`^data:(\w+/[-+.\w]+)?(?:;[-\w]+=[-\w]+)*(;base64)?$`)
	jwtPattern         = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
	mimePattern        = regexp.MustCompile(`^(?i:multipart|application|audio|image|message|text|video|font|example|model)/[-+.\w]+$`)
)

const base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func isBase64(value string) bool {
	if len(value)%4 != 0 {
		return false
	}
	if value == "" {
		return true
	}

	data := strings.TrimSuffix(strings.TrimSuffix(value, "="), "=")
	for i := range len(data) {
		if strings.IndexByte(base64Alphabet, data[i]) < 0 {
			return false
		}
	}
	// The unused bits must be zero for the encoding to be canonical.
	last := strings.IndexByte(base64Alphabet, data[len(data)-1])
	switch len(value) - len(data) {
	case 2:
		return last&15 == 0
	case 1:
		return last&3 == 0
	default:
		return true
	}
}

func isCIDR(value string) bool {
	host, mask, ok := strings.Cut(value, "/")
	if !ok || len(mask) > 2 || !isDigits(mask) || (len(mask) > 1 && mask[0] == '0') {
		return false
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || addr.Zone() != "" {
		return false
	}
	bits, _ := strconv.Atoi(mask)
	return bits <= 32
}

// DataURIMediaTypes constructs a data URI rule with an explicit media-type allowlist.
// PHP equivalent: Intervention\Validation\Rules\DataUri::__construct($media_types).
// For example, DataURIMediaTypes("text/plain").IsValid("data:text/plain,sample") is true.
func DataURIMediaTypes(mediaTypes ...string) Checker {
	allowed := slices.Clone(mediaTypes)
	return Checker{"datauri", func(value string) bool { return checkDataURI(value, allowed, true) }}
}

// IsDataURIMediaTypes validates a data URI against the allowed media types.
// PHP equivalent: Intervention\Validation\Rules\DataUri::isValid() with $media_types.
// For example, IsDataURIMediaTypes("data:,sample", "text/plain") returns false.
func IsDataURIMediaTypes(value string, mediaTypes ...string) bool {
	return checkDataURI(value, mediaTypes, true)
}

func isDataURI(value string) bool { return checkDataURI(value, nil, false) }

func checkDataURI(value string, mediaTypes []string, restricted bool) bool {
	header, data, ok := strings.Cut(value, ",")
	if !ok {
		return false
	}
	match := dataURIPattern.FindStringSubmatch(header)
	if match == nil {
		return false
	}
	media := match[1]
	if media != "" && !IsMimeType(media) {
		return false
	}
	if restricted && (media == "" || !slices.Contains(mediaTypes, media)) {
		return false
	}
	if match[2] == "" {
		return true
	}
	return data != "" && IsBase64(data)
}

func hasASCIIControl(value string) bool {
	for i := range len(value) {
		if value[i] < 0x20 || value[i] == 0x7f {
			return true
		}
	}
	return false
}

func isDomainName(value string) bool {
	// Bound work in the punycode converter and reject ASCII controls (including NUL)
	// before IDNA conversion so downstream hostname consumers never see control bytes.
	if value == "" || len(value) > 4096 || hasASCIIControl(value) || !utf8.ValidString(value) {
		return false
	}
	ascii, err := domainASCII.ToASCII(value)
	if err != nil || !strings.Contains(ascii, ".") {
		return false
	}
	var last string
	var aLabel bool
	for label := range strings.SplitSeq(ascii, ".") {
		if !domainLabelPattern.MatchString(label) || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		aLabel = strings.HasPrefix(label, "xn--")
		if aLabel {
			unicodeLabel, err := domainUnicode.ToUnicode(label)
			if err != nil || unicodeLabel == "" || hasASCIIControl(unicodeLabel) {
				return false
			}
		}
		last = label
	}
	return aLabel || domainTLDPattern.MatchString(last)
}

func isMimeType(value string) bool {
	return isASCII(value) && mimePattern.MatchString(value)
}

// Base64 constructs a rule for values such as "c2FtcGxl".
// PHP equivalent: Intervention\Validation\Rules\Base64.
func Base64() Checker { return Checker{"base64", IsBase64} }

// IsBase64 reports whether value satisfies Base64.
// PHP equivalent: Intervention\Validation\Rules\Base64::isValid().
// For example, IsBase64("c2FtcGxl=") returns false.
func IsBase64(value string) bool { return isBase64(value) }

// CIDR constructs a rule for values such as "192.0.2.0/24".
// PHP equivalent: Intervention\Validation\Rules\Cidr.
func CIDR() Checker { return Checker{"cidr", IsCIDR} }

// IsCIDR reports whether value satisfies CIDR.
// PHP equivalent: Intervention\Validation\Rules\Cidr::isValid().
// For example, IsCIDR("192.0.2.0/33") returns false.
func IsCIDR(value string) bool { return isCIDR(value) }

// DataURI constructs a rule for values such as "data:,sample".
// PHP equivalent: Intervention\Validation\Rules\DataUri.
func DataURI() Checker { return Checker{"datauri", IsDataURI} }

// IsDataURI reports whether value satisfies DataURI.
// PHP equivalent: Intervention\Validation\Rules\DataUri::isValid().
// For example, IsDataURI("data:;base64,") returns false.
func IsDataURI(value string) bool { return isDataURI(value) }

// DomainName constructs a rule for values such as "example.com".
// PHP equivalent: Intervention\Validation\Rules\Domainname.
func DomainName() Checker { return Checker{"domainname", IsDomainName} }

// IsDomainName reports whether value satisfies DomainName.
// PHP equivalent: Intervention\Validation\Rules\Domainname::isValid().
// Inputs over 4096 bytes are rejected before IDNA conversion.
// For example, IsDomainName("example.123") returns false.
func IsDomainName(value string) bool { return isDomainName(value) }

// JWT constructs a rule for values such as "aaa.bbb.ccc".
// PHP equivalent: Intervention\Validation\Rules\Jwt.
func JWT() Checker { return regexChecker("jwt", jwtPattern) }

// IsJWT reports whether value satisfies JWT.
// PHP equivalent: Intervention\Validation\Rules\Jwt::isValid().
// For example, IsJWT("aaa.bbb") returns false.
func IsJWT(value string) bool { return jwtPattern.MatchString(value) }

// MimeType constructs a rule for values such as "text/plain".
// PHP equivalent: Intervention\Validation\Rules\MimeType.
func MimeType() Checker { return Checker{"mimetype", IsMimeType} }

// IsMimeType reports whether value satisfies MimeType.
// PHP equivalent: Intervention\Validation\Rules\MimeType::isValid().
// For example, IsMimeType("unknown/plain") returns false.
func IsMimeType(value string) bool { return isMimeType(value) }
