package ocpp16j

import (
	"errors"
	"strings"
)

// PayloadError describes one field of a Payload that breaks a rule of
// OCPP 1.6, as [DecodePayload] finds it. It names the ErrorCode of Table 7
// that describes the fault, so that the receiver of a [Call] can answer with
// a correct [CallError]:
//
//	if payloadErr, ok := errors.AsType[*ocpp16j.PayloadError](err); ok {
//		callError, _ := ocpp16j.NewCallError(
//			call.UniqueId(), payloadErr.ErrorCode, "", json.RawMessage(`{}`),
//		)
//		// Send callError.
//	}
//
// The ErrorCode is one of four values of Table 7:
//   - [ErrorCodeFormationViolation]: the Payload is not valid JSON, not a
//     JSON object, or has a field that the message does not define. Errata
//     v1.0, item 3.1: "It is not allowed to add extra fields/values to OCPP
//     messages, this could cause interoperability issues in the field."
//   - [ErrorCodeTypeConstraintViolation]: a field has the wrong JSON type,
//     for example a string where the field type is integer.
//   - [ErrorCodeOccurenceConstraintViolation]: a required field is missing,
//     or a list with cardinality 1..* is empty.
//   - [ErrorCodePropertyConstraintViolation]: a field has a value that its
//     type does not allow, for example a CiString20Type of 21 characters or
//     a status that is not in its enumeration.
//
// The package only reports the fault. Whether to send a CallError is the
// decision of the application.
//
// DecodePayload can return one error that joins several *PayloadError
// values, one for each field that breaks a rule. errors.AsType returns the
// first one.
//
// A *PayloadError wraps [ErrInvalidMessage], and also the
// *ocpp16types.ValidationError that reports the fault when ocpp16types or
// ocpp16messages found it.
//
// PayloadError is not an OCPP-J type: the spec defines no error type.
type PayloadError struct {
	// Field is the path of the field in the Payload, with the field names
	// of OCPP 1.6, for example "idTagInfo.status" or
	// "meterValue[0].sampledValue[1].unit". It is empty for a rule about the
	// whole Payload.
	Field string
	// Value is the rejected JSON value, exactly as received and with no
	// length limit. It is empty when the field is missing.
	//
	// Error does not include Value, for the reason given at
	// [ValidationError].
	Value string
	// ErrorCode is the value of Table 7 that describes the fault.
	ErrorCode ErrorCode
	// Rule is the exact spec text of the rule that the value breaks: the
	// field type, such as "CiString20Type" or "integer", for a wrong JSON
	// type; "Required" for a missing field; the rule of ocpp16types or
	// ocpp16messages for a wrong value.
	Rule string
	// Section is the specification and section that state the rule, for
	// example "OCPP 1.6 section 6.3" or "OCPP-J 1.6 errata v1.0, item 3.1".
	Section string
	// Err is [ErrInvalidMessage] when this package found the fault, or the
	// *ocpp16types.ValidationError of ocpp16types or ocpp16messages.
	Err error
}

// Error returns the error in the form
// "field: invalid OCPP-J payload (ErrorCode): rule (section)". It leaves
// out the parts that are empty. It writes the rule as
// [ValidationError.Error] does, and never includes the rejected value.
func (e *PayloadError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field)
		text.WriteString(": ")
	}

	text.WriteString("invalid OCPP-J payload (")
	text.WriteString(e.ErrorCode.String())
	text.WriteString(")")

	if rule := errorRule(e.Rule); rule != "" {
		text.WriteString(": ")
		text.WriteString(rule)
	}

	if e.Section != "" {
		text.WriteString(" (" + e.Section + ")")
	}

	return text.String()
}

// Unwrap returns [ErrInvalidMessage] and Err, so that [errors.Is] finds
// ErrInvalidMessage, and the error of ocpp16types when there is one.
func (e *PayloadError) Unwrap() []error {
	if e.Err == nil || errors.Is(e.Err, ErrInvalidMessage) {
		return []error{ErrInvalidMessage}
	}

	return []error{ErrInvalidMessage, e.Err}
}
