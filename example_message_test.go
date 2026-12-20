//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp16j"
)

// NewCall builds the Heartbeat request of a Charge Point. Heartbeat.req has
// no fields, so its Payload is the empty object, which OCPP-J 1.6 Table 4
// calls good practice.
func ExampleNewCall() {
	uniqueId, err := ocpp16j.NewUniqueId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := ocpp16j.NewCall(
		uniqueId, ocpp16j.ActionHeartbeat, json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(call)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [2,"19223201","Heartbeat",{}]
}

// NewCallResult answers the Call with the same UniqueId.
func ExampleNewCallResult() {
	uniqueId, err := ocpp16j.NewUniqueId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	callResult, err := ocpp16j.NewCallResult(
		uniqueId, json.RawMessage(`{"currentTime":"2013-02-01T20:53:32.486Z"}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callResult)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [3,"19223201",{"currentTime":"2013-02-01T20:53:32.486Z"}]
}

// NewCallError builds the CallError example of OCPP-J errata v1.0, item
// 3.7. With no error details, ErrorDetails MUST be the empty object.
func ExampleNewCallError() {
	uniqueId, err := ocpp16j.NewUniqueId("162376037")
	if err != nil {
		fmt.Println(err)

		return
	}

	callError, err := ocpp16j.NewCallError(
		uniqueId,
		ocpp16j.ErrorCodeNotSupported,
		"SendLocalList.req not implemented",
		json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callError)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [4,"162376037","NotSupported","SendLocalList.req not implemented",{}]
}

// A message ID has at most 36 characters, "to allow for GUIDs" (OCPP-J 1.6,
// Table 3).
func ExampleNewUniqueId() {
	uniqueId, err := ocpp16j.NewUniqueId("550e8400-e29b-41d4-a716-446655440000")
	fmt.Println(uniqueId, err)

	_, err = ocpp16j.NewUniqueId("550e8400-e29b-41d4-a716-446655440000-1")
	fmt.Println(err)

	// Output:
	// 550e8400-e29b-41d4-a716-446655440000 <nil>
	// UniqueId: invalid OCPP-J message (38 bytes): maximum of 36 characters, to allow for GUIDs (OCPP-J 1.6 section 4.1.4)
}

// ParseErrorCode accepts only the values of Table 7, with the spec spelling.
// Errata v1.0, item 5.1, keeps the typo of the spec on the wire.
func ExampleParseErrorCode() {
	code, err := ocpp16j.ParseErrorCode("OccurenceConstraintViolation")
	fmt.Println(code, err)

	_, err = ocpp16j.ParseErrorCode("OccurrenceConstraintViolation")
	fmt.Println(err != nil)

	// Output:
	// OccurenceConstraintViolation <nil>
	// true
}
