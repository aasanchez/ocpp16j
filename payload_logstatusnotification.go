//nolint:dupl // Two messages with the same shape, each with its own types.
package ocpp16j

import (
	"encoding/json"

	lsn "github.com/evcorehq/ocpp16messages/logstatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of LogStatusNotification.req and LogStatusNotification.conf in the
// Security Whitepaper.
const (
	sectionLogStatusNotificationReq  = "Security 5.13"
	sectionLogStatusNotificationConf = "Security 5.14"
)

// logStatusNotificationReqJSON is the JSON form of LogStatusNotification.req
// (Security Whitepaper, section 5.13).
type logStatusNotificationReqJSON struct {
	Status    string `json:"status"`
	RequestId *int32 `json:"requestId,omitempty"`
}

// decodeLogStatusNotification decodes LogStatusNotification.req and
// LogStatusNotification.conf, which has no fields.
func decodeLogStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *lsn.Req:
		return true, decodeInto(
			target, payload, request, sectionLogStatusNotificationReq,
			func(obj *object) lsn.ReqFields {
				return lsn.ReqFields{
					Status: required(
						obj, "status", fromText(
							"UploadLogStatusEnumType",
							types.ParseUploadLogStatusEnumType,
						),
					),
					RequestId: optional(obj, "requestId", integer),
				}
			},
			lsn.NewReq,
		)
	case *lsn.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionLogStatusNotificationConf,
			noFields,
			alwaysValid(func(struct{}) lsn.Conf {
				return lsn.NewConf()
			}),
		)
	default:
		return false, nil
	}
}

// encodeLogStatusNotification encodes LogStatusNotification.req and
// LogStatusNotification.conf.
func encodeLogStatusNotification(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case lsn.Req:
		_, buildErr := lsn.NewReq(lsn.ReqFields{
			Status:    value.Status(),
			RequestId: value.RequestId(),
		})

		checkErr := checkBuild(sectionLogStatusNotificationReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(logStatusNotificationReqJSON{
			Status:    string(value.Status()),
			RequestId: optionalInteger(value.RequestId()),
		})

		return data, true, err
	case lsn.Conf:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
