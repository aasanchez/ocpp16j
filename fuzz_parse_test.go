//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// tooLongUniqueId is one character more than Table 3 allows.
const tooLongUniqueId = maxUniqueIdLength + oneMore

// parseSeeds returns valid messages from the spec plus edge
// cases and invalid inputs for FuzzParse.
func parseSeeds() []string {
	return []string{
		`[2,"19223201","BootNotification",{}]`,
		`[2,"19223201","BootNotification",` +
			`{"chargePointVendor":"VendorX",` +
			`"chargePointModel":"Model1"}]`,
		`[2,"abc","Authorize",{"idTag":"RFID"}]`,
		`[2,"1","Heartbeat",{}]`,
		`[3,"19223201",{"status":"Accepted"}]`,
		`[3,"19223201",{}]`,
		`[3,"19223201",null]`,
		`[4,"19223201","NotImplemented","",{}]`,
		`[4,"id","GenericError","desc",{"detail":"value"}]`,
		`[4,"id","FormationViolation","bad payload",{}]`,
		`[]`,
		`{}`,
		nullSeed,
		`"string"`,
		`42`,
		`true`,
		``,
		`[9,"id","Action",{}]`,
		`[2]`,
		`[2,""]`,
		`[2,"id","",{}]`,
		`[2,"id"]`,
		`[3]`,
		`[4,"id","BadCode","",{}]`,
		`[4,"id","GenericError","",42]`,
		`[2,123,"Action",{}]`,
		`[2,"1","Heartbeat",null]`,
		`[2,"1","Heartbeat",[]]`,
		`[3,"1",[]]`,
		`[4,"1","GenericError","",null]`,
		`[4,"1","GenericError","",[]]`,
		"[2,\"1\",\"Heartbeat\",{\"a\":\"\xff\"}]",
		`[2,"` + strings.Repeat("x", tooLongUniqueId) + `","Action",{}]`,
	}
}

// FuzzParse feeds random bytes to Parse and verifies it
// never panics. Valid messages are marshaled and parsed
// again, and must give the same message.
func FuzzParse(f *testing.F) {
	for _, seed := range parseSeeds() {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		message, parseErr := ocpp16j.Parse(data)
		if parseErr != nil {
			return
		}

		wireBytes, marshalErr := json.Marshal(message)
		if marshalErr != nil {
			t.Fatalf("marshal failed: %v", marshalErr)
		}

		reparsed, reparseErr := ocpp16j.Parse(wireBytes)
		if reparseErr != nil {
			t.Fatalf(
				"round-trip parse failed: %v\noriginal: %s\n"+
					"marshaled: %s",
				reparseErr, data, wireBytes,
			)
		}

		checkSameWire(t, reparsed, wireBytes)
	})
}

// checkSameWire fails the test when marshaling the parsed
// message again does not give the same bytes.
func checkSameWire(
	t *testing.T,
	reparsed ocpp16j.Message,
	wireBytes []byte,
) {
	t.Helper()

	again, marshalErr := json.Marshal(reparsed)
	if marshalErr != nil {
		t.Fatalf("second marshal failed: %v", marshalErr)
	}

	if string(again) != string(wireBytes) {
		t.Fatalf("round-trip mismatch: %s vs %s", wireBytes, again)
	}
}
