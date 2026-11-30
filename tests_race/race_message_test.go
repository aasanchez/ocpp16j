//go:build race

package race

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	ocpp16json "github.com/aasanchez/ocpp16j"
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
	// testAction is the Action that the registry tests register.
	testAction = "Test"
	// testPayload is a payload that testConstructor accepts.
	testPayload = `{"name":"test"}`
	// registeredActions is the number of actions in a shared registry.
	registeredActions = 8
	// writerEvery makes every second worker also register actions.
	writerEvery = 2
	// writerRemainder selects the workers that register actions.
	writerRemainder = 0
)

var (
	// errNameRequired is the error of testConstructor.
	errNameRequired = errors.New("name required")
	// errMismatch reports a result that differs from the expected one.
	errMismatch = errors.New("result mismatch")
)

// testInput is the payload type that testConstructor decodes.
type testInput struct {
	Name string `json:"name"`
}

// testConstructor accepts a testInput with a name.
func testConstructor(input testInput) (testInput, error) {
	if input.Name == "" {
		return testInput{}, errNameRequired
	}

	return input, nil
}

// TestParse_Concurrent parses the three message types from many
// goroutines at the same time, from shared byte slices.
func TestParse_Concurrent(t *testing.T) {
	t.Parallel()

	wires := [][]byte{
		[]byte(callWire), []byte(callResultWire), []byte(callErrorWire),
	}

	runConcurrent(t, func(_ int, iteration int) error {
		wire := wires[iteration%len(wires)]

		_, err := ocpp16json.Parse(wire)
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

	message, parseErr := ocpp16json.Parse([]byte(callErrorWire))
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

// TestRegistry_ConcurrentRegisterAndDecode registers actions and decodes
// payloads in the same registry from many goroutines.
func TestRegistry_ConcurrentRegisterAndDecode(t *testing.T) {
	t.Parallel()

	registry := ocpp16json.NewRegistry()
	decoder := ocpp16json.JSONDecoder(testConstructor)

	registerErr := registry.Register(testAction, decoder)
	if registerErr != nil {
		t.Fatal(registerErr)
	}

	runConcurrent(t, func(worker int, iteration int) error {
		action := fmt.Sprintf("Action%d", iteration%registeredActions)

		if worker%writerEvery == writerRemainder {
			_ = registry.Register(action, decoder)
		}

		_, err := registry.Decode(testAction, json.RawMessage(testPayload))
		if err != nil {
			return fmt.Errorf("decode: %w", err)
		}

		return nil
	})
}

// TestConstructors_Concurrent builds every message type from many
// goroutines at the same time.
func TestConstructors_Concurrent(t *testing.T) {
	t.Parallel()

	runConcurrent(t, func(_ int, _ int) error {
		uniqueId, idErr := ocpp16json.NewUniqueId("19223201")
		errorCode, codeErr := ocpp16json.NewErrorCode("NotSupported")
		_, callErr := ocpp16json.NewCall(uniqueId, testAction, nil)
		_, resultErr := ocpp16json.NewCallResult(uniqueId, nil)
		_, errorErr := ocpp16json.NewCallError(
			uniqueId, errorCode, "", nil,
		)

		return errors.Join(idErr, codeErr, callErr, resultErr, errorErr)
	})
}
