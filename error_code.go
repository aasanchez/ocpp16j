package ocpp16j

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ErrorCode("")

// errorCodeRule is the rule of Table 6 for the ErrorCode element.
const errorCodeRule = "This field must contain a string from the ErrorCode " +
	"table below."

// ErrorCode is the errorCode of a [CallError]: "This field must contain a
// string from the ErrorCode table below." The table is Table 7, Valid Error
// Codes.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP-J 1.6, section 4.2.3, Tables 6 and 7.
type ErrorCode string

// [ErrorCode] values, as defined in OCPP-J 1.6, section 4.2.3, Table 7. The
// values keep the spelling of the spec, which is the wire format.
const (
	// ErrorCodeNotImplemented is "NotImplemented": "Requested Action is not
	// known by receiver".
	ErrorCodeNotImplemented ErrorCode = "NotImplemented"
	// ErrorCodeNotSupported is "NotSupported": "Requested Action is
	// recognized but not supported by the receiver".
	ErrorCodeNotSupported ErrorCode = "NotSupported"
	// ErrorCodeInternalError is "InternalError": "An internal error occurred
	// and the receiver was not able to process the requested Action
	// successfully".
	ErrorCodeInternalError ErrorCode = "InternalError"
	// ErrorCodeProtocolError is "ProtocolError": "Payload for Action is
	// incomplete".
	ErrorCodeProtocolError ErrorCode = "ProtocolError"
	// ErrorCodeSecurityError is "SecurityError": "During the processing of
	// Action a security issue occurred preventing receiver from completing
	// the Action successfully".
	ErrorCodeSecurityError ErrorCode = "SecurityError"
	// ErrorCodeFormationViolation is "FormationViolation": "Payload for
	// Action is syntactically incorrect or not conform the PDU structure for
	// Action".
	//
	// Errata v1.0, item 5.2: the name should have been FormatViolation. "This
	// is a known issue that will not be fixed", so the wire value stays
	// "FormationViolation".
	ErrorCodeFormationViolation ErrorCode = "FormationViolation"
	// ErrorCodePropertyConstraintViolation is "PropertyConstraintViolation":
	// "Payload is syntactically correct but at least one field contains an
	// invalid value".
	ErrorCodePropertyConstraintViolation ErrorCode = "PropertyConstraintViolation"
	// ErrorCodeOccurenceConstraintViolation is
	// "OccurenceConstraintViolation": "Payload for Action is syntactically
	// correct but at least one of the fields violates occurence constraints".
	//
	// Errata v1.0, item 5.1: "Occurence" is a typo for "Occurrence". "This is
	// a known issue that will not be fixed", so the wire value keeps the
	// spec spelling.
	//
	//nolint:misspell // The wire value of OCPP-J 1.6, Table 7.
	ErrorCodeOccurenceConstraintViolation ErrorCode = "OccurenceConstraintViolation"
	// ErrorCodeTypeConstraintViolation is "TypeConstraintViolation": "Payload
	// for Action is syntactically correct but at least one of the fields
	// violates data type constraints (e.g. “somestring”: 12)".
	ErrorCodeTypeConstraintViolation ErrorCode = "TypeConstraintViolation"
	// ErrorCodeGenericError is "GenericError": "Any other error not covered
	// by the previous ones".
	ErrorCodeGenericError ErrorCode = "GenericError"
)

// IsValid reports whether the value is one of the [ErrorCode] values in
// OCPP-J 1.6, Table 7.
func (e ErrorCode) IsValid() bool {
	switch e {
	case ErrorCodeNotImplemented,
		ErrorCodeNotSupported,
		ErrorCodeInternalError,
		ErrorCodeProtocolError,
		ErrorCodeSecurityError,
		ErrorCodeFormationViolation,
		ErrorCodePropertyConstraintViolation,
		ErrorCodeOccurenceConstraintViolation,
		ErrorCodeTypeConstraintViolation,
		ErrorCodeGenericError:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e ErrorCode) String() string {
	return string(e)
}

// ParseErrorCode returns the [ErrorCode] whose value is exactly input, as
// spelled in OCPP-J 1.6, Table 7. The match is case-sensitive and input is
// not trimmed. For example, ParseErrorCode("NotSupported") returns
// ErrorCodeNotSupported, but ParseErrorCode("notSupported") returns an error.
//
// It returns a [*ValidationError] with Field "ErrorCode" that wraps
// [ErrInvalidMessage] if input is not one of the ErrorCode values.
func ParseErrorCode(input string) (ErrorCode, error) {
	code := ErrorCode(input)
	if !code.IsValid() {
		return "", invalid(fieldErrorCode, input, errorCodeRule, section423)
	}

	return code, nil
}
