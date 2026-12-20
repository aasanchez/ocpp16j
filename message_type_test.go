//go:build !functional && !integration

package ocpp16j_test

import (
	"testing"

	"github.com/evcorehq/ocpp16j"
)

const (
	// Message Type Numbers of Table 2.
	callNumber       = 2
	callResultNumber = 3
	callErrorNumber  = 4
	// unknownNumber is not a Message Type Number.
	unknownNumber = 5
)

func TestMessageType_numbers(t *testing.T) {
	t.Parallel()

	if ocpp16j.MessageTypeCall != callNumber ||
		ocpp16j.MessageTypeCallResult != callResultNumber ||
		ocpp16j.MessageTypeCallError != callErrorNumber {
		t.Fatal("MessageType values must be 2, 3 and 4 (Table 2)")
	}
}

func TestMessageType_IsValid(t *testing.T) {
	t.Parallel()

	for _, messageType := range []ocpp16j.MessageType{
		ocpp16j.MessageTypeCall,
		ocpp16j.MessageTypeCallResult,
		ocpp16j.MessageTypeCallError,
	} {
		if !messageType.IsValid() {
			t.Errorf("%v: IsValid() = false", messageType)
		}
	}
}

func TestMessageType_IsValid_unknown(t *testing.T) {
	t.Parallel()

	if ocpp16j.MessageType(unknownNumber).IsValid() {
		t.Fatal("5 must not be valid")
	}
}

func TestMessageType_String(t *testing.T) {
	t.Parallel()

	want := map[ocpp16j.MessageType]string{
		ocpp16j.MessageTypeCall:            "CALL",
		ocpp16j.MessageTypeCallResult:      "CALLRESULT",
		ocpp16j.MessageTypeCallError:       "CALLERROR",
		ocpp16j.MessageType(unknownNumber): "MessageType(5)",
	}

	for messageType, text := range want {
		if messageType.String() != text {
			t.Errorf(errFmtGotWantQ, messageType.String(), text)
		}
	}
}
