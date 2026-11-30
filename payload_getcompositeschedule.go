package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/getcompositeschedule"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of GetCompositeSchedule.req and GetCompositeSchedule.conf.
const (
	sectionGetCompositeScheduleReq  = "6.21"
	sectionGetCompositeScheduleConf = "6.22"
)

// getCompositeScheduleReqJSON is the JSON form of GetCompositeSchedule.req
// (section 6.21).
type getCompositeScheduleReqJSON struct {
	ConnectorId      int32   `json:"connectorId"`
	Duration         int32   `json:"duration"`
	ChargingRateUnit *string `json:"chargingRateUnit,omitempty"`
}

// getCompositeScheduleConfJSON is the JSON form of
// GetCompositeSchedule.conf (section 6.22).
type getCompositeScheduleConfJSON struct {
	Status           string        `json:"status"`
	ConnectorId      *int32        `json:"connectorId,omitempty"`
	ScheduleStart    *string       `json:"scheduleStart,omitempty"`
	ChargingSchedule *scheduleJSON `json:"chargingSchedule,omitempty"`
}

// decodeGetCompositeSchedule decodes GetCompositeSchedule.req and
// GetCompositeSchedule.conf.
func decodeGetCompositeSchedule(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getcompositeschedule.Req:
		return true, decodeInto(
			target, payload, request, sectionGetCompositeScheduleReq,
			func(obj *object) getcompositeschedule.ReqFields {
				return getcompositeschedule.ReqFields{
					ConnectorId: required(obj, "connectorId", integer),
					Duration:    required(obj, "duration", integer),
					ChargingRateUnit: optional(
						obj,
						"chargingRateUnit",
						fromText(
							"ChargingRateUnitType",
							types.ParseChargingRateUnitType,
						),
					),
				}
			},
			getcompositeschedule.NewReq,
		)
	case *getcompositeschedule.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionGetCompositeScheduleConf,
			func(obj *object) getcompositeschedule.ConfFields {
				return getcompositeschedule.ConfFields{
					Status: required(obj, "status", fromText(
						"GetCompositeScheduleStatus",
						types.ParseGetCompositeScheduleStatus,
					)),
					ConnectorId:   optional(obj, "connectorId", integer),
					ScheduleStart: optional(obj, "scheduleStart", dateTime()),
					ChargingSchedule: optional(
						obj, "chargingSchedule", chargingSchedule,
					),
				}
			},
			getcompositeschedule.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeGetCompositeSchedule encodes GetCompositeSchedule.req and
// GetCompositeSchedule.conf.
func encodeGetCompositeSchedule(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getcompositeschedule.Req:
		data, err := marshalPayload(getCompositeScheduleReqJSON{
			ConnectorId:      value.ConnectorId().Value(),
			Duration:         value.Duration().Value(),
			ChargingRateUnit: optionalEnum(value.ChargingRateUnit()),
		})

		return data, true, err
	case getcompositeschedule.Conf:
		data, err := encodeGetCompositeScheduleConf(value)

		return data, true, err
	default:
		return nil, false, nil
	}
}

// encodeGetCompositeScheduleConf encodes GetCompositeSchedule.conf.
func encodeGetCompositeScheduleConf(
	conf getcompositeschedule.Conf,
) (json.RawMessage, error) {
	_, buildErr := getcompositeschedule.NewConf(
		getcompositeschedule.ConfFields{
			Status:           conf.Status(),
			ConnectorId:      conf.ConnectorId(),
			ScheduleStart:    conf.ScheduleStart(),
			ChargingSchedule: conf.ChargingSchedule(),
		},
	)

	checkErr := checkBuild(sectionGetCompositeScheduleConf, buildErr)
	if checkErr != nil {
		return nil, checkErr
	}

	var schedule *scheduleJSON

	if conf.ChargingSchedule() != nil {
		encoded := encodeChargingSchedule(*conf.ChargingSchedule())
		schedule = &encoded
	}

	return marshalPayload(getCompositeScheduleConfJSON{
		Status:           string(conf.Status()),
		ConnectorId:      optionalInteger(conf.ConnectorId()),
		ScheduleStart:    optionalString(conf.ScheduleStart()),
		ChargingSchedule: schedule,
	})
}
