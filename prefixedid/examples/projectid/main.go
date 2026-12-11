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
