package ocpp16j_test

import (
	"encoding/json"
	"testing"

	"github.com/aasanchez/ocpp16j"
)

// Shared test constants used across all test files in this
// package. Defined here because message_test.go is the
// foundational test file.
const (
	expectedCall         ocpp16j.MessageType = 2
	expectedCallResult   ocpp16j.MessageType = 3
	expectedCallError    ocpp16j.MessageType = 4
	testUniqueIdStr                          = "19223201"
	testUniqueId         ocpp16j.UniqueId    = testUniqueIdStr
	testAction                               = "Authorize"
	testErrorCode        ocpp16j.ErrorCode   = "NotImplemented"
	testErrorDesc                            = "Unknown action"
	emptyPayload                             = `{}`
	errFmtIntExpGot                          = "expected %d, got %d"
	errFmtStrExpGot                          = "expected %q, got %q"
	errFmtNilGot                             = "expected nil error, got %v"
	errFmtExpErrGot                          = "expected %v, got %v"
	errFmtElementCount                       = "expected %d elements, got %d"
	errExpectedErrGotNil                     = "expected error, got nil"
	// Positions of the elements in an OCPP-J message array.
	messageTypeIdIndex = 0
	uniqueIdIndex      = 1
	errorCodeIndex     = 2
)

// --- MessageType constants ---

func Test_Call_Equals_2(t *testing.T) {
	t.Parallel()

	if ocpp16j.MessageTypeCall != expectedCall {
		t.Fatalf(
			errFmtIntExpGot,
			expectedCall,
			ocpp16j.MessageTypeCall,
		)
	}
}

func Test_CallResult_Equals_3(t *testing.T) {
	t.Parallel()

	if ocpp16j.MessageTypeCallResult != expectedCallResult {
		t.Fatalf(
			errFmtIntExpGot,
			expectedCallResult,
			ocpp16j.MessageTypeCallResult,
		)
	}
}

func Test_CallError_Equals_4(t *testing.T) {
	t.Parallel()

	if ocpp16j.MessageTypeCallError != expectedCallError {
		t.Fatalf(
			errFmtIntExpGot,
			expectedCallError,
			ocpp16j.MessageTypeCallError,
		)
	}
}

// --- DecodedMessage (Call) ---

func Test_DecodedCall_MessageType_ReturnsCall(
	t *testing.T,
) {
	t.Parallel()

	decodedCall, err := ocpp16j.NewDecodedCall[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if decodedCall.MessageType() != ocpp16j.MessageTypeCall {
		t.Fatalf(
			errFmtIntExpGot,
			ocpp16j.MessageTypeCall,
			decodedCall.MessageType(),
		)
	}
}

func Test_DecodedCall_MessageId_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	decodedCall, err := ocpp16j.NewDecodedCall[any](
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

	_, err := ocpp16j.NewDecodedCall[any](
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

	decodedCallResult, err := ocpp16j.NewDecodedCallResult[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if decodedCallResult.MessageType() != ocpp16j.MessageTypeCallResult {
		t.Fatalf(
			errFmtIntExpGot,
			ocpp16j.MessageTypeCallResult,
			decodedCallResult.MessageType(),
		)
	}
}

func Test_DecodedCallResult_MessageId_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	decodedCallResult, err := ocpp16j.NewDecodedCallResult[any](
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

	_, err := ocpp16j.NewDecodedCallResult[any](
		testUniqueId, "", nil,
	)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- IsCall ---

func Test_IsCall_Call_ReturnsTrue(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16j.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	if !ocpp16j.IsCall(rawCall) {
		t.Fatal("expected IsCall to return true for Call")
	}
}

func Test_IsCall_DecodedCall_ReturnsTrue(t *testing.T) {
	t.Parallel()

	decodedCall, err := ocpp16j.NewDecodedCall[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if !ocpp16j.IsCall(decodedCall) {
		t.Fatal(
			"expected IsCall to return true for DecodedMessage",
		)
	}
}

func Test_IsCall_CallResult_ReturnsFalse(t *testing.T) {
	t.Parallel()

	rawCallResult := ocpp16j.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	if ocpp16j.IsCall(rawCallResult) {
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

	rawCallResult := ocpp16j.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	if !ocpp16j.IsCallResult(rawCallResult) {
		t.Fatal(
			"expected IsCallResult true for CallResult",
		)
	}
}

func Test_IsCallResult_DecodedCallResult_ReturnsTrue(
	t *testing.T,
) {
	t.Parallel()

	decodedCallResult, err := ocpp16j.NewDecodedCallResult[any](
		testUniqueId, testAction, nil,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if !ocpp16j.IsCallResult(decodedCallResult) {
		t.Fatal(
			"expected IsCallResult true for DecodedMessage",
		)
	}
}

func Test_IsCallResult_Call_ReturnsFalse(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16j.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	if ocpp16j.IsCallResult(rawCall) {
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

	rawCallError := ocpp16j.CallError{
		UniqueId:         testUniqueId,
		ErrorCode:        testErrorCode,
		ErrorDescription: testErrorDesc,
		ErrorDetails:     map[string]any{},
	}

	if !ocpp16j.IsCallError(rawCallError) {
		t.Fatal(
			"expected IsCallError true for CallError",
		)
	}
}

func Test_IsCallError_Call_ReturnsFalse(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16j.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	if ocpp16j.IsCallError(rawCall) {
		t.Fatal(
			"expected IsCallError false for Call",
		)
	}
}

// --- AsCall ---

func Test_AsCall_Call_ReturnsValue(t *testing.T) {
	t.Parallel()

	rawCall := ocpp16j.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	result, err := ocpp16j.AsCall(rawCall)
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

	rawCallResult := ocpp16j.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	_, err := ocpp16j.AsCall(rawCallResult)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- AsCallResult ---

func Test_AsCallResult_CallResult_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	callResult := ocpp16j.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	result, err := ocpp16j.AsCallResult(callResult)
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

	call := ocpp16j.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	_, err := ocpp16j.AsCallResult(call)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}

// --- AsCallError ---

func Test_AsCallError_CallError_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	callError := ocpp16j.CallError{
		UniqueId:         testUniqueId,
		ErrorCode:        testErrorCode,
		ErrorDescription: testErrorDesc,
		ErrorDetails:     map[string]any{},
	}

	result, err := ocpp16j.AsCallError(callError)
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

	call := ocpp16j.Call{
		UniqueId: testUniqueId,
		Action:   testAction,
		Payload:  json.RawMessage(emptyPayload),
	}

	_, err := ocpp16j.AsCallError(call)
	if err == nil {
		t.Fatal(errExpectedErrGotNil)
	}
}
