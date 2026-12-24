package ocpp16j

import (
	"encoding/json"

	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/bootnotification"
	"github.com/evcorehq/ocpp16messages/cancelreservation"
	"github.com/evcorehq/ocpp16messages/certificatesigned"
	"github.com/evcorehq/ocpp16messages/changeavailability"
	"github.com/evcorehq/ocpp16messages/changeconfiguration"
	"github.com/evcorehq/ocpp16messages/clearcache"
	"github.com/evcorehq/ocpp16messages/clearchargingprofile"
	"github.com/evcorehq/ocpp16messages/datatransfer"
	"github.com/evcorehq/ocpp16messages/deletecertificate"
	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	"github.com/evcorehq/ocpp16messages/extendedtriggermessage"
	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/getcompositeschedule"
	"github.com/evcorehq/ocpp16messages/getconfiguration"
	"github.com/evcorehq/ocpp16messages/getdiagnostics"
	"github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp16messages/getlocallistversion"
	"github.com/evcorehq/ocpp16messages/getlog"
	"github.com/evcorehq/ocpp16messages/heartbeat"
	"github.com/evcorehq/ocpp16messages/installcertificate"
	"github.com/evcorehq/ocpp16messages/logstatusnotification"
	"github.com/evcorehq/ocpp16messages/metervalues"
	"github.com/evcorehq/ocpp16messages/remotestarttransaction"
	"github.com/evcorehq/ocpp16messages/remotestoptransaction"
	"github.com/evcorehq/ocpp16messages/reservenow"
	"github.com/evcorehq/ocpp16messages/reset"
	"github.com/evcorehq/ocpp16messages/securityeventnotification"
	"github.com/evcorehq/ocpp16messages/sendlocallist"
	"github.com/evcorehq/ocpp16messages/setchargingprofile"
	"github.com/evcorehq/ocpp16messages/signcertificate"
	"github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
	"github.com/evcorehq/ocpp16messages/signedupdatefirmware"
	"github.com/evcorehq/ocpp16messages/starttransaction"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	"github.com/evcorehq/ocpp16messages/stoptransaction"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	"github.com/evcorehq/ocpp16messages/unlockconnector"
	"github.com/evcorehq/ocpp16messages/updatefirmware"
)

// Payload is the set of OCPP 1.6 messages that [DecodePayload] and
// [EncodePayload] read and write: the request (Req) and the confirmation
// (Conf) of each Action, as the packages of
// github.com/evcorehq/ocpp16messages define them (chapter 6 of OCPP 1.6
// Edition 2, and chapter 5 of the Security Whitepaper).
//
// The Payload of a [Call] is the Req of its Action, and the Payload of a
// [CallResult] is the Conf of the Action of the Call it answers.
type Payload interface {
	authorize.Req |
		authorize.Conf |
		bootnotification.Req |
		bootnotification.Conf |
		cancelreservation.Req |
		cancelreservation.Conf |
		changeavailability.Req |
		changeavailability.Conf |
		changeconfiguration.Req |
		changeconfiguration.Conf |
		clearcache.Req |
		clearcache.Conf |
		clearchargingprofile.Req |
		clearchargingprofile.Conf |
		datatransfer.Req |
		datatransfer.Conf |
		diagnosticsstatusnotification.Req |
		diagnosticsstatusnotification.Conf |
		firmwarestatusnotification.Req |
		firmwarestatusnotification.Conf |
		getcompositeschedule.Req |
		getcompositeschedule.Conf |
		getconfiguration.Req |
		getconfiguration.Conf |
		getdiagnostics.Req |
		getdiagnostics.Conf |
		getlocallistversion.Req |
		getlocallistversion.Conf |
		heartbeat.Req |
		heartbeat.Conf |
		metervalues.Req |
		metervalues.Conf |
		remotestarttransaction.Req |
		remotestarttransaction.Conf |
		remotestoptransaction.Req |
		remotestoptransaction.Conf |
		reservenow.Req |
		reservenow.Conf |
		reset.Req |
		reset.Conf |
		sendlocallist.Req |
		sendlocallist.Conf |
		setchargingprofile.Req |
		setchargingprofile.Conf |
		starttransaction.Req |
		starttransaction.Conf |
		statusnotification.Req |
		statusnotification.Conf |
		stoptransaction.Req |
		stoptransaction.Conf |
		triggermessage.Req |
		triggermessage.Conf |
		unlockconnector.Req |
		unlockconnector.Conf |
		updatefirmware.Req |
		updatefirmware.Conf |
		certificatesigned.Req |
		certificatesigned.Conf |
		deletecertificate.Req |
		deletecertificate.Conf |
		extendedtriggermessage.Req |
		extendedtriggermessage.Conf |
		getinstalledcertificateids.Req |
		getinstalledcertificateids.Conf |
		getlog.Req |
		getlog.Conf |
		installcertificate.Req |
		installcertificate.Conf |
		logstatusnotification.Req |
		logstatusnotification.Conf |
		securityeventnotification.Req |
		securityeventnotification.Conf |
		signcertificate.Req |
		signcertificate.Conf |
		signedfirmwarestatusnotification.Req |
		signedfirmwarestatusnotification.Conf |
		signedupdatefirmware.Req |
		signedupdatefirmware.Conf
}

