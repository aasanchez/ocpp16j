//go:build !functional && !integration

package ocpp16j_test

import (
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// Payloads of the Firmware Management and Local Auth List Management
// Actions, each with every field, in the order of the tables of chapters 6
// and 7.
const (
	getDiagnosticsReq = `{"location":"ftp://example.com/diagnostics",` +
		`"retries":3,"retryInterval":60,` +
		`"startTime":"2026-11-29T00:00:00Z","stopTime":"2026-11-30T00:00:00Z"}`
	getDiagnosticsConf = `{"fileName":"diagnostics.zip"}`
	updateFirmwareReq  = `{"location":"https://example.com/fw.bin",` +
		`"retries":3,"retrieveDate":"2026-12-01T02:00:00Z",` +
		`"retryInterval":60}`
	sendLocalListReq = `{"listVersion":5,"localAuthorizationList":` +
		`[{"idTag":"B4F62CEF","idTagInfo":` +
		`{"expiryDate":"2026-12-31T23:59:59Z","parentIdTag":"PARENT",` +
		`"status":"Accepted"}},` +
		`{"idTag":"C5A73DF0","idTagInfo":{"status":"Blocked"}}],` +
		`"updateType":"Full"}`
	// listStart starts a SendLocalList.req.
	listStart = `{"listVersion":5,`
	// fieldRetries is the retries field of UpdateFirmware.req.
	fieldRetries = "retries"
)

func TestPayload_getDiagnostics(t *testing.T) {
	t.Parallel()

	roundTrip[getdiagnostics.Req](t, getDiagnosticsReq)
	roundTrip[getdiagnostics.Req](t, `{"location":"ftp://example.com/"}`)
	roundTrip[getdiagnostics.Conf](t, getDiagnosticsConf)
	roundTrip[getdiagnostics.Conf](t, emptyObject)

	checkPayloadError(
		t, decodeErr[getdiagnostics.Req](t, `{"location":1}`),
		"location", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
}

func TestPayload_diagnosticsStatusNotification(t *testing.T) {
	t.Parallel()

	roundTrip[diagnosticsstatusnotification.Req](t, `{"status":"Uploaded"}`)
	roundTrip[diagnosticsstatusnotification.Conf](t, emptyObject)

	checkPayloadError(
		t, encodeErr(t, diagnosticsstatusnotification.Req{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_firmwareStatusNotification(t *testing.T) {
	t.Parallel()

	roundTrip[firmwarestatusnotification.Req](t, `{"status":"Installed"}`)
	roundTrip[firmwarestatusnotification.Conf](t, emptyObject)

	checkPayloadError(
		t, decodeErr[firmwarestatusnotification.Req](
			t, `{"status":"Uploaded"}`,
		),
		fieldStatus, ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, firmwarestatusnotification.Req{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_updateFirmware(t *testing.T) {
	t.Parallel()

	roundTrip[updatefirmware.Req](t, updateFirmwareReq)
	roundTrip[updatefirmware.Conf](t, emptyObject)
}

func TestPayload_updateFirmwareIntegers(t *testing.T) {
	t.Parallel()

	// Errata v1.0, item 2.4: retries and retryInterval are integers.
	checkPayloadError(
		t, decodeErr[updatefirmware.Req](t, `{"location":"x",`+
			`"retries":1.5,"retrieveDate":"2026-12-01T02:00:00Z"}`),
		fieldRetries, ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, decodeErr[updatefirmware.Req](
			t, `{"location":"x","retries":3}`,
		),
		"retrieveDate", ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_getLocalListVersion(t *testing.T) {
	t.Parallel()

	roundTrip[getlocallistversion.Req](t, emptyObject)
	roundTrip[getlocallistversion.Conf](t, `{"listVersion":-1}`)
}

func TestPayload_sendLocalList(t *testing.T) {
	t.Parallel()

	req := roundTrip[sendlocallist.Req](t, sendLocalListReq)
	if len(req.LocalAuthorizationList()) != twoErrors {
		t.Fatalf("unexpected list %v", req.LocalAuthorizationList())
	}

	roundTrip[sendlocallist.Req](t, `{"listVersion":5,"updateType":"Full"}`)
	roundTrip[sendlocallist.Conf](t, `{"status":"VersionMismatch"}`)
}

func TestPayload_sendLocalListErrors(t *testing.T) {
	t.Parallel()

	checkPayloadError(
		t, decodeErr[sendlocallist.Req](t, listStart+
			`"localAuthorizationList":[{"idTag":"A","idTagInfo":`+
			`{"status":"Accepted"}},{"idTag":"a","idTagInfo":`+
			`{"status":"Accepted"}}],"updateType":"Full"}`),
		"localAuthorizationList[1].idTag",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	// Errata v1.0, item 2.2: expiryDate belongs inside idTagInfo.
	checkPayloadError(
		t, decodeErr[sendlocallist.Req](t, listStart+
			`"localAuthorizationList":[{"idTag":"A",`+
			`"expiryDate":"2026-12-31T23:59:59Z","idTagInfo":`+
			`{"status":"Accepted"}}],"updateType":"Full"}`),
		"localAuthorizationList[0].expiryDate",
		ocpp16j.ErrorCodeFormationViolation,
	)
	checkPayloadError(
		t, decodeErr[sendlocallist.Req](t, listStart+
			`"localAuthorizationList":["A"],"updateType":"Full"}`),
		"localAuthorizationList[0]",
		ocpp16j.ErrorCodeTypeConstraintViolation,
	)
	checkPayloadError(
		t, encodeErr(t, sendlocallist.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)

	faults := payloadErrors(t, encodeErr(t, sendlocallist.Req{}))
	if len(faults) != twoErrors {
		t.Fatalf("expected listVersion and updateType, got %v", faults)
	}
}
