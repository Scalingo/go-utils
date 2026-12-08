# Package `prefixedid`

Use `github.com/Scalingo/go-utils/prefixedid` to represent an application-defined
prefix followed immediately by a UUID, such as
`pn-650987e6-f10c-4540-8f4d-691487ac1e8b`.

- `New("pn-", uuid.DefaultGenerator)` generates a version 4 UUID with a
  prefix of 2 to 4 bytes, including any separator.
- `Parse("pn-", input)` validates the expected prefix and parses the UUID.
- `FromUUID("pn-", value)` adds a prefix to an existing UUID. It also accepts
  `uuid.Nil` for optional IDs and returns an error for an invalid prefix.
- `String()` returns the full ID and `UUID()` returns the underlying UUID.

The `uuid` package is `github.com/gofrs/uuid/v5`. IDs marshal as JSON strings.
Before unmarshaling into a new ID, initialize it with the expected prefix
using `prefixedid.FromUUID("pn-", uuid.Nil)`.
