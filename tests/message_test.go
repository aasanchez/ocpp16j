package ocpp16json_test

import (
	"encoding/json"
	"testing"

	ocpp16json "github.com/aasanchez/ocpp16j"
)

// Shared test constants used across all test files in this
// package. Defined here because message_test.go is the
// foundational test file.
const (
	expectedCall         ocpp16json.MessageType = 2
	expectedCallResult   ocpp16json.MessageType = 3
	expectedCallError    ocpp16json.MessageType = 4
	testUniqueIdStr                             = "19223201"
	testUniqueId         ocpp16json.UniqueId    = testUniqueIdStr
	testAction                                  = "Authorize"
	testErrorCode        ocpp16json.ErrorCode   = "NotImplemented"
	testErrorDesc                               = "Unknown action"
	emptyPayload                                = `{}`
	errFmtIntExpGot                             = "expected %d, got %d"
	errFmtStrExpGot                             = "expected %q, got %q"
	errFmtNilGot                                = "expected nil error, got %v"
	errFmtExpErrGot                             = "expected %v, got %v"
	errFmtElementCount                          = "expected %d elements, got %d"
	errExpectedErrGotNil                        = "expected error, got nil"
	// Positions of the elements in an OCPP-J message array.
	messageTypeIdIndex = 0
	uniqueIdIndex      = 1
	errorCodeIndex     = 2
)

// --- MessageType constants ---

func Test_Call_Equals_2(t *testing.T) {
	t.Parallel()

	if ocpp16json.MessageTypeCall != expectedCall {
		t.Fatalf(
			errFmtIntExpGot,
			expectedCall,
			ocpp16json.MessageTypeCall,
		)
	}
}

func Test_CallResult_Equals_3(t *testing.T) {
	t.Parallel()

	if ocpp16json.MessageTypeCallResult != expectedCallResult {
		t.Fatalf(
			errFmtIntExpGot,
			expectedCallResult,
			ocpp16json.MessageTypeCallResult,
		)
	}
}

func Test_CallError_Equals_4(t *testing.T) {
	t.Parallel()

	if ocpp16json.MessageTypeCallError != expectedCallError {
		t.Fatalf(
			errFmtIntExpGot,
			expectedCallError,
			ocpp16json.MessageTypeCallError,
		)
	}
}

// --- DecodedMessage (Call) ---

