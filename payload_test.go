//go:build !functional && !integration

package ocpp16j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/metervalues"
	types "github.com/evcorehq/ocpp16types"
)

// Payloads that the generic tests use.
const (
	// heartbeatConf is a Heartbeat.conf.
	heartbeatConf = `{"currentTime":"2013-02-01T20:53:32.486Z"}`
	// bootConf is the BootNotification.conf of the example of section
	// 4.2.2, with interval for heartbeatInterval, as in section 6.4.
	bootConf = `{"currentTime":"2013-02-01T20:53:32.486Z",` +
		`"interval":300,"status":"Accepted"}`
	// fieldInterval and fieldCurrentTime are fields of BootNotification.conf.
	fieldInterval    = "interval"
	fieldCurrentTime = "currentTime"
	// ruleRequired is the rule of a missing field.
	ruleRequired = "Required"
	// fieldStatus is the status field of a message.
	fieldStatus = "status"
	// once replaces the first match only.
	once = 1
	// tooLongIdTag is one character more than an IdToken allows.
	tooLongIdTag = 21
	// errataSection31 is the section that forbids extra fields.
	errataSection31 = "OCPP-J 1.6 errata v1.0, item 3.1"
)

// bootConfWith returns bootConf with the interval text interval.
func bootConfWith(interval string) string {
	return strings.Replace(bootConf, "300", interval, once)
}

