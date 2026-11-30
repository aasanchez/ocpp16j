package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/authorize"
)

// Sections of Authorize.req and Authorize.conf.
const (
	sectionAuthorizeReq  = "6.1"
	sectionAuthorizeConf = "6.2"
)

// authorizeReqJSON is the JSON form of Authorize.req (section 6.1).
type authorizeReqJSON struct {
	IdTag string `json:"idTag"`
}

// authorizeConfJSON is the JSON form of Authorize.conf (section 6.2).
type authorizeConfJSON struct {
	IdTagInfo idTagInfoJSON `json:"idTagInfo"`
}

// decodeAuthorize decodes Authorize.req and Authorize.conf.
func decodeAuthorize(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *authorize.Req:
		return true, decodeInto(
			target, payload, request, sectionAuthorizeReq,
			func(obj *object) authorize.ReqFields {
				return authorize.ReqFields{
					IdTag: required(obj, "idTag", idToken()),
				}
			},
			alwaysValid(authorize.NewReq),
		)
	case *authorize.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionAuthorizeConf,
			func(obj *object) authorize.ConfFields {
				return authorize.ConfFields{
					IdTagInfo: required(obj, "idTagInfo", idTagInfo),
				}
			},
			authorize.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeAuthorize encodes Authorize.req and Authorize.conf.
func encodeAuthorize(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case authorize.Req:
		data, err := marshalPayload(authorizeReqJSON{
			IdTag: value.IdTag().String(),
		})

		return data, true, err
	case authorize.Conf:
		_, buildErr := authorize.NewConf(authorize.ConfFields{
			IdTagInfo: value.IdTagInfo(),
		})

		checkErr := checkBuild(sectionAuthorizeConf, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(authorizeConfJSON{
			IdTagInfo: encodeIdTagInfo(value.IdTagInfo()),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
