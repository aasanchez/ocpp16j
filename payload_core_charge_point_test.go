//go:build !functional && !integration

package ocpp16j_test

import (
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	types "github.com/evcorehq/ocpp16types"
)

// Payloads of the core Actions that the Charge Point sends, each with every
// field, in the order of the tables of chapter 6.
const (
	authorizeReq  = `{"idTag":"B4F62CEF"}`
	authorizeConf = `{"idTagInfo":{"expiryDate":"2026-12-31T23:59:59Z",` +
		`"parentIdTag":"PARENT","status":"Accepted"}}`
	bootReq = `{"chargeBoxSerialNumber":"CB-1",` +
		`"chargePointModel":"SingleSocketCharger",` +
		`"chargePointSerialNumber":"CP-1","chargePointVendor":"VendorX",` +
		`"firmwareVersion":"1.0.0","iccid":"8931440400012345678",` +
		`"imsi":"310150123456789","meterSerialNumber":"M-1",` +
		`"meterType":"AC"}`
	dataTransferReq = `{"vendorId":"com.example","messageId":"Hello",` +
		`"data":"{\"a\":1}"}`
	dataTransferConf = `{"status":"Accepted","data":"done"}`
	sampledValues    = `"sampledValue":[{"value":"21.5",` +
		`"context":"Sample.Periodic","format":"Raw",` +
		`"measurand":"Temperature","phase":"L1","location":"Body",` +
		`"unit":"Celsius"}]`
	meterValuesReq = `{"connectorId":1,"transactionId":42,` +
		`"meterValue":[{"timestamp":"2026-11-30T12:00:00Z",` +
		sampledValues + `}]}`
	startTransactionReq = `{"connectorId":1,"idTag":"B4F62CEF",` +
		`"meterStart":1000,"reservationId":7,` +
		`"timestamp":"2026-11-30T12:00:00Z"}`
	startTransactionConf = `{"idTagInfo":{"status":"Accepted"},` +
		`"transactionId":42}`
	statusNotificationReq = `{"connectorId":1,"errorCode":"NoError",` +
		`"info":"ok","status":"Charging",` +
		`"timestamp":"2026-11-30T12:00:00Z","vendorId":"com.example",` +
		`"vendorErrorCode":"E0"}`
	stopTransactionReq = `{"idTag":"B4F62CEF","meterStop":2000,` +
		`"timestamp":"2026-11-30T13:00:00Z","transactionId":42,` +
		`"reason":"Local","transactionData":` +
		`[{"timestamp":"2026-11-30T13:00:00Z",` + sampledValues + `}]}`
	stopTransactionConf = `{"idTagInfo":{"status":"Accepted"}}`
	// meterValuesStart starts a MeterValues.req on connector 1.
	meterValuesStart = `{"connectorId":1,"meterValue":`
	// bootInterval is the interval of bootConf.
	bootInterval = 300
	// fieldConnectorId and fieldIdTagInfoStatus are fields of messages.
	fieldConnectorId     = "connectorId"
	fieldIdTagInfoStatus = "idTagInfo.status"
	// firstItem is the index of the first item of a list.
	firstItem = 0
)

func TestPayload_authorize(t *testing.T) {
	t.Parallel()

	req := roundTrip[authorize.Req](t, authorizeReq)
	if req.IdTag().String() != "B4F62CEF" {
		t.Fatalf("unexpected idTag %s", req.IdTag())
	}

	conf := roundTrip[authorize.Conf](t, authorizeConf)
	if conf.IdTagInfo().Status() != types.AuthorizationStatusAccepted {
		t.Fatalf("unexpected status %s", conf.IdTagInfo().Status())
	}

	roundTrip[authorize.Conf](t, `{"idTagInfo":{"status":"Blocked"}}`)
}

func TestPayload_authorizeErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[authorize.Req](t, emptyObject), "idTag",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[authorize.Conf](t, `{"idTagInfo":{}}`),
		fieldIdTagInfoStatus, ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[authorize.Conf](
			t, `{"idTagInfo":{"status":"Accepted","expiryDate":"x"}}`,
		),
		"idTagInfo.expiryDate", ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, authorize.Conf{}), fieldIdTagInfoStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_bootNotification(t *testing.T) {
	t.Parallel()

	roundTrip[bootnotification.Req](t, bootReq)
	roundTrip[bootnotification.Req](
		t, `{"chargePointModel":"M","chargePointVendor":"V"}`,
	)

	conf := roundTrip[bootnotification.Conf](t, bootConf)
	if conf.Interval().Value() != bootInterval {
		t.Fatalf("unexpected interval %s", conf.Interval())
	}
}

func TestPayload_bootNotificationErrors(t *testing.T) {
	t.Parallel()

	faults := payloadErrors(t, decodeErr[bootnotification.Req](t, emptyObject))
	if len(faults) != twoErrors {
		t.Fatalf("expected two missing fields, got %v", faults)
	}

	checkPayloadError(
		t, decodeErr[bootnotification.Req](
			t, `{"chargePointModel":"M","chargePointVendor":"V","imsi":1}`,
		),
		"imsi", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, bootnotification.Conf{}), "status",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_dataTransfer(t *testing.T) {
	t.Parallel()

	roundTrip[datatransfer.Req](t, dataTransferReq)
	roundTrip[datatransfer.Req](t, `{"vendorId":"com.example"}`)
	roundTrip[datatransfer.Conf](t, dataTransferConf)
	roundTrip[datatransfer.Conf](t, `{"status":"UnknownVendorId"}`)
}

func TestPayload_dataTransferErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[datatransfer.Req](t, `{"vendorId":"v","data":{}}`),
		"data", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, datatransfer.Conf{}), "status",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_heartbeat(t *testing.T) {
	t.Parallel()

	roundTrip[heartbeat.Req](t, emptyObject)
	roundTrip[heartbeat.Conf](t, heartbeatConf)
}

