//go:build race

package race

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/aasanchez/ocpp16j"
)

const (
	// callWire is the BootNotification example of section 4.2.1.
	callWire = `[2,"19223201","BootNotification",` +
		`{"chargePointVendor":"VendorX","chargePointModel":"Model1"}]`
	// callResultWire is a CallResult with the same UniqueId.
	callResultWire = `[3,"19223201",{"status":"Accepted"}]`
	// callErrorWire is the CallError example of errata 3.7.
	callErrorWire = `[4,"162376037","NotSupported",` +
		`"SendLocalList.req not implemented",{}]`
	// testAction is the Action of the Calls that the tests build.
	testAction = ocpp16j.ActionHeartbeat
	// emptyObject is the Payload and ErrorDetails of the tests.
	emptyObject = `{}`
)

// errMismatch reports a result that differs from the expected one.
var errMismatch = errors.New("result mismatch")

// TestParse_Concurrent parses the three message types from many
// goroutines at the same time, from shared byte slices.
func TestParse_Concurrent(t *testing.T) {
	t.Parallel()

	wires := [][]byte{
		[]byte(callWire), []byte(callResultWire), []byte(callErrorWire),
	}

	runConcurrent(t, func(_ int, iteration int) error {
		wire := wires[iteration%len(wires)]

		_, err := ocpp16j.Parse(wire)
		if err != nil {
			return fmt.Errorf("parse %s: %w", wire, err)
		}

		return nil
	})
}

// TestMarshal_ConcurrentSameMessage marshals one parsed message from
// many goroutines and checks that every result is the same.
func TestMarshal_ConcurrentSameMessage(t *testing.T) {
	t.Parallel()

	message, parseErr := ocpp16j.Parse([]byte(callErrorWire))
	if parseErr != nil {
		t.Fatal(parseErr)
	}

	runConcurrent(t, func(_ int, _ int) error {
		data, err := json.Marshal(message)
		if err != nil {
			return fmt.Errorf("marshal: %w", err)
		}

		if string(data) != callErrorWire {
			return fmt.Errorf("%w: %s", errMismatch, data)
		}

		return nil
	})
}

// TestConstructors_Concurrent builds every message type from many
// goroutines at the same time.
func TestConstructors_Concurrent(t *testing.T) {
	t.Parallel()

	payload := json.RawMessage(emptyObject)

	runConcurrent(t, func(_ int, _ int) error {
		uniqueId, idErr := ocpp16j.NewUniqueId("19223201")
		errorCode, codeErr := ocpp16j.ParseErrorCode("NotSupported")
		_, callErr := ocpp16j.NewCall(uniqueId, testAction, payload)
		_, resultErr := ocpp16j.NewCallResult(uniqueId, payload)
		_, errorErr := ocpp16j.NewCallError(
			uniqueId, errorCode, "", payload,
		)

		return errors.Join(idErr, codeErr, callErr, resultErr, errorErr)
	})
}
