package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/clearchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of ClearChargingProfile.req and ClearChargingProfile.conf.
const (
	sectionClearChargingProfileReq  = "6.13"
	sectionClearChargingProfileConf = "6.14"
)

// clearChargingProfileReqJSON is the JSON form of ClearChargingProfile.req
// (section 6.13).
type clearChargingProfileReqJSON struct {
	Id                     *int32  `json:"id,omitempty"`
	ConnectorId            *int32  `json:"connectorId,omitempty"`
	ChargingProfilePurpose *string `json:"chargingProfilePurpose,omitempty"`
	StackLevel             *int32  `json:"stackLevel,omitempty"`
}

// decodeClearChargingProfile decodes ClearChargingProfile.req and
// ClearChargingProfile.conf.
func decodeClearChargingProfile(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *clearchargingprofile.Req:
		return true, decodeInto(
			target, payload, request, sectionClearChargingProfileReq,
			func(obj *object) clearchargingprofile.ReqFields {
				return clearchargingprofile.ReqFields{
					Id:          optional(obj, "id", integer),
					ConnectorId: optional(obj, "connectorId", integer),
					ChargingProfilePurpose: optional(
						obj, "chargingProfilePurpose", fromText(
							"ChargingProfilePurposeType",
							types.ParseChargingProfilePurposeType,
						),
					),
					StackLevel: optional(obj, "stackLevel", integer),
				}
			},
			clearchargingprofile.NewReq,
		)
	case *clearchargingprofile.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionClearChargingProfileConf,
			func(obj *object) clearchargingprofile.ConfFields {
				return clearchargingprofile.ConfFields{
					Status: required(obj, "status", fromText(
						"ClearChargingProfileStatus",
						types.ParseClearChargingProfileStatus,
					)),
				}
			},
			clearchargingprofile.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeClearChargingProfile encodes ClearChargingProfile.req and
// ClearChargingProfile.conf.
func encodeClearChargingProfile(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case clearchargingprofile.Req:
		data, err := marshalPayload(clearChargingProfileReqJSON{
			Id:          optionalInteger(value.Id()),
			ConnectorId: optionalInteger(value.ConnectorId()),
			ChargingProfilePurpose: optionalEnum(
				value.ChargingProfilePurpose(),
			),
			StackLevel: optionalInteger(value.StackLevel()),
		})

		return data, true, err
	case clearchargingprofile.Conf:
		_, buildErr := clearchargingprofile.NewConf(
			clearchargingprofile.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionClearChargingProfileConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
