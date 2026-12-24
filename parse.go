package ocpp16j

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"unicode/utf8"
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
	// callPayloadRule is the Payload row of Table 4.
	callPayloadRule = "Payload is a JSON object containing the arguments " +
		"relevant to the Action. If there is no payload JSON allows for " +
		"two different notations: null or and empty object {}."
	// callResultPayloadRule is the Payload row of Table 5.
	callResultPayloadRule = "Payload is a JSON object containing the " +
		"results of the executed Action. If there is no payload JSON " +
		"allows for two different notations: null or and empty object {}."
	// errorDetailsRule is the ErrorDetails row of Table 6.
	errorDetailsRule = "This JSON object describes error details in an " +
		"undefined way. If there are no error details you MUST fill in an " +
		"empty object {}."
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
	// unknownMessageType is the MessageType of a message whose type is not
	// known.
	unknownMessageType = 0
	// emptyLength is the length of an empty JSON array.
	emptyLength = 0
	// firstByte is the index of the first byte of a JSON value.
	firstByte = 0
	// jsonWhitespace is the insignificant whitespace of JSON (RFC 8259).
	jsonWhitespace = " \t\r\n"
	// jsonNull is the JSON literal null.
	jsonNull = "null"
	// objectStart is the first byte of a JSON object.
	objectStart = '{'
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
//  1. data is valid JSON encoded with UTF-8 (section 4.1.2) and a JSON
//     array with at least one element (section 4.1).
//  2. The first element, the MessageTypeId, is 2, 3 or 4 (Table 2).
//  3. The message has the number of elements of its type: 4 for a Call, 3
//     for a CallResult, 5 for a CallError (section 4.2).
//  4. Each element has its type: UniqueId a string of at most 36 characters
//     (Table 3), Action a string (Table 4), Payload a JSON object or null
//     (Tables 4 and 5), errorCode a value of Table 7, errorDescription a
//     string and errorDetails a JSON object (Table 6).
//
// It returns an error as soon as step 1, 2 or 3 fails. In step 4 it checks
// every element and joins one [*ValidationError] for each element that
// breaks a rule. The errors wrap [ErrInvalidMessage], except a wrong
// MessageTypeId, which wraps [ErrUnsupportedMessageType]: section 4.1.3 says
// to ignore such a message, not to answer it.
//
// Each error of steps 3 and 4 names the MessageType of the message, and its
// UniqueId when it has a valid one, so that the application can answer a
// Call that has a fault with a [CallError].
//
// Parse accepts an Action that is not one of the 39 Actions of OCPP 1.6;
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

	message, err := parseMessage(messageType, elements)
	if err != nil {
		identify(err, messageType, elements)

		return nil, err
	}

	return message, nil
}

// parseMessage returns the message of the given type in elements.
//
//nolint:ireturn // parseMessage returns one of the three message types.
func parseMessage(
	messageType MessageType,
	elements []json.RawMessage,
) (Message, error) {
	if messageType == MessageTypeCall {
		return parseCall(elements)
	}

	if messageType == MessageTypeCallResult {
		return parseCallResult(elements)
	}

	return parseCallError(elements)
}

// identify sets the MessageType and the UniqueId of the message in elements
// on each *ValidationError in err.
func identify(
	err error,
	messageType MessageType,
	elements []json.RawMessage,
) {
	causes := []error{err}
	if joined, isJoined := err.(interface{ Unwrap() []error }); isJoined {
		causes = joined.Unwrap()
	}

	uniqueId := readUniqueId(elements)

	for _, cause := range causes {
		fault, isFault := errors.AsType[*ValidationError](cause)
		if isFault {
			fault.MessageType = messageType
			fault.UniqueId = uniqueId
		}
	}
}

// readUniqueId returns the UniqueId in elements, or nil if there is no valid
// one.
func readUniqueId(elements []json.RawMessage) *UniqueId {
	if len(elements) <= uniqueIdIndex {
		return nil
	}

	uniqueId, err := parseUniqueId(elements[uniqueIdIndex])
	if err != nil {
		return nil
	}

	return &uniqueId
}

// parseWrapper returns the elements of the JSON array in data.
func parseWrapper(data []byte) ([]json.RawMessage, error) {
	jsonErr := checkJSON(fieldMessage, data)
	if jsonErr != nil {
		return nil, jsonErr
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

			MessageType: unknownMessageType,
			UniqueId:    nil,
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

	payloadErr := checkPayload(
		elements[callPayloadIndex], callPayloadRule, section421,
	)

	err := errors.Join(idErr, actionErr, payloadErr)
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
	payloadErr := checkPayload(
		elements[resultPayloadIndex], callResultPayloadRule, section422,
	)

	err := errors.Join(idErr, payloadErr)
	if err != nil {
		return CallResult{}, err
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

	detailsErr := checkErrorDetails(elements[errorDetailsIndex])

	err := errors.Join(idErr, codeErr, descriptionErr, detailsErr)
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
// JSON encoded with UTF-8 (section 4.1.2). json.Valid alone accepts
// invalid UTF-8 in a string.
func checkJSON(field string, value []byte) error {
	if !utf8.Valid(value) || !json.Valid(value) {
		return invalid(field, string(value), jsonRule, section412)
	}

	return nil
}

// checkText returns a *ValidationError for field if value is not valid
// UTF-8 (section 4.1.2). json.Marshal would replace each invalid byte with
// U+FFFD and so change the value without an error.
func checkText(field, value string) error {
	if !utf8.ValidString(value) {
		return invalid(field, value, jsonRule, section412)
	}

	return nil
}

// checkPayload returns a *ValidationError for the Payload if payload is not
// valid JSON (section 4.1.2), or is not a JSON object or null (rule of
// Table 4 or 5, in section).
func checkPayload(payload json.RawMessage, rule, section string) error {
	jsonErr := checkJSON(fieldPayload, payload)
	if jsonErr != nil {
		return jsonErr
	}

	value := bytes.Trim(payload, jsonWhitespace)
	if value[firstByte] != objectStart && string(value) != jsonNull {
		return invalid(fieldPayload, string(payload), rule, section)
	}

	return nil
}

// checkErrorDetails returns a *ValidationError for the ErrorDetails if
// details is not valid JSON (section 4.1.2) or not a JSON object (Table 6).
// null is not an object: "If there are no error details you MUST fill in an
// empty object {}."
func checkErrorDetails(details json.RawMessage) error {
	jsonErr := checkJSON(fieldErrorDetails, details)
	if jsonErr != nil {
		return jsonErr
	}

	if bytes.Trim(details, jsonWhitespace)[firstByte] != objectStart {
		return invalid(
			fieldErrorDetails, string(details), errorDetailsRule, section423,
		)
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
