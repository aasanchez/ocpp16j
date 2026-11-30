package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/sendlocallist"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of SendLocalList.req and SendLocalList.conf.
const (
	sectionSendLocalListReq  = "6.41"
	sectionSendLocalListConf = "6.42"
	sectionAuthorizationData = "7.1"
)

// sendLocalListReqJSON is the JSON form of SendLocalList.req (section
// 6.41).
type sendLocalListReqJSON struct {
	ListVersion int32 `json:"listVersion"`

	LocalAuthorizationList []authDataJSON `json:"localAuthorizationList,omitempty"` //nolint:revive // Spec name.

	UpdateType string `json:"updateType"`
}

// authDataJSON is the JSON form of AuthorizationData (section
// 7.1). Errata v1.0, item 2.2: expiryDate and parentIdTag are properties of
// idTagInfo.
type authDataJSON struct {
	IdTag     string         `json:"idTag"`
	IdTagInfo *idTagInfoJSON `json:"idTagInfo,omitempty"`
}

// decodeSendLocalList decodes SendLocalList.req and SendLocalList.conf.
func decodeSendLocalList(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *sendlocallist.Req:
		return true, decodeInto(
			target, payload, request, sectionSendLocalListReq,
			func(obj *object) sendlocallist.ReqFields {
				return sendlocallist.ReqFields{
					ListVersion: required(obj, "listVersion", integer),
					LocalAuthorizationList: valueOrNil(optional(
						obj, "localAuthorizationList",
						list("AuthorizationData", authorizationData),
					)),
					UpdateType: required(obj, "updateType", fromText(
						"UpdateType", types.ParseUpdateType,
					)),
				}
			},
			sendlocallist.NewReq,
		)
	case *sendlocallist.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionSendLocalListConf,
			func(obj *object) sendlocallist.ConfFields {
				return sendlocallist.ConfFields{
					Status: required(obj, "status", fromText(
						"UpdateStatus", types.ParseUpdateStatus,
					)),
				}
			},
			sendlocallist.NewConf,
		)
	default:
		return false, nil
	}
}

// authorizationData reads a field of type AuthorizationData (section 7.1).
func authorizationData(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.AuthorizationData, bool) {
	obj, isObject := parent.child(
		path, raw, "AuthorizationData", sectionAuthorizationData,
	)
	if !isObject {
		return types.AuthorizationData{}, false
	}

	before := obj.dec.count()
	fields := types.AuthorizationDataFields{
		IdTag:     required(obj, "idTag", idToken()),
		IdTagInfo: optional(obj, "idTagInfo", idTagInfo),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewAuthorizationData)
}

// encodeSendLocalList encodes SendLocalList.req and SendLocalList.conf.
func encodeSendLocalList(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case sendlocallist.Req:
		_, buildErr := sendlocallist.NewReq(sendlocallist.ReqFields{
			ListVersion:            value.ListVersion(),
			LocalAuthorizationList: value.LocalAuthorizationList(),
			UpdateType:             value.UpdateType(),
		})

		checkErr := checkBuild(sectionSendLocalListReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(sendLocalListReqJSON{
			ListVersion: value.ListVersion().Value(),
			LocalAuthorizationList: encodeAuthorizationList(
				value.LocalAuthorizationList(),
			),
			UpdateType: string(value.UpdateType()),
		})

		return data, true, err
	case sendlocallist.Conf:
		_, buildErr := sendlocallist.NewConf(
			sendlocallist.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionSendLocalListConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}

// encodeAuthorizationList returns the JSON form of list.
func encodeAuthorizationList(
	list []types.AuthorizationData,
) []authDataJSON {
	result := make([]authDataJSON, len(list))

	for index, data := range list {
		var info *idTagInfoJSON

		if data.IdTagInfo() != nil {
			encoded := encodeIdTagInfo(*data.IdTagInfo())
			info = &encoded
		}

		result[index] = authDataJSON{
			IdTag:     data.IdTag().String(),
			IdTagInfo: info,
		}
	}

	return result
}
