//go:build fuzz

package fuzz

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/aasanchez/ocpp16j"
	"github.com/aasanchez/ocpp16messages/authorize"
	"github.com/aasanchez/ocpp16messages/bootnotification"
	"github.com/aasanchez/ocpp16messages/cancelreservation"
	"github.com/aasanchez/ocpp16messages/changeavailability"
	"github.com/aasanchez/ocpp16messages/changeconfiguration"
	"github.com/aasanchez/ocpp16messages/clearcache"
	"github.com/aasanchez/ocpp16messages/clearchargingprofile"
	"github.com/aasanchez/ocpp16messages/datatransfer"
	"github.com/aasanchez/ocpp16messages/diagnosticsstatusnotification"
	"github.com/aasanchez/ocpp16messages/firmwarestatusnotification"
	"github.com/aasanchez/ocpp16messages/getcompositeschedule"
	"github.com/aasanchez/ocpp16messages/getconfiguration"
	"github.com/aasanchez/ocpp16messages/getdiagnostics"
	"github.com/aasanchez/ocpp16messages/getlocallistversion"
	"github.com/aasanchez/ocpp16messages/heartbeat"
	"github.com/aasanchez/ocpp16messages/metervalues"
	"github.com/aasanchez/ocpp16messages/remotestarttransaction"
	"github.com/aasanchez/ocpp16messages/remotestoptransaction"
	"github.com/aasanchez/ocpp16messages/reservenow"
	"github.com/aasanchez/ocpp16messages/reset"
	"github.com/aasanchez/ocpp16messages/sendlocallist"
	"github.com/aasanchez/ocpp16messages/setchargingprofile"
	"github.com/aasanchez/ocpp16messages/starttransaction"
	"github.com/aasanchez/ocpp16messages/statusnotification"
	"github.com/aasanchez/ocpp16messages/stoptransaction"
	"github.com/aasanchez/ocpp16messages/triggermessage"
	"github.com/aasanchez/ocpp16messages/unlockconnector"
	"github.com/aasanchez/ocpp16messages/updatefirmware"
)

const (
	// responseSuffix ends the name of the confirmation of an Action.
	responseSuffix = "Response"
	// emptyObjectSeed is a Payload with no fields.
	emptyObjectSeed = "{}"
)

// payloadSeeds holds, for each of the 56 messages, valid payloads built
// from its official OCPP-J 1.6 JSON schema: one with every field and one
// with the required fields only. The key is the name of the schema.
//
//go:embed seeds/payloads.json
var payloadSeeds []byte

// payloadChecker decodes data as one message and checks the result.
type payloadChecker func(t *testing.T, data []byte)

// payloadEntry is a message name and its checker.
type payloadEntry struct {
	name  string
	check payloadChecker
}

// FuzzDecodePayload feeds random bytes to DecodePayload of each of the 56
// messages and verifies:
//   - it never panics;
//   - every error wraps [ocpp16j.ErrInvalidMessage] and holds a
//     [*ocpp16j.PayloadError] with an ErrorCode of Table 7;
//   - a payload that decodes also encodes, the encoded payload decodes
//     again, and encoding it again gives the same bytes.
//
// The first fuzz argument chooses the message.
func FuzzDecodePayload(f *testing.F) {
	entries := payloadEntries()

	var seeds map[string][]json.RawMessage

	err := json.Unmarshal(payloadSeeds, &seeds)
	if err != nil {
		f.Fatal(err)
	}

	for index, entry := range entries {
		if seeds[entry.name] == nil {
			f.Fatalf("no seed for %s", entry.name)
		}

		for _, seed := range seeds[entry.name] {
			f.Add(uint8(index), []byte(seed))
		}

		f.Add(uint8(index), []byte(emptyObjectSeed))
		f.Add(uint8(index), []byte(nullSeed))
	}

	f.Fuzz(func(t *testing.T, index uint8, data []byte) {
		entries[int(index)%len(entries)].check(t, data)
	})
}

// checkerFor returns the payloadChecker of the message P.
func checkerFor[P ocpp16j.Payload]() payloadChecker {
	return func(t *testing.T, data []byte) {
		t.Helper()

		message, err := ocpp16j.DecodePayload[P](data)
		if err != nil {
			checkPayloadFault(t, data, err)

			return
		}

		encoded := encodePayload(t, data, message)

		again, err := ocpp16j.DecodePayload[P](encoded)
		if err != nil {
			t.Fatalf("%s encoded as %s, which does not decode: %v",
				data, encoded, err)
		}

		encodedAgain := encodePayload(t, encoded, again)
		if !bytes.Equal(encoded, encodedAgain) {
			t.Fatalf("%s encoded as %s, then as %s",
				data, encoded, encodedAgain)
		}
	}
}

// encodePayload encodes a message decoded from data, and fails t when
// EncodePayload returns an error.
func encodePayload[P ocpp16j.Payload](
	t *testing.T,
	data []byte,
	message P,
) json.RawMessage {
	t.Helper()

	encoded, err := ocpp16j.EncodePayload(message)
	if err != nil {
		t.Fatalf("%s decodes but does not encode: %v", data, err)
	}

	return encoded
}

