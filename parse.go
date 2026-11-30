package ocpp16j

import (
	"encoding/json"
	"errors"
	"strconv"
)

// Rules of OCPP-J 1.6 that Parse and the constructors check, in the exact
// spec text.
const (
	// jsonRule is the character encoding rule of section 4.1.2.
	jsonRule = "The whole message consisting of wrapper and payload MUST be " +
		"valid JSON encoded with the UTF-8 (see [RFC3629]) character " +
		"encoding."
	// wrapperRule is the wrapper of section 4.1.
	wrapperRule = "Our actual OCPP message will be put into a wrapper that " +
		"at least contains the type of message, a unique message ID and " +
		"the payload, the OCPP message itself."
	// messageTypeRule is the last rule of section 4.1.3.
	messageTypeRule = "When a server receives a message with a Message Type " +
		"Number not in this list, it SHALL ignore the message payload."
	// callRule is the structure of a Call, section 4.2.1.
	callRule = "A Call always consists of 4 elements: The standard " +
		"elements MessageTypeId and UniqueId, a specific Action that is " +
		"required on the other side and a payload, the arguments to the " +
		"Action."
	// callResultRule is the structure of a CallResult, section 4.2.2.
	callResultRule = "A CallResult always consists of 3 elements: The " +
		"standard elements MessageTypeId and UniqueId and a payload, " +
		"containing the response to the Action in the original Call."
	// callErrorRule is the structure of a CallError, section 4.2.3.
	callErrorRule = "A CallError always consists of 5 elements: The " +
		"standard elements MessageTypeId and UniqueId, an errorCode " +
		"string, an errorDescription string and an errorDetails object."
	// uniqueIdTypeRule is the datatype of messageId in Table 3.
	uniqueIdTypeRule = "string"
	// actionRule is the Action row of Table 4.
	actionRule = "the name of the remote procedure or action. This will be " +
		"a case-sensitive string containing the same value as the " +
		"Action-field in SOAP-based messages, without the preceding slash."
	// errorDescriptionRule is the ErrorDescription row of Table 6.
	errorDescriptionRule = "Should be filled in if possible, otherwise a " +
		"clear empty string “”."
)

// Positions of the elements in a message (section 4.2).
const (
	messageTypeIndex      = 0
	uniqueIdIndex         = 1
	callActionIndex       = 2
	callPayloadIndex      = 3
	resultPayloadIndex    = 2
	errorCodeIndex        = 2
	errorDescriptionIndex = 3
	errorDetailsIndex     = 4
)

const (
	// emptyLength is the length of an empty JSON array.
	emptyLength = 0
	// firstByte is the index of the first byte of a JSON value.
	firstByte = 0
)

// decimalBase and messageTypeBits read a MessageTypeId as a decimal
// number of at most 8 bits, the size of [MessageType].
const (
	decimalBase     = 10
	messageTypeBits = 8
)

// Number of elements of each message type (section 4.2).
const (
	callLength       = 4
	callResultLength = 3
	callErrorLength  = 5
)

// Parse returns the [Message] in data: a [Call], a [CallResult] or a
// [CallError]. It checks the wrapper of the message, the rules of OCPP-J 1.6
// section 4, and keeps the Payload of a Call or CallResult and the
// ErrorDetails of a CallError as JSON text.
//
// Parse checks, in this order:
//  1. data is valid JSON (section 4.1.2) and a JSON array with at least one
//     element (section 4.1).
//  2. The first element, the MessageTypeId, is 2, 3 or 4 (Table 2).
//  3. The message has the number of elements of its type: 4 for a Call, 3
//     for a CallResult, 5 for a CallError (section 4.2).
//  4. Each element has its type: UniqueId a string of at most 36 characters
//     (Table 3), Action a string (Table 4), errorCode a value of Table 7 and
//     errorDescription a string (Table 6).
//
// It returns an error as soon as step 1, 2 or 3 fails. In step 4 it checks
// every element and joins one [*ValidationError] for each element that
// breaks a rule. The errors wrap [ErrInvalidMessage], except a wrong
// MessageTypeId, which wraps [ErrUnsupportedMessageType]: section 4.1.3 says
// to ignore such a message, not to answer it.
//
// Parse accepts an Action that is not one of the 28 Actions of OCPP 1.6;
// see [Action.IsValid].
//
//nolint:ireturn // Parse returns one of the three message types.
func Parse(data []byte) (Message, error) {
	elements, wrapperErr := parseWrapper(data)
	if wrapperErr != nil {
		return nil, wrapperErr
	}

	messageType, typeErr := parseMessageType(elements[messageTypeIndex])
	if typeErr != nil {
		return nil, typeErr
	}

	if messageType == MessageTypeCall {
		return parseCall(elements)
	}

	if messageType == MessageTypeCallResult {
		return parseCallResult(elements)
	}

	return parseCallError(elements)
}

// parseWrapper returns the elements of the JSON array in data.
func parseWrapper(data []byte) ([]json.RawMessage, error) {
	if !json.Valid(data) {
		return nil, invalid(fieldMessage, string(data), jsonRule, section412)
	}

	var elements []json.RawMessage

	unmarshalErr := json.Unmarshal(data, &elements)
	if unmarshalErr != nil || len(elements) == emptyLength {
		return nil, invalid(fieldMessage, string(data), wrapperRule, section41)
	}

	return elements, nil
}

