//go:build !functional && !integration

package ocpp16j_test

import (
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16messages/triggermessage"
)

// Payloads of the Reservation, Smart Charging and Remote Trigger Actions,
// each with every field, in the order of the tables of chapters 6 and 7.
const (
	reserveNowReq = `{"connectorId":1,"expiryDate":"2026-12-01T10:00:00Z",` +
		`"idTag":"B4F62CEF","parentIdTag":"PARENT","reservationId":7}`
	// chargingScheduleFull is a ChargingSchedule with every field.
	chargingScheduleFull = `{"duration":3600,` +
		`"startSchedule":"2026-12-01T00:00:00Z","chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":16.5,` +
		`"numberPhases":3},{"startPeriod":1800,"limit":8}],` +
		`"minChargingRate":6.1}`
	// chargingScheduleShort is a ChargingSchedule with the required
	// fields only.
	chargingScheduleShort = `{"chargingRateUnit":"W",` +
		`"chargingSchedulePeriod":[{"startPeriod":0,"limit":11000}]}`
	setChargingProfileReq = `{"connectorId":1,"csChargingProfiles":` +
		`{"chargingProfileId":12,"transactionId":34,"stackLevel":0,` +
		`"chargingProfilePurpose":"TxProfile",` +
		`"chargingProfileKind":"Recurring","recurrencyKind":"Daily",` +
		`"validFrom":"2026-12-01T00:00:00Z",` +
		`"validTo":"2026-12-31T00:00:00Z",` +
		`"chargingSchedule":` + chargingScheduleFull + `}}`
	// profileStart starts a SetChargingProfile.req, up to the field
	// chargingSchedule.
	profileStart = `{"connectorId":0,"csChargingProfiles":` +
		`{"chargingProfileId":1,"stackLevel":0,` +
		`"chargingProfilePurpose":"ChargePointMaxProfile",` +
		`"chargingProfileKind":"Absolute","chargingSchedule":`
	// profileEnd ends a payload that starts with profileStart.
	profileEnd = `}}`
	// periodsStart starts a ChargingSchedule, up to the list of periods.
	periodsStart = `{"chargingRateUnit":"A",` +
		`"chargingSchedulePeriod":`
	clearChargingProfileReq = `{"id":12,"connectorId":1,` +
		`"chargingProfilePurpose":"TxDefaultProfile","stackLevel":2}`
	getCompositeScheduleReq = `{"connectorId":1,"duration":3600,` +
		`"chargingRateUnit":"W"}`
	getCompositeScheduleConf = `{"status":"Accepted","connectorId":1,` +
		`"scheduleStart":"2026-12-01T00:00:00Z","chargingSchedule":` +
		chargingScheduleFull + `}`
	triggerMessageReq = `{"requestedMessage":"MeterValues",` +
		`"connectorId":1}`
	// fieldPeriod is the first ChargingSchedulePeriod of a
	// SetChargingProfile.req.
	fieldPeriod = "csChargingProfiles.chargingSchedule." +
		"chargingSchedulePeriod[0]"
	fieldSchedulePeriodStart  = fieldPeriod + ".startPeriod"
	fieldScheduleLimit        = fieldPeriod + ".limit"
	fieldRequestedMessage     = "requestedMessage"
	fieldChargingProfilesRoot = "csChargingProfiles"
)

