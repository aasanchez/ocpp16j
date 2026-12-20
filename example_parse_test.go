//go:build !functional && !integration

package ocpp16j_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16j"
)

// Parse reads the BootNotification example of OCPP-J 1.6, section 4.2.1. A
// type switch finds the kind of message.
func ExampleParse() {
	data := []byte(`[2, "19223201", "BootNotification",` +
		` {"chargePointVendor": "VendorX",` +
		` "chargePointModel": "SingleSocketCharger"}]`)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch message := message.(type) {
	case ocpp16j.Call:
		fmt.Println("Call", message.UniqueId(), message.Action())
		fmt.Println(string(message.Payload()))
	case ocpp16j.CallResult:
		fmt.Println("CallResult", message.UniqueId())
	case ocpp16j.CallError:
		fmt.Println("CallError", message.UniqueId(), message.ErrorCode())
	default:
		fmt.Println("no other message type exists")
	}

	// Output:
	// Call 19223201 BootNotification
	// {"chargePointVendor": "VendorX", "chargePointModel": "SingleSocketCharger"}
}

// A CallResult does not carry the Action: the receiver finds it from the Call
// with the same UniqueId.
func ExampleParse_callResult() {
	data := []byte(`[3, "19223201", {"status":"Accepted",
		"currentTime":"2013-02-01T20:53:32.486Z", "heartbeatInterval":300}]`)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(message.MessageType(), message.UniqueId())

	// Output:
	// CALLRESULT 19223201
}

// The CallError example of OCPP-J errata v1.0, item 3.7.
func ExampleParse_callError() {
	data := []byte(`[4, "162376037", "NotSupported",
		"SendLocalList.req not implemented", {}]`)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	callError, isCallError := message.(ocpp16j.CallError)
	if !isCallError {
		return
	}

	fmt.Println(callError.ErrorCode())
	fmt.Println(callError.ErrorDescription())
	fmt.Println(string(callError.ErrorDetails()))

	// Output:
	// NotSupported
	// SendLocalList.req not implemented
	// {}
}

// Section 4.1.3: "When a server receives a message with a Message Type
// Number not in this list, it SHALL ignore the message payload." Parse
// reports it with ErrUnsupportedMessageType, so the application can ignore
// the message.
func ExampleParse_unsupportedMessageType() {
	_, err := ocpp16j.Parse([]byte(`[5, "19223201", {}]`))

	fmt.Println(errors.Is(err, ocpp16j.ErrUnsupportedMessageType))
	fmt.Println(err)

	// Output:
	// true
	// MessageTypeId: unsupported OCPP-J message type (1 byte): when a server receives a message with a Message Type Number not in this list, it SHALL ignore the message payload (OCPP-J 1.6 section 4.1.3)
}

// Table 7 answers an unknown Action with NotImplemented. Parse keeps the
// Action, and Action.IsValid tells whether it is one of the 28 Actions of
// OCPP 1.6.
func ExampleParse_unknownAction() {
	message, err := ocpp16j.Parse([]byte(`[2, "42", "Unknown", {}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp16j.Call)
	if !isCall {
		return
	}

	fmt.Println(call.Action(), call.Action().IsValid())

	// Output:
	// Unknown false
}

// Every element that breaks a rule is reported as a *ValidationError, with
// the element, the spec text of the rule and its section.
func ExampleValidationError() {
	_, err := ocpp16j.Parse([]byte(`[4, "1", "FormatViolation", "", {}]`))

	validationErr, found := errors.AsType[*ocpp16j.ValidationError](err)
	if !found {
		return
	}

	fmt.Println(validationErr.Field)
	fmt.Println(validationErr.Rule)
	fmt.Println(validationErr.Section)

	// Output:
	// ErrorCode
	// This field must contain a string from the ErrorCode table below.
	// 4.2.3
}
