package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/updatefirmware"
)

// Sections of UpdateFirmware.req and UpdateFirmware.conf.
const (
	sectionUpdateFirmwareReq  = "6.55"
	sectionUpdateFirmwareConf = "6.56"
)

// updateFirmwareReqJSON is the JSON form of UpdateFirmware.req (section
// 6.55). Errata v1.0, item 2.4: retries and retryInterval are integers, not
// numbers.
type updateFirmwareReqJSON struct {
	Location      string `json:"location"`
	Retries       *int32 `json:"retries,omitempty"`
	RetrieveDate  string `json:"retrieveDate"`
	RetryInterval *int32 `json:"retryInterval,omitempty"`
}

// decodeUpdateFirmware decodes UpdateFirmware.req and UpdateFirmware.conf,
// which has no fields.
func decodeUpdateFirmware(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *updatefirmware.Req:
		return true, decodeInto(
			target, payload, request, sectionUpdateFirmwareReq,
			func(obj *object) updatefirmware.ReqFields {
				return updatefirmware.ReqFields{
					Location:      required(obj, "location", text(typeAnyURI)),
					Retries:       optional(obj, "retries", integer),
					RetrieveDate:  required(obj, "retrieveDate", dateTime()),
					RetryInterval: optional(obj, "retryInterval", integer),
				}
			},
			alwaysValid(updatefirmware.NewReq),
		)
	case *updatefirmware.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionUpdateFirmwareConf,
			noFields,
			alwaysValid(func(struct{}) updatefirmware.Conf {
				return updatefirmware.NewConf()
			}),
		)
	default:
		return false, nil
	}
}

// encodeUpdateFirmware encodes UpdateFirmware.req and UpdateFirmware.conf.
func encodeUpdateFirmware(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case updatefirmware.Req:
		data, err := marshalPayload(updateFirmwareReqJSON{
			Location:      value.Location(),
			Retries:       optionalInteger(value.Retries()),
			RetrieveDate:  value.RetrieveDate().String(),
			RetryInterval: optionalInteger(value.RetryInterval()),
		})

		return data, true, err
	case updatefirmware.Conf:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
