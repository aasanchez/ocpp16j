//go:build !functional && !integration

package ocpp16j_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
)

// Payloads of the core Actions that the Central System sends, each with
// every field, in the order of the tables of chapters 6 and 7.
const (
	changeAvailabilityReq = `{"connectorId":0,"type":"Inoperative"}`
	acceptedStatus        = `{"status":"Accepted"}`
	changeConfigReq       = `{"key":"HeartbeatInterval","value":"300"}`
	getConfigurationReq   = `{"key":["HeartbeatInterval",` +
		`"MeterValueSampleInterval"]}`
	getConfigurationConf = `{"configurationKey":[{"key":"HeartbeatInterval",` +
		`"readonly":false,"value":"300"},{"key":"NumberOfConnectors",` +
		`"readonly":true}],"unknownKey":["Color"]}`
	chargingSchedule = `"chargingSchedule":{"duration":3600,` +
		`"startSchedule":"2026-11-30T12:00:00Z","chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,` +
		`"limit":` + sampleLimit + `,"numberPhases":3},` +
		`{"startPeriod":1800,"limit":8}],` +
		`"minChargingRate":6.1}`
	remoteStartReq = `{"connectorId":1,"idTag":"B4F62CEF",` +
		`"chargingProfile":{"chargingProfileId":1,"stackLevel":0,` +
		`"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Recurring","recurrencyKind":"Daily",` +
		`"validFrom":"2026-11-30T00:00:00Z",` +
		`"validTo":"2026-12-31T00:00:00Z",` + chargingSchedule + `}}`
	remoteStopReq      = `{"transactionId":42}`
	resetReq           = `{"type":"Soft"}`
	unlockConnectorReq = `{"connectorId":1}`
	// sampleLimit is the limit of the first period of remoteStartReq.
	sampleLimit = "16.5"
	// tooLongValue is one character more than a CiString500Type allows.
	tooLongValue = 501
	// txProfileStart starts a RemoteStartTransaction.req with a
	// TxProfile ChargingProfile of kind Absolute, up to its schedule.
	txProfileStart = `{"idTag":"A","chargingProfile":` +
		`{"chargingProfileId":1,"stackLevel":0,` +
		`"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Absolute","chargingSchedule":`
	// fieldReadonly is the readonly field of the first KeyValue.
	fieldReadonly = "configurationKey[0].readonly"
	// fieldLimit is the limit of the first period of remoteStartReq.
	fieldLimit = "chargingProfile.chargingSchedule." +
		"chargingSchedulePeriod[0].limit"
)

// remoteStartWithLimit returns remoteStartReq with the limit text limit
// in its first period.
func remoteStartWithLimit(limit string) string {
	return strings.Replace(remoteStartReq, sampleLimit, limit, once)
}

