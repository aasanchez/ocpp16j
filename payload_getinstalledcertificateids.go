package ocpp16j

import (
	"encoding/json"

	ids "github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	types "github.com/evcorehq/ocpp16types"
)

// Sections of GetInstalledCertificateIds.req and
// GetInstalledCertificateIds.conf in the Security Whitepaper.
const (
	sectionInstalledIDsReq  = "Security 5.7"
	sectionInstalledIDsConf = "Security 5.8"
)

// getInstalledCertificateIDsReqJSON is the JSON form of
// GetInstalledCertificateIds.req (Security Whitepaper, section 5.7).
type getInstalledCertificateIDsReqJSON struct {
	CertificateType string `json:"certificateType"`
}

// getInstalledCertificateIDsConfJSON is the JSON form of
// GetInstalledCertificateIds.conf (Security Whitepaper, section 5.8).
type getInstalledCertificateIDsConfJSON struct {
	Status string `json:"status"`

	CertificateHashData []certificateHashDataJSON `json:"certificateHashData,omitempty"` //nolint:revive // Spec name.
}

// decodeGetInstalledCertificateIDs decodes GetInstalledCertificateIds.req and
// GetInstalledCertificateIds.conf.
func decodeGetInstalledCertificateIDs(
	target any,
	payload json.RawMessage,
) (bool, error) {
	switch target := target.(type) {
	case *ids.Req:
		return true, decodeInto(
			target, payload, request, sectionInstalledIDsReq,
			func(obj *object) ids.ReqFields {
				return ids.ReqFields{
					CertificateType: required(
						obj, "certificateType", fromText(
							"CertificateUseEnumType",
							types.ParseCertificateUseEnumType,
						),
					),
				}
			},
			ids.NewReq,
		)
	case *ids.Conf:
		return true, decodeInto(
			target, payload, confirmation, sectionInstalledIDsConf,
			func(obj *object) ids.ConfFields {
				return ids.ConfFields{
					Status: required(
						obj, "status", fromText(
							"GetInstalledCertificateStatusEnumType",
							types.ParseGetInstalledCertificateStatusEnumType,
						),
					),
					CertificateHashData: valueOrNil(optional(
						obj, "certificateHashData",
						list("CertificateHashDataType", certificateHashData),
					)),
				}
			},
			ids.NewConf,
		)
	default:
		return false, nil
	}
}

// encodeGetInstalledCertificateIDs encodes GetInstalledCertificateIds.req and
// GetInstalledCertificateIds.conf.
func encodeGetInstalledCertificateIDs(
	value any,
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case ids.Req:
		_, buildErr := ids.NewReq(ids.ReqFields{
			CertificateType: value.CertificateType(),
		})

		checkErr := checkBuild(sectionInstalledIDsReq, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(getInstalledCertificateIDsReqJSON{
			CertificateType: string(value.CertificateType()),
		})

		return data, true, err
	case ids.Conf:
		_, buildErr := ids.NewConf(ids.ConfFields{
			Status:              value.Status(),
			CertificateHashData: value.CertificateHashData(),
		})

		checkErr := checkBuild(sectionInstalledIDsConf, buildErr)
		if checkErr != nil {
			return nil, true, checkErr
		}

		data, err := marshalPayload(getInstalledCertificateIDsConfJSON{
			Status: string(value.Status()),
			CertificateHashData: encodeCertificateHashDataList(
				value.CertificateHashData(),
			),
		})

		return data, true, err
	default:
		return nil, false, nil
	}
}
