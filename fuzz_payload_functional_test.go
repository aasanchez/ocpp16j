//go:build !unit && !integration

package ocpp16j_test

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

const (
	// payloadNullSeed is the JSON literal null, used as a seed payload.
	payloadNullSeed = "null"
	// emptyObjectSeed is a Payload with no fields.
	emptyObjectSeed = "{}"
)

// payloadSeeds holds, for each of the 78 messages, valid payloads built
// from its official OCPP-J 1.6 JSON schema: one with every field and one
// with the required fields only. The key is the name of the schema.
//
//go:embed testdata/seeds/payloads.json
var payloadSeeds []byte

// payloadChecker decodes data as one message and checks the result.
type payloadChecker func(t *testing.T, data []byte)

// payloadEntry is a message name and its checker.
type payloadEntry struct {
	name  string
	check payloadChecker
}

// FuzzDecodePayload feeds random bytes to DecodePayload of each of the 78
// messages and verifies:
//   - it never panics;
//   - every error wraps [ocpp16j.ErrInvalidMessage] and holds a
//     [*ocpp16j.PayloadError] with an ErrorCode of Table 7;
//   - a payload that decodes also encodes, the encoded payload decodes
//     again, and encoding it again gives the same bytes.
//
// The first fuzz argument chooses the message.
func FuzzDecodePayload(f *testing.F) {
	entries := payloadEntries()

	var seeds map[string][]json.RawMessage

	err := json.Unmarshal(payloadSeeds, &seeds)
	if err != nil {
		f.Fatal(err)
	}

	for index, entry := range entries {
		if seeds[entry.name] == nil {
			f.Fatalf("no seed for %s", entry.name)
		}

		for _, seed := range seeds[entry.name] {
			f.Add(uint8(index), []byte(seed))
		}

		f.Add(uint8(index), []byte(emptyObjectSeed))
		f.Add(uint8(index), []byte(payloadNullSeed))
	}

	f.Fuzz(func(t *testing.T, index uint8, data []byte) {
		entries[int(index)%len(entries)].check(t, data)
	})
}

// checkerFor returns the payloadChecker of the message P.
func checkerFor[P ocpp16j.Payload]() payloadChecker {
	return func(t *testing.T, data []byte) {
		t.Helper()

		message, err := ocpp16j.DecodePayload[P](data)
		if err != nil {
			checkPayloadFault(t, data, err)

			return
		}

		encoded := encodePayload(t, data, message)

		again, err := ocpp16j.DecodePayload[P](encoded)
		if err != nil {
			t.Fatalf("%s encoded as %s, which does not decode: %v",
				data, encoded, err)
		}

		encodedAgain := encodePayload(t, encoded, again)
		if !bytes.Equal(encoded, encodedAgain) {
			t.Fatalf("%s encoded as %s, then as %s",
				data, encoded, encodedAgain)
		}
	}
}

// encodePayload encodes a message decoded from data, and fails t when
// EncodePayload returns an error.
func encodePayload[P ocpp16j.Payload](
	t *testing.T,
	data []byte,
	message P,
) json.RawMessage {
	t.Helper()

	encoded, err := ocpp16j.EncodePayload(message)
	if err != nil {
		t.Fatalf("%s decodes but does not encode: %v", data, err)
	}

	return encoded
}

// checkPayloadFault fails t when err does not wrap ErrInvalidMessage or
// holds no PayloadError with an ErrorCode of Table 7.
func checkPayloadFault(t *testing.T, data []byte, err error) {
	t.Helper()

	if !errors.Is(err, ocpp16j.ErrInvalidMessage) {
		t.Fatalf("%s: error does not wrap ErrInvalidMessage: %v", data, err)
	}

	var fault *ocpp16j.PayloadError
	if !errors.As(err, &fault) {
		t.Fatalf("%s: error holds no PayloadError: %v", data, err)
	}

	if !fault.ErrorCode.IsValid() {
		t.Fatalf("%s: ErrorCode %q is not in Table 7", data, fault.ErrorCode)
	}
}

// payloadEntries returns the checkers of the 78 messages, sorted by name.
// The name of a request is the name of its Action; the name of a
// confirmation adds the suffix Response.
func payloadEntries() []payloadEntry {
	var entries []payloadEntry

	add := func(action string, req, conf messageFuncs) {
		entries = append(entries,
			payloadEntry{name: action, check: req.check},
			payloadEntry{name: action + responseSuffix, check: conf.check},
		)
	}

	addChargePointMessages(add)
	addCentralSystemMessages(add)
	addSecurityMessages(add)

	slices.SortFunc(entries, func(first, second payloadEntry) int {
		return strings.Compare(first.name, second.name)
	})

	return entries
}
