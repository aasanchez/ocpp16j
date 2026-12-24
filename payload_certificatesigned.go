//nolint:dupl // Two messages with the same shape, each with its own types.
package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/certificatesigned"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of CertificateSigned.req and CertificateSigned.conf in the
// Security Whitepaper.
const (
	sectionCertificateSignedReq  = "Security 5.1"
	sectionCertificateSignedConf = "Security 5.2"
)

// certificateSignedReqJSON is the JSON form of CertificateSigned.req
// (Security Whitepaper, section 5.1).
type certificateSignedReqJSON struct {
	CertificateChain string `json:"certificateChain"`
}

// decodeCertificateSigned decodes CertificateSigned.req and
// CertificateSigned.conf.
func decodeCertificateSigned(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *certificatesigned.Req:
		return true, decodeInto(
			target, payload, request, sectionCertificateSignedReq,
			func(obj *object) certificatesigned.ReqFields {
				return certificatesigned.ReqFields{
					CertificateChain: required(
						obj, "certificateChain", text(typeString),
					),
				}
			},
			certificatesigned.NewReq,
		)
	case *certificatesigned.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionCertificateSignedConf,
			func(obj *object) certificatesigned.ConfFields {
				return certificatesigned.ConfFields{
					Status: required(
						obj, "status", fromText(
							"CertificateSignedStatusEnumType",
							types.ParseCertificateSignedStatusEnumType,
						),
					),
				}
			},
			certificatesigned.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeCertificateSigned encodes CertificateSigned.req and
// CertificateSigned.conf.
func encodeCertificateSigned(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case certificatesigned.Req:
		_, buildErr := certificatesigned.NewReq(certificatesigned.ReqFields{
			CertificateChain: value.CertificateChain(),
		})

		checkErr := checkBuild(sectionCertificateSignedReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(certificateSignedReqJSON{
			CertificateChain: value.CertificateChain(),
		})

		return data, true, err
	case certificatesigned.Conf:
		_, buildErr := certificatesigned.NewConf(certificatesigned.ConfFields{
			Status: value.Status(),
		})

		data, err := encodeStatus(
			sectionCertificateSignedConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
