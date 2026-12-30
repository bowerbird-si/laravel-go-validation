# Security

Trust boundaries, denial-of-service protections, and application responsibilities when validating untrusted input with `laravel-go-validation`.

## Reporting vulnerabilities

Report security issues privately using GitHub Private Vulnerability Reporting as described in the [Security policy](../SECURITY.md).

## What this package enforces

- **Linear-time regular expressions:** All compiled regular expressions use Go's RE2 `regexp` engine, avoiding catastrophic backtracking on crafted inputs.
- **Bounded domain and identifier work:** `DomainName` rejects inputs over 4,096 bytes and ASCII control bytes (`< 0x20` and `0x7f`, including NUL) before invoking `golang.org/x/net/idna`, and checks ASCII label syntax on every converted label including A-labels (`xn--`). `Base64`, `HTMLClean`, `Luhn`, and `ISIN` scan without allocating decoded or expanded payloads. `IBAN`, `AustrianInsuranceNumber`, `ISBN`, and `ISRC` collect significant bytes into fixed stack buffers and stop once the valid length is exceeded.
- **Safe custom delimiters:** `WithLanguageTagDelimiter` escapes the caller-supplied delimiter with `regexp.QuoteMeta` before compiling, and fails closed if compilation fails.
- **Strict end-of-string matching on regex rules:** Regex-backed rules anchor strictly to the string presented to the regex without accepting trailing `\n` (note that `ISRC` strips non-alphanumeric bytes before matching its format regex). `;base64` `DataURI` validates the full base64 payload after the comma.
- **Scoped UTF-8 and configuration checks:** `DomainName`, `Lowercase`, `Uppercase`, and `TitleCase` reject invalid UTF-8. Zero-value `Checker` and `laravelvalidation.Rule` values always reject input. `ByName`, `NewCountryCode`, and `NewCurrencyCode` return explicit sentinel errors (`ErrUnknownRule`, `ErrInvalidFormat`, `ErrInvalidOption`) without echoing raw inputs. `PostalCode` ignores unknown country codes while checking known ones in the same list, and rejects all inputs when no known country code is supplied.
- **No secret reflection in errors:** Validation failure messages return only the configured template with `:attribute`, never echoing raw IBANs, card numbers, JWTs, or other submitted values.
- **Fuzz testing:** Eleven native Go fuzz targets (`FuzzHTMLClean`, `FuzzDataURI`, `FuzzDomainName`, `FuzzIBAN`, `FuzzLanguageTag`, `FuzzPostalCode`, `FuzzSemVer`, `FuzzCIDR`, `FuzzAllRules`, `FuzzIdentifierOptions`, `FuzzSubmittedFields`) run against committed seed corpora in CI.

## What your application must still do

- **Enforce input size limits:** Configure HTTP request body limits in Laravel for Go and apply field-length limits in standalone Go callers before calling rules. While `DomainName` caps input at 4,096 bytes, `IBAN`/`ISBN`/`ISRC` still scan skipped characters across the input and non-ASCII Unicode `Lowercase`/`Uppercase` checks allocate proportionally to input length.
- **Do not treat preprocessing rules as raw-string sanitizers:** `ISBN` (length and checksum) and `ISRC` (length and format) discard bytes outside their accepted alphabets before checking; `HTMLClean` checks for NUL bytes and `<` followed by non-ASCII-whitespace or EOF without rejecting invalid UTF-8 or newlines; `Lowercase` and `Uppercase` accept valid UTF-8 containing whitespace or newlines. Normalize or reject control characters separately before reusing raw input in headers, logs, or single-line identifiers.
- **Inspect and verify decoded `DataURI` content:** Without `;base64`, `DataURI` checks only the `data:` header (optional MIME type and parameters) and treats everything after `,` as opaque text (raw characters and malformed percent-escapes are not parsed). Always use `DataURIMediaTypes(...)` with an explicit safe allowlist (for example `"image/png"`, `"image/jpeg"`), verify decoded byte size and actual file content before storing or serving uploads as images, and never serve untrusted `text/html` or `image/svg+xml` data URIs inline in a browser origin.
- **Choose the IBAN field type intentionally:** `laravelvalidation.IBAN()` on a `string` field rejects formatting characters other than ASCII spaces and verifies length and mod-97 without country BBAN layout checks. On a typed `iban.IBAN` field, `laravel-go-iban` parses and strips punctuation during binding before `IBAN()` checks `!value.IsZero()`. Bind as a `string` first if you need to reject hyphens or an `IBAN` prefix on the raw HTTP input.
- **Verify JWT signatures and claims:** `JWT()` checks only that a string has three base64url-like segments separated by dots. Always verify cryptographic signatures, `exp`, `nbf`, `iss`, and `aud` with a dedicated JWT verification library before trusting any token.
- **Escape HTML contextually:** `HTMLClean()` is not a substitute for contextual output escaping (`html/template`) or an HTML sanitizer when rendering untrusted strings in HTML, attributes, URLs, or scripts.
- **Treat payment checksums as syntax checks only:** `CreditCard()` and `IBAN()` validate checksums and structure only; they do not prove account ownership or payment authorization.

See the internal [Threat model](../design/threat-model.md) for the complete asset and mitigation matrix.
