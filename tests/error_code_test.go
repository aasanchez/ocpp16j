package ocpp16j_test

import (
	"errors"
	"testing"

	"github.com/aasanchez/ocpp16j"
)

const (
	errFmtExpCodeReq = "expected ErrErrorCodeRequired, got %v"
	errFmtExpNilCode = "expected nil error, got %v"
	errFmtCodeExpGot = "expected %q, got %q"
	totalErrorCodes  = 10
)

func allErrorCodes() []ocpp16j.ErrorCode {
	return []ocpp16j.ErrorCode{
		ocpp16j.NotImplemented,
		ocpp16j.NotSupported,
		ocpp16j.InternalError,
		ocpp16j.ProtocolError,
		ocpp16j.SecurityError,
		ocpp16j.FormationViolation,
		ocpp16j.PropertyConstraintViolation,
		ocpp16j.OccurenceConstraintViolation,
		ocpp16j.TypeConstraintViolation,
		ocpp16j.GenericError,
	}
}

func Test_ErrorCode_AllTenConstantsExist(t *testing.T) {
	t.Parallel()

	codes := allErrorCodes()
	if len(codes) != totalErrorCodes {
		t.Fatalf(
			"expected %d error codes, got %d",
			totalErrorCodes, len(codes),
		)
	}
}

func Test_ErrorCode_AllConstantsAreDistinct(t *testing.T) {
	t.Parallel()

	seen := make(map[ocpp16j.ErrorCode]bool)

	for _, code := range allErrorCodes() {
		if seen[code] {
			t.Fatalf("duplicate error code: %q", code)
		}

		seen[code] = true
	}
}

func Test_NewErrorCode_AllValidCodesAccepted(t *testing.T) {
	t.Parallel()

	for _, expected := range allErrorCodes() {
		code, err := ocpp16j.NewErrorCode(
			expected.String(),
		)
		if err != nil {
			t.Fatalf(
				errFmtExpNilCode+" for %q", err, expected,
			)
		}

		if code != expected {
			t.Fatalf(
				errFmtCodeExpGot, expected, code,
			)
		}
	}
}

func Test_NewErrorCode_Empty(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewErrorCode("")
	if !errors.Is(err, ocpp16j.ErrErrorCodeRequired) {
		t.Fatalf(errFmtExpCodeReq, err)
	}
}

func Test_NewErrorCode_InvalidValue(t *testing.T) {
	t.Parallel()

	_, err := ocpp16j.NewErrorCode("MadeUpError")
	if !errors.Is(err, ocpp16j.ErrErrorCodeRequired) {
		t.Fatalf(errFmtExpCodeReq, err)
	}
}

func Test_ErrorCode_OccurenceSpelling(t *testing.T) {
	t.Parallel()

	code := ocpp16j.OccurenceConstraintViolation
	expected := "OccurenceConstraintViolation"

	if code.String() != expected {
		t.Fatalf(
			errFmtCodeExpGot, expected, code.String(),
		)
	}
}
