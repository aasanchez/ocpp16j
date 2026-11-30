package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/getconfiguration"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of GetConfiguration.req and GetConfiguration.conf.
const (
	sectionGetConfigurationReq  = "6.23"
	sectionGetConfigurationConf = "6.24"
)

// getConfigurationReqJSON is the JSON form of GetConfiguration.req
// (section 6.23).
type getConfigurationReqJSON struct {
	Key []string `json:"key,omitempty"`
}

// getConfigurationConfJSON is the JSON form of GetConfiguration.conf
// (section 6.24).
type getConfigurationConfJSON struct {
	ConfigurationKey []keyValueJSON `json:"configurationKey,omitempty"`
	UnknownKey       []string       `json:"unknownKey,omitempty"`
}

// decodeGetConfiguration decodes GetConfiguration.req and
// GetConfiguration.conf.
func decodeGetConfiguration(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *getconfiguration.Req:
		return true, decodeInto(
			target, payload, request, sectionGetConfigurationReq,
			func(obj *object) getconfiguration.ReqFields {
				return getconfiguration.ReqFields{
					Key: valueOrNil(optional(obj, "key", keys())),
				}
			},
			alwaysValid(getconfiguration.NewReq),
		)
	case *getconfiguration.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionGetConfigurationConf,
			func(obj *object) getconfiguration.ConfFields {
				return getconfiguration.ConfFields{
					ConfigurationKey: valueOrNil(optional(
						obj, "configurationKey", list("KeyValue", keyValue),
					)),
					UnknownKey: valueOrNil(optional(obj, "unknownKey", keys())),
				}
			},
			alwaysValid(getconfiguration.NewConf),
		)
	default:
		return false, nil
	}
}

// keys reads a list of CiString50Type, the type of a configuration key.
func keys() valueParser[[]types.CiString50Type] {
	return list("CiString50Type", ciString50())
}

// encodeGetConfiguration encodes GetConfiguration.req and
// GetConfiguration.conf.
func encodeGetConfiguration(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case getconfiguration.Req:
		data, err := marshalPayload(getConfigurationReqJSON{
			Key: encodeTexts(value.Key()),
		})

		return data, true, err
	case getconfiguration.Conf:
		data, err := marshalPayload(getConfigurationConfJSON{
			ConfigurationKey: encodeKeyValues(value.ConfigurationKey()),
			UnknownKey:       encodeTexts(value.UnknownKey()),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}

// encodeTexts returns the text of each value.
func encodeTexts(values []types.CiString50Type) []string {
	result := make([]string, len(values))

	for index, value := range values {
		result[index] = value.String()
	}

	return result
}
