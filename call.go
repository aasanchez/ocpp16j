package ocpp16j

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Call is a CALL message (MessageTypeId 2): a request. Section 4.2.1: "A
// Call always consists of 4 elements: The standard elements MessageTypeId
// and UniqueId, a specific Action that is required on the other side and a
// payload, the arguments to the Action."
//
//	[<MessageTypeId>, "<UniqueId>", "<Action>", {<Payload>}]
//
// A Call is immutable: build it with [NewCall] or [Parse], and read it with
// its methods. The zero value is not a valid Call.
//
// Spec: OCPP-J 1.6, section 4.2.1, Table 4.
type Call struct {
	uniqueId UniqueId
	action   Action
	payload  json.RawMessage
}

// NewCall returns the [Call] with the given UniqueId, Action and Payload.
// NewCall keeps a copy of payload.
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "Action" if action is not valid UTF-8 (section 4.1.2).
//   - Field "Payload" if payload is not valid JSON encoded with UTF-8
//     (section 4.1.2), or is not a JSON object or null (Table 4).
//
// Table 4 calls the empty object {} good practice for a Call without a
// payload: "Null usually represents something undefined, which is not the
// same as empty, and also {} is shorter."
//
// NewCall accepts any Action, also one that is not one of the 28 Actions of
// OCPP 1.6: see [Action.IsValid].
func NewCall(
	uniqueId UniqueId,
	action Action,
	payload json.RawMessage,
) (Call, error) {
	err := errors.Join(
		checkText(fieldAction, string(action)),
		checkPayload(payload, callPayloadRule, section421),
	)
	if err != nil {
		return Call{}, err
	}

	return Call{
		uniqueId: uniqueId,
		action:   action,
		payload:  bytes.Clone(payload),
	}, nil
}

// MessageType returns [MessageTypeCall].
func (Call) MessageType() MessageType {
	return MessageTypeCall
}

// UniqueId returns the message ID of the Call. A CallResult or CallError
// that answers this Call carries the same UniqueId (section 4.1.4).
func (c Call) UniqueId() UniqueId {
	return c.uniqueId
}

// Action returns the Action of the Call: "the name of the remote procedure
// or action" (Table 4).
func (c Call) Action() Action {
	return c.action
}

// Payload returns a copy of the Payload of the Call: "Payload is a JSON
// object containing the arguments relevant to the Action" (Table 4).
func (c Call) Payload() json.RawMessage {
	return bytes.Clone(c.payload)
}

// MarshalJSON returns the Call as a JSON array:
//
//	[2, "<UniqueId>", "<Action>", {<Payload>}]
func (c Call) MarshalJSON() ([]byte, error) {
	return marshalArray(
		MessageTypeCall, c.uniqueId.value, c.action, c.payload,
	)
}

func (Call) message() {}
