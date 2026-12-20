//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// digitIndex is the index of the digit in the payload {"a":1}.
const digitIndex = 5

// newBootCall returns the Call of the example of section 4.2.1.
func newBootCall(t *testing.T) ocpp16j.Call {
	t.Helper()

	call, err := ocpp16j.NewCall(
		mustUniqueId(t, sampleId),
		ocpp16j.ActionBootNotification,
		json.RawMessage(bootPayload),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return call
}

func TestNewCall_accessors(t *testing.T) {
	t.Parallel()

	call := newBootCall(t)

	if call.MessageType() != ocpp16j.MessageTypeCall ||
		call.UniqueId().Value() != sampleId ||
		call.Action() != ocpp16j.ActionBootNotification ||
		string(call.Payload()) != bootPayload {
		t.Fatalf("unexpected Call: %+v", call)
	}
}

func TestNewCall_marshal(t *testing.T) {
	t.Parallel()

	want := `[2,"19223201","BootNotification",` + bootPayload + `]`
	if got := mustMarshal(t, newBootCall(t)); got != want {
		t.Fatalf(errFmtGotWantQ, got, want)
	}
}

func TestNewCall_unknownAction(t *testing.T) {
	t.Parallel()

	call, err := ocpp16j.NewCall(
		mustUniqueId(t, sampleId), "Unknown", json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if call.Action().IsValid() {
		t.Fatal("an unknown Action must not be valid")
	}
}

func TestNewCall_invalidJSON(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCall(
		mustUniqueId(t, sampleId),
		ocpp16j.ActionHeartbeat,
		json.RawMessage(`{`),
	)
	checkFieldSection(t, err, "Payload", "4.1.2")
}

func TestNewCall_copiesPayload(t *testing.T) {
	t.Parallel()

	payload := json.RawMessage(`{"a":1}`)

	call, err := ocpp16j.NewCall(
		mustUniqueId(t, sampleId), ocpp16j.ActionDataTransfer, payload,
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	payload[digitIndex] = '2'

	if string(call.Payload()) != `{"a":1}` {
		t.Fatal("the Call must keep a copy of the payload")
	}
}

func TestCall_Payload_returnsCopy(t *testing.T) {
	t.Parallel()

	call := newBootCall(t)
	call.Payload()[firstByte] = '['

	if string(call.Payload()) != bootPayload {
		t.Fatal("Payload must return a copy")
	}
}
