package ocpp16j

import "fmt"

// Compile-time interface verification.
var (
	_ Message = (*Call)(nil)
	_ Message = (*CallResult)(nil)
	_ Message = (*CallError)(nil)
)

// Names of the elements of a message, as section 4.2 writes them. They are
// the Field of a [ValidationError].
const (
	fieldMessage          = "message"
	fieldMessageTypeId    = "MessageTypeId"
	fieldUniqueId         = "UniqueId"
	fieldAction           = "Action"
	fieldPayload          = "Payload"
	fieldErrorCode        = "ErrorCode"
	fieldErrorDescription = "ErrorDescription"
	fieldErrorDetails     = "ErrorDetails"
)

// Sections of OCPP-J 1.6 that state the rules this package checks.
const (
	section41  = "4.1"
	section412 = "4.1.2"
	section413 = "4.1.3"
	section414 = "4.1.4"
	section421 = "4.2.1"
	section422 = "4.2.2"
	section423 = "4.2.3"
)

// MessageType is the message type of a message: the MessageTypeNumber of
// Table 2, which the message structures of section 4.2 call MessageTypeId.
// "To identify the type of message one of the following Message Type
// Numbers MUST be used."
//
// Spec: OCPP-J 1.6, section 4.1.3, Table 2.
type MessageType uint8

// [MessageType] values, as defined in OCPP-J 1.6, section 4.1.3, Table 2.
// Errata v1.0, item 3.5, replaces the Direction column of Table 2 with a
// Description column, because the Central System is always the WebSocket
// server.
const (
	// MessageTypeCall is 2, CALL: "Request message".
	MessageTypeCall MessageType = 2
	// MessageTypeCallResult is 3, CALLRESULT: "Response message".
	MessageTypeCallResult MessageType = 3
	// MessageTypeCallError is 4, CALLERROR: "Error response to a request
	// message".
	MessageTypeCallError MessageType = 4
)

// IsValid reports whether the value is one of the Message Type Numbers of
// OCPP-J 1.6, Table 2.
func (m MessageType) IsValid() bool {
	switch m {
	case MessageTypeCall, MessageTypeCallResult, MessageTypeCallError:
		return true
	default:
		return false
	}
}

// String returns the MessageType as the spec names it: "CALL", "CALLRESULT"
// or "CALLERROR", or the number for any other value.
func (m MessageType) String() string {
	switch m {
	case MessageTypeCall:
		return "CALL"
	case MessageTypeCallResult:
		return "CALLRESULT"
	case MessageTypeCallError:
		return "CALLERROR"
	default:
		return fmt.Sprintf("MessageType(%d)", uint8(m))
	}
}

// Message is one OCPP-J message: a [Call], a [CallResult] or a [CallError].
// [Parse] returns a Message; use a type switch to get the concrete type:
//
//	switch message := message.(type) {
//	case ocpp16j.Call:
//		// a request: message.Action(), message.Payload()
//	case ocpp16j.CallResult:
//		// a response to the Call with the same UniqueId
//	case ocpp16j.CallError:
//		// an error response to the Call with the same UniqueId
//	}
//
// Only the three types of this package implement Message.
//
// Spec: OCPP-J 1.6, section 4.2.
type Message interface {
	// MessageType returns the MessageTypeId of the message.
	MessageType() MessageType
	// UniqueId returns the message ID of the message.
	UniqueId() UniqueId
	// MarshalJSON returns the message as a JSON array, as section 4.2
	// shows it.
	MarshalJSON() ([]byte, error)

	// message keeps other types from implementing Message.
	message()
}
