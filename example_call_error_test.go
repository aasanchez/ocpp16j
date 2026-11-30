package ocpp16j_test

import (
	"encoding/json"
	"fmt"

	"github.com/aasanchez/ocpp16j"
)

func ExampleNewCallError() {
	uniqueId, _ := ocpp16j.NewUniqueId("19223201")

	rawCallError, err := ocpp16j.NewCallError(
		uniqueId,
		ocpp16j.NotImplemented,
		"Unknown action",
		map[string]any{},
	)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	wireBytes, marshalErr := json.Marshal(rawCallError)
	if marshalErr != nil {
		fmt.Println(errPrefix, marshalErr)

		return
	}

	fmt.Println(string(wireBytes))

	// Output:
	// [4,"19223201","NotImplemented","Unknown action",{}]
}
