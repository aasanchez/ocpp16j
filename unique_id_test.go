//go:build !functional && !integration

package ocpp16j_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

const (
	// maxUniqueIdLength is the maximum of Table 3, in characters.
	maxUniqueIdLength = 36
	// sampleGUID is a GUID, the reason for the maximum of Table 3.
	sampleGUID = "550e8400-e29b-41d4-a716-446655440000"
	// oneMore is the step from the maximum to a length that is too long.
	oneMore = 1
	// twoByteCharacter is a character of two bytes in UTF-8.
	twoByteCharacter = "é"
)

func TestNewUniqueId_guid(t *testing.T) {
	t.Parallel()

	uniqueId := mustUniqueId(t, sampleGUID)
	if uniqueId.Value() != sampleGUID {
		t.Fatalf(errFmtGotWantQ, uniqueId.Value(), sampleGUID)
	}
}

func TestNewUniqueId_empty(t *testing.T) {
	t.Parallel()

	// Table 3 states a maximum and no minimum.
	uniqueId := mustUniqueId(t, "")
	if uniqueId != (ocpp16j.UniqueId{}) {
		t.Fatalf("got %q, want the zero value", uniqueId)
	}
}

func TestNewUniqueId_maximum(t *testing.T) {
	t.Parallel()

	mustUniqueId(t, strings.Repeat("x", maxUniqueIdLength))
}

func TestNewUniqueId_tooLong(t *testing.T) {
	t.Parallel()

	value := strings.Repeat("x", maxUniqueIdLength+oneMore)

	_, err := ocpp16j.NewUniqueId(value)
	checkFieldSection(t, err, fieldUniqueId, section414)

	if validationError(t, err).Value != value {
		t.Fatal("Value must hold the rejected input")
	}
}

func TestNewUniqueId_countsCharacters(t *testing.T) {
	t.Parallel()

	// 36 characters of 2 bytes each: 72 bytes, but 36 characters.
	mustUniqueId(t, strings.Repeat(twoByteCharacter, maxUniqueIdLength))
}

func TestNewUniqueId_tooManyCharacters(t *testing.T) {
	t.Parallel()

	value := strings.Repeat(twoByteCharacter, maxUniqueIdLength+oneMore)

	_, err := ocpp16j.NewUniqueId(value)
	checkFieldSection(t, err, fieldUniqueId, section414)
}

func TestUniqueId_String(t *testing.T) {
	t.Parallel()

	if got := mustUniqueId(t, sampleId).String(); got != sampleId {
		t.Fatalf(errFmtGotWantQ, got, sampleId)
	}
}

func TestUniqueId_comparable(t *testing.T) {
	t.Parallel()

	first := mustUniqueId(t, sampleId)
	second := mustUniqueId(t, sampleId)

	if first != second {
		t.Fatal("two UniqueIds with the same value must be equal")
	}
}
