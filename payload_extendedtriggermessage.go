//nolint:dupl // Two messages with the same shape, each with its own types.
package ocpp16j

import (
	"encoding/json"

	etm "github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of ExtendedTriggerMessage.req and ExtendedTriggerMessage.conf in
// the Security Whitepaper.
const (
	sectionExtendedTriggerMessageReq  = "Security 5.5"
	sectionExtendedTriggerMessageConf = "Security 5.6"
)

// extendedTriggerMessageReqJSON is the JSON form of
// ExtendedTriggerMessage.req (Security Whitepaper, section 5.5).
type extendedTriggerMessageReqJSON struct {
	RequestedMessage string `json:"requestedMessage"`
	ConnectorId      *int32 `json:"connectorId,omitempty"`
}

// decodeExtendedTriggerMessage decodes ExtendedTriggerMessage.req and
// ExtendedTriggerMessage.conf.
func decodeExtendedTriggerMessage(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *etm.Req:
		return true, decodeInto(
			target, payload, request, sectionExtendedTriggerMessageReq,
			func(obj *object) etm.ReqFields {
				return etm.ReqFields{
					RequestedMessage: required(
						obj, "requestedMessage", fromText(
							"MessageTriggerEnumType",
							types.ParseMessageTriggerEnumType,
						),
					),
					ConnectorId: optional(obj, "connectorId", integer),
				}
			},
			etm.NewReq,
		)
	case *etm.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionExtendedTriggerMessageConf,
			func(obj *object) etm.ConfFields {
				return etm.ConfFields{
					Status: required(
						obj, "status", fromText(
							"TriggerMessageStatusEnumType",
							types.ParseTriggerMessageStatusEnumType,
						),
					),
				}
			},
			etm.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeExtendedTriggerMessage encodes ExtendedTriggerMessage.req and
// ExtendedTriggerMessage.conf.
func encodeExtendedTriggerMessage(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case etm.Req:
		_, buildErr := etm.NewReq(etm.ReqFields{
			RequestedMessage: value.RequestedMessage(),
			ConnectorId:      value.ConnectorId(),
		})

		checkErr := checkBuild(sectionExtendedTriggerMessageReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(extendedTriggerMessageReqJSON{
			RequestedMessage: string(value.RequestedMessage()),
			ConnectorId:      optionalInteger(value.ConnectorId()),
		})

		return data, true, err
	case etm.Conf:
		_, buildErr := etm.NewConf(etm.ConfFields{
			Status: value.Status(),
		})

		data, err := encodeStatus(
			sectionExtendedTriggerMessageConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
