//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

const (
	// firstFault and secondFault are indexes in a list of faults.
	firstFault  = 0
	secondFault = 1
	// oneFault is the length of a list with one fault.
	oneFault = 1
	// errFmtRule and errFmtSection report a wrong Rule or Section.
	errFmtRule    = "got rule %q"
	errFmtSection = "got section %q"
)

// payloadErrors returns every *PayloadError in err, the joined error of
// DecodePayload or EncodePayload, or fails the test.
func payloadErrors(t *testing.T, err error) []*ocpp16j.PayloadError {
	t.Helper()

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		t.Fatalf("expected joined errors, got %v", err)
	}

	causes := joined.Unwrap()
	result := make([]*ocpp16j.PayloadError, len(causes))

	for index, cause := range causes {
		payloadErr, isPayload := errors.AsType[*ocpp16j.PayloadError](cause)
		if !isPayload {
			t.Fatalf("expected a *PayloadError, got %T: %v", cause, cause)
		}

		result[index] = payloadErr
	}

	return result
}

// payloadFault returns the only *PayloadError in err, or fails the test
// unless it is for field, with code, and wraps ErrInvalidMessage.
func payloadFault(
	t *testing.T,
	err error,
	field string,
	code ocpp16j.ErrorCode,
) *ocpp16j.PayloadError {
	t.Helper()

	faults := payloadErrors(t, err)
	if len(faults) != oneFault {
		t.Fatalf("expected one *PayloadError, got %d: %v", len(faults), err)
	}

	if !errors.Is(err, ocpp16j.ErrInvalidMessage) {
		t.Fatalf("expected ErrInvalidMessage, got %v", err)
	}

	fault := faults[firstFault]
	if fault.Field != field || fault.ErrorCode != code {
		t.Fatalf(
			"got field %q code %s, want %q %s",
			fault.Field, fault.ErrorCode, field, code,
		)
	}

	return fault
}

// checkPayloadError fails the test unless err holds one *PayloadError, for
// field, with code.
func checkPayloadError(
	t *testing.T,
	err error,
	field string,
	code ocpp16j.ErrorCode,
) {
	t.Helper()

	_ = payloadFault(t, err, field, code)
}

// roundTrip decodes payload as P, encodes the result and fails the test
// unless the result is payload again.
//
//nolint:ireturn // P is the message type.
func roundTrip[P ocpp16j.Payload](t *testing.T, payload string) P {
	t.Helper()

	value, err := ocpp16j.DecodePayload[P](json.RawMessage(payload))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	encoded, err := ocpp16j.EncodePayload(value)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if string(encoded) != payload {
		t.Fatalf("round trip:\n got %s\nwant %s", encoded, payload)
	}

	return value
}

// decodeErr returns the error of DecodePayload[P](payload), or fails the
// test if there is none.
func decodeErr[P ocpp16j.Payload](t *testing.T, payload string) error {
	t.Helper()

	value, err := ocpp16j.DecodePayload[P](json.RawMessage(payload))
	if err == nil {
		t.Fatalf("expected an error, got %#v", value)
	}

	return err
}

// encodeErr returns the error of EncodePayload(value), or fails the test if
// there is none.
func encodeErr[P ocpp16j.Payload](t *testing.T, value P) error {
	t.Helper()

	data, err := ocpp16j.EncodePayload(value)
	if err == nil {
		t.Fatalf("expected an error, got %s", data)
	}

	//nolint:wrapcheck // The tests inspect the error of EncodePayload.
	return err
}
