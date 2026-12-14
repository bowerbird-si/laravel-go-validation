# Threat model

`laravel-go-validation` validates untrusted user strings against 42 standalone format and checksum rules (IBAN, BIC, credit cards, ISBN, EAN/GTIN, VIN, ULID, SemVer, CIDR, domain names, data URIs, postal codes, language tags, MIME types, HTML cleanliness, JWT syntax, and more) in Go and Laravel for Go.

## Trust boundaries

| Trusted | Untrusted |
| --- | --- |
| Application configuration, rule selection, allowlists (media types, country codes, allowed lengths), and custom message templates | Field values submitted in HTTP requests, JSON payloads, query strings, form fields, and referenced sibling fields (such as a postal-code country field) |
| Bundled ISO 3166-1, ISO 639-1, ISO 4217, IBAN length, and postal-code tables | Arbitrary user strings passed to `IsValid`, `Is*`, `ByName`, or `laravelvalidation` rules |

Adversaries:

- A remote caller submitting oversized, deeply repeated, non-UTF-8, NUL-bearing, or newline-terminated strings to trigger CPU exhaustion, memory exhaustion, panics, or injection past validation.
- A remote caller submitting format-valid but unauthenticated tokens (such as an unsigned or forged JWT), unescaped HTML fragments, or unexpected media types in data URIs expecting the format validator to enforce cryptographic or rendering safety.

## Assets

- Server CPU and memory availability: every rule must complete in bounded linear time without catastrophic backtracking or unbounded allocations on adversarial input.
- Validation integrity: rules must fail closed on invalid configuration, unknown rule names, non-string form inputs, oversized domain inputs, invalid UTF-8, or trailing newlines.
- Confidentiality of submitted values: validation errors and rule failures must return only configured message templates (with `:attribute`), never echoing raw secrets, card numbers, IBANs, or tokens into error messages.

## Threats and mitigations

| Threat | Mitigation | Where |
| --- | --- | --- |
| Regular expression denial of service (ReDoS) on adversarial input | All compiled expressions use Go's RE2 `regexp` engine, which runs in guaranteed linear time $O(n)$ with no backtracking. | `rules_*.go` |
| Regex injection or panic via custom `LanguageTag` delimiter | `WithLanguageTagDelimiter` escapes the caller-supplied delimiter with `regexp.QuoteMeta` before compiling, and fails closed if compilation fails. | `rules_language.go` |
| Memory or CPU exhaustion from oversized inputs to identifier and IDNA rules | Fixed-length rules (`IBAN`, `AustrianInsuranceNumber`, `ISBN`, `ISRC`) scan into stack-allocated buffers and stop immediately once significant bytes exceed the maximum valid length. `DomainName` rejects inputs over 4096 bytes before invoking `golang.org/x/net/idna`. | `rules_helpers.go`, `rules_financial.go`, `rules_identifiers.go`, `rules_web.go` |
| Trailing newline or payload smuggling past format validation | All regex rules anchor strictly to the full string without accepting trailing `\n`. `DataURI` validates the entire base64 payload after the comma, rejecting trailing lines or garbage. | `rules_helpers.go`, `rules_web.go`, `rules_*.go` |
| Unverified cryptographic claims on `JWT` or `CreditCard` | `JWT` checks only three base64url-like segments separated by dots; `CreditCard` checks only length (13–19) and Luhn checksum. Neither verifies cryptographic signatures, issuer claims, expiration, or payment authorization. Documented clearly in `docs/security.md`. | `rules_web.go`, `rules_financial.go`, `docs/security.md` |
| Cross-site scripting via `HTMLClean` or `DataURI` | `HTMLClean` rejects NUL bytes and `<` followed by any non-ASCII-whitespace byte or EOF. `DataURI` validates syntax and optional media-type allowlists; callers must still apply contextual HTML escaping and restrict allowed MIME types before rendering or serving content. | `htmlclean.go`, `rules_web.go`, `docs/security.md` |
| Panic or silent pass on unknown rules, invalid options, or invalid UTF-8 | `ByName`, `NewCountryCode`, and `NewCurrencyCode` return explicit sentinel errors (`ErrUnknownRule`, `ErrInvalidFormat`, `ErrInvalidOption`). `Checker.IsValid` returns `false` on a zero-value checker. `Lowercase`, `Uppercase`, `TitleCase`, and `DomainName` reject invalid UTF-8. | `validation.go`, `errors.go`, `registry.go`, `rules_codes.go`, `rules_text.go`, `rules_web.go` |
| Fuzzing coverage of untrusted-input parsers | Nine native Go fuzz targets (`FuzzHTMLClean`, `FuzzDataURI`, `FuzzDomainName`, `FuzzIBAN`, `FuzzLanguageTag`, `FuzzPostalCode`, `FuzzSemVer`, `FuzzCIDR`, `FuzzAllRules`) with committed seed corpora under `testdata/fuzz/` verify panic-freedom and core invariants. | `fuzz_test.go`, `testdata/fuzz/` |

## Assumptions

- Applications enforce HTTP request body size limits in Laravel for Go before request validation runs.
- Callers verify JWT signatures and claims with a dedicated JWT library after syntax validation.
- Callers escape output contextually when rendering user-supplied strings in HTML, attributes, URLs, or scripts, even when `HTMLClean` passes.

## Pre-release verification

Before releasing, run `scripts/kit ci`, full conformance tests against the pinned PHP fixtures, all Go fuzz targets over their seed corpora, an independent `review-port` audit, and an independent security review.