func TestDecodePayload_nullIsEmpty(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.DecodePayload[heartbeat.Req]([]byte(jsonNull))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestDecodePayload_nullMissesRequiredFields(t *testing.T) {
	t.Parallel()

	err := decodeErr[heartbeat.Conf](t, jsonNull)
	fault := payloadFault(
		t, err, fieldCurrentTime,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
	)

	if fault.Rule != ruleRequired || fault.Section != "OCPP 1.6 section 6.30" {
		t.Fatalf("got rule %q section %q", fault.Rule, fault.Section)
	}
}

func TestDecodePayload_invalidJSON(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{`{`, ``, `{"a":"` + invalidUTF8 + `"}`} {
		fault := payloadFault(
			t, decodeErr[heartbeat.Req](t, payload), "",
			ocpp16j.ErrorCodeFormationViolation,
		)
		if fault.Section != "OCPP-J 1.6 section 4.1.2" {
			t.Fatalf(errFmtSection, fault.Section)
		}
	}
}

func TestDecodePayload_notObject(t *testing.T) {
	t.Parallel()

	for _, payload := range notObjects() {
		fault := payloadFault(
			t, decodeErr[heartbeat.Req](t, payload), "",
			ocpp16j.ErrorCodeFormationViolation,
		)
		if fault.Section != "OCPP-J 1.6 section 4.2.1" {
			t.Fatalf(errFmtSection, fault.Section)
		}

		fault = payloadFault(
			t, decodeErr[heartbeat.Conf](t, payload), "",
			ocpp16j.ErrorCodeFormationViolation,
		)
		if fault.Section != "OCPP-J 1.6 section 4.2.2" {
			t.Fatalf(errFmtSection, fault.Section)
		}
	}
}

func TestDecodePayload_extraField(t *testing.T) {
	t.Parallel()

	fault := payloadFault(
		t, decodeErr[heartbeat.Req](t, `{"vendor":"X"}`), "vendor",
		ocpp16j.ErrorCodeFormationViolation,
	)

	if fault.Section != errataSection31 || fault.Value != `"X"` {
		t.Fatalf("got section %q value %q", fault.Section, fault.Value)
	}
}

func TestDecodePayload_extraFieldInNestedObject(t *testing.T) {
	t.Parallel()

	err := decodeErr[authorize.Conf](
		t, `{"idTagInfo":{"status":"Accepted","color":"red"}}`,
	)
	checkPayloadError(
		t, err, "idTagInfo.color", ocpp16j.ErrorCodeFormationViolation,
	)
}

func TestDecodePayload_extraFieldsSorted(t *testing.T) {
	t.Parallel()

	faults := payloadErrors(t, decodeErr[heartbeat.Req](t, `{"b":1,"a":2}`))
	if len(faults) != twoErrors || faults[firstFault].Field != "a" ||
		faults[secondFault].Field != "b" {
		t.Fatalf("expected faults for a and b, got %v", faults)
	}
}

func TestDecodePayload_integerTypes(t *testing.T) {
	t.Parallel()

	for _, interval := range []string{
		`"300"`, `300.0`, `3e2`, jsonTrue, jsonNull,
	} {
		fault := payloadFault(
			t, decodeErr[bootnotification.Conf](t, bootConfWith(interval)),
			fieldInterval, ocpp16j.ErrorCodeTypeConstraintViolation,
		)
		if fault.Rule != "integer" {
			t.Fatalf(errFmtRule, fault.Rule)
		}
	}
}

func TestDecodePayload_integerRange(t *testing.T) {
	t.Parallel()

	for _, interval := range []string{
		`2147483648`,
		`-2147483649`,
		`99999999999999999999`,
		`-99999999999999999999`,
	} {
		fault := payloadFault(
			t, decodeErr[bootnotification.Conf](t, bootConfWith(interval)),
			fieldInterval, ocpp16j.ErrorCodePropertyConstraintViolation,
		)
		if fault.Value != interval {
			t.Fatalf(errFmtGotWantQ, fault.Value, interval)
		}

		if !errors.Is(fault, types.ErrInvalidValue) {
			t.Fatal("expected the ocpp16types error")
		}
	}
}

func TestDecodePayload_integerExtremes(t *testing.T) {
	t.Parallel()

	for _, interval := range []string{`2147483647`, `-2147483648`, `0`} {
		roundTrip[bootnotification.Conf](t, bootConfWith(interval))
	}
}

func TestDecodePayload_textType(t *testing.T) {
	t.Parallel()

	err := decodeErr[bootnotification.Conf](
		t, strings.Replace(bootConf, `"Accepted"`, `1`, once),
	)
	fault := payloadFault(
		t, err, fieldStatus, ocpp16j.ErrorCodeTypeConstraintViolation,
	)

	if fault.Rule != "RegistrationStatus" {
		t.Fatalf(errFmtRule, fault.Rule)
	}
}

func TestDecodePayload_enumValue(t *testing.T) {
	t.Parallel()

	err := decodeErr[bootnotification.Conf](
		t, strings.Replace(bootConf, "Accepted", "accepted", once),
	)
	fault := payloadFault(
		t, err, fieldStatus, ocpp16j.ErrorCodePropertyConstraintViolation,
	)

	if fault.Section != "OCPP 1.6 section 7.38" {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

func TestDecodePayload_objectType(t *testing.T) {
	t.Parallel()

	for _, info := range []string{`[]`, `"Accepted"`, jsonNull} {
		fault := payloadFault(
			t, decodeErr[authorize.Conf](t, `{"idTagInfo":`+info+`}`),
			"idTagInfo", ocpp16j.ErrorCodeTypeConstraintViolation,
		)
		if fault.Rule != "IdTagInfo" {
			t.Fatalf(errFmtRule, fault.Rule)
		}
	}
}

func TestDecodePayload_listType(t *testing.T) {
	t.Parallel()

	err := decodeErr[metervalues.Req](
		t, `{"connectorId":1,"meterValue":{}}`,
	)
	fault := payloadFault(
		t, err, "meterValue", ocpp16j.ErrorCodeTypeConstraintViolation,
	)

	if fault.Rule != "MeterValue" {
		t.Fatalf(errFmtRule, fault.Rule)
	}
}

func TestDecodePayload_reportsEveryField(t *testing.T) {
	t.Parallel()

	faults := payloadErrors(t, decodeErr[bootnotification.Conf](
		t, `{"interval":"300","status":"Unknown","extra":1}`,
	))

	want := []string{fieldCurrentTime, fieldInterval, fieldStatus, "extra"}
	if len(faults) != len(want) {
		t.Fatalf("expected %d faults, got %v", len(want), faults)
	}

	for index, field := range want {
		if faults[index].Field != field {
			t.Fatalf(errFmtGotWantQ, faults[index].Field, field)
		}
	}
}

func TestPayloadError_Error(t *testing.T) {
	t.Parallel()

	err := decodeErr[bootnotification.Conf](t, bootConfWith(`"300"`))

	want := "interval: invalid OCPP-J payload (TypeConstraintViolation): " +
		"integer (OCPP 1.6 section 6.4)"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestPayloadError_ErrorKeepsTypeName(t *testing.T) {
	t.Parallel()

	err := decodeErr[authorize.Conf](t, `{"idTagInfo":1}`)

	want := "idTagInfo: invalid OCPP-J payload " +
		"(TypeConstraintViolation): IdTagInfo (OCPP 1.6 section 6.2)"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestPayloadError_ErrorWithoutParts(t *testing.T) {
	t.Parallel()

	err := &ocpp16j.PayloadError{
		Field:     "",
		Value:     "",
		ErrorCode: ocpp16j.ErrorCodeFormationViolation,
		Rule:      "",
		Section:   "",
		Err:       nil,
	}

	want := "invalid OCPP-J payload (FormationViolation)"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}

	if !errors.Is(err, ocpp16j.ErrInvalidMessage) {
		t.Fatal("a *PayloadError must wrap ErrInvalidMessage")
	}
}

func TestPayloadError_wrapsTypesError(t *testing.T) {
	t.Parallel()

	err := decodeErr[authorize.Req](
		t, `{"idTag":"`+strings.Repeat("A", tooLongIdTag)+`"}`,
	)
	fault := payloadFault(
		t, err, "idTag", ocpp16j.ErrorCodePropertyConstraintViolation,
	)

	_, found := errors.AsType[*types.ValidationError](fault.Err)
	if !found {
		t.Fatalf("expected the *ocpp16types.ValidationError, got %v", err)
	}

	if fault.Section != "OCPP 1.6 section 7.15" {
		t.Fatalf(errFmtSection, fault.Section)
	}
}

func TestPayloadError_ownFaultWrapsOnlySentinel(t *testing.T) {
	t.Parallel()

	fault := payloadFault(
		t, decodeErr[heartbeat.Req](t, `{"a":1}`), "a",
		ocpp16j.ErrorCodeFormationViolation,
	)

	if len(fault.Unwrap()) != oneFault {
		t.Fatalf("expected only ErrInvalidMessage, got %v", fault.Unwrap())
	}
}

func TestEncodePayload_noFields(t *testing.T) {
	t.Parallel()

	data, err := ocpp16j.EncodePayload(heartbeat.NewReq())
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if string(data) != emptyObject {
		t.Fatalf(errFmtGotWantQ, data, emptyObject)
	}
}

func TestEncodePayload_isCallPayload(t *testing.T) {
	t.Parallel()

	conf := roundTrip[heartbeat.Conf](t, heartbeatConf)

	payload, err := ocpp16j.EncodePayload(conf)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	result, err := ocpp16j.NewCallResult(mustUniqueId(t, sampleId), payload)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	want := `[3,"19223201",` + heartbeatConf + `]`
	if got := mustMarshal(t, result); got != want {
		t.Fatalf(errFmtGotWantQ, got, want)
	}
}
