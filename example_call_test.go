package ocpp16j_test

import (
	"encoding/json"
	"fmt"

	"github.com/aasanchez/ocpp16j"
)

func ExampleNewCall() {
	uniqueId, _ := ocpp16j.NewUniqueId("19223201")

	payload := map[string]string{
		"idTag": "RFID-001",
	}

	rawCall, err := ocpp16j.NewCall(
		uniqueId, "Authorize", payload,
	)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	wireBytes, marshalErr := json.Marshal(rawCall)
	if marshalErr != nil {
		fmt.Println(errPrefix, marshalErr)

		return
	}

	fmt.Println(string(wireBytes))

	// Output:
	// [2,"19223201","Authorize",{"idTag":"RFID-001"}]
}
