# Package `prefixedid`

Use `github.com/Scalingo/go-utils/prefixedid` to represent an application-defined
prefix followed immediately by a UUID, such as
`pn-650987e6-f10c-4540-8f4d-691487ac1e8b`.

- `New("pn-", uuid.DefaultGenerator)` generates a version 4 UUID with a
  prefix of 2 to 4 bytes, including any separator.
- `Parse("pn-", input)` validates the expected prefix and parses the UUID.
- `FromUUID("pn-", value)` adds a prefix to an existing UUID. It also accepts
  `uuid.Nil` for optional IDs.
- `String()` returns the full ID and `UUID()` returns the underlying UUID.

The `uuid` package is `github.com/gofrs/uuid/v5`. IDs marshal as JSON strings.
Before unmarshaling into a new ID, initialize it with the expected prefix
using `prefixedid.FromUUID("pn-", uuid.Nil)`.

## Example Usage

The runnable [ProjectID example](examples/projectid) generates a project ID,
recreates it from a prefixed string and a UUID, and verifies a JSON round trip.

From the `prefixedid` module directory, run

```sh
go run ./examples/projectid
```

Define a new type of prefixed ID, such as a ProjectID with the prefix `prj-[uuid]`

```go
package domain

import (
  "github.com/gofrs/uuid/v5"
  "github.com/Scalingo/go-utils/prefixedid"
)

// projectIDPrefix is the prefix for all project IDs.
// We have a custom type ProjectID for the internal code
// We communicate with the outside world using strings prefixed with "prj-" (for "project").
const projectIDPrefix = "prj-"

type ProjectID struct {
  prefixedid.ID
}

func NewProjectID(uuidGenerator uuid.Generator) (ProjectID, error) {
  id, err := prefixedid.New(projectIDPrefix, uuidGenerator)
  if err != nil {
    return ProjectID{}, err
  }
  return ProjectID{id}, nil
}

func NewProjectIDFromPrefixedString(str string) (ProjectID, error) {
  id, err := prefixedid.Parse(projectIDPrefix, str)
  if err != nil {
    return ProjectID{}, err
  }
  return ProjectID{id}, nil
}

// NewProjectIDFromUUID creates a new ProjectID from a UUID.
// We purposefully allow nil UUIDs to be passed in, as we want to be able to create a ProjectID with a nil UUID.
func NewProjectIDFromUUID(in uuid.UUID) ProjectID {
  // We know the projectIDPrefix is valid, so we can safely ignore the error.
  newPrefixedID, _ := prefixedid.FromUUID(projectIDPrefix, in)
  return ProjectID{newPrefixedID}
}

// UnmarshalJSON implements the json.Unmarshaler interface for ProjectID.
func (id *ProjectID) UnmarshalJSON(data []byte) error { 
  // We know the projectIDPrefix is valid and the UUID is nil, so we can safely ignore the error.
  parsed, _ := prefixedid.FromUUID(projectIDPrefix, uuid.Nil)
  if err := parsed.UnmarshalJSON(data); err != nil {
    return err
  }
  id.ID = parsed
  return nil
}

```
