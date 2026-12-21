//go:build !functional && !integration

package ocpp16j_test

import (
	"testing"

	"github.com/evcorehq/ocpp16j"
)

// allErrorCodes returns the ErrorCodes of Table 7, in the order of the
// table.
func allErrorCodes() []ocpp16j.ErrorCode {
	return []ocpp16j.ErrorCode{
		ocpp16j.ErrorCodeNotImplemented,
		ocpp16j.ErrorCodeNotSupported,
		ocpp16j.ErrorCodeInternalError,
		ocpp16j.ErrorCodeProtocolError,
		ocpp16j.ErrorCodeSecurityError,
		ocpp16j.ErrorCodeFormationViolation,
		ocpp16j.ErrorCodePropertyConstraintViolation,
		ocpp16j.ErrorCodeOccurenceConstraintViolation,
		ocpp16j.ErrorCodeTypeConstraintViolation,
		ocpp16j.ErrorCodeGenericError,
	}
}

// tableSeven returns the error codes of Table 7 as printed in the spec, in
// the order of the table.
func tableSeven() []string {
	return []string{
		"NotImplemented",
		"NotSupported",
		"InternalError",
		"ProtocolError",
		"SecurityError",
		"FormationViolation",
		"PropertyConstraintViolation",
		"OccurenceConstraintViolation",
		"TypeConstraintViolation",
		"GenericError",
	}
}

// errorCodeCount is the number of rows of Table 7.
const errorCodeCount = 10

func TestErrorCode_count(t *testing.T) {
	t.Parallel()

	if len(allErrorCodes()) != errorCodeCount {
		t.Fatalf(errFmtGotWant, len(allErrorCodes()), errorCodeCount)
	}
}

func TestErrorCode_wireValues(t *testing.T) {
	t.Parallel()

	wires := tableSeven()

	for index, code := range allErrorCodes() {
		wire := wires[index]
		if code.String() != wire || !code.IsValid() {
			t.Errorf(
				"%q: String() = %q, IsValid() = %t",
				wire,
				code,
				code.IsValid(),
			)
		}
	}
}

func TestParseErrorCode_allValues(t *testing.T) {
	t.Parallel()

	wires := tableSeven()

	for index, code := range allErrorCodes() {
		wire := wires[index]

		parsed, err := ocpp16j.ParseErrorCode(wire)
		if err != nil || parsed != code {
			t.Errorf("%q: got %q, %v", wire, parsed, err)
		}
	}
}

func TestParseErrorCode_correctedSpelling(t *testing.T) {
	t.Parallel()

	// Errata v1.0, item 5.1: the typo is not fixed in OCPP 1.6.
	_, err := ocpp16j.ParseErrorCode("OccurrenceConstraintViolation")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParseErrorCode_formatViolation(t *testing.T) {
	t.Parallel()

	// Errata v1.0, item 5.2: the name is not fixed in OCPP 1.6.
	_, err := ocpp16j.ParseErrorCode("FormatViolation")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParseErrorCode_caseSensitive(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.ParseErrorCode("notsupported")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParseErrorCode_empty(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.ParseErrorCode("")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestErrorCode_IsValid_unknown(t *testing.T) {
	t.Parallel()

	if ocpp16j.ErrorCode("MadeUpError").IsValid() {
		t.Fatal(`"MadeUpError" must not be valid`)
	}
}
