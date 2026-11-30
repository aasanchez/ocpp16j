package ocpp16j

import (
	"encoding/json"

	fsn "github.com/aasanchez/ocpp16messages/firmwarestatusnotification"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of FirmwareStatusNotification.req and
// FirmwareStatusNotification.conf.
const (
	sectionFirmwareStatusNotificationReq  = "6.19"
	sectionFirmwareStatusNotificationConf = "6.20"
)

// decodeFirmwareStatusNotification decodes FirmwareStatusNotification.req
// and FirmwareStatusNotification.conf, which has no fields.
func decodeFirmwareStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	return decodeStatusNotice(
		target, payload,
		sectionFirmwareStatusNotificationReq,
		sectionFirmwareStatusNotificationConf,
		fromText("FirmwareStatus", types.ParseFirmwareStatus),
		firmwareStatusFields, fsn.NewReq, fsn.NewConf,
	)
}

// encodeFirmwareStatusNotification encodes FirmwareStatusNotification.req
// and FirmwareStatusNotification.conf.
func encodeFirmwareStatusNotification(
	value any,
) (json.RawMessage, bool, error) {
	return encodeStatusNotice[fsn.Req, fsn.Conf](
		value, sectionFirmwareStatusNotificationReq,
		firmwareStatusFields, fsn.NewReq,
	)
}

// firmwareStatusFields returns the fields of FirmwareStatusNotification.req.
func firmwareStatusFields(status types.FirmwareStatus) fsn.ReqFields {
	return fsn.ReqFields{Status: status}
}
