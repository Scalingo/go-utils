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
