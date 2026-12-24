package ocpp16j

import (
	"encoding/json"

	suf "github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of SignedUpdateFirmware.req and SignedUpdateFirmware.conf in the
// Security Whitepaper.
const (
	sectionSignedUpdateFirmwareReq  = "Security 5.21"
	sectionSignedUpdateFirmwareConf = "Security 5.22"
)

// signedUpdateFirmwareReqJSON is the JSON form of SignedUpdateFirmware.req
// (Security Whitepaper, section 5.21).
type signedUpdateFirmwareReqJSON struct {
	Retries       *int32       `json:"retries,omitempty"`
	RetryInterval *int32       `json:"retryInterval,omitempty"`
	RequestId     int32        `json:"requestId"`
	Firmware      firmwareJSON `json:"firmware"`
}

// decodeSignedUpdateFirmware decodes SignedUpdateFirmware.req and
// SignedUpdateFirmware.conf.
func decodeSignedUpdateFirmware(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *suf.Req:
		return true, decodeInto(
			target, payload, request, sectionSignedUpdateFirmwareReq,
			func(obj *object) suf.ReqFields {
				return suf.ReqFields{
					Retries:       optional(obj, "retries", integer),
					RetryInterval: optional(obj, "retryInterval", integer),
					RequestId:     required(obj, "requestId", integer),
					Firmware:      required(obj, "firmware", firmware),
				}
			},
			alwaysValid(suf.NewReq),
		)
	case *suf.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionSignedUpdateFirmwareConf,
			func(obj *object) suf.ConfFields {
				return suf.ConfFields{
					Status: required(
						obj, "status", fromText(
							"UpdateFirmwareStatusEnumType",
							types.ParseUpdateFirmwareStatusEnumType,
						),
					),
				}
			},
			suf.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeSignedUpdateFirmware encodes SignedUpdateFirmware.req and
// SignedUpdateFirmware.conf.
func encodeSignedUpdateFirmware(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case suf.Req:
		data, err := marshalPayload(signedUpdateFirmwareReqJSON{
			Retries:       optionalInteger(value.Retries()),
			RetryInterval: optionalInteger(value.RetryInterval()),
			RequestId:     value.RequestId().Value(),
			Firmware:      encodeFirmware(value.Firmware()),
		})

		return data, true, err
	case suf.Conf:
		_, buildErr := suf.NewConf(suf.ConfFields{
			Status: value.Status(),
		})

		data, err := encodeStatus(
			sectionSignedUpdateFirmwareConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
