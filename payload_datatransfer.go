package ocpp16j

import (
	"encoding/json"

	"github.com/aasanchez/ocpp16messages/datatransfer"
	types "github.com/aasanchez/ocpp16types"
)

// Sections of DataTransfer.req and DataTransfer.conf.
const (
	sectionDataTransferReq  = "6.15"
	sectionDataTransferConf = "6.16"
)

// dataTransferReqJSON is the JSON form of DataTransfer.req (section 6.15).
type dataTransferReqJSON struct {
	VendorId  string  `json:"vendorId"`
	MessageId *string `json:"messageId,omitempty"`
	Data      *string `json:"data,omitempty"`
}

// dataTransferConfJSON is the JSON form of DataTransfer.conf (section
// 6.16).
type dataTransferConfJSON struct {
	Status string  `json:"status"`
	Data   *string `json:"data,omitempty"`
}

// decodeDataTransfer decodes DataTransfer.req and DataTransfer.conf.
func decodeDataTransfer(target any, payload json.RawMessage) (bool, error) {
	switch target := target.(type) {
	case *datatransfer.Req:
		return true, decodeInto(
			target, payload, request, sectionDataTransferReq,
			func(obj *object) datatransfer.ReqFields {
				return datatransfer.ReqFields{
					VendorId:  required(obj, "vendorId", ciString255()),
					MessageId: optional(obj, "messageId", ciString50()),
					Data:      optional(obj, "data", text(typeText)),
				}
			},
			alwaysValid(datatransfer.NewReq),
		)
	case *datatransfer.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionDataTransferConf,
			func(obj *object) datatransfer.ConfFields {
				return datatransfer.ConfFields{
					Status: required(obj, "status", fromText(
						"DataTransferStatus",
						types.ParseDataTransferStatus,
					)),
					Data: optional(obj, "data", text(typeText)),
				}
			},
			datatransfer.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeDataTransfer encodes DataTransfer.req and DataTransfer.conf.
func encodeDataTransfer(value any) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case datatransfer.Req:
		data, err := marshalPayload(dataTransferReqJSON{
			VendorId:  value.VendorId().String(),
			MessageId: optionalString(value.MessageId()),
			Data:      value.Data(),
		})

		return data, true, err
	case datatransfer.Conf:
		_, buildErr := datatransfer.NewConf(datatransfer.ConfFields{
			Status: value.Status(),
			Data:   value.Data(),
		})

		checkErr := checkBuild(sectionDataTransferConf, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(dataTransferConfJSON{
			Status: string(value.Status()),
			Data:   value.Data(),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
