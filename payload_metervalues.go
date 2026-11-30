package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/metervalues"
)

// Sections of MeterValues.req and MeterValues.conf.
const (
	sectionMeterValuesReq  = "6.31"
	sectionMeterValuesConf = "6.32"
)

// meterValuesReqJSON is the JSON form of MeterValues.req (section 6.31).
type meterValuesReqJSON struct {
	ConnectorId   int32            `json:"connectorId"`
	TransactionId *int32           `json:"transactionId,omitempty"`
	MeterValue    []meterValueJSON `json:"meterValue"`
}

// decodeMeterValues decodes MeterValues.req and MeterValues.conf, which
// has no fields.
func decodeMeterValues(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *metervalues.Req:
		return true, decodeInto(
			target, payload, request, sectionMeterValuesReq,
			func(obj *object) metervalues.ReqFields {
				return metervalues.ReqFields{
					ConnectorId:   required(obj, "connectorId", integer),
					TransactionId: optional(obj, "transactionId", integer),
					MeterValue:    required(obj, "meterValue", meterValues()),
				}
			},
			metervalues.NewReq,
		)
	case *metervalues.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionMeterValuesConf, noFields,
			alwaysValid(func(struct{}) metervalues.Conf {
				return metervalues.NewConf()
			}),
		)
	default:
		return false, nil
	}
}

// encodeMeterValues encodes MeterValues.req and MeterValues.conf.
func encodeMeterValues(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case metervalues.Req:
		_, buildErr := metervalues.NewReq(metervalues.ReqFields{
			ConnectorId:   value.ConnectorId(),
			TransactionId: value.TransactionId(),
			MeterValue:    value.MeterValue(),
		})

		checkErr := checkBuild(sectionMeterValuesReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(meterValuesReqJSON{
			ConnectorId:   value.ConnectorId().Value(),
			TransactionId: optionalInteger(value.TransactionId()),
			MeterValue:    encodeMeterValueList(value.MeterValue()),
		})

		return data, true, err
	case metervalues.Conf:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
