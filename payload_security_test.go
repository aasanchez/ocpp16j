//go:build !functional && !integration

package ocpp16j_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
)

// Payloads of the Security Whitepaper, each with every field, in the order of
// the tables of its chapters 5 and 6.
const (
	pemLine        = `-----BEGIN CERTIFICATE-----\nMIIB\n`
	statusAccepted = `{"status":"Accepted"}`
	hashData       = `{"hashAlgorithm":"SHA256","issuerNameHash":"a1b2",` +
		`"issuerKeyHash":"c3d4","serialNumber":"1f"}`
	getLogReq = `{"logType":"SecurityLog","requestId":7,"retries":3,` +
		`"retryInterval":60,"log":{"remoteLocation":"https://example.com/",` +
		`"oldestTimestamp":"2026-11-29T00:00:00Z",` +
		`"latestTimestamp":"2026-11-30T00:00:00Z"}}`
	signedUpdateFirmwareReq = `{"retries":3,"retryInterval":60,` +
		`"requestId":7,"firmware":{"location":"https://example.com/fw.bin",` +
		`"retrieveDateTime":"2026-12-01T02:00:00Z",` +
		`"installDateTime":"2026-12-01T03:00:00Z",` +
		`"signingCertificate":"` + pemLine + `","signature":"c2ln"}}`
	// textEnd ends an object whose last field is a string.
	textEnd = `"}`
	// csrLimit is the maximum length of csr (section 5.17).
	csrLimit = 5500
)

