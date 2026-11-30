package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/getdiagnostics"
)

// Sections of GetDiagnostics.req and GetDiagnostics.conf.
const (
	sectionGetDiagnosticsReq  = "6.25"
	sectionGetDiagnosticsConf = "6.26"
)

// getDiagnosticsReqJSON is the JSON form of GetDiagnostics.req (section
// 6.25).
type getDiagnosticsReqJSON struct {
	Location      string  `json:"location"`
	Retries       *int32  `json:"retries,omitempty"`
	RetryInterval *int32  `json:"retryInterval,omitempty"`
	StartTime     *string `json:"startTime,omitempty"`
	StopTime      *string `json:"stopTime,omitempty"`
}

// getDiagnosticsConfJSON is the JSON form of GetDiagnostics.conf (section
// 6.26).
type getDiagnosticsConfJSON struct {
	FileName *string `json:"fileName,omitempty"`
}

// decodeGetDiagnostics decodes GetDiagnostics.req and GetDiagnostics.conf.
func decodeGetDiagnostics(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *getdiagnostics.Req:
		return true, decodeInto(
			target, payload, request, sectionGetDiagnosticsReq,
			func(obj *object) getdiagnostics.ReqFields {
				return getdiagnostics.ReqFields{
					Location:      required(obj, "location", text(typeAnyURI)),
					Retries:       optional(obj, "retries", integer),
					RetryInterval: optional(obj, "retryInterval", integer),
					StartTime:     optional(obj, "startTime", dateTime()),
					StopTime:      optional(obj, "stopTime", dateTime()),
				}
			},
			alwaysValid(getdiagnostics.NewReq),
		)
	case *getdiagnostics.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionGetDiagnosticsConf,
			func(obj *object) getdiagnostics.ConfFields {
				return getdiagnostics.ConfFields{
					FileName: optional(obj, "fileName", ciString255()),
				}
			},
			alwaysValid(getdiagnostics.NewConf),
		)
	default:
		return false, nil
	}
}

// encodeGetDiagnostics encodes GetDiagnostics.req and GetDiagnostics.conf.
func encodeGetDiagnostics(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getdiagnostics.Req:
		data, err := marshalPayload(getDiagnosticsReqJSON{
			Location:      value.Location(),
			Retries:       optionalInteger(value.Retries()),
			RetryInterval: optionalInteger(value.RetryInterval()),
			StartTime:     optionalString(value.StartTime()),
			StopTime:      optionalString(value.StopTime()),
		})

		return data, true, err
	case getdiagnostics.Conf:
		data, err := marshalPayload(getDiagnosticsConfJSON{
			FileName: optionalString(value.FileName()),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