func Test_DecodedCall_MessageType_ReturnsCall(
	t *testing.T,
) {
	t.Parallel()

	decodedCall, err := ocpp16json.NewDecodedCall[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if decodedCall.MessageType() != ocpp16json.MessageTypeCall {
		t.Fatalf(
			errFmtIntExpGot,
			ocpp16json.MessageTypeCall,
			decodedCall.MessageType(),
		)
	}
}

func Test_DecodedCall_MessageId_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	decodedCall, err := ocpp16json.NewDecodedCall[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if decodedCall.MessageId() != testUniqueIdStr {
		t.Fatalf(
			errFmtStrExpGot,
			testUniqueId,
			decodedCall.MessageId(),
		)
	}
}

func Test_DecodedCall_EmptyAction_ReturnsError(
	t *testing.T,
) {
	t.Parallel()

	_, err := ocpp16json.NewDecodedCall[any](
		testUniqueId, "", nil,
	)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- DecodedMessage (CallResult) ---

func Test_DecodedCallResult_MessageType_ReturnsCallResult(
	t *testing.T,
) {
	t.Parallel()

	decodedCallResult, err := ocpp16json.NewDecodedCallResult[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if decodedCallResult.MessageType() != ocpp16json.MessageTypeCallResult {
		t.Fatalf(
			errFmtIntExpGot,
			ocpp16json.MessageTypeCallResult,
			decodedCallResult.MessageType(),
		)
	}
}

func Test_DecodedCallResult_MessageId_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	decodedCallResult, err := ocpp16json.NewDecodedCallResult[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if decodedCallResult.MessageId() != testUniqueIdStr {
		t.Fatalf(
			errFmtStrExpGot,
			testUniqueId,
			decodedCallResult.MessageId(),
		)
	}
}

func Test_DecodedCallResult_EmptyAction_ReturnsError(
	t *testing.T,
) {
	t.Parallel()

	_, err := ocpp16json.NewDecodedCallResult[any](
		testUniqueId, "", nil,
	)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- IsCall ---

func Test_IsCall_Call_ReturnsTrue(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16json.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	if !ocpp16json.IsCall(rawCall) {
		t.Fatal("expected IsCall to return true for Call")
	}
}

func Test_IsCall_DecodedCall_ReturnsTrue(t *testing.T) {
	t.Parallel()

	decodedCall, err := ocpp16json.NewDecodedCall[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if !ocpp16json.IsCall(decodedCall) {
		t.Fatal(
			"expected IsCall to return true for DecodedMessage",
		)
	}
}

func Test_IsCall_CallResult_ReturnsFalse(t *testing.T) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	if ocpp16json.IsCall(rawCallResult) {
		t.Fatal(
			"expected IsCall false for CallResult",
		)
	}
}

// --- IsCallResult ---

func Test_IsCallResult_CallResult_ReturnsTrue(
	t *testing.T,
) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	if !ocpp16json.IsCallResult(rawCallResult) {
		t.Fatal(
			"expected IsCallResult true for CallResult",
		)
	}
}

func Test_IsCallResult_DecodedCallResult_ReturnsTrue(
	t *testing.T,
) {
	t.Parallel()

	decodedCallResult, err := ocpp16json.NewDecodedCallResult[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if !ocpp16json.IsCallResult(decodedCallResult) {
		t.Fatal(
			"expected IsCallResult true for DecodedMessage",
		)
	}
}

func Test_IsCallResult_Call_ReturnsFalse(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16json.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	if ocpp16json.IsCallResult(rawCall) {
		t.Fatal(
			"expected IsCallResult false for Call",
		)
	}
}

// --- IsCallError ---

func Test_IsCallError_CallError_ReturnsTrue(
	t *testing.T,
) {
	t.Parallel()

	rawCallError := ocpp16json.CallError{
		UniqueId:         testUniqueId,
		ErrorCode:        testErrorCode,
		ErrorDescription: testErrorDesc,
		ErrorDetails:     map[string]any{},
	}

	if !ocpp16json.IsCallError(rawCallError) {
		t.Fatal(
			"expected IsCallError true for CallError",
		)
	}
}

func Test_IsCallError_Call_ReturnsFalse(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16json.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	if ocpp16json.IsCallError(rawCall) {
		t.Fatal(
			"expected IsCallError false for Call",
		)
	}
}

// --- AsCall ---

func Test_AsCall_Call_ReturnsValue(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16json.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	result, err := ocpp16json.AsCall(rawCall)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if result.UniqueId != testUniqueId {
		t.Fatalf(
			errFmtStrExpGot,
			testUniqueId,
			result.UniqueId,
		)
	}
}

func Test_AsCall_CallResult_ReturnsError(
	t *testing.T,
) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	_, err := ocpp16json.AsCall(rawCallResult)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- AsCallResult ---

func Test_AsCallResult_CallResult_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	callResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	result, err := ocpp16json.AsCallResult(callResult)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if result.UniqueId != testUniqueId {
		t.Fatalf(
			errFmtStrExpGot,
			testUniqueId,
			result.UniqueId,
		)
	}
}

func Test_AsCallResult_Call_ReturnsError(t *testing.T) {
	t.Parallel()

	call := ocpp16json.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	_, err := ocpp16json.AsCallResult(call)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- AsCallError ---

func Test_AsCallError_CallError_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	callError := ocpp16json.CallError{
		UniqueId:         testUniqueId,
		ErrorCode:        testErrorCode,
		ErrorDescription: testErrorDesc,
		ErrorDetails:     map[string]any{},
	}

	result, err := ocpp16json.AsCallError(callError)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if result.ErrorCode != testErrorCode {
		t.Fatalf(
			errFmtStrExpGot,
			testErrorCode,
			result.ErrorCode,
		)
	}
}

func Test_AsCallError_Call_ReturnsError(t *testing.T) {
	t.Parallel()

	call := ocpp16json.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	_, err := ocpp16json.AsCallError(call)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}
