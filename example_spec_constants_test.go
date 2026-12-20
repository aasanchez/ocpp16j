//go:build !functional && !integration

package ocpp16j_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16j"
)

// WebSocketSubprotocol is the value of the Sec-WebSocket-Protocol header
// that a Charge Point sends to ask for OCPP 1.6 (OCPP-J 1.6, section 3.1.3).
func ExampleWebSocketSubprotocol() {
	fmt.Println("Sec-WebSocket-Protocol: " + ocpp16j.WebSocketSubprotocol)

	// Output:
	// Sec-WebSocket-Protocol: ocpp1.6
}

// The keys of OCPP-J 1.6 Table 8 are configuration keys like the keys of
// OCPP 1.6 chapter 9: a Central System sets them with
// ChangeConfiguration.req.
func ExampleKeyWebSocketPingInterval() {
	fmt.Printf(`{"key":%q,"value":"60"}`+"\n", ocpp16j.KeyWebSocketPingInterval)

	// Output:
	// {"key":"WebSocketPingInterval","value":"60"}
}
