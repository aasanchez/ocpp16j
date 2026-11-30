package ocpp16j_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16j"
)

const errPrefix = "error:"

func ExampleParse() {
	data := []byte(
		`[2, "19223201", "BootNotification",` +
			` {"chargePointVendor": "VendorX"}]`,
	)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	fmt.Println(message.MessageType())
	fmt.Println(message.MessageId())
	fmt.Println(ocpp16j.IsCall(message))

	// Output:
	// 2
	// 19223201
	// true
}

func ExampleParse_callResult() {
	data := []byte(
		`[3, "19223201",` +
			` {"status": "Accepted"}]`,
	)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	fmt.Println(message.MessageType())
	fmt.Println(ocpp16j.IsCallResult(message))

	// Output:
	// 3
	// true
}

func ExampleParse_callError() {
	data := []byte(
		`[4, "19223201", "NotImplemented",` +
			` "Unknown action", {}]`,
	)

	message, err := ocpp16j.Parse(data)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	fmt.Println(message.MessageType())
	fmt.Println(ocpp16j.IsCallError(message))

	// Output:
	// 4
	// true
}
