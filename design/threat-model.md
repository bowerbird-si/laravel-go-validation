# Threat model

`laravel-go-validation` validates untrusted user strings against 42 standalone format and checksum rules (IBAN, BIC, credit cards, ISBN, EAN/GTIN, VIN, ULID, SemVer, CIDR, domain names, data URIs, postal codes, language tags, MIME types, HTML cleanliness, JWT syntax, and more) in Go and Laravel for Go.

## Trust boundaries

| Trusted | Untrusted |
| --- | --- |
| Application configuration, rule selection (including `ByName` rule names and option parameters), allowlists (media types, country codes, allowed lengths), and custom message templates | Field values submitted in HTTP requests, JSON payloads, query strings, form fields, and referenced sibling fields (such as a postal-code country field) |
| Bundled ISO 3166-1, ISO 639-1, ISO 4217, IBAN length, and postal-code tables | Arbitrary user strings passed to `IsValid`, `Is*`, or `laravelvalidation` rules |

Adversaries:

- A remote caller submitting oversized, deeply repeated, non-UTF-8, NUL-bearing, or newline-terminated strings to trigger CPU exhaustion, memory exhaustion, panics, or injection past validation.
- A remote caller submitting format-valid but unauthenticated tokens (such as an unsigned or forged JWT), unescaped HTML fragments, or unexpected media types in data URIs expecting the format validator to enforce cryptographic or rendering safety.

## Assets

- Server CPU and memory availability: every rule must complete in linear time without catastrophic regex backtracking on adversarial input.
- Validation integrity: rules must fail closed on invalid configuration errors, unknown rule names, non-string form inputs, oversized or control-bearing domain names, and malformed inputs within each rule's documented contract.
- Confidentiality of submitted values: validation failures and configuration errors must never echo raw secrets, card numbers, IBANs, tokens, or unvalidated inputs into error messages.

## Threats and mitigations

| Threat | Mitigation | Where |
| --- | --- | --- |
| Regular expression denial of service (ReDoS) on adversarial input | All compiled expressions use Go's RE2 `regexp` engine, which runs in guaranteed linear time $O(n)$ with no backtracking. | `rules_*.go` |
| Regex injection or panic via custom `LanguageTag` delimiter | `WithLanguageTagDelimiter` escapes the caller-supplied delimiter with `regexp.QuoteMeta` before compiling, and fails closed if compilation fails. | `rules_language.go` |
| Memory or CPU exhaustion from oversized inputs | `DomainName` rejects inputs over 4,096 bytes before invoking `golang.org/x/net/idna`. `Base64`, `HTMLClean`, `Luhn`, and `ISIN` scan without allocating decoded or expanded payloads. `IBAN`, `AustrianInsuranceNumber`, `ISBN`, and `ISRC` collect significant bytes into fixed stack buffers and stop once the valid length is exceeded (while still scanning ignored characters across the input). Unicode `Lowercase` and `Uppercase` allocate proportionally to non-ASCII input length; applications must bound request and standalone field sizes. | `rules_helpers.go`, `rules_financial.go`, `rules_identifiers.go`, `rules_text.go`, `rules_web.go` |
| Control bytes or trailing newlines in identifiers and hostnames | `DomainName` rejects ASCII control bytes (`< 0x20` and `0x7f`, including NUL) before IDNA conversion and validates ASCII label syntax (`[a-z0-9-]`, no leading/trailing `-`) on every converted label including A-labels (`xn--`). Regex-backed rules anchor strictly to the string presented to the regex without accepting trailing `\n`, and `;base64` `DataURI` validates the full payload after the comma. Rules that intentionally preprocess or accept free text behave per their documented contracts: non-base64 `DataURI` treats payload bytes after `,` as opaque; `ISBN` checks length and checksum, and `ISRC` checks length and format, after discarding bytes outside their accepted alphabets (so `ISRC` ignores a trailing `\n` during filtering); `Lowercase`, `Uppercase`, and `HTMLClean` permit valid text containing whitespace or newlines; `HTMLClean` checks bytes for NUL and `<` followed by non-ASCII-whitespace or EOF rather than UTF-8 validity. | `rules_web.go`, `rules_identifiers.go`, `rules_text.go`, `htmlclean.go` |
| Unverified cryptographic claims on `JWT` or `CreditCard` | `JWT` checks only three base64url-like segments separated by dots; `CreditCard` checks only length (13–19) and Luhn checksum. Neither verifies cryptographic signatures, issuer claims, expiration, or payment authorization. Documented in `docs/security.md`. | `rules_web.go`, `rules_financial.go`, `docs/security.md` |
| IBAN character contract differences between `string` and typed `iban.IBAN` fields | String IBAN validation (`validation.IBAN`, `laravelvalidation.IBAN()` on `string` fields) strips ASCII spaces only, checks 111 country lengths, rejects non-alphanumerics, and verifies mod-97 (without country BBAN layout checks). Typed `iban.IBAN` fields in `laravelvalidation` are parsed during binding by `laravel-go-iban` before `IBAN()` verifies `!value.IsZero()`. Documented separately in `README.md`, `docs/laravel.md`, and `docs/security.md`. | `rules_financial.go`, `laravelvalidation/rule.go`, `laravelvalidation/package_test.go` |
| Cross-site scripting via `HTMLClean` or `DataURI` | `HTMLClean` rejects NUL bytes and `<` followed by any non-ASCII-whitespace byte or EOF. `DataURI` validates the header, optional media-type allowlist, and (for `;base64`) canonical base64 encoding; non-base64 payloads are opaque and callers must decode, bound, and verify content bytes and apply contextual HTML escaping before rendering or serving content. | `htmlclean.go`, `rules_web.go`, `docs/security.md` |
| Panic, silent pass, or input reflection on invalid options or unknown rules | `ByName` returns static `ErrUnknownRule` without quoting the supplied name; `NewCountryCode` and `NewCurrencyCode` return `ErrInvalidFormat` or `ErrInvalidOption`. `Checker.IsValid` and `laravelvalidation.Rule.Validate` fail closed on zero values. `PostalCode` ignores unknown country codes while still matching known ones in the same list (an empty or all-unknown list rejects all inputs). `DomainName`, `Lowercase`, `Uppercase`, and `TitleCase` reject invalid UTF-8. | `validation.go`, `errors.go`, `registry.go`, `rules_codes.go`, `rules_postalcode.go`, `rules_text.go`, `rules_web.go`, `laravelvalidation/rule.go` |
| Fuzzing coverage of untrusted-input parsers | Nine native Go fuzz targets (`FuzzHTMLClean`, `FuzzDataURI`, `FuzzDomainName`, `FuzzIBAN`, `FuzzLanguageTag`, `FuzzPostalCode`, `FuzzSemVer`, `FuzzCIDR`, `FuzzAllRules`) with committed seed corpora under `testdata/fuzz/` verify panic-freedom and parser invariants. | `fuzz_test.go`, `testdata/fuzz/` |

## Assumptions

- Applications enforce HTTP request body size limits in Laravel for Go and field length limits in standalone Go callers before calling rules on untrusted input.
- Rule selection (`ByName` names and option parameters) is trusted application or schema configuration.
- Callers verify JWT signatures and claims with a dedicated JWT library after syntax validation.
- Callers escape output contextually when rendering user-supplied strings in HTML, attributes, URLs, or scripts, even when `HTMLClean` passes, and validate decoded `DataURI` bytes and size before serving them.

## Pre-release verification

Before releasing, run `scripts/kit ci`, full conformance tests against the pinned PHP fixtures, all Go fuzz targets over their seed corpora and active fuzz runs, an independent `review-port` audit, and an independent security review.
