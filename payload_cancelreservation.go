package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/cancelreservation"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of CancelReservation.req and CancelReservation.conf.
const (
	sectionCancelReservationReq  = "6.5"
	sectionCancelReservationConf = "6.6"
)

// cancelReservationReqJSON is the JSON form of CancelReservation.req
// (section 6.5).
type cancelReservationReqJSON struct {
	ReservationId int32 `json:"reservationId"`
}

// decodeCancelReservation decodes CancelReservation.req and
// CancelReservation.conf.
func decodeCancelReservation(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *cancelreservation.Req:
		return true, decodeInto(
			target, payload, request, sectionCancelReservationReq,
			func(obj *object) cancelreservation.ReqFields {
				return cancelreservation.ReqFields{
					ReservationId: required(obj, "reservationId", integer),
				}
			},
			alwaysValid(cancelreservation.NewReq),
		)
	case *cancelreservation.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionCancelReservationConf,
			func(obj *object) cancelreservation.ConfFields {
				return cancelreservation.ConfFields{
					Status: required(obj, "status", fromText(
						"CancelReservationStatus",
						types.ParseCancelReservationStatus,
					)),
				}
			},
			cancelreservation.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeCancelReservation encodes CancelReservation.req and
// CancelReservation.conf.
func encodeCancelReservation(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case cancelreservation.Req:
		data, err := marshalPayload(cancelReservationReqJSON{
			ReservationId: value.ReservationId().Value(),
		})

		return data, true, err
	case cancelreservation.Conf:
		_, buildErr := cancelreservation.NewConf(
			cancelreservation.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionCancelReservationConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
