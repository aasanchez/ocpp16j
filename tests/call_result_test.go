package ocpp16json_test

import (
	"encoding/json"
	"errors"
	"testing"

	ocpp16json "github.com/aasanchez/ocpp16j"
)

const expectedCallResultElements = 3

// --- CallResult struct ---

func Test_CallResult_MessageType_ReturnsCallResult(
	t *testing.T,
) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	if rawCallResult.MessageType() != ocpp16json.MessageTypeCallResult {
		t.Fatalf(
			errFmtIntExpGot,
			ocpp16json.MessageTypeCallResult,
			rawCallResult.MessageType(),
		)
	}
}

func Test_CallResult_MessageId_ReturnsValue(
	t *testing.T,
) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	if rawCallResult.MessageId() != testUniqueIdStr {
		t.Fatalf(
			errFmtStrExpGot,
			testUniqueId,
			rawCallResult.MessageId(),
		)
	}
}

// --- NewCallResult ---

func Test_NewCallResult_Success(t *testing.T) {
	t.Parallel()

	payload := map[string]string{"status": "Accepted"}

	rawCallResult, err := ocpp16json.NewCallResult(
		testUniqueId, payload,
	)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	if rawCallResult.UniqueId != testUniqueId {
		t.Fatalf(
			errFmtStrExpGot,
			testUniqueId, rawCallResult.UniqueId,
		)
	}

	if rawCallResult.Payload == nil {
		t.Fatal("expected non-nil payload")
	}
}

func Test_NewCallResult_UnmarshalablePayload(
	t *testing.T,
) {
	t.Parallel()

	_, err := ocpp16json.NewCallResult(
		testUniqueId, make(chan int),
	)
	if !errors.Is(err, ocpp16json.ErrPayloadDecode) {
		t.Fatalf(
			errFmtExpErrGot,
			ocpp16json.ErrPayloadDecode, err,
		)
	}
}

// --- CallResult MarshalJSON ---

func Test_CallResult_MarshalJSON_ProducesValidArray(
	t *testing.T,
) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	data, err := json.Marshal(rawCallResult)
	if err != nil {
		t.Fatalf(errFmtNilGot, err)
	}

	var elements []json.RawMessage

	_ = json.Unmarshal(data, &elements)

	if len(elements) != expectedCallResultElements {
		t.Fatalf(
			errFmtElementCount,
			expectedCallResultElements,
			len(elements),
		)
	}
}

func Test_CallResult_MarshalJSON_CorrectMessageTypeId(
	t *testing.T,
) {
	t.Parallel()

	rawCallResult := ocpp16json.CallResult{
		UniqueId: testUniqueId,
		Payload:  json.RawMessage(emptyPayload),
	}

	data, marshalErr := json.Marshal(rawCallResult)
	if marshalErr != nil {
		t.Fatalf(errFmtNilGot, marshalErr)
	}

	var elements []json.RawMessage

	_ = json.Unmarshal(data, &elements)

	var messageTypeId uint8

	_ = json.Unmarshal(elements[messageTypeIdIndex], &messageTypeId)

	if messageTypeId != uint8(ocpp16json.MessageTypeCallResult) {
		t.Fatalf(
			errFmtIntExpGot,
			ocpp16json.MessageTypeCallResult,
			messageTypeId,
		)
	}
}
