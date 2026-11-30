package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/statusnotification"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of StatusNotification.req and StatusNotification.conf.
const (
	sectionStatusNotificationReq  = "6.47"
	sectionStatusNotificationConf = "6.48"
)

// statusNotificationReqJSON is the JSON form of StatusNotification.req
// (section 6.47).
type statusNotificationReqJSON struct {
	ConnectorId     int32   `json:"connectorId"`
	ErrorCode       string  `json:"errorCode"`
	Info            *string `json:"info,omitempty"`
	Status          string  `json:"status"`
	Timestamp       *string `json:"timestamp,omitempty"`
	VendorId        *string `json:"vendorId,omitempty"`
	VendorErrorCode *string `json:"vendorErrorCode,omitempty"`
}

// decodeStatusNotification decodes StatusNotification.req and
// StatusNotification.conf, which has no fields.
func decodeStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *statusnotification.Req:
		return true, decodeInto(
			target, payload, request, sectionStatusNotificationReq,
			readStatusNotificationReq,
			statusnotification.NewReq,
		)
	case *statusnotification.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionStatusNotificationConf,
			noFields,
			alwaysValid(func(struct{}) statusnotification.Conf {
				return statusnotification.NewConf()
			}),
		)
	default:
		return false, nil
	}
}

// readStatusNotificationReq reads the fields of StatusNotification.req.
func readStatusNotificationReq(obj *object) statusnotification.ReqFields {
	return statusnotification.ReqFields{
		ConnectorId: required(obj, "connectorId", integer),
		ErrorCode: required(obj, "errorCode", fromText(
			"ChargePointErrorCode", types.ParseChargePointErrorCode,
		)),
		Info: optional(obj, "info", ciString50()),
		Status: required(obj, "status", fromText(
			"ChargePointStatus", types.ParseChargePointStatus,
		)),
		Timestamp:       optional(obj, "timestamp", dateTime()),
		VendorId:        optional(obj, "vendorId", ciString255()),
		VendorErrorCode: optional(obj, "vendorErrorCode", ciString50()),
	}
}

// encodeStatusNotification encodes StatusNotification.req and
// StatusNotification.conf.
func encodeStatusNotification(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case statusnotification.Req:
		_, buildErr := statusnotification.NewReq(statusnotification.ReqFields{
			ConnectorId:     value.ConnectorId(),
			ErrorCode:       value.ErrorCode(),
			Info:            value.Info(),
			Status:          value.Status(),
			Timestamp:       value.Timestamp(),
			VendorId:        value.VendorId(),
			VendorErrorCode: value.VendorErrorCode(),
		})

		checkErr := checkBuild(sectionStatusNotificationReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(statusNotificationReqJSON{
			ConnectorId:     value.ConnectorId().Value(),
			ErrorCode:       string(value.ErrorCode()),
			Info:            optionalString(value.Info()),
			Status:          string(value.Status()),
			Timestamp:       optionalString(value.Timestamp()),
			VendorId:        optionalString(value.VendorId()),
			VendorErrorCode: optionalString(value.VendorErrorCode()),
		})

		return data, true, err
	case statusnotification.Conf:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
