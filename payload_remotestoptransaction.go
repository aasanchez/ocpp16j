package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/remotestoptransaction"
)

// Sections of RemoteStopTransaction.req and RemoteStopTransaction.conf.
const (
	sectionRemoteStopTransactionReq  = "6.35"
	sectionRemoteStopTransactionConf = "6.36"
)

// remoteStopTransactionReqJSON is the JSON form of
// RemoteStopTransaction.req (section 6.35).
type remoteStopTransactionReqJSON struct {
	TransactionId int32 `json:"transactionId"`
}

// decodeRemoteStopTransaction decodes RemoteStopTransaction.req and
// RemoteStopTransaction.conf.
func decodeRemoteStopTransaction(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *remotestoptransaction.Req:
		return true, decodeInto(
			target, payload, request, sectionRemoteStopTransactionReq,
			func(obj *object) remotestoptransaction.ReqFields {
				return remotestoptransaction.ReqFields{
					TransactionId: required(obj, "transactionId", integer),
				}
			},
			alwaysValid(remotestoptransaction.NewReq),
		)
	case *remotestoptransaction.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionRemoteStopTransactionConf,
			func(obj *object) remotestoptransaction.ConfFields {
				return remotestoptransaction.ConfFields{
					Status: required(obj, "status", remoteStartStopStatus()),
				}
			},
			remotestoptransaction.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeRemoteStopTransaction encodes RemoteStopTransaction.req and
// RemoteStopTransaction.conf.
func encodeRemoteStopTransaction(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case remotestoptransaction.Req:
		data, err := marshalPayload(remoteStopTransactionReqJSON{
			TransactionId: value.TransactionId().Value(),
		})

		return data, true, err
	case remotestoptransaction.Conf:
		_, buildErr := remotestoptransaction.NewConf(
			remotestoptransaction.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionRemoteStopTransactionConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
