//go:build !functional && !integration

package ocpp16j_test

import (
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// allActions returns the 28 Actions of OCPP 1.6 Edition 2 and the 11 Actions
// of the Security Whitepaper.
func allActions() []ocpp16j.Action {
	return []ocpp16j.Action{
		ocpp16j.ActionAuthorize,
		ocpp16j.ActionBootNotification,
		ocpp16j.ActionCancelReservation,
		ocpp16j.ActionChangeAvailability,
		ocpp16j.ActionChangeConfiguration,
		ocpp16j.ActionClearCache,
		ocpp16j.ActionClearChargingProfile,
		ocpp16j.ActionDataTransfer,
		ocpp16j.ActionDiagnosticsStatusNotification,
		ocpp16j.ActionFirmwareStatusNotification,
		ocpp16j.ActionGetCompositeSchedule,
		ocpp16j.ActionGetConfiguration,
		ocpp16j.ActionGetDiagnostics,
		ocpp16j.ActionGetLocalListVersion,
		ocpp16j.ActionHeartbeat,
		ocpp16j.ActionMeterValues,
		ocpp16j.ActionRemoteStartTransaction,
		ocpp16j.ActionRemoteStopTransaction,
		ocpp16j.ActionReserveNow,
		ocpp16j.ActionReset,
		ocpp16j.ActionSendLocalList,
		ocpp16j.ActionSetChargingProfile,
		ocpp16j.ActionStartTransaction,
		ocpp16j.ActionStatusNotification,
		ocpp16j.ActionStopTransaction,
		ocpp16j.ActionTriggerMessage,
		ocpp16j.ActionUnlockConnector,
		ocpp16j.ActionUpdateFirmware,
		ocpp16j.ActionCertificateSigned,
		ocpp16j.ActionDeleteCertificate,
		ocpp16j.ActionExtendedTriggerMessage,
		ocpp16j.ActionGetInstalledCertificateIds,
		ocpp16j.ActionGetLog,
		ocpp16j.ActionInstallCertificate,
		ocpp16j.ActionLogStatusNotification,
		ocpp16j.ActionSecurityEventNotification,
		ocpp16j.ActionSignCertificate,
		ocpp16j.ActionSignedFirmwareStatusNotification,
		ocpp16j.ActionSignedUpdateFirmware,
	}
}

// actionCount is the number of Actions in OCPP 1.6: 28 in Edition 2 (chapters
// 4 and 5) and 11 in the Security Whitepaper (chapter 5).
const actionCount = 39

func TestAction_count(t *testing.T) {
	t.Parallel()

	if len(allActions()) != actionCount {
		t.Fatalf(errFmtGotWant, len(allActions()), actionCount)
	}
}

func TestAction_IsValid_allActions(t *testing.T) {
	t.Parallel()

	for _, action := range allActions() {
		if !action.IsValid() {
			t.Errorf("%q: IsValid() = false", action)
		}
	}
}

func TestAction_IsValid_caseSensitive(t *testing.T) {
	t.Parallel()

	if ocpp16j.Action("heartbeat").IsValid() {
		t.Fatal(`"heartbeat" must not be valid: Actions are case-sensitive`)
	}
}

func TestAction_IsValid_withSlash(t *testing.T) {
	t.Parallel()

	if ocpp16j.Action("/Heartbeat").IsValid() {
		t.Fatal(`"/Heartbeat" must not be valid: no preceding slash`)
	}
}

func TestAction_IsValid_empty(t *testing.T) {
	t.Parallel()

	if ocpp16j.Action("").IsValid() {
		t.Fatal(`"" must not be valid`)
	}
}

func TestAction_String(t *testing.T) {
	t.Parallel()

	if got := ocpp16j.ActionHeartbeat.String(); got != "Heartbeat" {
		t.Fatalf(errFmtGotWantQ, got, "Heartbeat")
	}
}
