package ocpp16j_test

import (
	"errors"
	"testing"

	"github.com/aasanchez/ocpp16j"
)

func Test_ErrInvalidMessage_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrInvalidMessage == nil {
		t.Fatal("ErrInvalidMessage is nil")
	}
}

func Test_ErrUnsupportedMessageType_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrUnsupportedMessageType == nil {
		t.Fatal("ErrUnsupportedMessageType is nil")
	}
}

func Test_ErrInvalidMessageID_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrInvalidMessageID == nil {
		t.Fatal("ErrInvalidMessageID is nil")
	}
}

func Test_ErrInvalidAction_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrInvalidAction == nil {
		t.Fatal("ErrInvalidAction is nil")
	}
}

func Test_ErrPayloadRequired_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrPayloadRequired == nil {
		t.Fatal("ErrPayloadRequired is nil")
	}
}

func Test_ErrPayloadDecode_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrPayloadDecode == nil {
		t.Fatal("ErrPayloadDecode is nil")
	}
}

func Test_ErrErrorCodeRequired_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrErrorCodeRequired == nil {
		t.Fatal("ErrErrorCodeRequired is nil")
	}
}

func Test_ErrErrorDescriptionAbsent_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrErrorDescriptionAbsent == nil {
		t.Fatal("ErrErrorDescriptionAbsent is nil")
	}
}

func Test_ErrErrorDetailsInvalid_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrErrorDetailsInvalid == nil {
		t.Fatal("ErrErrorDetailsInvalid is nil")
	}
}

func Test_ErrActionAlreadyRegistered_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrActionAlreadyRegistered == nil {
		t.Fatal("ErrActionAlreadyRegistered is nil")
	}
}

func Test_ErrUnknownAction_NonNil(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrUnknownAction == nil {
		t.Fatal("ErrUnknownAction is nil")
	}
}

const nextIndex = 1

func Test_SentinelErrors_AreDistinct(t *testing.T) {
	t.Parallel()

	sentinels := []error{
		ocpp16j.ErrInvalidMessage,
		ocpp16j.ErrUnsupportedMessageType,
		ocpp16j.ErrInvalidMessageID,
		ocpp16j.ErrInvalidAction,
		ocpp16j.ErrPayloadRequired,
		ocpp16j.ErrPayloadDecode,
		ocpp16j.ErrErrorCodeRequired,
		ocpp16j.ErrErrorDescriptionAbsent,
		ocpp16j.ErrErrorDetailsInvalid,
		ocpp16j.ErrActionAlreadyRegistered,
		ocpp16j.ErrUnknownAction,
	}

	for outer := range sentinels {
		for inner := outer + nextIndex; inner < len(sentinels); inner++ {
			if errors.Is(sentinels[outer], sentinels[inner]) {
				t.Errorf(
					"sentinel %d and %d are not distinct",
					outer,
					inner,
				)
			}
		}
	}
}
