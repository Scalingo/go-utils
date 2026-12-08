// Package prefixedid provides UUIDs with application-defined prefixes.
package prefixedid

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gofrs/uuid/v5"
)

// ErrInvalidID indicates invalid prefixed ID input.
var ErrInvalidID = errors.New("invalid prefixed id")

// ID combines a prefix with a UUID.
type ID struct { //nolint:recvcheck // Only UnmarshalJSON mutates the receiver.
	prefix string
	uuid   uuid.UUID
}

// New generates a version 4 UUID with a prefix of 2 to 4 bytes.
func New(prefix string, generator uuid.Generator) (ID, error) {
	err := validatePrefix(prefix)
	if err != nil {
		return ID{}, err
	}
	if generator == nil {
		return ID{}, fmt.Errorf("%w: uuid generator is required", ErrInvalidID)
	}
	value, err := generator.NewV4()
	if err != nil {
		return ID{}, err
	}
	if value.IsNil() {
		return ID{}, fmt.Errorf("%w: uuid generator returned a nil UUID", ErrInvalidID)
	}
	return ID{prefix: prefix, uuid: value}, nil
}

// Parse reads a prefixed UUID string using the expected prefix of 2 to 4 bytes.
func Parse(prefix, value string) (ID, error) {
	err := validatePrefix(prefix)
	if err != nil {
		return ID{}, err
	}
	if value == "" {
		return ID{}, fmt.Errorf("%w: is required", ErrInvalidID)
	}
	uuidLength := len(uuid.Nil.String())
	if len(value) != len(prefix)+uuidLength {
		return ID{}, fmt.Errorf("%w: string must be exactly %d bytes long", ErrInvalidID, len(prefix)+uuidLength)
	}
	rawUUID, ok := strings.CutPrefix(value, prefix)
	if !ok {
		return ID{}, fmt.Errorf("%w: must start with %s", ErrInvalidID, prefix)
	}
	parsed, err := uuid.FromString(rawUUID)
	if err != nil {
		return ID{}, fmt.Errorf("%w: must be a valid UUID prefixed with %s", ErrInvalidID, prefix)
	}
	return ID{prefix: prefix, uuid: parsed}, nil
}

// FromUUID combines a prefix of 2 to 4 bytes with an existing UUID.
// It accepts uuid.Nil for optional IDs and can initialize the expected prefix for JSON decoding.
func FromUUID(prefix string, value uuid.UUID) (ID, error) {
	err := validatePrefix(prefix)
	if err != nil {
		return ID{}, err
	}
	return ID{prefix: prefix, uuid: value}, nil
}

func validatePrefix(prefix string) error {
	if len(prefix) < 2 || len(prefix) > 4 {
		return fmt.Errorf("%w: prefix must be 2 to 4 bytes long", ErrInvalidID)
	}
	return nil
}

// UUID returns the underlying UUID.
func (id ID) UUID() uuid.UUID {
	return id.uuid
}

// String returns the prefix followed by the canonical UUID string.
func (id ID) String() string {
	return id.prefix + id.uuid.String()
}

// IsNil reports whether the underlying UUID is nil.
func (id ID) IsNil() bool {
	return id.uuid.IsNil()
}

// MarshalJSON encodes the ID as a JSON string.
func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.String())
}

// UnmarshalJSON decodes a JSON string using the receiver's expected prefix.
// Initialize the receiver with FromUUID before decoding into a new ID.
func (id *ID) UnmarshalJSON(data []byte) error {
	var value string
	err := json.Unmarshal(data, &value)
	if err != nil {
		return err
	}
	parsed, err := Parse(id.prefix, value)
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}
