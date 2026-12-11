# Package `prefixedid`

Use `github.com/Scalingo/go-utils/prefixedid` for typed UUIDs such as
`prj-650987e6-f10c-4540-8f4d-691487ac1e8b`.

## Define an ID type

Define one prefix type per kind of ID. Its zero value must return a fixed
prefix of 2 to 4 bytes, including any separator.

## Use an ID

- `New[projectPrefix](uuid.DefaultGenerator)` generates a v4 UUID.
- `Parse[projectPrefix](input)` validates and parses a prefixed string.
- `FromUUID[projectPrefix](value)` wraps an existing UUID.
- `String()` returns the prefixed ID, `UUID()` returns the UUID, and
  `IsNil()` reports whether the UUID is all zeros.

```go
func projectPath(id ProjectID) string {
	return "/projects/" + id.String()
}

// At the call site
path := projectPath(projectID)
```

JSON uses the prefixed string. Decode into a zero-value `ProjectID` with
`json.Unmarshal(data, &id)`. The decoder checks for `prj-`.

## Example

Run [the example](examples/projectid) from the module directory with
`go run ./examples/projectid`.

### `project_id.go`

```go
package main

import (
	"github.com/gofrs/uuid/v5"

	"github.com/Scalingo/go-utils/prefixedid"
)

type projectPrefix struct{}

func (projectPrefix) Prefix() string { return "prj-" }

// ProjectID identifies a project.
type ProjectID = prefixedid.ID[projectPrefix]

// NewProjectID generates a project ID.
func NewProjectID(generator uuid.Generator) (ProjectID, error) {
	return prefixedid.New[projectPrefix](generator)
}

// NewProjectIDFromPrefixedString parses a project ID.
func NewProjectIDFromPrefixedString(value string) (ProjectID, error) {
	return prefixedid.Parse[projectPrefix](value)
}

// NewProjectIDFromUUID wraps an existing UUID as a project ID.
func NewProjectIDFromUUID(value uuid.UUID) ProjectID {
	return prefixedid.FromUUID[projectPrefix](value)
}
```

### `main.go`

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/gofrs/uuid/v5"
)

func main() {
	projectID, err := NewProjectID(uuid.DefaultGenerator)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Generated: %s\n", projectID)

	parsed, err := NewProjectIDFromPrefixedString(projectID.String())
	if err != nil {
		log.Fatal(err)
	}
	if parsed != projectID {
		log.Fatalf("parsing returned %s, expected %s", parsed, projectID)
	}
	fmt.Printf("Parsed from string: %s\n", parsed)

	wrapped := NewProjectIDFromUUID(projectID.UUID())
	if wrapped != projectID {
		log.Fatalf("wrapping returned %s, expected %s", wrapped, projectID)
	}
	fmt.Printf("Wrapped from UUID: %s\n", wrapped)

	encoded, err := json.Marshal(projectID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON: %s\n", encoded)

	var decoded ProjectID
	fmt.Printf("Zero value is nil: %t\n", decoded.IsNil())
	err = json.Unmarshal(encoded, &decoded)
	if err != nil {
		log.Fatal(err)
	}
	if decoded != projectID {
		log.Fatalf("JSON round trip returned %s, expected %s", decoded, projectID)
	}
	fmt.Printf("Decoded from JSON: %s\n", decoded)
}
```