// DecodePayload returns the OCPP 1.6 message P in payload, the JSON text of
// the Payload of a [Call] or [CallResult]. The application chooses P from
// the Action: the Req of the Action of a Call, or the Conf of the Action of
// the Call that a CallResult answers.
//
//	call, _ := message.(ocpp16j.Call)
//	if call.Action() == ocpp16j.ActionBootNotification {
//		payload := call.Payload()
//		req, err := ocpp16j.DecodePayload[bootnotification.Req](payload)
//		// ...
//	}
//
// DecodePayload checks the Payload against the message definition of
// chapter 6 and the types of chapter 7, or those of chapters 5 and 6 of the
// Security Whitepaper, with errata v1.0 of OCPP-J 1.6:
//   - The Payload is valid JSON encoded with UTF-8, and a JSON object or
//     null (section 4.1.2, Tables 4 and 5). null is a Payload with no
//     fields.
//   - It has every required field, and no field that the message does not
//     define (errata v1.0, item 3.1), also in nested objects.
//   - Each field has the JSON type of its field type: a string for a
//     CiString, dateTime, enumeration, String or Text; a number with no
//     fraction and no exponent for an integer; a number for a decimal; true
//     or false for a boolean; an object for a class; an array for a list.
//     null is not a value of any field type.
//   - A decimal with an exponent, such as 1.5e1, is read in decimal
//     notation, 15, because JSON allows an exponent and decimal notation
//     does not.
//   - Each value meets the rules of ocpp16types and ocpp16messages.
//   - The unit "Celcius" of a SampledValue is read as Celsius (errata
//     v1.0, item 2.1).
//
// It returns one error that joins a [*PayloadError] for each field that
// breaks a rule. Each one names the ErrorCode of Table 7 for the fault and
// wraps [ErrInvalidMessage].
//
//nolint:ireturn,misspell // P is a message type; errata 2.1 spelling.
func DecodePayload[P Payload](payload json.RawMessage) (P, error) {
	var result P

	err := decodeTarget(&result, payload)

	return result, err
}

// EncodePayload returns the JSON text of the OCPP 1.6 message payload, to
// use as the Payload of [NewCall] or [NewCallResult]. It writes the fields
// in the order of the tables of the spec, leaves out each optional field
// that is not set, and writes "{}" for a message with no fields (Tables 4
// and 5). It writes the unit Celsius with the spelling of the spec
// (errata v1.0, item 2.1).
//
// A message built with its constructor always encodes. EncodePayload
// returns an error that joins a [*PayloadError] for each rule that payload
// breaks only for a value that no constructor returns, such as the zero
// value of bootnotification.Conf, whose status is empty.
func EncodePayload[P Payload](payload P) (json.RawMessage, error) {
	return encodeValue(payload)
}

