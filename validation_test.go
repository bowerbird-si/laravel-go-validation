package validation

import (
	"slices"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if Version != "0.1.0" {
		t.Fatalf("Version = %q", Version)
	}
}

func TestRules(t *testing.T) {
	cases := []struct {
		checker        Checker
		helper         func(string) bool
		params         []string
		valid, invalid []string
	}{
		{AustrianInsuranceNumber(), IsAustrianInsuranceNumber, nil, []string{"1002 112000"}, []string{"", "1003112000", "0000000000", "1002112100", "1002\t112000"}},
		{Base64(), IsBase64, nil, []string{"", "AA==", "AAA=", "YWJj"}, []string{"AA", "AB==", "AAB=", "====", "AA==\n", "AA_="}},
		{BIC(), IsBIC, nil, []string{"ZZZZ ZZ 00", "zzzzzz00ABC", "ZZZZZZ00 "}, []string{"ZZZZ-ZZ-00", "ZZZZZZ000"}},
		{CamelCase(), IsCamelCase, nil, []string{"camelCase", "Élan", "échantillonTest"}, []string{"ABC", "sample_case", ""}},
		{CIDR(), IsCIDR, nil, []string{"192.0.2.0/0", "192.0.2.1/32", "2001:db8::1/32"}, []string{"192.0.2.0/08", "192.0.2.0/+24", "192.0.2.0/24 ", "192.0.2.0/33", "192.0.2.0/1.0", "192.0.2.0/-1", "192.0.2.0/ 1", "fe80::1%test/1", "192.0.2.0", "192.000.2.0/2"}},
		{CountryCode(), func(v string) bool { return IsCountryCode(v) }, nil, []string{"BE", "US"}, []string{"be", "056", "OO"}},
		{CreditCard(), IsCreditCard, nil, []string{"4111111111111111", strings.Repeat("0", 13), strings.Repeat("0", 19)}, []string{"4111111111111112", strings.Repeat("0", 12), strings.Repeat("0", 20)}},
		{CurrencyCode(), func(v string) bool { return IsCurrencyCode(v) }, nil, []string{"EUR", "XTS", "XCG"}, []string{"eur", "978", "ZZZ"}},
		{DataURI(), IsDataURI, nil, []string{"data:,", "data:;base64,AA==", "data:text/plain;charset=utf-8,x", "data:TEXT/plain,x"}, []string{"data:;base64,", "data:;base64,\nAA==", "data:;base64,AA==\nextra", "data:unknown/type,x", "data:text/plain;charset=,x", "data:\n,", "DATA:,x"}},
		{DomainName(), IsDomainName, nil, []string{"example.com", "WWW.HÜTE.DE", "💩.com", "we❤️it.gm", "fußball.example", "例子.测试", "EXAMPLE。TEST", strings.Repeat("a", 63) + ".test"}, []string{"", "example", "example.c", "example.com.", "example.com\x00", "💩.com\x00", "xn--bcher-kva.com\x00", "example.com\n", "a\x01.example", "example.123", "exa_mple.com", "ab--cd.com", "-example.com", "example-.com", "xn--ao3ao12-39.com", strings.Repeat("a", 64) + ".test", strings.Repeat("a", 4097) + ".test", "\xff.example"}},
		{EAN(), func(v string) bool { return IsEAN(v) }, nil, []string{"00000000", "0000000000000", "10000007"}, []string{"", "00000001", "000000000000", "0000000X"}},
		{GRid(), IsGRid, nil, []string{"A1-00000-0000000000-X", "grid:a1000000000000000x"}, []string{"A1-00000-0000000000-0", "A2-00000-0000000000-X"}},
		{GTIN(), func(v string) bool { return IsGTIN(v) }, nil, []string{"00000000", "000000000000", "0000000000000", "90000000000000"}, []string{"90000000000003", "000000000", "00000000000x"}},
		{HexadecimalColor(), func(v string) bool { return IsHexadecimalColor(v) }, nil, []string{"#ABC", "abcd", "#AABBCC", "aabbccdd"}, []string{"#ab", "#abcde", "#abcdefg", "##abc", "abc##"}},
		{HSLColor(), IsHSLColor, nil, []string{"hsl(0,0,0)", "HSL(360.9, 100.9%, 100.9)", "hsl(1,1,)", "hsl(.,.,.)"}, []string{"hsl(361,0,0)", "hsl(0,101,0)", "hsl(0,0,101)", "hsl(-1,0,0)", "hsl(0,  0,0)"}},
		{HSVColor(), IsHSVColor, nil, []string{"hsv(0,0,0)", "HSB(360, 100%, 100%)", "hsv(0,0,)"}, []string{"hsl(0,0,0)", "hsv(361,0,0)", "hsv(0,101,0)", "hsv(0,0,101)"}},
		{HTMLClean(), IsHTMLClean, nil, []string{"", "one < two", ">>>test", "attr=\"test\"", "<\vtext", "<\f", "<\t"}, []string{"><", "<>", "<0>", "<html>", "Test</p>", "Test</>", "<!-- comment -->", "<? echo 'x'; ?>", "<a title='>'>text", "left\x00right"}},
		{IBAN(), IsIBAN, nil, []string{"be54 0000 0000 0000", "AO33000000000000000000000"}, []string{"BE55000000000000", "BE5400000000000", "BE54\t000000000000", "BE5400000000000!", "ZZ66000000000000", "BE54" + strings.Repeat("0", 4096)}},
		{IMEI(), IsIMEI, nil, []string{"000000000000000"}, []string{"00000000000000", "000000000000001"}},
		{ISBN(), func(v string) bool { return IsISBN(v) }, nil, []string{"0-000-00000-0", "978-0-000000-00-2", "000000006x", "000000006X"}, []string{"9780000000003", "0000000000000", "0000000001", ""}},
		{ISIN(), IsISIN, nil, []string{"A9", "AA8", "0"}, []string{"", "a9", "A8", "8A"}},
		{ISRC(), IsISRC, nil, []string{"zz-000-00-00000", "ZZ0000000000"}, []string{"Z00000000000", "ZZ000000000X", "ZZ00000000000"}},
		{ISSN(), IsISSN, nil, []string{"0000-0000", "0000-006X", "0000-006x"}, []string{"0000-0001", "00000000", "0000-0060"}},
		{JWT(), IsJWT, nil, []string{"aaa.bbb.ccc", "a-b.a_b.0"}, []string{"a..c", "a.b.c.", "a=.b.c"}},
		{KebabCase(), IsKebabCase, nil, []string{"foo-bar", "échantillon-test"}, []string{"foo--bar", "foo_Bar", "Foo-bar"}},
		{LanguageCode(), func(v string) bool { return IsLanguageCode(v) }, nil, []string{"fr", "en", "zu"}, []string{"EN", "eng", "zz"}},
		{LanguageTag(), func(v string) bool { return IsLanguageTag(v) }, nil, []string{"de", "en-US"}, []string{"en-us", "en_US", "en-ZZ", "en-Latn-US"}},
		{Latitude(), IsLatitude, nil, []string{"+90.000", "-90", "0.1"}, []string{"90.001", "09", "0.", "91"}},
		{LatLng(), IsLatLng, nil, []string{"-90, +180", "0,0"}, []string{"90.001, 0", "0, 180.001", "0,  0", "0 ,0", "0, 00)"}},
		{Longitude(), IsLongitude, nil, []string{"+180.000", "-180", "00"}, []string{"180.001", "181", "0)", "0))", "0."}},
		{Lowercase(), IsLowercase, nil, []string{"", "ß", "é sample 42"}, []string{"É", "aB", "\xff"}},
		{Luhn(), IsLuhn, nil, []string{"", "0", "18"}, []string{"19", "١٨", "18\n"}},
		{MimeType(), IsMimeType, nil, []string{"image/svg+xml", "APPLICATION/vnd.sample+json", "font/woff2"}, []string{"unknown/plain", "text/plain; charset=utf-8", "text/", "teXt/K"}},
		{PostalCode("BE", "US"), func(v string) bool { return IsPostalCode(v, "BE", "US") }, []string{"BE", "US"}, []string{"0000", "00000"}, []string{"000", "000000", "0000 AA"}},
		{SemVer(), IsSemVer, nil, []string{"0.0.0", "1.2.3-rc.1+build.007", "999999999999.0.0", "1.2.3-01a"}, []string{"1.2", "01.2.3", "1.2.3-01", "1.2.3+", "1.2.3-K"}},
		{Slug(), IsSlug, nil, []string{"Sample-42", "0"}, []string{"sample_42", "sample--test", "-sample"}},
		{SnakeCase(), IsSnakeCase, nil, []string{"sample_value", "été_test"}, []string{"sample__value", "sample_42", "sample_Value"}},
		{TitleCase(), IsTitleCase, nil, []string{"Sample Value", "Élan 42", "Sample\tvalue"}, []string{"", "Sample value", "Sample  Value", " Sample", "Sample\xff"}},
		{ULID(), IsULID, nil, []string{strings.Repeat("0", 26), "7" + strings.Repeat("z", 25), "A" + strings.Repeat("0", 25)}, []string{"8" + strings.Repeat("0", 25), "9" + strings.Repeat("0", 25), "I" + strings.Repeat("0", 25), "0", "0" + strings.Repeat("U", 25)}},
		{Uppercase(), IsUppercase, nil, []string{"", "É SAMPLE 42"}, []string{"é", "ABc", "FUßBALL", "\xff"}},
		{Username(), IsUsername, nil, []string{"Sample_42-test", "x"}, []string{"0sample", "sample__test", "sample-", "échantillon"}},
		{VIN(), func(v string) bool { return IsVIN(v) }, nil, []string{strings.Repeat("0", 17), "ZZZZZZZZ0ZZZZZZZZ"}, []string{strings.Repeat("0", 16), "IZZZZZZZ0ZZZZZZZZ", "zzzzzzzz0zzzzzzzz"}},
	}

	var wantNames []string
	for _, tc := range cases {
		name := tc.checker.Name()
		wantNames = append(wantNames, name)
		t.Run(name, func(t *testing.T) {
			byName, err := ByName(strings.ToUpper(name), tc.params...)
			if err != nil || byName.Name() != name {
				t.Fatalf("ByName(%q) = %q, %v", name, byName.Name(), err)
			}
			for _, group := range []struct {
				values []string
				want   bool
			}{{tc.valid, true}, {tc.invalid, false}} {
				for _, value := range group.values {
					if got := tc.checker.IsValid(value); got != group.want {
						t.Errorf("constructor check for %q = %t, want %t", value, got, group.want)
					}
					if got := tc.helper(value); got != group.want {
						t.Errorf("helper check for %q = %t, want %t", value, got, group.want)
					}
					if got := byName.IsValid(value); got != group.want {
						t.Errorf("registry check for %q = %t, want %t", value, got, group.want)
					}
				}
			}
		})
	}
	slices.Sort(wantNames)
	if len(wantNames) != 42 || !slices.Equal(RuleNames(), wantNames) {
		t.Errorf("RuleNames() = %v, want %v", RuleNames(), wantNames)
	}
}
