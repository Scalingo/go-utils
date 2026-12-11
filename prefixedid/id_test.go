package prefixedid_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/gofrs/uuid/v5"

	"github.com/Scalingo/go-utils/prefixedid"
)

type twoBytePrefix struct{}

func (twoBytePrefix) Prefix() string { return "p-" }

type threeBytePrefix struct{}

func (threeBytePrefix) Prefix() string { return "pn-" }

type projectPrefix struct{}

func (projectPrefix) Prefix() string { return "prj-" }

type shortPrefix struct{}

func (shortPrefix) Prefix() string { return "p" }

type longPrefix struct{}

func (longPrefix) Prefix() string { return "proj-" }

type multibytePrefix struct{}

func (multibytePrefix) Prefix() string { return "été-" }

type projectID = prefixedid.ID[projectPrefix]

func TestNew(t *testing.T) {
	t.Run("two byte prefix", checkNew[twoBytePrefix])
	t.Run("three byte prefix", checkNew[threeBytePrefix])
	t.Run("four byte prefix", checkNew[projectPrefix])
}

func checkNew[P prefixedid.Prefix](t *testing.T) {
	t.Helper()
	id, err := prefixedid.New[P](uuid.DefaultGenerator)
	if err != nil {
		t.Fatal(err)
	}
	if id.IsNil() || id.UUID().Version() != uuid.V4 {
		t.Fatalf("expected a version 4 UUID, got %v", id)
	}
	parsed, err := prefixedid.Parse[P](id.String())
	if err != nil {
		t.Fatal(err)
	}
	wrapped := prefixedid.FromUUID[P](id.UUID())
	if parsed != id || wrapped != id {
		t.Fatalf("expected both IDs to equal %v, got %v and %v", id, parsed, wrapped)
	}
}

func TestInvalidPrefixLength(t *testing.T) {
	t.Run("too short", checkInvalidPrefix[shortPrefix])
	t.Run("too long", checkInvalidPrefix[longPrefix])
	t.Run("multibyte prefix too long", checkInvalidPrefix[multibytePrefix])
}

func checkInvalidPrefix[P prefixedid.Prefix](t *testing.T) {
	t.Helper()
	_, err := prefixedid.New[P](uuid.DefaultGenerator)
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected New to reject the prefix, got %v", err)
	}
	var prefix P
	_, err = prefixedid.Parse[P](prefix.Prefix() + uuid.Nil.String())
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected Parse to reject the prefix, got %v", err)
	}
	_, err = json.Marshal(prefixedid.FromUUID[P](uuid.Nil))
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected JSON encoding to reject the prefix, got %v", err)
	}
}

func TestParse(t *testing.T) {
	value := uuid.FromStringOrNil("650987e6-f10c-4540-8f4d-691487ac1e8b")
	id, err := prefixedid.Parse[projectPrefix]("prj-" + value.String())
	if err != nil {
		t.Fatal(err)
	}
	if id.UUID() != value {
		t.Fatalf("expected UUID %v, got %v", value, id.UUID())
	}
	_, err = prefixedid.Parse[projectPrefix]("net-" + value.String())
	if !errors.Is(err, prefixedid.ErrInvalidID) {
		t.Fatalf("expected invalid ID for mismatched prefix, got %v", err)
	}
}

func TestJSON(t *testing.T) {
	value := uuid.FromStringOrNil("650987e6-f10c-4540-8f4d-691487ac1e8b")
	want := prefixedid.FromUUID[projectPrefix](value)
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `"prj-650987e6-f10c-4540-8f4d-691487ac1e8b"` {
		t.Fatalf("unexpected JSON %s", encoded)
	}

	var got projectID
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
}

func TestZeroValue(t *testing.T) {
	var id projectID
	if !id.IsNil() || id != prefixedid.FromUUID[projectPrefix](uuid.Nil) {
		t.Fatalf("expected the zero value to represent uuid.Nil, got %v", id)
	}
	encoded, err := json.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `"prj-00000000-0000-0000-0000-000000000000"` {
		t.Fatalf("unexpected zero value JSON %s", encoded)
	}
	var decoded projectID
	err = json.Unmarshal(encoded, &decoded)
	if err != nil || decoded != id {
		t.Fatalf("expected zero value after decoding, got %v with error %v", decoded, err)
	}
}
