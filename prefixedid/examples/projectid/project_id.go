package main

import (
	"github.com/gofrs/uuid/v5"

	"github.com/Scalingo/go-utils/prefixedid"
)

const projectIDPrefix = "prj-"

// ProjectID identifies a project.
type ProjectID struct {
	prefixedid.ID
}

// NewProjectID generates a project ID.
func NewProjectID(generator uuid.Generator) (ProjectID, error) {
	id, err := prefixedid.New(projectIDPrefix, generator)
	if err != nil {
		return ProjectID{}, err
	}
	return ProjectID{ID: id}, nil
}

// NewProjectIDFromPrefixedString parses a project ID.
func NewProjectIDFromPrefixedString(value string) (ProjectID, error) {
	id, err := prefixedid.Parse(projectIDPrefix, value)
	if err != nil {
		return ProjectID{}, err
	}
	return ProjectID{ID: id}, nil
}

// NewProjectIDFromUUID wraps a UUID, including uuid.Nil for optional IDs.
func NewProjectIDFromUUID(value uuid.UUID) ProjectID {
	// FromUUID only validates the prefix, and projectIDPrefix is valid.
	id, _ := prefixedid.FromUUID(projectIDPrefix, value)
	return ProjectID{ID: id}
}

// UnmarshalJSON decodes a project ID using the project prefix.
func (id *ProjectID) UnmarshalJSON(data []byte) error {
	parsed := NewProjectIDFromUUID(uuid.Nil)
	err := parsed.ID.UnmarshalJSON(data)
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}