// decoderFunc decodes payload into target if target points to one of the
// two messages of an Action. It returns false if it does not.
type decoderFunc func(target any, payload json.RawMessage) (bool, error)

// encoderFunc encodes value if it is one of the two messages of an Action.
// It returns false if it is not.
type encoderFunc func(value any) (json.RawMessage, bool, error)

// decodeTarget decodes payload into target, a pointer to a [Payload].
func decodeTarget(target any, payload json.RawMessage) error {
	for _, decode := range []decoderFunc{
		decodeAuthorize,
		decodeBootNotification,
		decodeCancelReservation,
		decodeChangeAvailability,
		decodeChangeConfiguration,
		decodeClearCache,
		decodeClearChargingProfile,
		decodeDataTransfer,
		decodeDiagnosticsStatusNotification,
		decodeFirmwareStatusNotification,
		decodeGetCompositeSchedule,
		decodeGetConfiguration,
		decodeGetDiagnostics,
		decodeGetLocalListVersion,
		decodeHeartbeat,
		decodeMeterValues,
		decodeRemoteStartTransaction,
		decodeRemoteStopTransaction,
		decodeReserveNow,
		decodeReset,
		decodeSendLocalList,
		decodeSetChargingProfile,
		decodeStartTransaction,
		decodeStatusNotification,
		decodeStopTransaction,
		decodeTriggerMessage,
		decodeUnlockConnector,
		decodeUpdateFirmware,
		decodeCertificateSigned,
		decodeDeleteCertificate,
		decodeExtendedTriggerMessage,
		decodeGetInstalledCertificateIDs,
		decodeGetLog,
		decodeInstallCertificate,
		decodeLogStatusNotification,
		decodeSecurityEventNotification,
		decodeSignCertificate,
		decodeSignedFirmwareStatusNotification,
		decodeSignedUpdateFirmware,
	} {
		if handled, err := decode(target, payload); handled {
			return err
		}
	}

	return nil
}

// encodeValue encodes value, a [Payload].
func encodeValue(value any) (json.RawMessage, error) {
	for _, encode := range []encoderFunc{
		encodeAuthorize,
		encodeBootNotification,
		encodeCancelReservation,
		encodeChangeAvailability,
		encodeChangeConfiguration,
		encodeClearCache,
		encodeClearChargingProfile,
		encodeDataTransfer,
		encodeDiagnosticsStatusNotification,
		encodeFirmwareStatusNotification,
		encodeGetCompositeSchedule,
		encodeGetConfiguration,
		encodeGetDiagnostics,
		encodeGetLocalListVersion,
		encodeHeartbeat,
		encodeMeterValues,
		encodeRemoteStartTransaction,
		encodeRemoteStopTransaction,
		encodeReserveNow,
		encodeReset,
		encodeSendLocalList,
		encodeSetChargingProfile,
		encodeStartTransaction,
		encodeStatusNotification,
		encodeStopTransaction,
		encodeTriggerMessage,
		encodeUnlockConnector,
		encodeUpdateFirmware,
		encodeCertificateSigned,
		encodeDeleteCertificate,
		encodeExtendedTriggerMessage,
		encodeGetInstalledCertificateIDs,
		encodeGetLog,
		encodeInstallCertificate,
		encodeLogStatusNotification,
		encodeSecurityEventNotification,
		encodeSignCertificate,
		encodeSignedFirmwareStatusNotification,
		encodeSignedUpdateFirmware,
	} {
		if data, handled, err := encode(value); handled {
			return data, err
		}
	}

	return nil, nil
}

