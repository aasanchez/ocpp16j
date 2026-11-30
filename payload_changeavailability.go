package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/changeavailability"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of ChangeAvailability.req and ChangeAvailability.conf.
const (
	sectionChangeAvailabilityReq  = "6.7"
	sectionChangeAvailabilityConf = "6.8"
)

// changeAvailabilityReqJSON is the JSON form of ChangeAvailability.req
// (section 6.7).
type changeAvailabilityReqJSON struct {
	ConnectorId int32  `json:"connectorId"`
	Type        string `json:"type"`
}

// decodeChangeAvailability decodes ChangeAvailability.req and
// ChangeAvailability.conf.
func decodeChangeAvailability(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *changeavailability.Req:
		return true, decodeInto(
			target, payload, request, sectionChangeAvailabilityReq,
			func(obj *object) changeavailability.ReqFields {
				return changeavailability.ReqFields{
					ConnectorId: required(obj, "connectorId", integer),
					Type: required(obj, "type", fromText(
						"AvailabilityType", types.ParseAvailabilityType,
					)),
				}
			},
			changeavailability.NewReq,
		)
	case *changeavailability.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionChangeAvailabilityConf,
			func(obj *object) changeavailability.ConfFields {
				return changeavailability.ConfFields{
					Status: required(obj, "status", fromText(
						"AvailabilityStatus", types.ParseAvailabilityStatus,
					)),
				}
			},
			changeavailability.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeChangeAvailability encodes ChangeAvailability.req and
// ChangeAvailability.conf.
func encodeChangeAvailability(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case changeavailability.Req:
		_, buildErr := changeavailability.NewReq(changeavailability.ReqFields{
			ConnectorId: value.ConnectorId(),
			Type:        value.Type(),
		})

		checkErr := checkBuild(sectionChangeAvailabilityReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(changeAvailabilityReqJSON{
			ConnectorId: value.ConnectorId().Value(),
			Type:        string(value.Type()),
		})

		return data, true, err
	case changeavailability.Conf:
		_, buildErr := changeavailability.NewConf(
			changeavailability.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionChangeAvailabilityConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
