package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/starttransaction"
)

// Sections of StartTransaction.req and StartTransaction.conf.
const (
	sectionStartTransactionReq  = "6.45"
	sectionStartTransactionConf = "6.46"
)

// startTransactionReqJSON is the JSON form of StartTransaction.req
// (section 6.45).
type startTransactionReqJSON struct {
	ConnectorId   int32  `json:"connectorId"`
	IdTag         string `json:"idTag"`
	MeterStart    int32  `json:"meterStart"`
	ReservationId *int32 `json:"reservationId,omitempty"`
	Timestamp     string `json:"timestamp"`
}

// startTransactionConfJSON is the JSON form of StartTransaction.conf
// (section 6.46).
type startTransactionConfJSON struct {
	IdTagInfo     idTagInfoJSON `json:"idTagInfo"`
	TransactionId int32         `json:"transactionId"`
}

// decodeStartTransaction decodes StartTransaction.req and
// StartTransaction.conf.
func decodeStartTransaction(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *starttransaction.Req:
		return true, decodeInto(
			target, payload, request, sectionStartTransactionReq,
			func(obj *object) starttransaction.ReqFields {
				return starttransaction.ReqFields{
					ConnectorId:   required(obj, "connectorId", integer),
					IdTag:         required(obj, "idTag", idToken()),
					MeterStart:    required(obj, "meterStart", integer),
					ReservationId: optional(obj, "reservationId", integer),
					Timestamp:     required(obj, "timestamp", dateTime()),
				}
			},
			starttransaction.NewReq,
		)
	case *starttransaction.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionStartTransactionConf,
			func(obj *object) starttransaction.ConfFields {
				return starttransaction.ConfFields{
					IdTagInfo:     required(obj, "idTagInfo", idTagInfo),
					TransactionId: required(obj, "transactionId", integer),
				}
			},
			starttransaction.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeStartTransaction encodes StartTransaction.req and
// StartTransaction.conf.
func encodeStartTransaction(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case starttransaction.Req:
		_, buildErr := starttransaction.NewReq(starttransaction.ReqFields{
			ConnectorId:   value.ConnectorId(),
			IdTag:         value.IdTag(),
			MeterStart:    value.MeterStart(),
			ReservationId: value.ReservationId(),
			Timestamp:     value.Timestamp(),
		})

		checkErr := checkBuild(sectionStartTransactionReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(startTransactionReqJSON{
			ConnectorId:   value.ConnectorId().Value(),
			IdTag:         value.IdTag().String(),
			MeterStart:    value.MeterStart().Value(),
			ReservationId: optionalInteger(value.ReservationId()),
			Timestamp:     value.Timestamp().String(),
		})

		return data, true, err
	case starttransaction.Conf:
		_, buildErr := starttransaction.NewConf(starttransaction.ConfFields{
			IdTagInfo:     value.IdTagInfo(),
			TransactionId: value.TransactionId(),
		})

		checkErr := checkBuild(sectionStartTransactionConf, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(startTransactionConfJSON{
			IdTagInfo:     encodeIdTagInfo(value.IdTagInfo()),
			TransactionId: value.TransactionId().Value(),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
