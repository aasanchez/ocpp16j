package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/remotestarttransaction"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of RemoteStartTransaction.req and RemoteStartTransaction.conf.
const (
	sectionRemoteStartTransactionReq  = "6.33"
	sectionRemoteStartTransactionConf = "6.34"
)

// remoteStartTransactionReqJSON is the JSON form of
// RemoteStartTransaction.req (section 6.33).
type remoteStartTransactionReqJSON struct {
	ConnectorId     *int32               `json:"connectorId,omitempty"`
	IdTag           string               `json:"idTag"`
	ChargingProfile *chargingProfileJSON `json:"chargingProfile,omitempty"`
}

// decodeRemoteStartTransaction decodes RemoteStartTransaction.req and
// RemoteStartTransaction.conf.
func decodeRemoteStartTransaction(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *remotestarttransaction.Req:
		return true, decodeInto(
			target, payload, request, sectionRemoteStartTransactionReq,
			func(obj *object) remotestarttransaction.ReqFields {
				return remotestarttransaction.ReqFields{
					ConnectorId: optional(obj, "connectorId", integer),
					IdTag:       required(obj, "idTag", idToken()),
					ChargingProfile: optional(
						obj, "chargingProfile", chargingProfile,
					),
				}
			},
			remotestarttransaction.NewReq,
		)
	case *remotestarttransaction.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionRemoteStartTransactionConf,
			func(obj *object) remotestarttransaction.ConfFields {
				return remotestarttransaction.ConfFields{
					Status: required(obj, "status", remoteStartStopStatus()),
				}
			},
			remotestarttransaction.NewConf,
		)
	default:
		return false, nil
	}
}

// remoteStartStopStatus reads a field of type RemoteStartStopStatus.
func remoteStartStopStatus() valueParser[types.RemoteStartStopStatus] {
	return fromText(
		"RemoteStartStopStatus", types.ParseRemoteStartStopStatus,
	)
}

// encodeRemoteStartTransaction encodes RemoteStartTransaction.req and
// RemoteStartTransaction.conf.
func encodeRemoteStartTransaction(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case remotestarttransaction.Req:
		var profile *chargingProfileJSON

		if value.ChargingProfile() != nil {
			encoded := encodeChargingProfile(*value.ChargingProfile())
			profile = &encoded
		}

		data, err := marshalPayload(remoteStartTransactionReqJSON{
			ConnectorId:     optionalInteger(value.ConnectorId()),
			IdTag:           value.IdTag().String(),
			ChargingProfile: profile,
		})

		return data, true, err
	case remotestarttransaction.Conf:
		_, buildErr := remotestarttransaction.NewConf(
			remotestarttransaction.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionRemoteStartTransactionConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
