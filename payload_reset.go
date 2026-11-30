package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/reset"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of Reset.req and Reset.conf.
const (
	sectionResetReq  = "6.39"
	sectionResetConf = "6.40"
)

// resetReqJSON is the JSON form of Reset.req (section 6.39).
type resetReqJSON struct {
	Type string `json:"type"`
}

// decodeReset decodes Reset.req and Reset.conf.
func decodeReset(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *reset.Req:
		return true, decodeInto(
			target, payload, request, sectionResetReq,
			func(obj *object) reset.ReqFields {
				return reset.ReqFields{
					Type: required(obj, "type", fromText(
						"ResetType", types.ParseResetType,
					)),
				}
			},
			reset.NewReq,
		)
	case *reset.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionResetConf,
			func(obj *object) reset.ConfFields {
				return reset.ConfFields{
					Status: required(obj, "status", fromText(
						"ResetStatus", types.ParseResetStatus,
					)),
				}
			},
			reset.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeReset encodes Reset.req and Reset.conf.
func encodeReset(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case reset.Req:
		_, buildErr := reset.NewReq(reset.ReqFields{Type: value.Type()})

		checkErr := checkBuild(sectionResetReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(resetReqJSON{Type: string(value.Type())})

		return data, true, err
	case reset.Conf:
		_, buildErr := reset.NewConf(reset.ConfFields{Status: value.Status()})

		data, err := encodeStatus(sectionResetConf, buildErr, value.Status())

		return data, true, err
	default:
		return nil, false, nil
	}
}
