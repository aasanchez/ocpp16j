package ocpp16j_test

import (
	"fmt"

	"github.com/aasanchez/ocpp16j"
)

func ExampleNewErrorCode() {
	code, err := ocpp16j.NewErrorCode("GenericError")
	if err != nil {
		fmt.Println(errPrefix, err)

		return
	}

	fmt.Println(code)

	// Output:
	// GenericError
}
