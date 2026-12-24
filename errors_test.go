//go:build !functional && !integration

package ocpp16j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// noMessageType is the MessageType of an error with no message.
const noMessageType = 0

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	err := &ocpp16j.ValidationError{
		Field:   "UniqueId",
		Value:   "secret",
		Rule:    "Maximum of 36 characters, to allow for GUIDs.",
		Section: "4.1.4",
		Err:     ocpp16j.ErrInvalidMessage,

		MessageType: noMessageType,
		UniqueId:    nil,
	}

	want := "UniqueId: invalid OCPP-J message (6 bytes): maximum of 36 " +
		"characters, to allow for GUIDs (OCPP-J 1.6 section 4.1.4)"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Error_capitalWord(t *testing.T) {
	t.Parallel()

	err := &ocpp16j.ValidationError{
		Field:   "",
		Value:   "x",
		Rule:    "MUST be valid.",
		Section: "",
		Err:     ocpp16j.ErrInvalidMessage,

		MessageType: noMessageType,
		UniqueId:    nil,
	}

	want := "invalid OCPP-J message (1 byte): MUST be valid"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Error_empty(t *testing.T) {
	t.Parallel()

	err := &ocpp16j.ValidationError{
		Field: "", Value: "", Rule: "", Section: "", Err: nil,
		MessageType: noMessageType, UniqueId: nil,
	}

	if want := " (0 bytes)"; err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Error_oneLetterWord(t *testing.T) {
	t.Parallel()

	err := &ocpp16j.ValidationError{
		Field: "", Value: "", Rule: "A rule.", Section: "", Err: nil,
		MessageType: noMessageType, UniqueId: nil,
	}

	if want := " (0 bytes): a rule"; err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &ocpp16j.ValidationError{
		Field: "", Value: "", Rule: "", Section: "",
		Err:         ocpp16j.ErrUnsupportedMessageType,
		MessageType: noMessageType,
		UniqueId:    nil,
	}

	if !errors.Is(err, ocpp16j.ErrUnsupportedMessageType) {
		t.Fatal("errors.Is must find the sentinel error")
	}
}

func TestValidationError_Error_doesNotPrintValue(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.ParseErrorCode("RFID-SECRET-TOKEN")
	if err == nil {
		t.Fatal(errNoError)
	}

	if got := err.Error(); strings.Contains(got, "RFID-SECRET-TOKEN") {
		t.Fatalf("Error() must not print the value: %q", got)
	}
}
