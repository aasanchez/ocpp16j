//go:build !functional && !integration

package ocpp16j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// Values for the rules of section 4.1.2 and Tables 4, 5 and 6.
const (
	// invalidUTF8 is a byte that is never valid in UTF-8.
	invalidUTF8 = "\xff"
	// jsonTrue is the JSON literal true.
	jsonTrue = "true"
	// jsonNull is the JSON literal null.
	jsonNull = "null"
	// spacedObject is an empty object with insignificant whitespace.
	spacedObject = " { } "
	// fieldAction, fieldPayload, fieldErrorDescription and
	// fieldErrorDetails are Fields of a *ValidationError.
	fieldAction           = "Action"
	fieldPayload          = "Payload"
	fieldErrorDescription = "ErrorDescription"
	fieldErrorDetails     = "ErrorDetails"
	// section412 is the section of the UTF-8 rule.
	section412 = "4.1.2"
	// section422 is the section of the CallResult.
	section422 = "4.2.2"
	// arrayEnd closes a message.
	arrayEnd = "]"
	// threeErrors is the number of errors of a call with three wrong
	// arguments.
	threeErrors = 3
)

// notObjects returns JSON values that are neither an object nor null.
func notObjects() []string {
	return []string{`[]`, `"text"`, `1`, jsonTrue, `false`}
}

func TestParse_invalidUTF8(t *testing.T) {
	t.Parallel()

	for _, data := range []string{
		`[2,"1","Heartbeat",{"a":"` + invalidUTF8 + `"}]`,
		`[3,"` + invalidUTF8 + `",{}]`,
		`[4,"1","GenericError","` + invalidUTF8 + `",{}]`,
	} {
		checkFieldSection(t, parseErr(t, data), fieldMessage, section412)
	}
}

func TestParse_callPayloadNull(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(`[2,"1","Heartbeat",null]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	call, isCall := message.(ocpp16j.Call)
	if !isCall || string(call.Payload()) != jsonNull {
		t.Fatalf("got %#v, want a Call with a null Payload", message)
	}
}

func TestParse_callResultPayloadNull(t *testing.T) {
	t.Parallel()

	message, err := ocpp16j.Parse([]byte(`[3,"1",null]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	result, isResult := message.(ocpp16j.CallResult)
	if !isResult || string(result.Payload()) != jsonNull {
		t.Fatalf("got %#v, want a CallResult with a null Payload", message)
	}
}

func TestParse_callPayloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		err := parseErr(t, `[2,"1","Heartbeat",`+payload+arrayEnd)
		checkFieldSection(t, err, fieldPayload, section421)
	}
}

func TestParse_callResultPayloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		err := parseErr(t, `[3,"1",`+payload+arrayEnd)
		checkFieldSection(t, err, fieldPayload, section422)
	}
}

func TestParse_errorDetailsNotObject(t *testing.T) {
	t.Parallel()

	for _, details := range append(notObjects(), jsonNull) {
		err := parseErr(t, `[4,"1","GenericError","",`+details+arrayEnd)
		checkFieldSection(t, err, fieldErrorDetails, section423)
	}
}

func TestParse_callResultReportsUniqueIdAndPayload(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[3,1,[]]`)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}
}

func TestNewUniqueId_invalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewUniqueId(invalidUTF8)
	checkFieldSection(t, err, fieldUniqueId, section412)
}

func TestNewCall_actionInvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCall(
		mustUniqueId(t, sampleId),
		ocpp16j.Action(invalidUTF8),
		json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldAction, section412)
}

func TestNewCall_payloadInvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCall(
		mustUniqueId(t, sampleId),
		ocpp16j.ActionDataTransfer,
		json.RawMessage(`{"data":"`+invalidUTF8+`"}`),
	)
	checkFieldSection(t, err, fieldPayload, section412)
}

func TestNewCall_payloadNullOrSpaced(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{jsonNull, spacedObject} {
		_, err := ocpp16j.NewCall(
			mustUniqueId(t, sampleId),
			ocpp16j.ActionHeartbeat,
			json.RawMessage(payload),
		)
		if err != nil {
			t.Fatalf(errFmtUnexpected, err)
		}
	}
}

func TestNewCall_payloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		_, err := ocpp16j.NewCall(
			mustUniqueId(t, sampleId),
			ocpp16j.ActionHeartbeat,
			json.RawMessage(payload),
		)
		checkFieldSection(t, err, fieldPayload, section421)
	}
}

func TestNewCallResult_payloadNull(t *testing.T) {
	t.Parallel()

	result, err := ocpp16j.NewCallResult(
		mustUniqueId(t, sampleId), json.RawMessage(jsonNull),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if string(result.Payload()) != jsonNull {
		t.Fatalf(errFmtGotWantQ, result.Payload(), jsonNull)
	}
}

func TestNewCallResult_payloadNotObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		_, err := ocpp16j.NewCallResult(
			mustUniqueId(t, sampleId), json.RawMessage(payload),
		)
		checkFieldSection(t, err, fieldPayload, section422)
	}
}

func TestNewCallError_descriptionInvalidUTF8(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId), ocpp16j.ErrorCodeGenericError,
		invalidUTF8, json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorDescription, section412)
}

func TestNewCallError_detailsNotObject(t *testing.T) {
	t.Parallel()

	for _, details := range append(notObjects(), jsonNull) {
		_, err := ocpp16j.NewCallError(
			mustUniqueId(t, errataId), ocpp16j.ErrorCodeGenericError, "",
			json.RawMessage(details),
		)
		checkFieldSection(t, err, fieldErrorDetails, section423)
	}
}

func TestNewCallError_detailsSpaced(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId), ocpp16j.ErrorCodeGenericError, "",
		json.RawMessage(spacedObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewCallError_reportsThreeErrors(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewCallError(
		mustUniqueId(t, errataId), "MadeUpError", invalidUTF8,
		json.RawMessage(jsonNull),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != threeErrors {
		t.Fatalf("expected three joined errors, got %v", err)
	}
}
