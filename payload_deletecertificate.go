package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/deletecertificate"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of DeleteCertificate.req and DeleteCertificate.conf in the
// Security Whitepaper.
const (
	sectionDeleteCertificateReq  = "Security 5.3"
	sectionDeleteCertificateConf = "Security 5.4"
)

// deleteCertificateReqJSON is the JSON form of DeleteCertificate.req
// (Security Whitepaper, section 5.3).
type deleteCertificateReqJSON struct {
	CertificateHashData certificateHashDataJSON `json:"certificateHashData"`
}

// decodeDeleteCertificate decodes DeleteCertificate.req and
// DeleteCertificate.conf.
func decodeDeleteCertificate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *deletecertificate.Req:
		return true, decodeInto(
			target, payload, request, sectionDeleteCertificateReq,
			func(obj *object) deletecertificate.ReqFields {
				return deletecertificate.ReqFields{
					CertificateHashData: required(
						obj, "certificateHashData", certificateHashData,
					),
				}
			},
			deletecertificate.NewReq,
		)
	case *deletecertificate.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionDeleteCertificateConf,
			func(obj *object) deletecertificate.ConfFields {
				return deletecertificate.ConfFields{
					Status: required(
						obj, "status", fromText(
							"DeleteCertificateStatusEnumType",
							types.ParseDeleteCertificateStatusEnumType,
						),
					),
				}
			},
			deletecertificate.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeDeleteCertificate encodes DeleteCertificate.req and
// DeleteCertificate.conf.
func encodeDeleteCertificate(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case deletecertificate.Req:
		_, buildErr := deletecertificate.NewReq(deletecertificate.ReqFields{
			CertificateHashData: value.CertificateHashData(),
		})

		checkErr := checkBuild(sectionDeleteCertificateReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(deleteCertificateReqJSON{
			CertificateHashData: encodeCertificateHashData(
				value.CertificateHashData(),
			),
		})

		return data, true, err
	case deletecertificate.Conf:
		_, buildErr := deletecertificate.NewConf(deletecertificate.ConfFields{
			Status: value.Status(),
		})

		data, err := encodeStatus(
			sectionDeleteCertificateConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
