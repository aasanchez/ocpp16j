//nolint:dupl // Two messages with the same shape, each with its own types.
package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/signcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of SignCertificate.req and SignCertificate.conf in the Security
// Whitepaper.
const (
	sectionSignCertificateReq  = "Security 5.17"
	sectionSignCertificateConf = "Security 5.18"
)

// signCertificateReqJSON is the JSON form of SignCertificate.req (Security
// Whitepaper, section 5.17).
type signCertificateReqJSON struct {
	Csr string `json:"csr"`
}

// decodeSignCertificate decodes SignCertificate.req and SignCertificate.conf.
func decodeSignCertificate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *signcertificate.Req:
		return true, decodeInto(
			target, payload, request, sectionSignCertificateReq,
			func(obj *object) signcertificate.ReqFields {
				return signcertificate.ReqFields{
					Csr: required(obj, "csr", text(typeString)),
				}
			},
			signcertificate.NewReq,
		)
	case *signcertificate.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionSignCertificateConf,
			func(obj *object) signcertificate.ConfFields {
				return signcertificate.ConfFields{
					Status: required(
						obj, "status", fromText(
							"GenericStatusEnumType",
							types.ParseGenericStatusEnumType,
						),
					),
				}
			},
			signcertificate.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeSignCertificate encodes SignCertificate.req and SignCertificate.conf.
func encodeSignCertificate(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case signcertificate.Req:
		_, buildErr := signcertificate.NewReq(signcertificate.ReqFields{
			Csr: value.Csr(),
		})

		checkErr := checkBuild(sectionSignCertificateReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(signCertificateReqJSON{
			Csr: value.Csr(),
		})

		return data, true, err
	case signcertificate.Conf:
		_, buildErr := signcertificate.NewConf(signcertificate.ConfFields{
			Status: value.Status(),
		})

		data, err := encodeStatus(
			sectionSignCertificateConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
