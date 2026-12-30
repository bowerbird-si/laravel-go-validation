package validation

import (
	"encoding/base64"
	"strings"
	"testing"
)

func FuzzHTMLClean(f *testing.F) {
	f.Fuzz(func(t *testing.T, value string) {
		if IsHTMLClean(value) && strings.IndexByte(value, 0) >= 0 {
			t.Fatal("NUL byte survived HTML check")
		}
		if IsHTMLClean("<!--"+value+"-->") || IsHTMLClean("<?"+value+"?>") {
			t.Fatal("accepted a tag opener")
		}
	})
}

func FuzzDataURI(f *testing.F) {
	f.Fuzz(func(t *testing.T, value string) {
		if IsDataURIMediaTypes(value, "text/plain") && !IsDataURI(value) {
			t.Fatal("the allowlist weakened the general validator")
		}
		if IsDataURIMediaTypes(value) {
			t.Fatal("accepted data URI with an empty allowlist")
		}
		if len(value) != 0 && !IsDataURI("data:;base64,"+base64.StdEncoding.EncodeToString([]byte(value))) {
			t.Fatal("rejected a canonical base64 payload")
		}
	})
}

func FuzzDomainName(f *testing.F) {
	f.Fuzz(func(t *testing.T, value string) {
		if IsDomainName(value) && IsDomainName(value+"\x00") {
			t.Fatal("accepted a DNS name with a terminal NUL")
		}
	})
}

func FuzzIBAN(f *testing.F) {
	f.Fuzz(func(t *testing.T, value string) {
		if IsIBAN(value) && (!IsIBAN(" "+value+" ") || IsIBAN(value+"\t")) {
			t.Fatal("ASCII spaces and tabs must be treated differently")
		}
	})
}

func FuzzLanguageTag(f *testing.F) {
	f.Fuzz(func(t *testing.T, value, delimiter string) {
		opts := []LanguageTagOption{
			WithLanguageTagDelimiter(delimiter), WithAllowScript(true), WithAllowVariants(true),
			WithAllowExtensions(true), WithAllowPrivateUse(true),
		}
		if IsLanguageTag(value, opts...) &&
			(len(value) < 2 || !IsLanguageCode(value[:2])) {
			t.Fatal("a valid language tag must start with a registered language")
		}
	})
}

func FuzzPostalCode(f *testing.F) {
	f.Fuzz(func(t *testing.T, value, country string) {
		if IsPostalCode(value, country) != IsPostalCode(value, country, "ZZ") {
			t.Fatal("unknown country changed the result")
		}
	})
}

func FuzzSemVer(f *testing.F) {
	f.Fuzz(func(t *testing.T, value string) {
		if IsSemVer(value) && IsSemVer("v"+value) {
			t.Fatal("accepted v-prefix")
		}
	})
}

func FuzzCIDR(f *testing.F) {
	f.Fuzz(func(t *testing.T, value string) {
		if IsCIDR(value) && (strings.Count(value, "/") != 1 || strings.Contains(value, "%")) {
			t.Fatal("CIDR must have one slash and no zone")
		}
	})
}

func FuzzAllRules(f *testing.F) {
	var rules []Checker
	for _, name := range RuleNames() {
		checker, err := ByName(name)
		if err != nil {
			f.Fatal(err)
		}
		rules = append(rules, checker)
	}
	f.Fuzz(func(t *testing.T, value string) {
		for _, checker := range rules {
			first := checker.IsValid(value)
			if checker.IsValid(value) != first {
				t.Errorf("%s returned different results for the same input", checker.Name())
			}
		}
	})
}

func FuzzIdentifierOptions(f *testing.F) {
	f.Add("1M8GDM9AXKP042788", 17)
	f.Add("10000007", 8)
	f.Add("90000000000000", 14)
	f.Fuzz(func(t *testing.T, value string, length int) {
		if IsVIN(value, WithVINCheckDigit(true)) && !IsVIN(value, WithVINCheckDigit(false)) {
			t.Fatal("check digit broadened VIN acceptance")
		}
		for _, check := range []func(string, ...int) bool{IsEAN, IsGTIN} {
			if check(value, length) != (length == len(value) && check(value, len(value))) {
				t.Fatal("unexpected length validation")
			}
			if check(value, length, len(value)) != check(value, len(value)) {
				t.Fatal("adding a length changed the matching length")
			}
		}
	})
}
