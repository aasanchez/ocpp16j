package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/installcertificate"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of InstallCertificate.req and InstallCertificate.conf in the
// Security Whitepaper.
const (
	sectionInstallCertificateReq  = "Security 5.11"
	sectionInstallCertificateConf = "Security 5.12"
)

// installCertificateReqJSON is the JSON form of InstallCertificate.req
// (Security Whitepaper, section 5.11).
type installCertificateReqJSON struct {
	CertificateType string `json:"certificateType"`
	Certificate     string `json:"certificate"`
}

// decodeInstallCertificate decodes InstallCertificate.req and
// InstallCertificate.conf.
func decodeInstallCertificate(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *installcertificate.Req:
		return true, decodeInto(
			target, payload, request, sectionInstallCertificateReq,
			func(obj *object) installcertificate.ReqFields {
				return installcertificate.ReqFields{
					CertificateType: required(
						obj, "certificateType", fromText(
							"CertificateUseEnumType",
							types.ParseCertificateUseEnumType,
						),
					),
					Certificate: required(obj, "certificate", text(typeString)),
				}
			},
			installcertificate.NewReq,
		)
	case *installcertificate.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionInstallCertificateConf,
			func(obj *object) installcertificate.ConfFields {
				return installcertificate.ConfFields{
					Status: required(
						obj, "status", fromText(
							"CertificateStatusEnumType",
							types.ParseCertificateStatusEnumType,
						),
					),
				}
			},
			installcertificate.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeInstallCertificate encodes InstallCertificate.req and
// InstallCertificate.conf.
func encodeInstallCertificate(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case installcertificate.Req:
		_, buildErr := installcertificate.NewReq(installcertificate.ReqFields{
			CertificateType: value.CertificateType(),
			Certificate:     value.Certificate(),
		})

		checkErr := checkBuild(sectionInstallCertificateReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(installCertificateReqJSON{
			CertificateType: string(value.CertificateType()),
			Certificate:     value.Certificate(),
		})

		return data, true, err
	case installcertificate.Conf:
		_, buildErr := installcertificate.NewConf(installcertificate.ConfFields{
			Status: value.Status(),
		})

		data, err := encodeStatus(
			sectionInstallCertificateConf, buildErr, value.Status(),
		)

		return data, true, err
	default:
		return nil, false, nil
	}
}
