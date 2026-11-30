package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/unlockconnector"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of UnlockConnector.req and UnlockConnector.conf.
const (
	sectionUnlockConnectorReq  = "6.53"
	sectionUnlockConnectorConf = "6.54"
)

// unlockConnectorReqJSON is the JSON form of UnlockConnector.req (section
// 6.53).
type unlockConnectorReqJSON struct {
	ConnectorId int32 `json:"connectorId"`
}

// decodeUnlockConnector decodes UnlockConnector.req and
// UnlockConnector.conf.
func decodeUnlockConnector(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *unlockconnector.Req:
		return true, decodeInto(
			target, payload, request, sectionUnlockConnectorReq,
			func(obj *object) unlockconnector.ReqFields {
				return unlockconnector.ReqFields{
					ConnectorId: required(obj, "connectorId", integer),
				}
			},
			unlockconnector.NewReq,
		)
	case *unlockconnector.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionUnlockConnectorConf,
			func(obj *object) unlockconnector.ConfFields {
				return unlockconnector.ConfFields{
					Status: required(obj, "status", fromText(
						"UnlockStatus", types.ParseUnlockStatus,
					)),
				}
			},
			unlockconnector.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeUnlockConnector encodes UnlockConnector.req and
// UnlockConnector.conf.
func encodeUnlockConnector(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case unlockconnector.Req:
		_, buildErr := unlockconnector.NewReq(
			unlockconnector.ReqFields{ConnectorId: value.ConnectorId()},
		)

		checkErr := checkBuild(sectionUnlockConnectorReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(unlockConnectorReqJSON{
			ConnectorId: value.ConnectorId().Value(),
		})

		return data, true, err
	case unlockconnector.Conf:
		_, buildErr := unlockconnector.NewConf(
			unlockconnector.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionUnlockConnectorConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
