//go:build race

package race

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/aasanchez/ocpp16j"
	"github.com/aasanchez/ocpp16messages/metervalues"
	"github.com/aasanchez/ocpp16messages/setchargingprofile"
)

const (
	// meterValuesReq is a MeterValues.req with the unit spelling of
	// errata v1.0 item 2.1, which decodes as Celsius.
	//
	//nolint:misspell // The errata spelling is the point of this payload.
	meterValuesReq = `{"connectorId":1,"transactionId":42,` +
		`"meterValue":[{"timestamp":"2026-11-30T12:00:00Z",` +
		`"sampledValue":[{"value":"21.5","measurand":"Temperature",` +
		`"unit":"Celcius"}]}]}`
	// meterValuesEncoded is meterValuesReq as EncodePayload writes it.
	meterValuesEncoded = `{"connectorId":1,"transactionId":42,` +
		`"meterValue":[{"timestamp":"2026-11-30T12:00:00Z",` +
		`"sampledValue":[{"value":"21.5","measurand":"Temperature",` +
		`"unit":"Celsius"}]}]}`
	// setChargingProfileReq is a SetChargingProfile.req with a decimal
	// limit.
	setChargingProfileReq = `{"connectorId":1,"csChargingProfiles":` +
		`{"chargingProfileId":12,"stackLevel":0,` +
		`"chargingProfilePurpose":"TxDefaultProfile",` +
		`"chargingProfileKind":"Absolute","chargingSchedule":` +
		`{"chargingRateUnit":"A","chargingSchedulePeriod":` +
		`[{"startPeriod":0,"limit":16.5}]}}}`
)

// TestDecodePayload_Concurrent decodes and encodes payloads from many
// goroutines at the same time, from shared byte slices, and checks that
// every result is the same.
func TestDecodePayload_Concurrent(t *testing.T) {
	t.Parallel()

	meterValues := json.RawMessage(meterValuesReq)
	profile := json.RawMessage(setChargingProfileReq)

	runConcurrent(t, func(_ int, _ int) error {
		err := roundTrip[metervalues.Req](meterValues, meterValuesEncoded)
		if err != nil {
			return err
		}

		return roundTrip[setchargingprofile.Req](
			profile, setChargingProfileReq,
		)
	})
}

// TestEncodePayload_ConcurrentSameMessage encodes one decoded message
// from many goroutines and checks that every result is the same.
func TestEncodePayload_ConcurrentSameMessage(t *testing.T) {
	t.Parallel()

	message, decodeErr := ocpp16j.DecodePayload[metervalues.Req](
		json.RawMessage(meterValuesReq),
	)
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}

	runConcurrent(t, func(_ int, _ int) error {
		data, err := ocpp16j.EncodePayload(message)
		if err != nil {
			return fmt.Errorf("encode: %w", err)
		}

		if string(data) != meterValuesEncoded {
			return fmt.Errorf("%w: %s", errMismatch, data)
		}

		return nil
	})
}

// roundTrip decodes payload as the message P, encodes it, and returns an
// error when the result is not want.
func roundTrip[P ocpp16j.Payload](payload json.RawMessage, want string) error {
	message, err := ocpp16j.DecodePayload[P](payload)
	if err != nil {
		return fmt.Errorf("decode %s: %w", payload, err)
	}

	data, err := ocpp16j.EncodePayload(message)
	if err != nil {
		return fmt.Errorf("encode %s: %w", payload, err)
	}

	if string(data) != want {
		return fmt.Errorf("%w: %s", errMismatch, data)
	}

	return nil
}
