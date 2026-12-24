//go:build !functional && !integration

package ocpp16j_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// messageId is the UniqueId of the messages in the tests of this file.
const messageId = "19223201"

// identityOf returns the first *ValidationError of Parse(data), or fails the
// test if there is none.
func identityOf(t *testing.T, data string) *ocpp16j.ValidationError {
	t.Helper()

	err := parseErr(t, data)

	fault, isFault := errors.AsType[*ocpp16j.ValidationError](err)
	if !isFault {
		t.Fatalf("expected a *ValidationError, got %T", err)
	}

	return fault
}

// checkIdentity fails the test unless fault names the message messageId of
// the given type.
func checkIdentity(
	t *testing.T,
	fault *ocpp16j.ValidationError,
	messageType ocpp16j.MessageType,
) {
	t.Helper()

	if fault.MessageType != messageType {
		t.Errorf(errFmtGotWant, fault.MessageType, messageType)
	}

	if fault.UniqueId == nil || fault.UniqueId.Value() != messageId {
		t.Errorf("got UniqueId %v, want %s", fault.UniqueId, messageId)
	}
}

func TestParse_faultNamesTheMessage(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		data string
		want ocpp16j.MessageType
	}{
		"payload is not an object": {
			data: `[2,"19223201","Heartbeat",1]`,
			want: ocpp16j.MessageTypeCall,
		},
		"action is not a string": {
			data: `[2,"19223201",7,{}]`,
			want: ocpp16j.MessageTypeCall,
		},
		"call with three elements": {
			data: `[2,"19223201","Heartbeat"]`,
			want: ocpp16j.MessageTypeCall,
		},
		"result with four elements": {
			data: `[3,"19223201",{},{}]`,
			want: ocpp16j.MessageTypeCallResult,
		},
		"error with an unknown code": {
			data: `[4,"19223201","NoCode","",{}]`,
			want: ocpp16j.MessageTypeCallError,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkIdentity(t, identityOf(t, test.data), test.want)
		})
	}
}

func TestParse_everyFaultNamesTheMessage(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[2,"19223201",7,1]`)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		t.Fatalf("expected joined errors, got %v", err)
	}

	for _, cause := range joined.Unwrap() {
		fault, isFault := errors.AsType[*ocpp16j.ValidationError](cause)
		if !isFault || fault.UniqueId == nil ||
			fault.UniqueId.Value() != messageId {
			t.Errorf("no UniqueId in %#v", cause)
		}
	}
}

func TestParse_faultWithNoUniqueId(t *testing.T) {
	t.Parallel()

	for name, data := range map[string]string{
		"UniqueId is a number":   `[2,1,"Heartbeat",{}]`,
		"UniqueId is missing":    `[2]`,
		"not a JSON array":       `{}`,
		"not JSON":               `[2,"19223201"`,
		"unknown message type":   `[9,"19223201","Heartbeat",{}]`,
		"no message type at all": `["19223201"]`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fault := identityOf(t, data)
			if fault.UniqueId != nil {
				t.Errorf("got UniqueId %v, want none", fault.UniqueId)
			}
		})
	}
}