// checkPayloadFault fails t when err does not wrap ErrInvalidMessage or
// holds no PayloadError with an ErrorCode of Table 7.
func checkPayloadFault(t *testing.T, data []byte, err error) {
	t.Helper()

	if !errors.Is(err, ocpp16j.ErrInvalidMessage) {
		t.Fatalf("%s: error does not wrap ErrInvalidMessage: %v", data, err)
	}

	var fault *ocpp16j.PayloadError
	if !errors.As(err, &fault) {
		t.Fatalf("%s: error holds no PayloadError: %v", data, err)
	}

	if !fault.ErrorCode.IsValid() {
		t.Fatalf("%s: ErrorCode %q is not in Table 7", data, fault.ErrorCode)
	}
}

// payloadEntries returns the checkers of the 56 messages, sorted by name.
// The name of a request is the name of its Action; the name of a
// confirmation adds the suffix Response.
func payloadEntries() []payloadEntry {
	var entries []payloadEntry

	add := func(action string, req, conf payloadChecker) {
		entries = append(entries,
			payloadEntry{name: action, check: req},
			payloadEntry{name: action + responseSuffix, check: conf},
		)
	}

	addChargePointCheckers(add)
	addCentralSystemCheckers(add)

	slices.SortFunc(entries, func(first, second payloadEntry) int {
		return strings.Compare(first.name, second.name)
	})

	return entries
}

// addChecker adds the checkers of the request and the confirmation of an
// Action.
type addChecker func(action string, req, conf payloadChecker)

// addChargePointCheckers adds the Actions of chapter 4, Operations
// Initiated by Charge Point. DataTransfer, which both sides can send, is
// here.
func addChargePointCheckers(add addChecker) {
	add("Authorize",
		checkerFor[authorize.Req](),
		checkerFor[authorize.Conf]())
	add("BootNotification",
		checkerFor[bootnotification.Req](),
		checkerFor[bootnotification.Conf]())
	add("DataTransfer",
		checkerFor[datatransfer.Req](),
		checkerFor[datatransfer.Conf]())
	add("DiagnosticsStatusNotification",
		checkerFor[diagnosticsstatusnotification.Req](),
		checkerFor[diagnosticsstatusnotification.Conf]())
	add("FirmwareStatusNotification",
		checkerFor[firmwarestatusnotification.Req](),
		checkerFor[firmwarestatusnotification.Conf]())
	add("Heartbeat",
		checkerFor[heartbeat.Req](),
		checkerFor[heartbeat.Conf]())
	add("MeterValues",
		checkerFor[metervalues.Req](),
		checkerFor[metervalues.Conf]())
	add("StartTransaction",
		checkerFor[starttransaction.Req](),
		checkerFor[starttransaction.Conf]())
	add("StatusNotification",
		checkerFor[statusnotification.Req](),
		checkerFor[statusnotification.Conf]())
	add("StopTransaction",
		checkerFor[stoptransaction.Req](),
		checkerFor[stoptransaction.Conf]())
}

// addCentralSystemCheckers adds the Actions of chapter 5, Operations
// Initiated by Central System.
func addCentralSystemCheckers(add addChecker) {
	add("CancelReservation",
		checkerFor[cancelreservation.Req](),
		checkerFor[cancelreservation.Conf]())
	add("ChangeAvailability",
		checkerFor[changeavailability.Req](),
		checkerFor[changeavailability.Conf]())
	add("ChangeConfiguration",
		checkerFor[changeconfiguration.Req](),
		checkerFor[changeconfiguration.Conf]())
	add("ClearCache",
		checkerFor[clearcache.Req](),
		checkerFor[clearcache.Conf]())
	add("ClearChargingProfile",
		checkerFor[clearchargingprofile.Req](),
		checkerFor[clearchargingprofile.Conf]())
	add("GetCompositeSchedule",
		checkerFor[getcompositeschedule.Req](),
		checkerFor[getcompositeschedule.Conf]())
	add("GetConfiguration",
		checkerFor[getconfiguration.Req](),
		checkerFor[getconfiguration.Conf]())
	add("GetDiagnostics",
		checkerFor[getdiagnostics.Req](),
		checkerFor[getdiagnostics.Conf]())
	add("GetLocalListVersion",
		checkerFor[getlocallistversion.Req](),
		checkerFor[getlocallistversion.Conf]())
	add("RemoteStartTransaction",
		checkerFor[remotestarttransaction.Req](),
		checkerFor[remotestarttransaction.Conf]())
	add("RemoteStopTransaction",
		checkerFor[remotestoptransaction.Req](),
		checkerFor[remotestoptransaction.Conf]())
	add("ReserveNow",
		checkerFor[reservenow.Req](),
		checkerFor[reservenow.Conf]())
	add("Reset",
		checkerFor[reset.Req](),
		checkerFor[reset.Conf]())
	add("SendLocalList",
		checkerFor[sendlocallist.Req](),
		checkerFor[sendlocallist.Conf]())
	add("SetChargingProfile",
		checkerFor[setchargingprofile.Req](),
		checkerFor[setchargingprofile.Conf]())
	add("TriggerMessage",
		checkerFor[triggermessage.Req](),
		checkerFor[triggermessage.Conf]())
	add("UnlockConnector",
		checkerFor[unlockconnector.Req](),
		checkerFor[unlockconnector.Conf]())
	add("UpdateFirmware",
		checkerFor[updatefirmware.Req](),
		checkerFor[updatefirmware.Conf]())
}