// decodeInto decodes payload, the Payload of a message of kind defined in
// section of OCPP 1.6, into target. read reads the fields of the message,
// and build is the constructor of ocpp16messages. decodeInto calls build
// only when every field is correct.
func decodeInto[F, P any](
	target *P,
	payload json.RawMessage,
	kind payloadKind,
	section string,
	read func(obj *object) F,
	build func(F) (P, error),
) error {
	dec := &decoder{errs: nil}

	obj, isObject := openPayload(dec, payload, kind, section)
	if !isObject {
		return dec.err()
	}

	fields := read(obj)
	obj.finish()

	if dec.count() != noFaults {
		return dec.err()
	}

	value, err := build(fields)
	if err != nil {
		dec.buildFaults("", obj.section, err)

		return dec.err()
	}

	*target = value

	return nil
}

// alwaysValid adapts a constructor of ocpp16messages that returns no error
// to decodeInto.
func alwaysValid[F, P any](build func(F) P) func(F) (P, error) {
	return func(fields F) (P, error) {
		return build(fields), nil
	}
}

// noFields reads the Payload of a message with no fields.
func noFields(*object) struct{} {
	return struct{}{}
}

// checkBuild returns the error of the constructor of ocpp16messages that
// rebuilds a message from its own fields, as a *PayloadError for each rule.
func checkBuild(section string, err error) error {
	if err == nil {
		return nil
	}

	dec := &decoder{errs: nil}
	dec.buildFaults("", sectionName(section), err)

	return dec.err()
}

// marshalPayload returns the JSON text of value, the JSON form of a
// message.
func marshalPayload(value any) (json.RawMessage, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, invalid(fieldPayload, "", jsonRule, section412)
	}

	return data, nil
}

// emptyPayload is the JSON text of a message with no fields: "we consider
// it good practice to only use the empty object statement" (Tables 4 and
// 5).
func emptyPayload() json.RawMessage {
	return json.RawMessage(`{}`)
}

// statusJSON is the JSON form of a confirmation whose only field is a
// required status, such as Reset.conf.
type statusJSON struct {
	Status string `json:"status"`
}

// encodeStatus returns the JSON form of a confirmation whose only field is
// status, or the faults in buildErr, the error of its constructor.
func encodeStatus[E ~string](
	section string,
	buildErr error,
	status E,
) (json.RawMessage, error) {
	checkErr := checkBuild(section, buildErr)
	if checkErr != nil {
		return nil, checkErr
	}

	return marshalPayload(statusJSON{Status: string(status)})
}

// decodeStatusNotice decodes the two messages of an Action whose request
// has one required field, status, and whose confirmation has no fields,
// such as DiagnosticsStatusNotification. status reads the field, fields
// makes the fields of the request, and newReq and newConf are the
// constructors of ocpp16messages.
func decodeStatusNotice[R, C any, E ~string, F any](
	target any,
	payload json.RawMessage,
	reqSection, confSection string,
	status valueParser[E],
	fields func(E) F,
	newReq func(F) (R, error),
	newConf func() C,
) (bool, error) {
	switch target := target.(type) {
	case *R:
		return true, decodeInto(
			target, payload, request, reqSection,
			func(obj *object) F {
				return fields(required(obj, "status", status))
			},
			newReq,
		)
	case *C:
		return true, decodeInto(
			target, payload, confirmation, confSection,
			noFields,
			alwaysValid(func(struct{}) C { return newConf() }),
		)
	default:
		return false, nil
	}
}

// encodeStatusNotice encodes the two messages of an Action that
// decodeStatusNotice decodes.
func encodeStatusNotice[R interface{ Status() E }, C any, E ~string, F any](
	value any,
	section string,
	fields func(E) F,
	newReq func(F) (R, error),
) (json.RawMessage, bool, error) {
	switch value := value.(type) {
	case R:
		_, buildErr := newReq(fields(value.Status()))

		data, err := encodeStatus(section, buildErr, value.Status())

		return data, true, err
	case C:
		return emptyPayload(), true, nil
	default:
		return nil, false, nil
	}
}
