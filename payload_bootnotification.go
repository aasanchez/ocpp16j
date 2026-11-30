package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/bootnotification"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of BootNotification.req and BootNotification.conf.
const (
	sectionBootNotificationReq  = "6.3"
	sectionBootNotificationConf = "6.4"
)

// bootNotificationReqJSON is the JSON form of BootNotification.req
// (section 6.3).
type bootNotificationReqJSON struct {
	ChargeBoxSerialNumber   *string `json:"chargeBoxSerialNumber,omitempty"`
	ChargePointModel        string  `json:"chargePointModel"`
	ChargePointSerialNumber *string `json:"chargePointSerialNumber,omitempty"`
	ChargePointVendor       string  `json:"chargePointVendor"`
	FirmwareVersion         *string `json:"firmwareVersion,omitempty"`
	Iccid                   *string `json:"iccid,omitempty"`
	Imsi                    *string `json:"imsi,omitempty"`
	MeterSerialNumber       *string `json:"meterSerialNumber,omitempty"`
	MeterType               *string `json:"meterType,omitempty"`
}

// bootNotificationConfJSON is the JSON form of BootNotification.conf
// (section 6.4). Errata v1.0, item 2.3: interval is an integer, not a
// number.
type bootNotificationConfJSON struct {
	CurrentTime string `json:"currentTime"`
	Interval    int32  `json:"interval"`
	Status      string `json:"status"`
}

// decodeBootNotification decodes BootNotification.req and
// BootNotification.conf.
func decodeBootNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *bootnotification.Req:
		return true, decodeInto(
			target, payload, request, sectionBootNotificationReq,
			readBootNotificationReq,
			alwaysValid(bootnotification.NewReq),
		)
	case *bootnotification.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionBootNotificationConf,
			func(obj *object) bootnotification.ConfFields {
				return bootnotification.ConfFields{
					CurrentTime: required(obj, "currentTime", dateTime()),
					Interval:    required(obj, "interval", integer),
					Status: required(obj, "status", fromText(
						"RegistrationStatus",
						types.ParseRegistrationStatus,
					)),
				}
			},
			bootnotification.NewConf,
		)
	default:
		return false, nil
	}
}

// readBootNotificationReq reads the fields of BootNotification.req.
func readBootNotificationReq(obj *object) bootnotification.ReqFields {
	return bootnotification.ReqFields{
		ChargeBoxSerialNumber: optional(
			obj, "chargeBoxSerialNumber", ciString25(),
		),
		ChargePointModel: required(obj, "chargePointModel", ciString20()),
		ChargePointSerialNumber: optional(
			obj, "chargePointSerialNumber", ciString25(),
		),
		ChargePointVendor: required(obj, "chargePointVendor", ciString20()),
		FirmwareVersion:   optional(obj, "firmwareVersion", ciString50()),
		Iccid:             optional(obj, "iccid", ciString20()),
		Imsi:              optional(obj, "imsi", ciString20()),
		MeterSerialNumber: optional(obj, "meterSerialNumber", ciString25()),
		MeterType:         optional(obj, "meterType", ciString25()),
	}
}

// encodeBootNotification encodes BootNotification.req and
// BootNotification.conf.
func encodeBootNotification(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case bootnotification.Req:
		data, err := marshalPayload(bootNotificationReqJSON{
			ChargeBoxSerialNumber: optionalString(
				value.ChargeBoxSerialNumber(),
			),
			ChargePointModel: value.ChargePointModel().String(),
			ChargePointSerialNumber: optionalString(
				value.ChargePointSerialNumber(),
			),
			ChargePointVendor: value.ChargePointVendor().String(),
			FirmwareVersion:   optionalString(value.FirmwareVersion()),
			Iccid:             optionalString(value.Iccid()),
			Imsi:              optionalString(value.Imsi()),
			MeterSerialNumber: optionalString(value.MeterSerialNumber()),
			MeterType:         optionalString(value.MeterType()),
		})

		return data, true, err
	case bootnotification.Conf:
		_, buildErr := bootnotification.NewConf(bootnotification.ConfFields{
			CurrentTime: value.CurrentTime(),
			Interval:    value.Interval(),
			Status:      value.Status(),
		})

		checkErr := checkBuild(sectionBootNotificationConf, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(bootNotificationConfJSON{
			CurrentTime: value.CurrentTime().String(),
			Interval:    value.Interval().Value(),
			Status:      string(value.Status()),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
