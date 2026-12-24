//nolint:dupl // Two messages with the same shape, each with its own types.
package ocpp16j

import (
	"encoding/json"

	sfsn "github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of SignedFirmwareStatusNotification.req and
// SignedFirmwareStatusNotification.conf in the Security Whitepaper.
const (
	sectionSignedFirmwareStatusReq  = "Security 5.19"
	sectionSignedFirmwareStatusConf = "Security 5.20"
)

// signedFirmwareStatusNotificationReqJSON is the JSON form of
// SignedFirmwareStatusNotification.req (Security Whitepaper, section 5.19).
type signedFirmwareStatusNotificationReqJSON struct {
	Status    string `json:"status"`
	RequestId *int32 `json:"requestId,omitempty"`
}

// decodeSignedFirmwareStatusNotification decodes
// SignedFirmwareStatusNotification.req and
// SignedFirmwareStatusNotification.conf, which has no fields.
func decodeSignedFirmwareStatusNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *sfsn.Req:
		return true, decodeInto(
			target, payload, request, sectionSignedFirmwareStatusReq,
			func(obj *object) sfsn.ReqFields {
				return sfsn.ReqFields{
					Status: required(
						obj, "status", fromText(
							"FirmwareStatusEnumType",
							types.ParseFirmwareStatusEnumType,
						),
					),
					RequestId: optional(obj, "requestId", integer),
				}
			},
			sfsn.NewReq,
		)
	case *sfsn.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionSignedFirmwareStatusConf,
			noFields,
			alwaysValid(func(struct{}) sfsn.Conf {
				return sfsn.NewConf()
			}),
		)
	default:
		return false, nil
	}
}

// encodeSignedFirmwareStatusNotification encodes
// SignedFirmwareStatusNotification.req and
// SignedFirmwareStatusNotification.conf.
func encodeSignedFirmwareStatusNotification(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case sfsn.Req:
		_, buildErr := sfsn.NewReq(sfsn.ReqFields{
			Status:    value.Status(),
			RequestId: value.RequestId(),
		})

		checkErr := checkBuild(sectionSignedFirmwareStatusReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(signedFirmwareStatusNotificationReqJSON{
			Status:    string(value.Status()),
			RequestId: optionalInteger(value.RequestId()),
		})

		return data, true, err
	case sfsn.Conf:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