// parseMessageType returns the MessageTypeId in raw, if it is one of the
// Message Type Numbers of Table 2.
func parseMessageType(raw json.RawMessage) (MessageType, error) {
	number, parseErr := strconv.ParseUint(
		string(raw), decimalBase, messageTypeBits,
	)
	messageType := MessageType(number)

	if parseErr != nil || !messageType.IsValid() {
		return messageType, &ValidationError{
			Field:   fieldMessageTypeId,
			Value:   string(raw),
			Rule:    messageTypeRule,
			Section: section413,
			Err:     ErrUnsupportedMessageType,
		}
	}

	return messageType, nil
}

// checkLength returns an error if elements does not have length elements.
func checkLength(
	elements []json.RawMessage,
	length int,
	rule, section string,
) error {
	if len(elements) != length {
		return invalid(
			fieldMessage, strconv.Itoa(len(elements))+" elements",
			rule, section,
		)
	}

	return nil
}

// parseCall returns the Call in elements.
func parseCall(elements []json.RawMessage) (Call, error) {
	lengthErr := checkLength(elements, callLength, callRule, section421)
	if lengthErr != nil {
		return Call{}, lengthErr
	}

	uniqueId, idErr := parseUniqueId(elements[uniqueIdIndex])
	action, actionErr := parseString(
		elements[callActionIndex], fieldAction, actionRule, section421,
	)

	err := errors.Join(idErr, actionErr)
	if err != nil {
		return Call{}, err
	}

	return Call{
		uniqueId: uniqueId,
		action:   Action(action),
		payload:  elements[callPayloadIndex],
	}, nil
}

// parseCallResult returns the CallResult in elements.
func parseCallResult(elements []json.RawMessage) (CallResult, error) {
	lengthErr := checkLength(
		elements, callResultLength, callResultRule, section422,
	)
	if lengthErr != nil {
		return CallResult{}, lengthErr
	}

	uniqueId, idErr := parseUniqueId(elements[uniqueIdIndex])
	if idErr != nil {
		return CallResult{}, idErr
	}

	return CallResult{
		uniqueId: uniqueId,
		payload:  elements[resultPayloadIndex],
	}, nil
}

// parseCallError returns the CallError in elements.
func parseCallError(elements []json.RawMessage) (CallError, error) {
	lengthErr := checkLength(
		elements, callErrorLength, callErrorRule, section423,
	)
	if lengthErr != nil {
		return CallError{}, lengthErr
	}

	uniqueId, idErr := parseUniqueId(elements[uniqueIdIndex])
	errorCode, codeErr := parseErrorCodeElement(elements[errorCodeIndex])
	description, descriptionErr := parseString(
		elements[errorDescriptionIndex],
		fieldErrorDescription, errorDescriptionRule, section423,
	)

	err := errors.Join(idErr, codeErr, descriptionErr)
	if err != nil {
		return CallError{}, err
	}

	return CallError{
		uniqueId:         uniqueId,
		errorCode:        errorCode,
		errorDescription: description,
		errorDetails:     elements[errorDetailsIndex],
	}, nil
}

// parseUniqueId returns the UniqueId in raw.
func parseUniqueId(raw json.RawMessage) (UniqueId, error) {
	value, stringErr := parseString(
		raw, fieldUniqueId, uniqueIdTypeRule, section414,
	)
	if stringErr != nil {
		return UniqueId{}, stringErr
	}

	return NewUniqueId(value)
}

// parseErrorCodeElement returns the ErrorCode in raw.
func parseErrorCodeElement(raw json.RawMessage) (ErrorCode, error) {
	value, stringErr := parseString(
		raw, fieldErrorCode, errorCodeRule, section423,
	)
	if stringErr != nil {
		return "", stringErr
	}

	code, codeErr := ParseErrorCode(value)
	if codeErr != nil {
		// Report the element as received, with its quotes.
		return "", invalid(
			fieldErrorCode,
			string(raw),
			errorCodeRule,
			section423,
		)
	}

	return code, nil
}

// parseString returns the JSON string in raw. It returns a
// *ValidationError for field with rule and section if raw is not a JSON
// string.
func parseString(
	raw json.RawMessage,
	field, rule, section string,
) (string, error) {
	var value string

	unmarshalErr := json.Unmarshal(raw, &value)
	if unmarshalErr != nil || raw[firstByte] != '"' {
		return "", invalid(field, string(raw), rule, section)
	}

	return value, nil
}

// checkJSON returns a *ValidationError for field if value is not valid
// JSON (section 4.1.2).
func checkJSON(field string, value json.RawMessage) error {
	if !json.Valid(value) {
		return invalid(field, string(value), jsonRule, section412)
	}

	return nil
}

// marshalArray returns elements as a JSON array.
func marshalArray(elements ...any) ([]byte, error) {
	data, err := json.Marshal(elements)
	if err != nil {
		return nil, invalid(fieldMessage, "", jsonRule, section412)
	}

	return data, nil
}
