package ocpp16j

// WebSocketSubprotocol is the WebSocket subprotocol name of OCPP 1.6. A
// Charge Point "MUST" give it in the Sec-WebSocket-Protocol header when it
// opens the connection, and the Central System gives it back to accept
// OCPP 1.6:
//
//	Sec-WebSocket-Protocol: ocpp1.6
//
// The package does not open connections; the constant is for the WebSocket
// library of the application.
//
// Spec: OCPP-J 1.6, section 3.1.2, Table 1; examples in sections 3.1.3 and
// 3.2.
const WebSocketSubprotocol = "ocpp1.6"

// The configuration keys that OCPP-J 1.6 adds to the keys of OCPP 1.6
// chapter 9, "to control JSON/WebSockets behaviour". A Central System reads
// and sets them with GetConfiguration and ChangeConfiguration, as any other
// key. The package does not check their values; the rules below are for the
// application.
//
// Spec: OCPP-J 1.6, section 7, Table 8, and errata v1.0 item 3.10.
const (
	// KeyWebSocketPingInterval is "WebSocketPingInterval", an integer: the
	// number of seconds between WebSocket pings. "A value of 0 disables
	// client side websocket Ping / Pong." "Negative values are not allowed.
	// ChangeConfiguration is expected to return a REJECTED result."
	//
	// Errata v1.0 item 3.9 recommends a value smaller than
	// TransactionMessageAttempts * TransactionMessageRetryInterval, so that
	// a ping detects a half-open connection before messages are dropped.
	KeyWebSocketPingInterval = "WebSocketPingInterval"
	// KeyAuthorizationKey is "AuthorizationKey", a write-only String: the
	// "Hexadecimal representation of the password that the Charging Station
	// uses to authenticate itself if HTTP Basic authentication is used.
	// Maximum string length is 40 characters." It is write-only "so that it
	// cannot be accidentally stored in plaintext by the Central System when
	// it reads out all configuration keys".
	//
	// Section 6.2.2 sets it with ChangeConfiguration.req, as "a 40-character
	// hexadecimal representation of the 20-byte authorization key".
	//
	// Spec: errata v1.0 item 3.10, which adds it to Table 8.
	KeyAuthorizationKey = "AuthorizationKey"
)
