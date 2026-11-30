package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/reservenow"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of ReserveNow.req and ReserveNow.conf.
const (
	sectionReserveNowReq  = "6.37"
	sectionReserveNowConf = "6.38"
)

// reserveNowReqJSON is the JSON form of ReserveNow.req (section 6.37).
type reserveNowReqJSON struct {
	ConnectorId   int32   `json:"connectorId"`
	ExpiryDate    string  `json:"expiryDate"`
	IdTag         string  `json:"idTag"`
	ParentIdTag   *string `json:"parentIdTag,omitempty"`
	ReservationId int32   `json:"reservationId"`
}

// decodeReserveNow decodes ReserveNow.req and ReserveNow.conf.
func decodeReserveNow(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *reservenow.Req:
		return true, decodeInto(
			target, payload, request, sectionReserveNowReq,
			func(obj *object) reservenow.ReqFields {
				return reservenow.ReqFields{
					ConnectorId:   required(obj, "connectorId", integer),
					ExpiryDate:    required(obj, "expiryDate", dateTime()),
					IdTag:         required(obj, "idTag", idToken()),
					ParentIdTag:   optional(obj, "parentIdTag", idToken()),
					ReservationId: required(obj, "reservationId", integer),
				}
			},
			reservenow.NewReq,
		)
	case *reservenow.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionReserveNowConf,
			func(obj *object) reservenow.ConfFields {
				return reservenow.ConfFields{
					Status: required(obj, "status", fromText(
						"ReservationStatus", types.ParseReservationStatus,
					)),
				}
			},
			reservenow.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeReserveNow encodes ReserveNow.req and ReserveNow.conf.
func encodeReserveNow(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case reservenow.Req:
		data, err := marshalPayload(reserveNowReqJSON{
			ConnectorId:   value.ConnectorId().Value(),
			ExpiryDate:    value.ExpiryDate().String(),
			IdTag:         value.IdTag().String(),
			ParentIdTag:   optionalString(value.ParentIdTag()),
			ReservationId: value.ReservationId().Value(),
		})

		return data, true, err
	case reservenow.Conf:
		_, buildErr := reservenow.NewConf(
			reservenow.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionReserveNowConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