func TestPayload_changeAvailability(t *testing.T) {
	t.Parallel()

	roundTrip[changeavailability.Req](t, changeAvailabilityReq)
	roundTrip[changeavailability.Conf](t, `{"status":"Scheduled"}`)

	checkPayloadError(
		t, encodeErr(t, changeavailability.Req{}), "type",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, changeavailability.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_changeConfiguration(t *testing.T) {
	t.Parallel()

	roundTrip[changeconfiguration.Req](t, changeConfigReq)
	roundTrip[changeconfiguration.Conf](t, `{"status":"RebootRequired"}`)

	checkPayloadError(
		t, decodeErr[changeconfiguration.Req](
			t, `{"key":"K","value":"`+strings.Repeat("v", tooLongValue)+`"}`,
		),
		"value", ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, changeconfiguration.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_clearCache(t *testing.T) {
	t.Parallel()

	roundTrip[clearcache.Req](t, emptyObject)
	roundTrip[clearcache.Conf](t, `{"status":"Rejected"}`)

	checkPayloadError(
		t, encodeErr(t, clearcache.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_getConfiguration(t *testing.T) {
	t.Parallel()

	roundTrip[getconfiguration.Req](t, getConfigurationReq)
	roundTrip[getconfiguration.Req](t, emptyObject)
	roundTrip[getconfiguration.Conf](t, getConfigurationConf)
	roundTrip[getconfiguration.Conf](t, emptyObject)
}

func TestPayload_getConfigurationErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[getconfiguration.Req](t, `{"key":"HeartbeatInterval"}`),
		"key", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[getconfiguration.Req](t, `{"key":[1]}`),
		"key[0]", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[getconfiguration.Conf](
			t, `{"configurationKey":[{"key":"K","readonly":"no"}]}`,
		),
		fieldReadonly,
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[getconfiguration.Conf](
			t, `{"configurationKey":[{"key":"K","readonly":null}]}`,
		),
		fieldReadonly,
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[getconfiguration.Conf](
			t, `{"configurationKey":[{"key":"K"}]}`,
		),
		fieldReadonly,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[getconfiguration.Conf](t, `{"configurationKey":["K"]}`),
		"configurationKey[0]", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
}

func TestPayload_remoteStartTransaction(t *testing.T) {
	t.Parallel()

	req := roundTrip[remotestarttransaction.Req](t, remoteStartReq)
	if req.ChargingProfile() == nil {
		t.Fatal("expected a chargingProfile")
	}

	roundTrip[remotestarttransaction.Req](t, `{"idTag":"B4F62CEF"}`)
	roundTrip[remotestarttransaction.Conf](t, acceptedStatus)

	checkPayloadError(
		t, encodeErr(t, remotestarttransaction.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_remoteStartTransactionDecimal(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ limit, want string }{
		{"1.5e1", "15"},
		{"165E-1", sampleLimit},
		{"5e-1", "0.5"},
		{"16.50", sampleLimit},
	} {
		req, err := ocpp16j.DecodePayload[remotestarttransaction.Req](
			[]byte(remoteStartWithLimit(test.limit)),
		)
		if err != nil {
			t.Fatalf(errFmtUnexpected, err)
		}

		limit := req.ChargingProfile().ChargingSchedule().
			ChargingSchedulePeriod()[firstItem].Limit()
		if limit.String() != test.want {
			t.Fatalf(errFmtGotWantQ, limit.String(), test.want)
		}
	}
}

func TestPayload_remoteStartTransactionDecimalErrors(t *testing.T) {
	t.Parallel()

	for _, limit := range []string{`"16.5"`, jsonNull, `true`, `{}`} {
		checkPayloadError(
			t, decodeErr[remotestarttransaction.Req](
				t, remoteStartWithLimit(limit),
			),
			fieldLimit, ocpp16j.ErrorCodeTypeConstraintViolation,
		)
	}

	for _, limit := range []string{`16.55`, `1e101`} {
		checkPayloadError(
			t, decodeErr[remotestarttransaction.Req](
				t, remoteStartWithLimit(limit),
			),
			fieldLimit, ocpp16j.ErrorCodePropertyConstraintViolation,
		)
	}
}

func TestPayload_remoteStartTransactionErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[remotestarttransaction.Req](t, strings.Replace(
			remoteStartReq, "TxProfile", "TxDefaultProfile", once,
		)),
		"chargingProfile.chargingProfilePurpose",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[remotestarttransaction.Req](t, strings.Replace(
			remoteStartReq, `"chargingRateUnit":"A"`, `"chargingRateUnit":1`,
			once,
		)),
		"chargingProfile.chargingSchedule.chargingRateUnit",
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[remotestarttransaction.Req](t, txProfileStart+
			`{"chargingRateUnit":"W","chargingSchedulePeriod":[]}}}`),
		"chargingProfile.chargingSchedule.chargingSchedulePeriod",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[remotestarttransaction.Req](
			t, `{"idTag":"A","chargingProfile":[]}`,
		),
		"chargingProfile", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[remotestarttransaction.Req](t, txProfileStart+
			`{"chargingRateUnit":"W","chargingSchedulePeriod":[1]}}}`),
		"chargingProfile.chargingSchedule.chargingSchedulePeriod[0]",
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[remotestarttransaction.Req](t, `{"idTag":"A",`+
			`"chargingProfile":{"chargingProfileId":1,"stackLevel":0,`+
			`"chargingProfilePurpose":"TxProfile",`+
			`"chargingProfileKind":"Absolute","chargingSchedule":1}}`),
		"chargingProfile.chargingSchedule",
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
}

func TestPayload_remoteStopTransaction(t *testing.T) {
	t.Parallel()

	roundTrip[remotestoptransaction.Req](t, remoteStopReq)
	roundTrip[remotestoptransaction.Conf](t, `{"status":"Rejected"}`)

	checkPayloadError(
		t, encodeErr(t, remotestoptransaction.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_reset(t *testing.T) {
	t.Parallel()

	roundTrip[reset.Req](t, resetReq)
	roundTrip[reset.Conf](t, acceptedStatus)

	checkPayloadError(
		t, encodeErr(t, reset.Req{}), "type",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, reset.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_unlockConnector(t *testing.T) {
	t.Parallel()

	roundTrip[unlockconnector.Req](t, unlockConnectorReq)
	roundTrip[unlockconnector.Conf](t, `{"status":"Unlocked"}`)

	checkPayloadError(
		t, decodeErr[unlockconnector.Req](t, `{"connectorId":0}`),
		fieldConnectorId, ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, unlockconnector.Req{}), fieldConnectorId,
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, unlockconnector.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}
