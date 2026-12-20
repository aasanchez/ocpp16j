//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

const (
	// errataId is the UniqueId of the CallError example of errata 3.7.
	errataId = "162376037"
	// errataDescription is the errorDescription of that example.
	errataDescription = "SendLocalList.req not implemented"
	// errataWire is the CallError example of errata 3.7, compact.
	errataWire = `[4,"162376037","NotSupported",` +
		`"SendLocalList.req not implemented",{}]`
	// twoErrors is the number of errors of a call with two wrong arguments.
	twoErrors = 2
)

// newErrataCallError returns the CallError example of errata 3.7.
func newErrataCallError(t *testing.T) ocpp16j.CallError {
	t.Helper()

	callError, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId),
		ocpp16j.ErrorCodeNotSupported,
		errataDescription,
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return callError
}

func TestNewCallError_accessors(t *testing.T) {
	t.Parallel()

	callError := newErrataCallError(t)

	if callError.MessageType() != ocpp16j.MessageTypeCallError ||
		callError.UniqueId().Value() != errataId ||
		callError.ErrorCode() != ocpp16j.ErrorCodeNotSupported ||
		callError.ErrorDescription() != errataDescription ||
		string(callError.ErrorDetails()) != emptyObject {
		t.Fatalf("unexpected CallError: %+v", callError)
	}
}

func TestNewCallError_marshal(t *testing.T) {
	t.Parallel()

	if got := mustMarshal(t, newErrataCallError(t)); got != errataWire {
		t.Fatalf(errFmtGotWantQ, got, errataWire)
	}
}

func TestNewCallError_emptyDescription(t *testing.T) {
	t.Parallel()

	// Table 6: "otherwise a clear empty string".
	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId),
		ocpp16j.ErrorCodeGenericError,
		"",
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewCallError_unknownErrorCode(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId), "MadeUpError", "",
		json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestNewCallError_invalidDetails(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId), ocpp16j.ErrorCodeGenericError, "",
		json.RawMessage(`{`),
	)
	checkFieldSection(t, err, "ErrorDetails", "4.1.2")
}

func TestNewCallError_reportsEveryError(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId), "MadeUpError", "", json.RawMessage(`{`),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}

	if !errors.Is(err, ocpp16j.ErrInvalidMessage) {
		t.Fatal("every error must wrap ErrInvalidMessage")
	}
}

func TestCallError_ErrorDetails_returnsCopy(t *testing.T) {
	t.Parallel()

	callError := newErrataCallError(t)
	callError.ErrorDetails()[firstByte] = '['

	if string(callError.ErrorDetails()) != emptyObject {
		t.Fatal("ErrorDetails must return a copy")
	}
}