func TestPayload_reserveNow(t *testing.T) {
	t.Parallel()

	roundTrip[reservenow.Req](t, reserveNowReq)
	roundTrip[reservenow.Conf](t, `{"status":"Occupied"}`)

	checkPayloadError(
		t, decodeErr[reservenow.Req](t, `{"connectorId":-1,`+
			`"expiryDate":"2026-12-01T10:00:00Z","idTag":"A",`+
			`"reservationId":7}`),
		fieldConnectorId, ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, reservenow.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_cancelReservation(t *testing.T) {
	t.Parallel()

	roundTrip[cancelreservation.Req](t, `{"reservationId":7}`)
	roundTrip[cancelreservation.Conf](t, `{"status":"Rejected"}`)

	checkPayloadError(
		t, decodeErr[cancelreservation.Req](t, `{"reservationId":"7"}`),
		"reservationId", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, cancelreservation.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_setChargingProfile(t *testing.T) {
	t.Parallel()

	req := roundTrip[setchargingprofile.Req](t, setChargingProfileReq)
	if req.CsChargingProfiles().TransactionId() == nil {
		t.Fatal("transactionId is lost")
	}

	roundTrip[setchargingprofile.Req](
		t, profileStart+chargingScheduleShort+profileEnd,
	)
	roundTrip[setchargingprofile.Conf](t, `{"status":"NotSupported"}`)
}

func TestPayload_setChargingProfileErrors(t *testing.T) {
	t.Parallel()

	// Errata v4.0 item 4.17: the first startPeriod is 0.
	checkPayloadError(
		t, decodeErr[setchargingprofile.Req](t, profileStart+
			periodsStart+
			`[{"startPeriod":5,"limit":8}]}`+profileEnd),
		fieldSchedulePeriodStart,
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[setchargingprofile.Req](t, profileStart+
			periodsStart+
			`[{"startPeriod":0.5,"limit":8}]}`+profileEnd),
		fieldSchedulePeriodStart, ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[setchargingprofile.Req](t, profileStart+
			periodsStart+
			`[{"startPeriod":0,"limit":"8"}]}`+profileEnd),
		fieldScheduleLimit, ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[setchargingprofile.Req](
			t, `{"connectorId":1,"csChargingProfiles":[]}`,
		),
		fieldChargingProfilesRoot, ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, setchargingprofile.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)

	// The zero value has no chargingProfilePurpose, chargingProfileKind,
	// chargingRateUnit or chargingSchedulePeriod.
	faults := payloadErrors(t, encodeErr(t, setchargingprofile.Req{}))
	if len(faults) < oneFault {
		t.Fatal("expected faults for the zero value")
	}
}

func TestPayload_clearChargingProfile(t *testing.T) {
	t.Parallel()

	roundTrip[clearchargingprofile.Req](t, clearChargingProfileReq)
	roundTrip[clearchargingprofile.Req](t, emptyObject)
	roundTrip[clearchargingprofile.Conf](t, `{"status":"Unknown"}`)

	checkPayloadError(
		t, decodeErr[clearchargingprofile.Req](
			t, `{"chargingProfilePurpose":"Other"}`,
		),
		"chargingProfilePurpose", ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, clearchargingprofile.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_getCompositeSchedule(t *testing.T) {
	t.Parallel()

	roundTrip[getcompositeschedule.Req](t, getCompositeScheduleReq)
	roundTrip[getcompositeschedule.Req](t, `{"connectorId":0,"duration":60}`)
	roundTrip[getcompositeschedule.Conf](t, getCompositeScheduleConf)
	roundTrip[getcompositeschedule.Conf](t, `{"status":"Rejected"}`)

	checkPayloadError(
		t, decodeErr[getcompositeschedule.Conf](t, `{"status":"Accepted",`+
			`"chargingSchedule":{"chargingRateUnit":"A",`+
			`"chargingSchedulePeriod":[]}}`),
		"chargingSchedule.chargingSchedulePeriod",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, getcompositeschedule.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_triggerMessage(t *testing.T) {
	t.Parallel()

	roundTrip[triggermessage.Req](t, triggerMessageReq)
	roundTrip[triggermessage.Req](t, `{"requestedMessage":"Heartbeat"}`)
	roundTrip[triggermessage.Conf](t, `{"status":"NotImplemented"}`)

	checkPayloadError(
		t, decodeErr[triggermessage.Req](
			t, `{"requestedMessage":"Authorize"}`,
		),
		fieldRequestedMessage, ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, triggermessage.Req{}), fieldRequestedMessage,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, triggermessage.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}
