package ocpp16j

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Action("")

// Action is the Action of a [Call]: "the name of the remote procedure or
// action. This will be a case-sensitive string containing the same value as
// the Action-field in SOAP-based messages, without the preceding slash."
//
// OCPP 1.6 has 39 Actions: one for each of the 28 operations of chapters 4
// and 5 of OCPP 1.6 Edition 2, and one for each of the 11 operations that the
// Security Whitepaper ("Improved security for OCPP 1.6-J", Edition 4) adds.
// The constants below hold them. IsValid reports whether a value is one of
// them.
//
// [Parse] keeps the Action of a Call as received, also when it is not one of
// the 39: Table 7 makes an unknown Action a reason for a [CallError] with
// [ErrorCodeNotImplemented] ("Requested Action is not known by receiver"),
// and the application decides whether to send it. Use IsValid to find out.
//
// Spec: OCPP-J 1.6, section 4.2.1, Table 4.
type Action string

// [Action] values: the operations of OCPP 1.6 Edition 2, chapters 4
// (initiated by the Charge Point) and 5 (initiated by the Central System).
const (
	// ActionAuthorize is "Authorize", sent by the Charge Point (OCPP 1.6
	// Edition 2, section 4.1; messages Authorize.req, section 6.1, and
	// Authorize.conf, section 6.2).
	ActionAuthorize Action = "Authorize"
	// ActionBootNotification is "BootNotification", sent by the Charge Point
	// (OCPP 1.6 Edition 2, section 4.2; messages BootNotification.req, section
	// 6.3, and BootNotification.conf, section 6.4).
	ActionBootNotification Action = "BootNotification"
	// ActionCancelReservation is "CancelReservation", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.1; messages CancelReservation.req,
	// section 6.5, and CancelReservation.conf, section 6.6).
	ActionCancelReservation Action = "CancelReservation"
	// ActionChangeAvailability is "ChangeAvailability", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.2; messages ChangeAvailability.req,
	// section 6.7, and ChangeAvailability.conf, section 6.8).
	ActionChangeAvailability Action = "ChangeAvailability"
	// ActionChangeConfiguration is "ChangeConfiguration", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.3; messages
	// ChangeConfiguration.req, section 6.9, and ChangeConfiguration.conf,
	// section 6.10).
	ActionChangeConfiguration Action = "ChangeConfiguration"
	// ActionClearCache is "ClearCache", sent by the Central System (OCPP 1.6
	// Edition 2, section 5.4; messages ClearCache.req, section 6.11, and
	// ClearCache.conf, section 6.12).
	ActionClearCache Action = "ClearCache"
	// ActionClearChargingProfile is "ClearChargingProfile", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.5; messages
	// ClearChargingProfile.req, section 6.13, and ClearChargingProfile.conf,
	// section 6.14).
	ActionClearChargingProfile Action = "ClearChargingProfile"
	// ActionDataTransfer is "DataTransfer", sent by the Charge Point or the
	// Central System (OCPP 1.6 Edition 2, section 4.3 and 5.6; messages
	// DataTransfer.req, section 6.15, and DataTransfer.conf, section 6.16).
	ActionDataTransfer Action = "DataTransfer"
	// ActionDiagnosticsStatusNotification is "DiagnosticsStatusNotification",
	// sent by the Charge Point (OCPP 1.6 Edition 2, section 4.4; messages
	// DiagnosticsStatusNotification.req, section 6.17, and
	// DiagnosticsStatusNotification.conf, section 6.18).
	ActionDiagnosticsStatusNotification Action = "DiagnosticsStatusNotification"
	// ActionFirmwareStatusNotification is "FirmwareStatusNotification", sent by
	// the Charge Point (OCPP 1.6 Edition 2, section 4.5; messages
	// FirmwareStatusNotification.req, section 6.19, and
	// FirmwareStatusNotification.conf, section 6.20).
	ActionFirmwareStatusNotification Action = "FirmwareStatusNotification"
	// ActionGetCompositeSchedule is "GetCompositeSchedule", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.7; messages
	// GetCompositeSchedule.req, section 6.21, and GetCompositeSchedule.conf,
	// section 6.22).
	ActionGetCompositeSchedule Action = "GetCompositeSchedule"
	// ActionGetConfiguration is "GetConfiguration", sent by the Central System
	// (OCPP 1.6 Edition 2, section 5.8; messages GetConfiguration.req, section
	// 6.23, and GetConfiguration.conf, section 6.24).
	ActionGetConfiguration Action = "GetConfiguration"
	// ActionGetDiagnostics is "GetDiagnostics", sent by the Central System
	// (OCPP 1.6 Edition 2, section 5.9; messages GetDiagnostics.req, section
	// 6.25, and GetDiagnostics.conf, section 6.26).
	ActionGetDiagnostics Action = "GetDiagnostics"
	// ActionGetLocalListVersion is "GetLocalListVersion", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.10; messages
	// GetLocalListVersion.req, section 6.27, and GetLocalListVersion.conf,
	// section 6.28).
	ActionGetLocalListVersion Action = "GetLocalListVersion"
	// ActionHeartbeat is "Heartbeat", sent by the Charge Point (OCPP 1.6
	// Edition 2, section 4.6; messages Heartbeat.req, section 6.29, and
	// Heartbeat.conf, section 6.30).
	ActionHeartbeat Action = "Heartbeat"
	// ActionMeterValues is "MeterValues", sent by the Charge Point (OCPP 1.6
	// Edition 2, section 4.7; messages MeterValues.req, section 6.31, and
	// MeterValues.conf, section 6.32).
	ActionMeterValues Action = "MeterValues"
	// ActionRemoteStartTransaction is "RemoteStartTransaction", sent by the
	// Central System (OCPP 1.6 Edition 2, section 5.11; messages
	// RemoteStartTransaction.req, section 6.33, and
	// RemoteStartTransaction.conf, section 6.34).
	ActionRemoteStartTransaction Action = "RemoteStartTransaction"
	// ActionRemoteStopTransaction is "RemoteStopTransaction", sent by the
	// Central System (OCPP 1.6 Edition 2, section 5.12; messages
	// RemoteStopTransaction.req, section 6.35, and RemoteStopTransaction.conf,
	// section 6.36).
	ActionRemoteStopTransaction Action = "RemoteStopTransaction"
	// ActionReserveNow is "ReserveNow", sent by the Central System (OCPP 1.6
	// Edition 2, section 5.13; messages ReserveNow.req, section 6.37, and
	// ReserveNow.conf, section 6.38).
	ActionReserveNow Action = "ReserveNow"
	// ActionReset is "Reset", sent by the Central System (OCPP 1.6 Edition 2,
	// section 5.14; messages Reset.req, section 6.39, and Reset.conf, section
	// 6.40).
	ActionReset Action = "Reset"
	// ActionSendLocalList is "SendLocalList", sent by the Central System (OCPP
	// 1.6 Edition 2, section 5.15; messages SendLocalList.req, section 6.41,
	// and SendLocalList.conf, section 6.42).
	ActionSendLocalList Action = "SendLocalList"
	// ActionSetChargingProfile is "SetChargingProfile", sent by the Central
	// System (OCPP 1.6 Edition 2, section 5.16; messages
	// SetChargingProfile.req, section 6.43, and SetChargingProfile.conf,
	// section 6.44).
	ActionSetChargingProfile Action = "SetChargingProfile"
	// ActionStartTransaction is "StartTransaction", sent by the Charge Point
	// (OCPP 1.6 Edition 2, section 4.8; messages StartTransaction.req, section
	// 6.45, and StartTransaction.conf, section 6.46).
	ActionStartTransaction Action = "StartTransaction"
	// ActionStatusNotification is "StatusNotification", sent by the Charge
	// Point (OCPP 1.6 Edition 2, section 4.9; messages StatusNotification.req,
	// section 6.47, and StatusNotification.conf, section 6.48).
	ActionStatusNotification Action = "StatusNotification"
	// ActionStopTransaction is "StopTransaction", sent by the Charge Point
	// (OCPP 1.6 Edition 2, section 4.10; messages StopTransaction.req, section
	// 6.49, and StopTransaction.conf, section 6.50).
	ActionStopTransaction Action = "StopTransaction"
	// ActionTriggerMessage is "TriggerMessage", sent by the Central System
	// (OCPP 1.6 Edition 2, section 5.17; messages TriggerMessage.req, section
	// 6.51, and TriggerMessage.conf, section 6.52).
	ActionTriggerMessage Action = "TriggerMessage"
	// ActionUnlockConnector is "UnlockConnector", sent by the Central System
	// (OCPP 1.6 Edition 2, section 5.18; messages UnlockConnector.req, section
	// 6.53, and UnlockConnector.conf, section 6.54).
	ActionUnlockConnector Action = "UnlockConnector"
	// ActionUpdateFirmware is "UpdateFirmware", sent by the Central System
	// (OCPP 1.6 Edition 2, section 5.19; messages UpdateFirmware.req, section
	// 6.55, and UpdateFirmware.conf, section 6.56).
	ActionUpdateFirmware Action = "UpdateFirmware"
)

