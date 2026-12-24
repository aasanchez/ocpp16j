package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/getlog"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of GetLog.req and GetLog.conf in the Security Whitepaper.
const (
	sectionGetLogReq  = "Security 5.9"
	sectionGetLogConf = "Security 5.10"
)

// getLogReqJSON is the JSON form of GetLog.req (Security Whitepaper, section
// 5.9).
type getLogReqJSON struct {
	LogType       string            `json:"logType"`
	RequestId     int32             `json:"requestId"`
	Retries       *int32            `json:"retries,omitempty"`
	RetryInterval *int32            `json:"retryInterval,omitempty"`
	Log           logParametersJSON `json:"log"`
}

// getLogConfJSON is the JSON form of GetLog.conf (Security Whitepaper,
// section 5.10).
type getLogConfJSON struct {
	Status   string  `json:"status"`
	Filename *string `json:"filename,omitempty"`
}

// decodeGetLog decodes GetLog.req and GetLog.conf.
func decodeGetLog(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getlog.Req:
		return true, decodeInto(
			target, payload, request, sectionGetLogReq,
			func(obj *object) getlog.ReqFields {
				return getlog.ReqFields{
					LogType: required(
						obj, "logType", fromText(
							"LogEnumType",
							types.ParseLogEnumType,
						),
					),
					RequestId:     required(obj, "requestId", integer),
					Retries:       optional(obj, "retries", integer),
					RetryInterval: optional(obj, "retryInterval", integer),
					Log:           required(obj, "log", logParameters),
				}
			},
			getlog.NewReq,
		)
	case *getlog.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionGetLogConf,
			func(obj *object) getlog.ConfFields {
				return getlog.ConfFields{
					Status: required(
						obj, "status", fromText(
							"LogStatusEnumType",
							types.ParseLogStatusEnumType,
						),
					),
					Filename: optional(obj, "filename", text(typeString)),
				}
			},
			getlog.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeGetLog encodes GetLog.req and GetLog.conf.
func encodeGetLog(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getlog.Req:
		_, buildErr := getlog.NewReq(getlog.ReqFields{
			LogType:       value.LogType(),
			RequestId:     value.RequestId(),
			Retries:       value.Retries(),
			RetryInterval: value.RetryInterval(),
			Log:           value.Log(),
		})

		checkErr := checkBuild(sectionGetLogReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(getLogReqJSON{
			LogType:       string(value.LogType()),
			RequestId:     value.RequestId().Value(),
			Retries:       optionalInteger(value.Retries()),
			RetryInterval: optionalInteger(value.RetryInterval()),
			Log:           encodeLogParameters(value.Log()),
		})

		return data, true, err
	case getlog.Conf:
		_, buildErr := getlog.NewConf(getlog.ConfFields{
			Status:   value.Status(),
			Filename: value.Filename(),
		})

		checkErr := checkBuild(sectionGetLogConf, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(getLogConfJSON{
			Status:   string(value.Status()),
			Filename: value.Filename(),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
