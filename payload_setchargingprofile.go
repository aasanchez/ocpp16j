package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/setchargingprofile"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of SetChargingProfile.req and SetChargingProfile.conf.
const (
	sectionSetChargingProfileReq  = "6.43"
	sectionSetChargingProfileConf = "6.44"
)

// setChargingProfileReqJSON is the JSON form of SetChargingProfile.req
// (section 6.43).
type setChargingProfileReqJSON struct {
	ConnectorId        int32               `json:"connectorId"`
	CsChargingProfiles chargingProfileJSON `json:"csChargingProfiles"`
}

// decodeSetChargingProfile decodes SetChargingProfile.req and
// SetChargingProfile.conf.
func decodeSetChargingProfile(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *setchargingprofile.Req:
		return true, decodeInto(
			target, payload, request, sectionSetChargingProfileReq,
			func(obj *object) setchargingprofile.ReqFields {
				return setchargingprofile.ReqFields{
					ConnectorId: required(obj, "connectorId", integer),
					CsChargingProfiles: required(
						obj, "csChargingProfiles", chargingProfile,
					),
				}
			},
			setchargingprofile.NewReq,
		)
	case *setchargingprofile.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionSetChargingProfileConf,
			func(obj *object) setchargingprofile.ConfFields {
				return setchargingprofile.ConfFields{
					Status: required(obj, "status", fromText(
						"ChargingProfileStatus",
						types.ParseChargingProfileStatus,
					)),
				}
			},
			setchargingprofile.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeSetChargingProfile encodes SetChargingProfile.req and
// SetChargingProfile.conf.
func encodeSetChargingProfile(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case setchargingprofile.Req:
		_, buildErr := setchargingprofile.NewReq(setchargingprofile.ReqFields{
			ConnectorId:        value.ConnectorId(),
			CsChargingProfiles: value.CsChargingProfiles(),
		})

		checkErr := checkBuild(sectionSetChargingProfileReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(setChargingProfileReqJSON{
			ConnectorId: value.ConnectorId().Value(),
			CsChargingProfiles: encodeChargingProfile(
				value.CsChargingProfiles(),
			),
		})

		return data, true, err
	case setchargingprofile.Conf:
		_, buildErr := setchargingprofile.NewConf(
			setchargingprofile.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionSetChargingProfileConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
