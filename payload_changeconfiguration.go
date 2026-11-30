package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/changeconfiguration"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of ChangeConfiguration.req and ChangeConfiguration.conf.
const (
	sectionChangeConfigurationReq  = "6.9"
	sectionChangeConfigurationConf = "6.10"
)

// changeConfigurationReqJSON is the JSON form of ChangeConfiguration.req
// (section 6.9).
type changeConfigurationReqJSON struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// decodeChangeConfiguration decodes ChangeConfiguration.req and
// ChangeConfiguration.conf.
func decodeChangeConfiguration(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *changeconfiguration.Req:
		return true, decodeInto(
			target, payload, request, sectionChangeConfigurationReq,
			func(obj *object) changeconfiguration.ReqFields {
				return changeconfiguration.ReqFields{
					Key:   required(obj, "key", ciString50()),
					Value: required(obj, "value", ciString500()),
				}
			},
			alwaysValid(changeconfiguration.NewReq),
		)
	case *changeconfiguration.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionChangeConfigurationConf,
			func(obj *object) changeconfiguration.ConfFields {
				return changeconfiguration.ConfFields{
					Status: required(obj, "status", fromText(
						"ConfigurationStatus", types.ParseConfigurationStatus,
					)),
				}
			},
			changeconfiguration.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeChangeConfiguration encodes ChangeConfiguration.req and
// ChangeConfiguration.conf.
func encodeChangeConfiguration(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case changeconfiguration.Req:
		data, err := marshalPayload(changeConfigurationReqJSON{
			Key:   value.Key().String(),
			Value: value.Value().String(),
		})

		return data, true, err
	case changeconfiguration.Conf:
		_, buildErr := changeconfiguration.NewConf(
			changeconfiguration.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionChangeConfigurationConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
