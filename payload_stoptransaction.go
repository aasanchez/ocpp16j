package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/stoptransaction"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of StopTransaction.req and StopTransaction.conf.
const (
	sectionStopTransactionReq  = "6.49"
	sectionStopTransactionConf = "6.50"
)

// stopTransactionReqJSON is the JSON form of StopTransaction.req (section
// 6.49). Errata v1.0, item 2.5: reason is optional.
type stopTransactionReqJSON struct {
	IdTag           *string          `json:"idTag,omitempty"`
	MeterStop       int32            `json:"meterStop"`
	Timestamp       string           `json:"timestamp"`
	TransactionId   int32            `json:"transactionId"`
	Reason          *string          `json:"reason,omitempty"`
	TransactionData []meterValueJSON `json:"transactionData,omitempty"`
}

// stopTransactionConfJSON is the JSON form of StopTransaction.conf
// (section 6.50).
type stopTransactionConfJSON struct {
	IdTagInfo *idTagInfoJSON `json:"idTagInfo,omitempty"`
}

// decodeStopTransaction decodes StopTransaction.req and
// StopTransaction.conf.
func decodeStopTransaction(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *stoptransaction.Req:
		return true, decodeInto(
			target, payload, request, sectionStopTransactionReq,
			func(obj *object) stoptransaction.ReqFields {
				return stoptransaction.ReqFields{
					IdTag:         optional(obj, "idTag", idToken()),
					MeterStop:     required(obj, "meterStop", integer),
					Timestamp:     required(obj, "timestamp", dateTime()),
					TransactionId: required(obj, "transactionId", integer),
					Reason: optional(obj, "reason", fromText(
						"Reason", types.ParseReason,
					)),
					TransactionData: valueOrNil(optional(
						obj, "transactionData", meterValues(),
					)),
				}
			},
			stoptransaction.NewReq,
		)
	case *stoptransaction.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionStopTransactionConf,
			func(obj *object) stoptransaction.ConfFields {
				return stoptransaction.ConfFields{
					IdTagInfo: optional(obj, "idTagInfo", idTagInfo),
				}
			},
			stoptransaction.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeStopTransaction encodes StopTransaction.req and
// StopTransaction.conf.
func encodeStopTransaction(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case stoptransaction.Req:
		data, err := marshalPayload(stopTransactionReqJSON{
			IdTag:           optionalString(value.IdTag()),
			MeterStop:       value.MeterStop().Value(),
			Timestamp:       value.Timestamp().String(),
			TransactionId:   value.TransactionId().Value(),
			Reason:          optionalEnum(value.Reason()),
			TransactionData: encodeMeterValueList(value.TransactionData()),
		})

		return data, true, err
	case stoptransaction.Conf:
		var info *idTagInfoJSON

		if value.IdTagInfo() != nil {
			encoded := encodeIdTagInfo(*value.IdTagInfo())
			info = &encoded
		}

		data, err := marshalPayload(stopTransactionConfJSON{IdTagInfo: info})

		return data, true, err
	default:
		return nil, false, nil
	}
}
