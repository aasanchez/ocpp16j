package ocpp16j

import (
	"encoding/json"

	types "github.com/evcorehq/ocpp16types"
)

// Sections of chapter 6 of the Security Whitepaper for the classes that a
// Payload holds.
const (
	sectionCertificateHashDataType = "Security 6.1"
	sectionFirmwareType            = "Security 6.9"
	sectionLogParametersType       = "Security 6.14"
)

// certificateHashDataJSON is the JSON form of CertificateHashDataType
// (Security Whitepaper, section 6.1).
type certificateHashDataJSON struct {
	HashAlgorithm  string `json:"hashAlgorithm"`
	IssuerNameHash string `json:"issuerNameHash"`
	IssuerKeyHash  string `json:"issuerKeyHash"`
	SerialNumber   string `json:"serialNumber"`
}

// firmwareJSON is the JSON form of FirmwareType (Security Whitepaper,
// section 6.9).
type firmwareJSON struct {
	Location           string  `json:"location"`
	RetrieveDateTime   string  `json:"retrieveDateTime"`
	InstallDateTime    *string `json:"installDateTime,omitempty"`
	SigningCertificate string  `json:"signingCertificate"`
	Signature          string  `json:"signature"`
}

// logParametersJSON is the JSON form of LogParametersType (Security
// Whitepaper, section 6.14).
type logParametersJSON struct {
	RemoteLocation  string  `json:"remoteLocation"`
	OldestTimestamp *string `json:"oldestTimestamp,omitempty"`
	LatestTimestamp *string `json:"latestTimestamp,omitempty"`
}

// certificateHashData reads a field of type CertificateHashDataType
// (Security Whitepaper, section 6.1).
func certificateHashData(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.CertificateHashDataType, bool) {
	obj, isObject := parent.child(
		path, raw, "CertificateHashDataType", sectionCertificateHashDataType,
	)
	if !isObject {
		return types.CertificateHashDataType{}, false
	}

	before := obj.dec.count()
	fields := types.CertificateHashDataTypeFields{
		HashAlgorithm: required(obj, "hashAlgorithm", fromText(
			"HashAlgorithmEnumType", types.ParseHashAlgorithmEnumType,
		)),
		IssuerNameHash: required(obj, "issuerNameHash", ciString128()),
		IssuerKeyHash:  required(obj, "issuerKeyHash", ciString128()),
		SerialNumber: required(obj, "serialNumber", fromText(
			"CiString40Type", types.NewCiString40Type,
		)),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewCertificateHashDataType)
}

// ciString128 reads the type CiString128Type of the Security Whitepaper.
func ciString128() valueParser[types.CiString128Type] {
	return fromText("CiString128Type", types.NewCiString128Type)
}

// firmware reads a field of type FirmwareType (Security Whitepaper, section
// 6.9).
func firmware(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.FirmwareType, bool) {
	obj, isObject := parent.child(
		path, raw, "FirmwareType", sectionFirmwareType,
	)
	if !isObject {
		return types.FirmwareType{}, false
	}

	before := obj.dec.count()
	fields := types.FirmwareTypeFields{
		Location:         required(obj, "location", text(typeString)),
		RetrieveDateTime: required(obj, "retrieveDateTime", dateTime()),
		InstallDateTime:  optional(obj, "installDateTime", dateTime()),
		SigningCertificate: required(
			obj, "signingCertificate", text(typeString),
		),
		Signature: required(obj, "signature", text(typeString)),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewFirmwareType)
}

// logParameters reads a field of type LogParametersType (Security
// Whitepaper, section 6.14).
func logParameters(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.LogParametersType, bool) {
	obj, isObject := parent.child(
		path, raw, "LogParametersType", sectionLogParametersType,
	)
	if !isObject {
		return types.LogParametersType{}, false
	}

	before := obj.dec.count()
	fields := types.LogParametersTypeFields{
		RemoteLocation:  required(obj, "remoteLocation", text(typeString)),
		OldestTimestamp: optional(obj, "oldestTimestamp", dateTime()),
		LatestTimestamp: optional(obj, "latestTimestamp", dateTime()),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewLogParametersType)
}

// encodeCertificateHashData returns the JSON form of data.
func encodeCertificateHashData(
	data types.CertificateHashDataType,
) certificateHashDataJSON {
	return certificateHashDataJSON{
		HashAlgorithm:  string(data.HashAlgorithm()),
		IssuerNameHash: data.IssuerNameHash().String(),
		IssuerKeyHash:  data.IssuerKeyHash().String(),
		SerialNumber:   data.SerialNumber().String(),
	}
}

// encodeCertificateHashDataList returns the JSON form of list.
func encodeCertificateHashDataList(
	list []types.CertificateHashDataType,
) []certificateHashDataJSON {
	result := make([]certificateHashDataJSON, len(list))

	for index, data := range list {
		result[index] = encodeCertificateHashData(data)
	}

	return result
}

// encodeFirmware returns the JSON form of value.
func encodeFirmware(value types.FirmwareType) firmwareJSON {
	return firmwareJSON{
		Location:           value.Location(),
		RetrieveDateTime:   value.RetrieveDateTime().String(),
		InstallDateTime:    optionalString(value.InstallDateTime()),
		SigningCertificate: value.SigningCertificate(),
		Signature:          value.Signature(),
	}
}

// encodeLogParameters returns the JSON form of value.
func encodeLogParameters(value types.LogParametersType) logParametersJSON {
	return logParametersJSON{
		RemoteLocation:  value.RemoteLocation(),
		OldestTimestamp: optionalString(value.OldestTimestamp()),
		LatestTimestamp: optionalString(value.LatestTimestamp()),
	}
}
