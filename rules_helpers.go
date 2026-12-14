package validation

import "regexp"

func regexChecker(name string, pattern *regexp.Regexp) Checker {
	return Checker{name, func(value string) bool {
		return pattern.MatchString(value)
	}}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := range len(value) {
		if !isDigit(value[i]) {
			return false
		}
	}
	return true
}

func upperASCII(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}

func isUpperASCII(c byte) bool { return c >= 'A' && c <= 'Z' }

func isASCII(value string) bool {
	for i := range len(value) {
		if value[i] >= 128 {
			return false
		}
	}
	return true
}

func asciiSpace(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }

// collectBytes filters into a fixed-size buffer and stops once the result cannot fit.
func collectBytes(dst []byte, value string, keep func(byte) bool) ([]byte, bool) {
	n := 0
	for i := range len(value) {
		if keep(value[i]) {
			if n == len(dst) {
				return nil, false
			}
			dst[n] = value[i]
			n++
		}
	}
	return dst[:n], true
}

// decimalDigit matches PHP's integer conversion of one byte.
func decimalDigit(c byte) int {
	if isDigit(c) {
		return int(c - '0')
	}
	return 0
}
