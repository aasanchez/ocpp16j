//go:build !functional && !integration

package ocpp16j

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"

	types "github.com/evcorehq/ocpp16types"
)

func TestDecodeTarget_notPayload(t *testing.T) {
	t.Parallel()

	// The Payload constraint lets no other type reach decodeTarget.
	var number int

	err := decodeTarget(&number, json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEncodeValue_notPayload(t *testing.T) {
	t.Parallel()

	// The Payload constraint lets no other type reach encodeValue.
	const notPayload = 1

	data, err := encodeValue(notPayload)
	if data != nil || err != nil {
		t.Fatalf("got %s, %v, want nil, nil", data, err)
	}
}

func TestMarshalPayload_invalid(t *testing.T) {
	t.Parallel()

	// The JSON forms of the messages always marshal; a channel does not.
	_, err := marshalPayload(make(chan int))
	if !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("got %v, want ErrInvalidMessage", err)
	}
}

func TestCheckBuild_nil(t *testing.T) {
	t.Parallel()

	err := checkBuild("6.1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestJoinPath(t *testing.T) {
	t.Parallel()

	const (
		meterValue = "meterValue"
		status     = "status"
	)

	for _, test := range []struct{ path, field, want string }{
		{meterValue, "", meterValue},
		{"", status, status},
		{meterValue, "[0]", "meterValue[0]"},
		{"idTagInfo", status, "idTagInfo.status"},
	} {
		if got := joinPath(test.path, test.field); got != test.want {
			t.Fatalf("got %q, want %q", got, test.want)
		}
	}
}

func TestIntegerRule(t *testing.T) {
	t.Parallel()

	if strconv.IntSize == integerBits {
		t.Skip("types.NewInteger rejects no int on a 32-bit platform")
	}

	tooLarge := math.MaxInt32
	tooLarge++

	_, err := types.NewInteger(tooLarge)

	var cause *types.ValidationError
	if !errors.As(err, &cause) || cause.Rule != integerRule {
		t.Fatalf("integerRule differs from ocpp16types: %v", err)
	}
}

func TestDecimalNotation(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ number, want string }{
		{"16.5", "16.5"},
		{"1.5e1", "15"},
		{"1.25E1", "12.5"},
		{"5e-3", "0.005"},
		{"-2.5e-1", "-0.25"},
		{"3e+2", "300"},
		{"1e101", "1e101"},
		{"1e-101", "1e-101"},
		{"1ex", "1ex"},
	} {
		if got := decimalNotation(test.number); got != test.want {
			t.Fatalf("%s: got %q, want %q", test.number, got, test.want)
		}
	}
}