func TestPayload_meterValues(t *testing.T) {
	t.Parallel()

	req := roundTrip[metervalues.Req](t, meterValuesReq)
	if len(req.MeterValue()) != oneFault {
		t.Fatalf("unexpected meterValue %v", req.MeterValue())
	}

	roundTrip[metervalues.Req](t, `{"connectorId":0,"meterValue":`+
		`[{"timestamp":"2026-11-30T12:00:00Z",`+
		`"sampledValue":[{"value":"10"},{"value":"11"}]}]}`)
	roundTrip[metervalues.Conf](t, emptyObject)
}

func TestPayload_meterValuesCelcius(t *testing.T) {
	t.Parallel()

	//nolint:misspell // Errata v1.0, item 2.1: the schema spelling.
	payload := meterValuesStart + `[{"timestamp":` +
		`"2026-11-30T12:00:00Z","sampledValue":[{"value":"21",` +
		`"unit":"Celcius"}]}]}`

	req, err := ocpp16j.DecodePayload[metervalues.Req]([]byte(payload))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	unit := req.MeterValue()[firstItem].SampledValue()[firstItem].Unit()
	if unit == nil || *unit != types.UnitOfMeasureCelsius {
		t.Fatalf("got unit %v, want Celsius", unit)
	}
}

func TestPayload_meterValuesErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[metervalues.Req](t, meterValuesStart+`[]}`),
		"meterValue", ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[metervalues.Req](t, meterValuesStart+``+
			`[{"timestamp":"2026-11-30T12:00:00Z","sampledValue":[]}]}`),
		"meterValue[0].sampledValue",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[metervalues.Req](t, meterValuesStart+``+
			`[{"timestamp":"2026-11-30T12:00:00Z","sampledValue":`+
			`[{"value":"1","unit":"Kelvin"}]}]}`),
		"meterValue[0].sampledValue[0].unit",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[metervalues.Req](t, meterValuesStart+``+
			`[{"timestamp":"2026-11-30T12:00:00Z","sampledValue":`+
			`[{"value":"°"}]}]}`),
		"meterValue[0].sampledValue[0].value",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[metervalues.Req](t, meterValuesStart+``+
			`[{"timestamp":"2026-11-30T12:00:00Z","sampledValue":[1]}]}`),
		"meterValue[0].sampledValue[0]",
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[metervalues.Req](t, meterValuesStart+`[2]}`),
		"meterValue[0]", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[metervalues.Req](t, `{"connectorId":-1,"meterValue":`+
			`[{"timestamp":"2026-11-30T12:00:00Z",`+
			`"sampledValue":[{"value":"1"}]}]}`),
		fieldConnectorId, ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, metervalues.Req{}), "meterValue",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_startTransaction(t *testing.T) {
	t.Parallel()

	roundTrip[starttransaction.Req](t, startTransactionReq)
	roundTrip[starttransaction.Conf](t, startTransactionConf)
}

func TestPayload_startTransactionErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[starttransaction.Req](t, `{"connectorId":0,`+
			`"idTag":"A","meterStart":0,"timestamp":"2026-11-30T12:00:00Z"}`),
		fieldConnectorId, ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, starttransaction.Req{}), "connectorId",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, starttransaction.Conf{}), fieldIdTagInfoStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_statusNotification(t *testing.T) {
	t.Parallel()

	roundTrip[statusnotification.Req](t, statusNotificationReq)
	roundTrip[statusnotification.Req](
		t, `{"connectorId":0,"errorCode":"NoError","status":"Available"}`,
	)
	roundTrip[statusnotification.Conf](t, emptyObject)
}

func TestPayload_statusNotificationErrors(t *testing.T) {
	t.Parallel()

	faults := payloadErrors(t, encodeErr(t, statusnotification.Req{}))
	if len(faults) != twoErrors {
		t.Fatalf("expected errorCode and status, got %v", faults)
	}
}

func TestPayload_stopTransaction(t *testing.T) {
	t.Parallel()

	roundTrip[stoptransaction.Req](t, stopTransactionReq)
	roundTrip[stoptransaction.Conf](t, stopTransactionConf)
	roundTrip[stoptransaction.Conf](t, emptyObject)
}

func TestPayload_stopTransactionReasonOptional(t *testing.T) {
	t.Parallel()

	// Errata v1.0, item 2.5: reason is optional.
	req := roundTrip[stoptransaction.Req](t, `{"meterStop":2000,`+
		`"timestamp":"2026-11-30T13:00:00Z","transactionId":42}`)
	if req.Reason() != nil {
		t.Fatalf("unexpected reason %v", req.Reason())
	}
}

func TestPayload_stopTransactionErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[stoptransaction.Req](t, `{"meterStop":1,`+
			`"timestamp":"2026-11-30T13:00:00Z","transactionId":1,`+
			`"transactionData":[{"timestamp":"x","sampledValue":`+
			`[{"value":"1"}]}]}`),
		"transactionData[0].timestamp",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
}
