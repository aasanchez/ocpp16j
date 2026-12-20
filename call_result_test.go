//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// bootResultPayload is the Payload of the example of section 4.2.2.
const bootResultPayload = `{"status":"Accepted",` +
	`"currentTime":"2013-02-01T20:53:32.486Z","heartbeatInterval":300}`

// newBootResult returns the CallResult of the example of section 4.2.2.
func newBootResult(t *testing.T) ocpp16j.CallResult {
	t.Helper()

	callResult, err := ocpp16j.NewCallResult(
		mustUniqueId(t, sampleId), json.RawMessage(bootResultPayload),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return callResult
}

func TestNewCallResult_accessors(t *testing.T) {
	t.Parallel()

	callResult := newBootResult(t)

	if callResult.MessageType() != ocpp16j.MessageTypeCallResult ||
		callResult.UniqueId().Value() != sampleId ||
		string(callResult.Payload()) != bootResultPayload {
		t.Fatalf("unexpected CallResult: %+v", callResult)
	}
}

func TestNewCallResult_marshal(t *testing.T) {
	t.Parallel()

	want := `[3,"19223201",` + bootResultPayload + `]`
	if got := mustMarshal(t, newBootResult(t)); got != want {
		t.Fatalf(errFmtGotWantQ, got, want)
	}
}

func TestNewCallResult_invalidJSON(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallResult(
		mustUniqueId(t, sampleId), json.RawMessage(`nul`),
	)
	checkFieldSection(t, err, "Payload", "4.1.2")
}

func TestCallResult_Payload_returnsCopy(t *testing.T) {
	t.Parallel()

	callResult := newBootResult(t)
	callResult.Payload()[firstByte] = '['

	if string(callResult.Payload()) != bootResultPayload {
		t.Fatal("Payload must return a copy")
	}
}
