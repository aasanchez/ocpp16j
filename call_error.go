package ocpp16j

import (
	"bytes"
	"encoding/json"
	"errors"
)

// CallError is a CALLERROR message (MessageTypeId 4): the response to a
// [Call] that could not be handled. Section 4.2.3: "A CallError always
// consists of 5 elements: The standard elements MessageTypeId and UniqueId,
// an errorCode string, an errorDescription string and an errorDetails
// object."
//
//	[<MessageTypeId>, "<UniqueId>", "<errorCode>", "<errorDescription>",
//	 {<errorDetails>}]
//
// Section 4.2.3 uses a CallError in two situations only: "An error occurred
// during the transport of the message", and "The call is received but the
// content of the call does not meet the requirements for a proper message."
// Errata v1.0, item 3.2, adds: "When a server needs to report a 'failure to
// process the message', the server SHALL use a Message Type: CallError
// (MessageTypeNumber = 4)." Whether and when to send a CallError is the
// decision of the application.
//
// A CallError is immutable: build it with [NewCallError] or [Parse], and
// read it with its methods. The zero value is not a valid CallError.
//
// Spec: OCPP-J 1.6, section 4.2.3, Tables 6 and 7.
type CallError struct {
	uniqueId         UniqueId
	errorCode        ErrorCode
	errorDescription string
	errorDetails     json.RawMessage
}

// NewCallError returns the [CallError] with the given UniqueId, ErrorCode,
// ErrorDescription and ErrorDetails. The UniqueId must be the one of the
// Call it answers (Table 6). NewCallError keeps a copy of errorDetails.
//
// The ErrorDescription "Should be filled in if possible, otherwise a clear
// empty string “”." The ErrorDetails "describes error details in an
// undefined way. If there are no error details you MUST fill in an empty
// object {}."
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "ErrorCode" if errorCode is not one of the values of Table 7.
//   - Field "ErrorDescription" if errorDescription is not valid UTF-8
//     (section 4.1.2).
//   - Field "ErrorDetails" if errorDetails is not valid JSON encoded with
//     UTF-8 (section 4.1.2), or is not a JSON object (Table 6). null is not
//     an object.
func NewCallError(
	uniqueId UniqueId,
	errorCode ErrorCode,
	errorDescription string,
	errorDetails json.RawMessage,
) (CallError, error) {
	var codeErr error
	if !errorCode.IsValid() {
		codeErr = invalid(
			fieldErrorCode, errorCode.String(), errorCodeRule, section423,
		)
	}

	err := errors.Join(
		codeErr,
		checkText(fieldErrorDescription, errorDescription),
		checkErrorDetails(errorDetails),
	)
	if err != nil {
		return CallError{}, err
	}

	return CallError{
		uniqueId:         uniqueId,
		errorCode:        errorCode,
		errorDescription: errorDescription,
		errorDetails:     bytes.Clone(errorDetails),
	}, nil
}

// MessageType returns [MessageTypeCallError].
func (CallError) MessageType() MessageType {
	return MessageTypeCallError
}

// UniqueId returns the message ID of the CallError, the one of the Call it
// answers (section 4.1.4).
func (c CallError) UniqueId() UniqueId {
	return c.uniqueId
}

// ErrorCode returns the errorCode of the CallError, one of the values of
// Table 7.
func (c CallError) ErrorCode() ErrorCode {
	return c.errorCode
}

// ErrorDescription returns the errorDescription of the CallError. It can be
// the empty string (Table 6).
func (c CallError) ErrorDescription() string {
	return c.errorDescription
}

// ErrorDetails returns a copy of the errorDetails of the CallError: "This
// JSON object describes error details in an undefined way" (Table 6).
func (c CallError) ErrorDetails() json.RawMessage {
	return bytes.Clone(c.errorDetails)
}

// MarshalJSON returns the CallError as a JSON array:
//
//	[4, "<UniqueId>", "<errorCode>", "<errorDescription>", {<errorDetails>}]
func (c CallError) MarshalJSON() ([]byte, error) {
	return marshalArray(
		MessageTypeCallError,
		c.uniqueId.value,
		c.errorCode,
		c.errorDescription,
		c.errorDetails,
	)
}

func (CallError) message() {}
