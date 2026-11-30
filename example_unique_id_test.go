package ocpp16j_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16j"
)

func ExampleNewUniqueId() {
	uniqueId, err := ocpp16j.NewUniqueId(
		"550e8400-e29b-41d4-a716-446655440000",
	)
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	fmt.Println(uniqueId)

	// Output:
	// 550e8400-e29b-41d4-a716-446655440000
}
