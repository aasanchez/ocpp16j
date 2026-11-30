package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/clearcache"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of ClearCache.req and ClearCache.conf.
const (
	sectionClearCacheReq  = "6.11"
	sectionClearCacheConf = "6.12"
)

// decodeClearCache decodes ClearCache.req, which has no fields, and
// ClearCache.conf.
func decodeClearCache(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *clearcache.Req:
		return true, decodeInto(
			target, payload, request, sectionClearCacheReq, noFields,
			alwaysValid(func(struct{}) clearcache.Req {
				return clearcache.NewReq()
			}),
		)
	case *clearcache.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionClearCacheConf,
			func(obj *object) clearcache.ConfFields {
				return clearcache.ConfFields{
					Status: required(obj, "status", fromText(
						"ClearCacheStatus", types.ParseClearCacheStatus,
					)),
				}
			},
			clearcache.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeClearCache encodes ClearCache.req and ClearCache.conf.
func encodeClearCache(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case clearcache.Req:
		return emptyPayload(), true, nil
	case clearcache.Conf:
		_, buildErr := clearcache.NewConf(
			clearcache.ConfFields{Status: value.Status()},
		)

		data, err := encodeStatus(
			sectionClearCacheConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
