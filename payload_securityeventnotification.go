package ocpp16j

import (
	"encoding/json"

	sen "github.com/evcorehq/ocpp16messages/securityeventnotification"
)

// Sections of SecurityEventNotification.req and
// SecurityEventNotification.conf in the Security Whitepaper.
const (
	sectionSecurityEventNotificationReq  = "Security 5.15"
	sectionSecurityEventNotificationConf = "Security 5.16"
)

// securityEventNotificationReqJSON is the JSON form of
// SecurityEventNotification.req (Security Whitepaper, section 5.15).
type securityEventNotificationReqJSON struct {
	Type      string  `json:"type"`
	Timestamp string  `json:"timestamp"`
	TechInfo  *string `json:"techInfo,omitempty"`
}

// decodeSecurityEventNotification decodes SecurityEventNotification.req and
// SecurityEventNotification.conf, which has no fields.
func decodeSecurityEventNotification(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *sen.Req:
		return true, decodeInto(
			target, payload, request, sectionSecurityEventNotificationReq,
			func(obj *object) sen.ReqFields {
				return sen.ReqFields{
					Type:      required(obj, "type", text(typeString)),
					Timestamp: required(obj, "timestamp", dateTime()),
					TechInfo:  optional(obj, "techInfo", text(typeString)),
				}
			},
			sen.NewReq,
		)
	case *sen.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionSecurityEventNotificationConf,
			noFields,
			alwaysValid(func(struct{}) sen.Conf {
				return sen.NewConf()
			}),
		)
	default:
		return false, nil
	}
}

// encodeSecurityEventNotification encodes SecurityEventNotification.req and
// SecurityEventNotification.conf.
func encodeSecurityEventNotification(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case sen.Req:
		_, buildErr := sen.NewReq(sen.ReqFields{
			Type:      value.Type(),
			Timestamp: value.Timestamp(),
			TechInfo:  value.TechInfo(),
		})

		checkErr := checkBuild(sectionSecurityEventNotificationReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(securityEventNotificationReqJSON{
			Type:      value.Type(),
			Timestamp: value.Timestamp().String(),
			TechInfo:  value.TechInfo(),
		})

		return data, true, err
	case sen.Conf:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