func TestPayload_certificateSigned(t *testing.T) {
	t.Parallel()

	req := roundTrip[certificatesigned.Req](
		t, `{"certificateChain":"`+pemLine+textEnd,
	)
	if !strings.Contains(req.CertificateChain(), "MIIB") {
		t.Fatalf("got certificateChain %q", req.CertificateChain())
	}

	roundTrip[certificatesigned.Conf](t, statusAccepted)
	checkPayloadError(
		t, encodeErr(t, certificatesigned.Conf{}), fieldStatus,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_deleteCertificate(t *testing.T) {
	t.Parallel()

	roundTrip[deletecertificate.Req](
		t, `{"certificateHashData":`+hashData+`}`,
	)
	roundTrip[deletecertificate.Conf](t, `{"status":"NotFound"}`)
	checkPayloadError(
		t, decodeErr[deletecertificate.Req](
			t, `{"certificateHashData":{"hashAlgorithm":"SHA256",`+
				`"issuerNameHash":"zz","issuerKeyHash":"c3d4",`+
				`"serialNumber":"1f"}}`,
		),
		"certificateHashData.issuerNameHash",
		ocpp16j.ErrorCodePropertyConstraintViolation,
	)
}

func TestPayload_extendedTriggerMessage(t *testing.T) {
	t.Parallel()

	roundTrip[extendedtriggermessage.Req](
		t, `{"requestedMessage":"SignChargePointCertificate","connectorId":1}`,
	)
	roundTrip[extendedtriggermessage.Conf](t, `{"status":"NotImplemented"}`)
	checkPayloadError(
		t, decodeErr[extendedtriggermessage.Req](
			t, `{"requestedMessage":"DiagnosticsStatusNotification"}`,
		),
		"requestedMessage", ocpp16j.ErrorCodePropertyConstraintViolation,
	)
}

func TestPayload_getInstalledCertificateIds(t *testing.T) {
	t.Parallel()

	roundTrip[getinstalledcertificateids.Req](
		t, `{"certificateType":"ManufacturerRootCertificate"}`,
	)
	conf := roundTrip[getinstalledcertificateids.Conf](
		t, `{"status":"Accepted","certificateHashData":[`+hashData+`]}`,
	)

	if len(conf.CertificateHashData()) != oneFault {
		t.Fatalf("got %v", conf.CertificateHashData())
	}

	roundTrip[getinstalledcertificateids.Conf](t, `{"status":"NotFound"}`)
}

func TestPayload_getLog(t *testing.T) {
	t.Parallel()

	roundTrip[getlog.Req](t, getLogReq)
	roundTrip[getlog.Conf](
		t, `{"status":"AcceptedCanceled","filename":"security.log"}`,
	)
	checkPayloadError(
		t, decodeErr[getlog.Req](
			t, `{"logType":"SecurityLog","requestId":7,"log":{}}`,
		),
		"log.remoteLocation", ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_installCertificate(t *testing.T) {
	t.Parallel()

	roundTrip[installcertificate.Req](
		t, `{"certificateType":"CentralSystemRootCertificate",`+
			`"certificate":"`+pemLine+textEnd,
	)
	roundTrip[installcertificate.Conf](t, `{"status":"Failed"}`)
}

func TestPayload_securityNotifications(t *testing.T) {
	t.Parallel()

	roundTrip[logstatusnotification.Req](
		t, `{"status":"Uploading","requestId":7}`,
	)
	roundTrip[logstatusnotification.Conf](t, emptyObject)
	roundTrip[signedfirmwarestatusnotification.Req](
		t, `{"status":"InvalidSignature","requestId":7}`,
	)
	roundTrip[signedfirmwarestatusnotification.Conf](t, emptyObject)
	roundTrip[securityeventnotification.Req](
		t, `{"type":"InvalidCentralSystemCertificate",`+
			`"timestamp":"2026-11-30T12:00:00Z","techInfo":"expired"}`,
	)
	roundTrip[securityeventnotification.Conf](t, emptyObject)
}

func TestPayload_signCertificate(t *testing.T) {
	t.Parallel()

	roundTrip[signcertificate.Req](t, `{"csr":"`+pemLine+textEnd)
	roundTrip[signcertificate.Conf](t, `{"status":"Rejected"}`)

	// The section of the Security Whitepaper is cited as such: it has its own
	// section numbers.
	fault := payloadFault(
		t, decodeErr[signcertificate.Req](
			t, `{"csr":"`+strings.Repeat("a", csrLimit+oneFault)+textEnd,
		),
		"csr", ocpp16j.ErrorCodePropertyConstraintViolation,
	)
	if fault.Section != "OCPP 1.6 Security section 5.17" {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

func TestPayload_securitySectionOfMissingField(t *testing.T) {
	t.Parallel()

	fault := payloadFault(
		t, decodeErr[getlog.Conf](t, emptyObject),
		fieldStatus, ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
	if fault.Section != "OCPP 1.6 Security section 5.10" {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

func TestPayload_signedUpdateFirmware(t *testing.T) {
	t.Parallel()

	roundTrip[signedupdatefirmware.Req](t, signedUpdateFirmwareReq)
	roundTrip[signedupdatefirmware.Conf](t, `{"status":"RevokedCertificate"}`)
	checkPayloadError(
		t, decodeErr[signedupdatefirmware.Req](
			t, `{"requestId":7,"firmware":"https://example.com/fw.bin"}`,
		),
		"firmware", ocpp16j.ErrorCodeTypeConstraintViolation,
	)
}

func TestPayload_securityZeroRequests(t *testing.T) {
	t.Parallel()

	// No constructor returns the zero value of these messages, so
	// EncodePayload reports the first required field.
	for field, err := range map[string]error{
		"certificateHashData.hashAlgorithm": encodeErr(
			t, deletecertificate.Req{},
		),
		"requestedMessage": encodeErr(t, extendedtriggermessage.Req{}),
		"certificateType":  encodeErr(t, getinstalledcertificateids.Req{}),
		"logType":          encodeErr(t, getlog.Req{}),
	} {
		faults := payloadErrors(t, err)
		if faults[firstFault].Field != field {
			t.Errorf("got field %q, want %q", faults[firstFault].Field, field)
		}
	}

	checkPayloadError(
		t, encodeErr(t, installcertificate.Req{}), "certificateType",
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)
}

func TestPayload_securityZeroStatuses(t *testing.T) {
	t.Parallel()

	for _, err := range []error{
		encodeErr(t, getinstalledcertificateids.Conf{}),
		encodeErr(t, getlog.Conf{}),
		encodeErr(t, logstatusnotification.Req{}),
		encodeErr(t, signedfirmwarestatusnotification.Req{}),
	} {
		checkPayloadError(
			t, err, fieldStatus,
			ocpp16j.ErrorCodeOccurenceConstraintViolation,
		)
	}
}
