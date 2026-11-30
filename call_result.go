package ocpp16j

import (
	"bytes"
	"encoding/json"
)

// CallResult is a CALLRESULT message (MessageTypeId 3): the response to a
// [Call] that "can be handled correctly". Section 4.2.2: "A CallResult always
// consists of 3 elements: The standard elements MessageTypeId and UniqueId
// and a payload, containing the response to the Action in the original
// Call."
//
//	[<MessageTypeId>, "<UniqueId>", {<Payload>}]
//
// A CallResult does not carry the Action. The receiver knows it from the Call
// with the same UniqueId; matching the two is the work of the application.
//
// "Error situations that are covered by the definition of the OCPP response
// definition are not considered errors in this context. They are regular
// results and as such will be treated as a normal CallResult, even if the
// result is undesirable for the recipient." For example, an Authorize.conf
// with the status Invalid is a CallResult, not a [CallError].
//
// A CallResult is immutable: build it with [NewCallResult] or [Parse], and
// read it with its methods. The zero value is not a valid CallResult.
//
// Spec: OCPP-J 1.6, section 4.2.2, Table 5.
type CallResult struct {
	uniqueId UniqueId
	payload  json.RawMessage
}

// NewCallResult returns the [CallResult] with the given UniqueId and
// Payload. The UniqueId must be the one of the Call it answers: "This must
// be the exact same ID that is in the call request so that the recipient can
// match request and result." NewCallResult keeps a copy of payload.
//
// It returns a [*ValidationError] with Field "Payload" that wraps
// [ErrInvalidMessage] if payload is not valid JSON encoded with UTF-8
// (section 4.1.2), or is not a JSON object or null (Table 5). Table 5 calls
// the empty object {} good practice for a CallResult without a payload.
func NewCallResult(
	uniqueId UniqueId,
	payload json.RawMessage,
) (CallResult, error) {
	payloadErr := checkPayload(payload, callResultPayloadRule, section422)
	if payloadErr != nil {
		return CallResult{}, payloadErr
	}

	return CallResult{
		uniqueId: uniqueId,
		payload:  bytes.Clone(payload),
	}, nil
}

// MessageType returns [MessageTypeCallResult].
func (CallResult) MessageType() MessageType {
	return MessageTypeCallResult
}

// UniqueId returns the message ID of the CallResult, the one of the Call it
// answers (section 4.1.4).
func (c CallResult) UniqueId() UniqueId {
	return c.uniqueId
}

// Payload returns a copy of the Payload of the CallResult: "Payload is a
// JSON object containing the results of the executed Action" (Table 5).
func (c CallResult) Payload() json.RawMessage {
	return bytes.Clone(c.payload)
}

// MarshalJSON returns the CallResult as a JSON array:
//
//	[3, "<UniqueId>", {<Payload>}]
func (c CallResult) MarshalJSON() ([]byte, error) {
	return marshalArray(MessageTypeCallResult, c.uniqueId.value, c.payload)
}

func (CallResult) message() {}
