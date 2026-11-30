package ocpp16j

import (
	"encoding/json"

	dsn "github.com/aasanchez/ocpp16messages/diagnosticsstatusnotification"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of DiagnosticsStatusNotification.req and
// DiagnosticsStatusNotification.conf.
const (
	sectionDiagnosticsStatusNotificationReq  = "6.17"
	sectionDiagnosticsStatusNotificationConf = "6.18"
)

// decodeDiagnosticsStatusNotification decodes
// DiagnosticsStatusNotification.req and DiagnosticsStatusNotification.conf,
// which has no fields.
func decodeDiagnosticsStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	return decodeStatusNotice(
		target, payload,
		sectionDiagnosticsStatusNotificationReq,
		sectionDiagnosticsStatusNotificationConf,
		fromText("DiagnosticsStatus", types.ParseDiagnosticsStatus),
		diagnosticsStatusFields, dsn.NewReq, dsn.NewConf,
	)
}

// encodeDiagnosticsStatusNotification encodes
// DiagnosticsStatusNotification.req and DiagnosticsStatusNotification.conf.
func encodeDiagnosticsStatusNotification(
	value any,
) (json.RawMessage, bool, error) {
	return encodeStatusNotice[dsn.Req, dsn.Conf](
		value, sectionDiagnosticsStatusNotificationReq,
		diagnosticsStatusFields, dsn.NewReq,
	)
}

// diagnosticsStatusFields returns the fields of
// DiagnosticsStatusNotification.req.
func diagnosticsStatusFields(status types.DiagnosticsStatus) dsn.ReqFields {
	return dsn.ReqFields{Status: status}
}
