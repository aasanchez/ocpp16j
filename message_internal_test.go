//go:build !functional && !integration

package ocpp16j

import "testing"

func TestMessage_sealed(t *testing.T) {
	t.Parallel()

	// message has no statements: it only keeps other types from
	// implementing Message. The calls mark it as run in the coverage
	// profile, which counts it as one line.
	var (
		call   Call
		result CallResult
		fault  CallError
	)

	for _, value := range []Message{call, result, fault} {
		value.message()
	}
}
