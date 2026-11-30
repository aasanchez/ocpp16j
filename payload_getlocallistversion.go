package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/getlocallistversion"
)

// Sections of GetLocalListVersion.req and GetLocalListVersion.conf.
const (
	sectionGetLocalListVersionReq  = "6.27"
	sectionGetLocalListVersionConf = "6.28"
)

// getLocalListVersionConfJSON is the JSON form of GetLocalListVersion.conf
// (section 6.28).
type getLocalListVersionConfJSON struct {
	ListVersion int32 `json:"listVersion"`
}

// decodeGetLocalListVersion decodes GetLocalListVersion.req, which has no
// fields, and GetLocalListVersion.conf.
func decodeGetLocalListVersion(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getlocallistversion.Req:
		return true, decodeInto(
			target, payload, request, sectionGetLocalListVersionReq,
			noFields,
			alwaysValid(func(struct{}) getlocallistversion.Req {
				return getlocallistversion.NewReq()
			}),
		)
	case *getlocallistversion.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionGetLocalListVersionConf,
			func(obj *object) getlocallistversion.ConfFields {
				return getlocallistversion.ConfFields{
					ListVersion: required(obj, "listVersion", integer),
				}
			},
			alwaysValid(getlocallistversion.NewConf),
		)
	default:
		return false, nil
	}
}

// encodeGetLocalListVersion encodes GetLocalListVersion.req and
// GetLocalListVersion.conf.
func encodeGetLocalListVersion(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getlocallistversion.Req:
		return emptyPayload(), true, nil
	case getlocallistversion.Conf:
		data, err := marshalPayload(getLocalListVersionConfJSON{
			ListVersion: value.ListVersion().Value(),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
