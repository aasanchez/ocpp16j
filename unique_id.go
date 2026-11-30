package ocpp16j

import (
	"fmt"
	"unicode/utf8"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*UniqueId)(nil)

const (
	// maxUniqueIdLength is the maximum length of a message ID, in
	// characters (Table 3).
	maxUniqueIdLength = 36
	// uniqueIdRule is the restriction of Table 3.
	uniqueIdRule = "Maximum of 36 characters, to allow for GUIDs."
)

// UniqueId is the message ID of a message: "The message ID serves to
// identify a request." Table 3 calls it messageId; the message structures of
// section 4.2 call it UniqueId.
//
// Table 3 gives its datatype, string, and one restriction: "Maximum of 36
// characters, to allow for GUIDs." The spec states no minimum, so the empty
// string is a valid UniqueId, and so is the zero value UniqueId{}.
//
// Section 4.1.4 also states two rules that need the history of a connection,
// so this package does not check them; the application does:
//   - "A message ID for a CALL message MUST be different from all message IDs
//     previously used by the same sender for CALL messages on the same
//     WebSocket connection."
//   - "A message ID for a CALLRESULT or CALLERROR message MUST be equal to
//     that of the CALL message that the CALLRESULT or CALLERROR message is a
//     response to."
//
// UniqueId values are comparable with ==.
//
// Spec: OCPP-J 1.6, section 4.1.4, Table 3.
type UniqueId struct {
	value string
}

// NewUniqueId returns the [UniqueId] with the given value. It counts the
// length in characters (Unicode code points), not in bytes.
//
// It returns a [*ValidationError] with Field "UniqueId" that wraps
// [ErrInvalidMessage] if value is not valid UTF-8 (section 4.1.2) or has
// more than 36 characters (Table 3).
func NewUniqueId(value string) (UniqueId, error) {
	textErr := checkText(fieldUniqueId, value)
	if textErr != nil {
		return UniqueId{}, textErr
	}

	if utf8.RuneCountInString(value) > maxUniqueIdLength {
		return UniqueId{}, invalid(
			fieldUniqueId, value, uniqueIdRule, section414,
		)
	}

	return UniqueId{value: value}, nil
}

// Value returns the message ID as a string.
func (u UniqueId) Value() string {
	return u.value
}

// String returns the message ID as a string.
func (u UniqueId) String() string {
	return u.value
}
