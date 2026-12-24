package ocpp16j

import (
	"errors"
	"strconv"
	"strings"
)

var (
	// ErrInvalidMessage is the sentinel error for a message, or a part of a
	// message, that breaks a rule of OCPP-J 1.6 section 4: a message that is
	// not a JSON array, a wrong number of elements, a UniqueId that is not
	// a string or is too long, an ErrorCode that is not in Table 7, and so
	// on. Every function in this package that checks a rule returns it
	// wrapped in a [*ValidationError]. Use [errors.Is] to check for it.
	ErrInvalidMessage = errors.New("invalid OCPP-J message")

	// ErrUnsupportedMessageType is the sentinel error for a message whose
	// first element is not one of the Message Type Numbers 2, 3 and 4 of
	// Table 2. Section 4.1.3: "When a server receives a message with a
	// Message Type Number not in this list, it SHALL ignore the message
	// payload." [Parse] returns it wrapped in a [*ValidationError], and the
	// application decides how to ignore the message. Use [errors.Is] to
	// check for it.
	ErrUnsupportedMessageType = errors.New(
		"unsupported OCPP-J message type",
	)
)

// specName is the name of the specification that [ValidationError] cites.
const specName = "OCPP-J 1.6 section "

// ValidationError describes one part of a message that breaks a rule of the
// OCPP-J 1.6 specification. Every function in this package returns its
// validation failures as *ValidationError values, except [DecodePayload]
// and [EncodePayload], which return a [*PayloadError] for each field of a
// Payload.
//
// A *ValidationError wraps [ErrInvalidMessage] or
// [ErrUnsupportedMessageType], so [errors.Is] still works. Use
// [errors.AsType] (or [errors.As]) to read the element, the rejected value,
// the rule and the spec section:
//
//	if validationErr, ok := errors.AsType[*ValidationError](err); ok {
//		fmt.Println(validationErr.Field, validationErr.Section)
//	}
//
// [Parse] and the constructors can return one error that joins several
// *ValidationError values, one for each element that breaks a rule.
// errors.AsType returns the first one.
//
// ValidationError is not an OCPP-J type: the spec defines no error type.
type ValidationError struct {
	// Field is the element of the message, with the name that section 4.2
	// gives it: "MessageTypeId", "UniqueId", "Action", "Payload",
	// "ErrorCode", "ErrorDescription" or "ErrorDetails". It is "message"
	// for a rule about the whole message, such as the number of elements.
	Field string
	// Value is the rejected value as text, exactly as received and with no
	// length limit: the JSON text of the element for [Parse], the Go value
	// for a constructor. It is empty when the value is missing.
	//
	// Error does not include Value. A message can carry an idTag (an RFID
	// token) or a very long input, and many apps log err.Error(). Read Value
	// only where your app has decided that it is safe to show or log it.
	Value string
	// Rule is the exact spec text of the rule that the value breaks, with
	// its capital letters and final period. Error prints a shorter form
	// (see [ValidationError.Error]).
	Rule string
	// Section is the section of OCPP-J 1.6 that states the rule, for example
	// "4.1.4".
	Section string
	// Err is [ErrInvalidMessage] or [ErrUnsupportedMessageType].
	Err error

	// MessageType is the type of the message that [Parse] rejected. It is 0
	// when Parse could not read it, and for an error of a constructor.
	//
	// Section 4.2.3 defines the CallError as the answer to a Call only: for a
	// fault in a CallResult or a CallError there is no answer to send.
	MessageType MessageType
	// UniqueId is the message ID of the message that [Parse] rejected, so
	// that the application can answer a Call with a [CallError] that has the
	// same message ID (section 4.1.4). It is nil when Parse could not read a
	// valid message ID or a known MessageType, and for an error of a
	// constructor.
	UniqueId *UniqueId
}

// Error returns the error in the form
// "field: invalid OCPP-J message (N bytes): rule (OCPP-J 1.6 section N)". It
// leaves out the parts that are empty.
//
// The rule follows the Go convention for error strings: Error drops a final
// period from Rule and writes its first letter in lower case, unless the
// first word is a name, such as "CALL". Rule keeps the exact spec text.
//
// Error never includes the rejected value, only its length in bytes. The app
// decides whether to show the value: it can read the Value field.
func (e *ValidationError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field)
		text.WriteString(": ")
	}

	if e.Err != nil {
		text.WriteString(e.Err.Error())
	}

	text.WriteString(" (")
	text.WriteString(byteCount(len(e.Value)))
	text.WriteString(")")

	if rule := errorRule(e.Rule); rule != "" {
		text.WriteString(": ")
		text.WriteString(rule)
	}

	if e.Section != "" {
		text.WriteString(" (" + specName + e.Section + ")")
	}

	return text.String()
}

// Unwrap returns Err, so that [errors.Is] finds the sentinel error.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// errorRule returns rule in the form of a Go error string, for Error: it
// drops a final period and writes the first letter in lower case, unless the
// first word is a name with a capital letter after its first letter, such
// as "CALL" or "CiString20Type".
func errorRule(rule string) string {
	rule = strings.TrimSuffix(rule, ".")

	word, _, _ := strings.Cut(rule, " ")
	if word == "" || isName(word) {
		return rule
	}

	const firstLength = 1

	return strings.ToLower(rule[:firstLength]) + rule[firstLength:]
}

// isName reports whether word has an upper case ASCII letter after its
// first byte, as in "CALL", "MUST" or "IdTagInfo".
func isName(word string) bool {
	const firstLength = 1

	return strings.ContainsFunc(word[firstLength:], func(letter rune) bool {
		return letter >= 'A' && letter <= 'Z'
	})
}

// byteCount returns "1 byte" or "N bytes".
func byteCount(count int) string {
	const one = 1

	if count == one {
		return "1 byte"
	}

	return strconv.Itoa(count) + " bytes"
}

// invalid returns a *ValidationError that wraps [ErrInvalidMessage].
func invalid(field, value, rule, section string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     ErrInvalidMessage,

		MessageType: unknownMessageType,
		UniqueId:    nil,
	}
}
