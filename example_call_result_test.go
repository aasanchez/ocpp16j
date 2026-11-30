package ocpp16j_test

import (
	"encoding/json"
	"fmt"

	"github.com/aasanchez/ocpp16j"
)

func ExampleNewCallResult() {
	uniqueId, _ := ocpp16j.NewUniqueId("19223201")

	payload := map[string]string{
		"status": "Accepted",
	}

	result, err := ocpp16j.NewCallResult(
		uniqueId, payload,
	)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	wireBytes, marshalErr := json.Marshal(result)
	if marshalErr != nil {
		fmt.Println(errPrefix, marshalErr)

		return
	}

	fmt.Println(string(wireBytes))

	// Output:
	// [3,"19223201",{"status":"Accepted"}]
}
