// Package prefixedid provides UUIDs with application-defined prefixes.
package prefixedid

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gofrs/uuid/v5"
)

// ErrInvalidID indicates an invalid prefix, ID string, or generator.
var ErrInvalidID = errors.New("invalid prefixed id")

// Prefix supplies a fixed prefix of 2 to 4 bytes from its zero value.
type Prefix interface {
	Prefix() string
}

// ID is a UUID with the prefix supplied by P. Its zero value holds uuid.Nil.
type ID[P Prefix] struct { //nolint:recvcheck // Only UnmarshalJSON mutates the receiver.
	uuid uuid.UUID
}

// New validates the prefix and generates a version 4 UUID.
func New[P Prefix](generator uuid.Generator) (ID[P], error) {
	err := validatePrefix(prefixOf[P]())
	if err != nil {
		return ID[P]{}, err
	}
	if generator == nil {
		return ID[P]{}, fmt.Errorf("%w: uuid generator is required", ErrInvalidID)
	}
	value, err := generator.NewV4()
	if err != nil {
		return ID[P]{}, err
	}
	if value.IsNil() {
		return ID[P]{}, fmt.Errorf("%w: uuid generator returned a nil UUID", ErrInvalidID)
	}
	return FromUUID[P](value), nil
}

// Parse reads a prefixed UUID string using the prefix supplied by P.
func Parse[P Prefix](value string) (ID[P], error) {
	prefix := prefixOf[P]()
	err := validatePrefix(prefix)
	if err != nil {
		return ID[P]{}, err
	}
	if value == "" {
		return ID[P]{}, fmt.Errorf("%w: is required", ErrInvalidID)
	}
	expectedLength := len(prefix) + len(uuid.Nil.String())
	if len(value) != expectedLength {
		return ID[P]{}, fmt.Errorf("%w: string must be exactly %d bytes long", ErrInvalidID, expectedLength)
	}
	rawUUID, ok := strings.CutPrefix(value, prefix)
	if !ok {
		return ID[P]{}, fmt.Errorf("%w: must start with %s", ErrInvalidID, prefix)
	}
	parsed, err := uuid.FromString(rawUUID)
	if err != nil {
		return ID[P]{}, fmt.Errorf("%w: must be a valid UUID prefixed with %s", ErrInvalidID, prefix)
	}
	return FromUUID[P](parsed), nil
}

// FromUUID wraps a UUID, including uuid.Nil, and assumes P supplies a valid prefix.
func FromUUID[P Prefix](value uuid.UUID) ID[P] {
	return ID[P]{uuid: value}
}

func prefixOf[P Prefix]() string {
	var prefix P
	return prefix.Prefix()
}

func validatePrefix(prefix string) error {
	if len(prefix) < 2 || len(prefix) > 4 {
		return fmt.Errorf("%w: prefix must be 2 to 4 bytes long", ErrInvalidID)
	}
	return nil
}

// UUID returns the underlying UUID.
func (id ID[P]) UUID() uuid.UUID {
	return id.uuid
}

// String returns the prefix followed by the canonical UUID string.
func (id ID[P]) String() string {
	return prefixOf[P]() + id.uuid.String()
}

// IsNil reports whether the underlying UUID is nil.
func (id ID[P]) IsNil() bool {
	return id.uuid.IsNil()
}

// MarshalJSON encodes the ID as a JSON string.
func (id ID[P]) MarshalJSON() ([]byte, error) {
	prefix := prefixOf[P]()
	err := validatePrefix(prefix)
	if err != nil {
		return nil, err
	}
	return json.Marshal(prefix + id.uuid.String())
}

// UnmarshalJSON decodes a JSON string and validates the prefix supplied by P.
func (id *ID[P]) UnmarshalJSON(data []byte) error {
	var value string
	err := json.Unmarshal(data, &value)
	if err != nil {
		return err
	}
	parsed, err := Parse[P](value)
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}
