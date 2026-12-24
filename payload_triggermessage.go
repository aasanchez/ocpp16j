//nolint:dupl // Two messages with the same shape, each with its own types.
package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of TriggerMessage.req and TriggerMessage.conf.
const (
	sectionTriggerMessageReq  = "6.51"
	sectionTriggerMessageConf = "6.52"
)

// triggerMessageReqJSON is the JSON form of TriggerMessage.req (section
// 6.51).
type triggerMessageReqJSON struct {
	RequestedMessage string `json:"requestedMessage"`
	ConnectorId      *int32 `json:"connectorId,omitempty"`
}

// decodeTriggerMessage decodes TriggerMessage.req and TriggerMessage.conf.
func decodeTriggerMessage(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *triggermessage.Req:
		return true, decodeInto(
			target, payload, request, sectionTriggerMessageReq,
			func(obj *object) triggermessage.ReqFields {
				return triggermessage.ReqFields{
					RequestedMessage: required(
						obj,
						"requestedMessage",
						fromText(
							"MessageTrigger", types.ParseMessageTrigger,
						),
					),
					ConnectorId: optional(obj, "connectorId", integer),
				}
			},
			triggermessage.NewReq,
		)
	case *triggermessage.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionTriggerMessageConf,
			func(obj *object) triggermessage.ConfFields {
				return triggermessage.ConfFields{
					Status: required(obj, "status", fromText(
						"TriggerMessageStatus", types.ParseTriggerMessageStatus,
					)),
				}
			},
			triggermessage.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeTriggerMessage encodes TriggerMessage.req and TriggerMessage.conf.
func encodeTriggerMessage(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case triggermessage.Req:
		_, buildErr := triggermessage.NewReq(triggermessage.ReqFields{
			RequestedMessage: value.RequestedMessage(),
			ConnectorId:      value.ConnectorId(),
		})

		checkErr := checkBuild(sectionTriggerMessageReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(triggerMessageReqJSON{
			RequestedMessage: string(value.RequestedMessage()),
			ConnectorId:      optionalInteger(value.ConnectorId()),
		})

		return data, true, err
	case triggermessage.Conf:
		_, buildErr := triggermessage.NewConf(
			triggermessage.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionTriggerMessageConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