// [Action] values: the operations that the Security Whitepaper ("Improved
// security for OCPP 1.6-J", Edition 4) adds to OCPP 1.6.
const (
	// ActionCertificateSigned is "CertificateSigned", sent by the Central
	// System (Security Whitepaper; messages CertificateSigned.req, section
	// 5.1, and CertificateSigned.conf, section 5.2).
	ActionCertificateSigned Action = "CertificateSigned"
	// ActionDeleteCertificate is "DeleteCertificate", sent by the Central
	// System (Security Whitepaper; messages DeleteCertificate.req, section
	// 5.3, and DeleteCertificate.conf, section 5.4).
	ActionDeleteCertificate Action = "DeleteCertificate"
	// ActionExtendedTriggerMessage is "ExtendedTriggerMessage", sent by the
	// Central System (Security Whitepaper; messages
	// ExtendedTriggerMessage.req, section 5.5, and
	// ExtendedTriggerMessage.conf, section 5.6).
	ActionExtendedTriggerMessage Action = "ExtendedTriggerMessage"
	// ActionGetInstalledCertificateIds is "GetInstalledCertificateIds", sent
	// by the Central System (Security Whitepaper; messages
	// GetInstalledCertificateIds.req, section 5.7, and
	// GetInstalledCertificateIds.conf, section 5.8).
	//nolint:revive // The spec name, GetInstalledCertificateIds.req.
	ActionGetInstalledCertificateIds Action = "GetInstalledCertificateIds"
	// ActionGetLog is "GetLog", sent by the Central System (Security
	// Whitepaper; messages GetLog.req, section 5.9, and GetLog.conf, section
	// 5.10).
	ActionGetLog Action = "GetLog"
	// ActionInstallCertificate is "InstallCertificate", sent by the Central
	// System (Security Whitepaper; messages InstallCertificate.req, section
	// 5.11, and InstallCertificate.conf, section 5.12).
	ActionInstallCertificate Action = "InstallCertificate"
	// ActionLogStatusNotification is "LogStatusNotification", sent by the
	// Charge Point (Security Whitepaper; messages LogStatusNotification.req,
	// section 5.13, and LogStatusNotification.conf, section 5.14).
	ActionLogStatusNotification Action = "LogStatusNotification"
	// ActionSecurityEventNotification is "SecurityEventNotification", sent
	// by the Charge Point (Security Whitepaper; messages
	// SecurityEventNotification.req, section 5.15, and
	// SecurityEventNotification.conf, section 5.16).
	ActionSecurityEventNotification Action = "SecurityEventNotification"
	// ActionSignCertificate is "SignCertificate", sent by the Charge Point
	// (Security Whitepaper; messages SignCertificate.req, section 5.17, and
	// SignCertificate.conf, section 5.18).
	ActionSignCertificate Action = "SignCertificate"
	// ActionSignedFirmwareStatusNotification is
	// "SignedFirmwareStatusNotification", sent by the Charge Point (Security
	// Whitepaper; messages SignedFirmwareStatusNotification.req, section
	// 5.19, and SignedFirmwareStatusNotification.conf, section 5.20).
	ActionSignedFirmwareStatusNotification Action = "SignedFirmwareStatusNotification"
	// ActionSignedUpdateFirmware is "SignedUpdateFirmware", sent by the
	// Central System (Security Whitepaper; messages
	// SignedUpdateFirmware.req, section 5.21, and SignedUpdateFirmware.conf,
	// section 5.22).
	ActionSignedUpdateFirmware Action = "SignedUpdateFirmware"
)

