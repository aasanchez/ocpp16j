package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/heartbeat"
)

// Sections of Heartbeat.req and Heartbeat.conf.
const (
	sectionHeartbeatReq  = "6.29"
	sectionHeartbeatConf = "6.30"
)

// heartbeatConfJSON is the JSON form of Heartbeat.conf (section 6.30).
type heartbeatConfJSON struct {
	CurrentTime string `json:"currentTime"`
}

// decodeHeartbeat decodes Heartbeat.req, which has no fields, and
// Heartbeat.conf.
func decodeHeartbeat(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *heartbeat.Req:
		return true, decodeInto(
			target, payload, request, sectionHeartbeatReq, noFields,
			alwaysValid(func(struct{}) heartbeat.Req {
				return heartbeat.NewReq()
			}),
		)
	case *heartbeat.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionHeartbeatConf,
			func(obj *object) heartbeat.ConfFields {
				return heartbeat.ConfFields{
					CurrentTime: required(obj, "currentTime", dateTime()),
				}
			},
			alwaysValid(heartbeat.NewConf),
		)
	default:
		return false, nil
	}
}

// encodeHeartbeat encodes Heartbeat.req and Heartbeat.conf.
func encodeHeartbeat(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case heartbeat.Req:
		return emptyPayload(), true, nil
	case heartbeat.Conf:
		data, err := marshalPayload(heartbeatConfJSON{
			CurrentTime: value.CurrentTime().String(),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
