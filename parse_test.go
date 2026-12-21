//go:build !functional && !integration

package ocpp16j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// specCall is the BootNotification example of section 4.2.1, as printed.
const specCall = `[2,
  "19223201",
  "BootNotification",
  {"chargePointVendor": "VendorX", "chargePointModel": "SingleSocketCharger"}
]`

// specCallResult is the BootNotification example of section 4.2.2.
const specCallResult = `[3,
  "19223201",
  {"status":"Accepted", "currentTime":"2013-02-01T20:53:32.486Z", ` +
	`"heartbeatInterval":300}
]`

// specCallError is the example of errata v1.0, item 3.7.
const specCallError = `[4,
  "162376037",
  "NotSupported",
  "SendLocalList.req not implemented",
  {}
]`

// parseErr returns the error of Parse(data), or fails the test if there is
// none.
func parseErr(t *testing.T, data string) error {
	t.Helper()

	message, err := ocpp16j.Parse([]byte(data))
	if err == nil {
		t.Fatalf("expected an error, got %#v", message)
	}

	//nolint:wrapcheck // The tests inspect the error that Parse returns.
	return err
}

func TestParse_specCall(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(specCall))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	call, isCall := message.(ocpp16j.Call)
	if !isCall {
		t.Fatalf("got %T, want ocpp16j.Call", message)
	}

	if call.UniqueId().Value() != sampleId ||
		call.Action() != ocpp16j.ActionBootNotification {
		t.Fatalf("unexpected Call: %+v", call)
	}
}

func TestParse_specCallResult(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(specCallResult))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if _, isResult := message.(ocpp16j.CallResult); !isResult {
		t.Fatalf("got %T, want ocpp16j.CallResult", message)
	}
}

func TestParse_specCallError(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(specCallError))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	callError, isError := message.(ocpp16j.CallError)
	if !isError || callError.ErrorCode() != ocpp16j.ErrorCodeNotSupported ||
		callError.ErrorDescription() != errataDescription {
		t.Fatalf("unexpected message: %+v", message)
	}
}

func TestParse_roundTrip(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(errataWire))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if got := mustMarshal(t, message); got != errataWire {
		t.Fatalf(errFmtGotWantQ, got, errataWire)
	}
}

func TestParse_unknownAction(t *testing.T) {
	t.Parallel()

	// Table 7: an unknown Action is answered with NotImplemented, so the
	// Call must be readable.
	message, err := ocpp16j.Parse([]byte(`[2,"1","Unknown",{}]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	call, isCall := message.(ocpp16j.Call)
	if !isCall || call.Action().IsValid() {
		t.Fatal("an unknown Action must not be valid")
	}
}

func TestParse_emptyUniqueId(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(`[3,"",{}]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if message.UniqueId().Value() != "" {
		t.Fatal("want the empty UniqueId")
	}
}

func TestParse_invalidJSON(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[2,"1"`), fieldMessage, "4.1.2")
}

func TestParse_notAnArray(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `{"a":1}`), fieldMessage, "4.1")
}

func TestParse_emptyArray(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[]`), fieldMessage, "4.1")
}

func TestParse_unsupportedMessageType(t *testing.T) {
	t.Parallel()

	for _, data := range []string{
		`[5,"1",{}]`, `[0,"1",{}]`, `["2","1","Heartbeat",{}]`,
		`[2.0,"1","Heartbeat",{}]`, `[-2,"1",{}]`, `[300,"1",{}]`,
	} {
		err := parseErr(t, data)
		if !errors.Is(err, ocpp16j.ErrUnsupportedMessageType) ||
			validationError(t, err).Field != "MessageTypeId" {
			t.Errorf("%s: got %v", data, err)
		}
	}
}

func TestParse_wrongLength(t *testing.T) {
	t.Parallel()

	sections := map[string]string{
		`[2,"1","Heartbeat"]`:            section421,
		`[2,"1","Heartbeat",{},{}]`:      section421,
		`[3,"1"]`:                        "4.2.2",
		`[3,"1",{},{}]`:                  "4.2.2",
		`[4,"1","GenericError",""]`:      section423,
		`[4,"1","GenericError","",{},1]`: section423,
	}

	for data, section := range sections {
		checkFieldSection(t, parseErr(t, data), fieldMessage, section)
	}
}

func TestParse_uniqueIdNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(
		t,
		parseErr(t, `[3,19223201,{}]`),
		fieldUniqueId,
		section414,
	)
}

func TestParse_uniqueIdNull(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[3,null,{}]`), fieldUniqueId, section414)
}

func TestParse_uniqueIdTooLong(t *testing.T) {
	t.Parallel()

	data := `[3,"` + strings.Repeat("x", maxUniqueIdLength+oneMore) + `",{}]`
	checkFieldSection(t, parseErr(t, data), fieldUniqueId, section414)
}

func TestParse_actionNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[2,"1",7,{}]`), "Action", section421)
}

func TestParse_errorCodeUnknown(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[4,"1","MadeUpError","",{}]`)
	checkFieldSection(t, err, fieldErrorCode, section423)

	if validationError(t, err).Value != `"MadeUpError"` {
		t.Fatal("Value must hold the element as received")
	}
}

func TestParse_errorCodeNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(
		t,
		parseErr(t, `[4,"1",1,"",{}]`),
		fieldErrorCode,
		section423,
	)
}

func TestParse_errorDescriptionNotString(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[4,"1","GenericError",null,{}]`)
	checkFieldSection(t, err, "ErrorDescription", section423)
}

func TestParse_reportsEveryElement(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[4,1,"MadeUpError",2,{}]`)

	const threeErrors = 3

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != threeErrors {
		t.Fatalf("expected three joined errors, got %v", err)
	}
}

func TestParse_callReportsUniqueIdAndAction(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[2,1,2,{}]`)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}
}