// IsValid reports whether the value is one of the 39 [Action] values of
// OCPP 1.6. The match is case-sensitive (OCPP-J 1.6, Table 4).
func (a Action) IsValid() bool {
	switch a {
	case ActionAuthorize,
		ActionBootNotification,
		ActionCancelReservation,
		ActionChangeAvailability,
		ActionChangeConfiguration,
		ActionClearCache,
		ActionClearChargingProfile,
		ActionDataTransfer,
		ActionDiagnosticsStatusNotification,
		ActionFirmwareStatusNotification,
		ActionGetCompositeSchedule,
		ActionGetConfiguration,
		ActionGetDiagnostics,
		ActionGetLocalListVersion,
		ActionHeartbeat,
		ActionMeterValues,
		ActionRemoteStartTransaction,
		ActionRemoteStopTransaction,
		ActionReserveNow,
		ActionReset,
		ActionSendLocalList,
		ActionSetChargingProfile,
		ActionStartTransaction,
		ActionStatusNotification,
		ActionStopTransaction,
		ActionTriggerMessage,
		ActionUnlockConnector,
		ActionUpdateFirmware,
		ActionCertificateSigned,
		ActionDeleteCertificate,
		ActionExtendedTriggerMessage,
		ActionGetInstalledCertificateIds,
		ActionGetLog,
		ActionInstallCertificate,
		ActionLogStatusNotification,
		ActionSecurityEventNotification,
		ActionSignCertificate,
		ActionSignedFirmwareStatusNotification,
		ActionSignedUpdateFirmware:
		return true
	default:
		return false
	}
}

// String returns the Action as written on the wire.
func (a Action) String() string {
	return string(a)
}
