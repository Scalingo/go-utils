package prefixedid_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/gofrs/uuid/v5"

	"github.com/Scalingo/go-utils/prefixedid"
)

func TestNew(t *testing.T) {
	for _, prefix := range []string{"p-", "pn-", "prj-"} {
		t.Run(prefix, func(t *testing.T) {
			id, err := prefixedid.New(prefix, uuid.DefaultGenerator)
			if err != nil {
				t.Fatal(err)
			}
			if id.IsNil() || id.UUID().Version() != uuid.V4 {
				t.Fatalf("expected a version 4 UUID, got %v", id)
			}
			parsed, err := prefixedid.Parse(prefix, id.String())
			if err != nil {
				t.Fatal(err)
			}
			wrapped, err := prefixedid.FromUUID(prefix, id.UUID())
			if err != nil {
				t.Fatal(err)
			}
			if parsed != id || wrapped != id {
				t.Fatalf("expected both IDs to equal %v, got %v and %v", id, parsed, wrapped)
			}
		})
	}
}

func TestInvalidPrefixLength(t *testing.T) {
	for _, prefix := range []string{"p", "proj-", "été-"} {
		t.Run(prefix, func(t *testing.T) {
			_, err := prefixedid.New(prefix, uuid.DefaultGenerator)
			if !errors.Is(err, prefixedid.ErrInvalidID) {
				t.Fatalf("expected New to reject the prefix, got %v", err)
			}
			_, err = prefixedid.Parse(prefix, prefix+uuid.Nil.String())
			if !errors.Is(err, prefixedid.ErrInvalidID) {
				t.Fatalf("expected Parse to reject the prefix, got %v", err)
			}
			_, err = prefixedid.FromUUID(prefix, uuid.Nil)
			if !errors.Is(err, prefixedid.ErrInvalidID) {
				t.Fatalf("expected FromUUID to reject the prefix, got %v", err)
			}
		})
	}
}

func TestParse(t *testing.T) {
	value := uuid.FromStringOrNil("650987e6-f10c-4540-8f4d-691487ac1e8b")
	id, err := prefixedid.Parse("prj-", "prj-"+value.String())
	if err != nil {
		t.Fatal(err)
	}
	if id.UUID() != value {
		t.Fatalf("expected UUID %v, got %v", value, id.UUID())
	}
	_, err = prefixedid.Parse("prj-", "net-"+value.String())
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected invalid ID for mismatched prefix, got %v", err)
	}
}

func TestJSON(t *testing.T) {
	value := uuid.FromStringOrNil("650987e6-f10c-4540-8f4d-691487ac1e8b")
	want, err := prefixedid.FromUUID("prj-", value)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `"prj-650987e6-f10c-4540-8f4d-691487ac1e8b"` {
		t.Fatalf("unexpected JSON %s", encoded)
	}

	got, err := prefixedid.FromUUID("prj-", uuid.Nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsNil() {
		t.Fatal("expected a nil UUID")
	}
	err = json.Unmarshal(encoded, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("expected %v, got %v", want, got)
	}

	err = json.Unmarshal([]byte(`"net-650987e6-f10c-4540-8f4d-691487ac1e8b"`), &got)
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected invalid ID for mismatched prefix, got %v", err)
	}
	if got != want {
		t.Fatalf("expected %v after failed decode, got %v", want, got)
	}

	var uninitialized prefixedid.ID
	err = json.Unmarshal(encoded, &uninitialized)
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected invalid ID for a missing prefix, got %v", err)
	}
}
