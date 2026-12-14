# Security

Trust boundaries, denial-of-service protections, and application responsibilities when validating untrusted input with `laravel-go-validation`.

## Reporting vulnerabilities

Report security issues privately using GitHub Private Vulnerability Reporting as described in the [Security policy](../SECURITY.md).

## What this package enforces

- **Linear-time regular expressions:** All compiled regular expressions use Go's RE2 `regexp` engine, avoiding catastrophic backtracking on crafted inputs.
- **Bounded work on identifier and domain inputs:** Fixed-length rules (`IBAN`, `AustrianInsuranceNumber`, `ISBN`, `ISRC`) scan into stack-allocated buffers and stop as soon as significant bytes exceed the maximum valid length. `DomainName` rejects inputs over 4,096 bytes before invoking `golang.org/x/net/idna`.
- **Safe custom delimiters:** `WithLanguageTagDelimiter` escapes the caller-supplied delimiter with `regexp.QuoteMeta` before compiling, and fails closed if compilation fails.
- **Strict full-string matching:** Regex-backed rules anchor strictly to the full string without accepting trailing `\n`. `DataURI` validates the entire base64 payload after the comma.
- **Fail-closed defaults:** Zero-value `Checker` and `laravelvalidation.Rule` values always reject input. `ByName`, `NewCountryCode`, and `NewCurrencyCode` return explicit sentinel errors on invalid names or options. `Lowercase`, `Uppercase`, `TitleCase`, and `DomainName` reject invalid UTF-8.
- **No secret reflection in errors:** Failure messages return only the configured template with `:attribute`, never echoing raw IBANs, card numbers, JWTs, or other submitted values.
- **Fuzz testing:** Nine native Go fuzz targets (`FuzzHTMLClean`, `FuzzDataURI`, `FuzzDomainName`, `FuzzIBAN`, `FuzzLanguageTag`, `FuzzPostalCode`, `FuzzSemVer`, `FuzzCIDR`, `FuzzAllRules`) run against committed seed corpora in CI.

## What your application must still do

- **Verify JWT signatures and claims:** `JWT()` checks only that a string has three base64url-like segments separated by dots. Always verify cryptographic signatures, `exp`, `nbf`, `iss`, and `aud` with a dedicated JWT verification library before trusting any token.
- **Escape HTML contextually:** `HTMLClean()` rejects NUL bytes and `<` followed by any non-ASCII-whitespace byte or end of string. It is not a substitute for contextual output escaping (`html/template`) or an HTML sanitizer when rendering untrusted strings in HTML, attributes, URLs, or scripts.
- **Restrict Data URI media types and sizes:** Always use `DataURIMediaTypes(...)` with an explicit safe allowlist (for example `"image/png"`, `"image/jpeg"`) instead of unrestricted `DataURI()` when accepting untrusted data URIs, and never serve untrusted `text/html` or `image/svg+xml` data URIs inline in a browser origin.
- **Enforce HTTP body limits:** Configure request body size limits in Laravel for Go before validation runs so unbounded `Base64`, `DataURI`, or `HTMLClean` payloads cannot exhaust memory.
- **Treat payment checksums as syntax checks only:** `CreditCard()` and `IBAN()` validate checksums and structure only; they do not prove account ownership or payment authorization.

See the internal [Threat model](../design/threat-model.md) for the complete asset and mitigation matrix.
