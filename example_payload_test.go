//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/heartbeat"
	types "github.com/evcorehq/ocpp16types"
)

// A Central System reads the BootNotification of section 4.2.1: Parse
// reads the message, and DecodePayload reads its Payload as the Req of the
// Action.
func ExampleDecodePayload() {
	data := []byte(`[2, "19223201", "BootNotification", ` +
		`{"chargePointVendor": "VendorX", ` +
		`"chargePointModel": "SingleSocketCharger"}]`)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp16j.Call)
	if !isCall || call.Action() != ocpp16j.ActionBootNotification {
		return
	}

	req, err := ocpp16j.DecodePayload[bootnotification.Req](call.Payload())
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(req.ChargePointVendor(), req.ChargePointModel())
	// Output: VendorX SingleSocketCharger
}

// A Charge Point answers a Heartbeat: it builds the Heartbeat.conf with
// ocpp16messages, encodes it, and puts it in the CallResult of the Call.
func ExampleEncodePayload() {
	currentTime, err := types.NewDateTime("2013-02-01T20:53:32.486Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	conf := heartbeat.NewConf(heartbeat.ConfFields{CurrentTime: currentTime})

	payload, err := ocpp16j.EncodePayload(conf)
	if err != nil {
		fmt.Println(err)

		return
	}

	uniqueId, err := ocpp16j.NewUniqueId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	result, err := ocpp16j.NewCallResult(uniqueId, payload)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(result)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))
	// Output: [3,"19223201",{"currentTime":"2013-02-01T20:53:32.486Z"}]
}

// The Payload of this BootNotification.conf writes the interval as text.
// DecodePayload reports the field and the ErrorCode of Table 7, and the
// receiver uses the ErrorCode in its answer.
func ExamplePayloadError() {
	payload := json.RawMessage(`{"currentTime": "2013-02-01T20:53:32.486Z", ` +
		`"interval": "300", "status": "Accepted"}`)

	_, err := ocpp16j.DecodePayload[bootnotification.Conf](payload)

	payloadErr, found := errors.AsType[*ocpp16j.PayloadError](err)
	if !found {
		return
	}

	fmt.Println(payloadErr.Field)
	fmt.Println(payloadErr.ErrorCode)
	fmt.Println(payloadErr.Rule)
	fmt.Println(err)
	// Output:
	// interval
	// TypeConstraintViolation
	// integer
	// interval: invalid OCPP-J payload (TypeConstraintViolation): integer (OCPP 1.6 section 6.4)
}
