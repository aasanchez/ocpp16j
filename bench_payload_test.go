//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
)

// Sample payloads that the payload benchmarks decode and encode.
const (
	heartbeatReq = `{}`
	benchBootReq = `{"chargePointVendor":"VendorX",` +
		`"chargePointModel":"Model1"}`
	benchMeterValuesReq = `{"connectorId":1,"transactionId":42,` +
		`"meterValue":[{"timestamp":"2026-11-30T12:00:00Z",` +
		`"sampledValue":[{"value":"1500","measurand":` +
		`"Energy.Active.Import.Register","unit":"Wh"},` +
		`{"value":"21.5","measurand":"Temperature",` +
		`"unit":"Celsius","location":"Body"}]}]}`
	benchSetChargingProfileReq = `{"connectorId":1,"csChargingProfiles":` +
		`{"chargingProfileId":12,"transactionId":34,"stackLevel":0,` +
		`"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Absolute","chargingSchedule":` +
		`{"chargingRateUnit":"A","chargingSchedulePeriod":` +
		`[{"startPeriod":0,"limit":16.5,"numberPhases":3},` +
		`{"startPeriod":1800,"limit":8}]}}}`
	invalidPayload = `{"chargePointVendor":1,"extra":true}`
)

// benchmarkDecodePayload measures DecodePayload of the message P on one
// payload.
func benchmarkDecodePayload[P ocpp16j.Payload](b *testing.B, payload string) {
	b.Helper()
	b.ReportAllocs()

	data := json.RawMessage(payload)

	for b.Loop() {
		_, _ = ocpp16j.DecodePayload[P](data)
	}
}

// benchmarkEncodePayload measures EncodePayload of the message P decoded
// from one payload.
func benchmarkEncodePayload[P ocpp16j.Payload](b *testing.B, payload string) {
	b.Helper()
	b.ReportAllocs()

	message, decodeErr := ocpp16j.DecodePayload[P](json.RawMessage(payload))
	if decodeErr != nil {
		b.Fatal(decodeErr)
	}

	for b.Loop() {
		_, encodeErr := ocpp16j.EncodePayload(message)
		if encodeErr != nil {
			b.Fatal(encodeErr)
		}
	}
}

func BenchmarkDecodePayload_Heartbeat(b *testing.B) {
	benchmarkDecodePayload[heartbeat.Req](b, heartbeatReq)
}

func BenchmarkDecodePayload_BootNotification(b *testing.B) {
	benchmarkDecodePayload[bootnotification.Req](b, benchBootReq)
}

func BenchmarkDecodePayload_MeterValues(b *testing.B) {
	benchmarkDecodePayload[metervalues.Req](b, benchMeterValuesReq)
}

func BenchmarkDecodePayload_SetChargingProfile(b *testing.B) {
	benchmarkDecodePayload[setchargingprofile.Req](
		b, benchSetChargingProfileReq)
}

func BenchmarkDecodePayload_Invalid(b *testing.B) {
	benchmarkDecodePayload[bootnotification.Req](b, invalidPayload)
}

func BenchmarkEncodePayload_Heartbeat(b *testing.B) {
	benchmarkEncodePayload[heartbeat.Req](b, heartbeatReq)
}

func BenchmarkEncodePayload_BootNotification(b *testing.B) {
	benchmarkEncodePayload[bootnotification.Req](b, benchBootReq)
}

func BenchmarkEncodePayload_MeterValues(b *testing.B) {
	benchmarkEncodePayload[metervalues.Req](b, benchMeterValuesReq)
}

func BenchmarkEncodePayload_SetChargingProfile(b *testing.B) {
	benchmarkEncodePayload[setchargingprofile.Req](
		b, benchSetChargingProfileReq)
}
