// Package ocpp16j implements OCPP-J 1.6, the JSON encoding of the Open Charge
// Point Protocol 1.6: the RPC framework of section 4 of the OCPP-J 1.6
// specification.
//
// A Charge Point and a Central System exchange three kinds of message, each
// a JSON array (section 4.2):
//
//	Call:       [2, "<UniqueId>", "<Action>", {<Payload>}]
//	CallResult: [3, "<UniqueId>", {<Payload>}]
//	CallError:  [4, "<UniqueId>", "<errorCode>", "<errorDescription>",
//	             {<errorDetails>}]
//
// [Parse] reads a message and returns a [Call], a [CallResult] or a
// [CallError]. [NewCall], [NewCallResult] and [NewCallError] build one, and
// [json.Marshal] writes it as a JSON array. The spec concepts are Go types:
// [MessageType] (Table 2), [UniqueId] (Table 3), [Action] (Table 4) and
// [ErrorCode] (Table 7).
//
// # Payloads
//
// The Payload of a Call is the request (Req) of its Action, and the
// Payload of a CallResult is the confirmation (Conf) of the Action of the
// Call it answers. The packages of github.com/evcorehq/ocpp16messages
// define these messages (OCPP 1.6, chapter 6, and the Security Whitepaper,
// chapter 5). [DecodePayload] reads a Payload as one of them, and
// [EncodePayload] writes one as a Payload:
//
//	req, err := ocpp16j.DecodePayload[bootnotification.Req](call.Payload())
//
// DecodePayload checks the Payload against the JSON form of the message:
// every required field, no extra field (errata v1.0, item 3.1), the JSON
// type of each field and the rules of ocpp16types and ocpp16messages. It
// reports each fault as a [*PayloadError] that names the ErrorCode of
// Table 7 for it. [Payload] lists the messages that the package reads and
// writes.
//
// # A Call and its response
//
// A [CallResult] or [CallError] answers the [Call] with the same [UniqueId]
// (section 4.1.4). A CallResult does not carry the Action, so the receiver
// must remember which Action each UniqueId belongs to.
//
// # The rules of a message
//
// The whole message must be valid JSON encoded with UTF-8 (section 4.1.2).
// The Payload of a Call or CallResult is a JSON object, or null when there is
// no payload; the spec calls the empty object {} good practice (Tables 4 and
// 5). The errorDetails of a CallError is always a JSON object: {} when there
// are no details (Table 6).
//
// # Errors
//
// Every rule that a message breaks is reported as a [*ValidationError] with
// the element, the exact spec text of the rule and its section. It wraps
// [ErrInvalidMessage], or [ErrUnsupportedMessageType] for a MessageTypeId
// that is not 2, 3 or 4: section 4.1.3 says to ignore such a message. A
// field of a Payload that breaks a rule is reported as a [*PayloadError],
// which also wraps ErrInvalidMessage. The package never panics, logs or
// exits.
//
// # Constants of the spec
//
// [WebSocketSubprotocol] is the WebSocket subprotocol name "ocpp1.6"
// (section 3.1.2, Table 1). [KeyWebSocketPingInterval] and
// [KeyAuthorizationKey] are the configuration keys that OCPP-J 1.6 adds
// (section 7, Table 8, errata v1.0 item 3.10). The package uses none of
// them: they are for the code of the application that opens the WebSocket
// and sets the configuration.
//
// # Scope
//
// The package checks only what OCPP-J 1.6 states about a single message. It
// does not open or manage WebSocket connections, keep track of the Calls in
// progress, apply timeouts or decide when to send a CallError: that is the
// work of the application. The rules of the OCPP 1.6 messages (chapter 6)
// and types (chapter 7) belong to github.com/evcorehq/ocpp16messages and
// github.com/evcorehq/ocpp16types; this package maps their values to and
// from JSON and reports their faults with the ErrorCode of Table 7.
package ocpp16j
