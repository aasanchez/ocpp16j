//go:build !unit && !integration

package ocpp16j_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp16j"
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

// The schema conformance tests check every codec against the official
// OCPP-J 1.6 JSON schema of its message (OCPP-J 1.6 section 4.2.4, added by
// errata v1.0 item 3.6). The schemas in testdata/schemas are the 56 draft-04
// files of the 2019-12 edition and the 22 draft-06 files of the Security
// Whitepaper, Edition 4, copied from spec.d of github.com/aasanchez/ocpp.md.
//
// From each schema the tests build a payload with every field and a payload
// with the required fields only, and check that DecodePayload accepts both
// and that EncodePayload writes them back unchanged. Then they change one
// field at a time and check the PayloadError: a missing required field, a
// wrong JSON type, a string longer than maxLength, a value outside the enum,
// a text that is not a date-time, a fraction for an integer, and a field
// that the schema does not list (additionalProperties is false).

const (
	// schemaDir holds the official schemas.
	schemaDir = "testdata/schemas"
	// responseSuffix ends the name of the schema of a confirmation.
	responseSuffix = "Response"
	// schemaExtension ends the file name of a schema.
	schemaExtension = ".json"
	// schemaCount is the number of schemas: a request and a confirmation
	// for each of the 39 Actions.
	schemaCount = 78
	// definitionPrefix starts a $ref to a definition of the same schema.
	definitionPrefix = "#/definitions/"
	// unknownField is a field that no schema lists.
	unknownField = "unknownField"
	// notInEnum is a text that no enum of the schemas holds.
	notInEnum = "NotAValue"
	// notDateTime is a text that is not a date-time.
	notDateTime = "not a date-time"
	// schemaDateTime is the date-time of the generated payloads.
	schemaDateTime = "2026-11-30T12:00:00Z"
	// schemaText is the text of a string field with no enum and no format.
	schemaText = "x"
	// schemaFiller fills a string up to its maxLength. It is a hexadecimal
	// digit, so that it also suits the hashes of CertificateHashDataType.
	schemaFiller = "a"
	// schemaInteger and schemaFraction are the numbers of the generated
	// payloads.
	schemaInteger  = 1
	schemaFraction = 1.5
	// JSON types of the schemas.
	jsonObject  = "object"
	jsonArray   = "array"
	jsonString  = "string"
	jsonInteger = "integer"
	jsonNumber  = "number"
	jsonBoolean = "boolean"
	// formatDateTime is the format of a date-time string.
	formatDateTime = "date-time"
	// firstStartPeriod is the startPeriod of the first
	// ChargingSchedulePeriod (section 7.13, errata v4.0 item 4.17).
	firstStartPeriod = 0
	// firstEnumValue is the index of the enum value of a generated payload.
	firstEnumValue = 0
	// fieldSeparator joins the names of a JSON path.
	fieldSeparator = "."
	// schemaFirstItem is the path of the first item of an array.
	schemaFirstItem = "[0]"
)

// schema is the part of a JSON schema that the official OCPP-J 1.6 schemas
// use.
type schema struct {
	Ref         string             `json:"$ref"`
	Definitions map[string]*schema `json:"definitions"`

	Type       string             `json:"type"`
	Properties map[string]*schema `json:"properties"`
	Required   []string           `json:"required"`
	Enum       []string           `json:"enum"`
	MaxLength  *int               `json:"maxLength"`
	Format     string             `json:"format"`
	Items      *schema            `json:"items"`
}

// fieldValues returns the value of each field where the first value that
// the schema allows breaks a rule of chapter 6 or 7 that the schema cannot
// state. The key is the name of the field.
func fieldValues() map[string]any {
	return map[string]any{
		// Section 7.13, errata v4.0 item 4.17: "The startPeriod of the first
		// ChargingSchedulePeriod SHALL always be 0."
		"startPeriod": firstStartPeriod,
		// Section 7.8: transactionId is "Only valid if ChargingProfilePurpose
		// is set to TxProfile".
		"chargingProfilePurpose": "TxProfile",
		// Section 7.8, errata v4.0 item 3.56: recurrencyKind is used only when
		// chargingProfileKind is Recurring.
		"chargingProfileKind": "Recurring",
		// Security Whitepaper, section 6.1: the hashes and the serial number
		// of CertificateHashDataType are hexadecimal.
		"issuerNameHash": "a1",
		"issuerKeyHash":  "b2",
		"serialNumber":   "c3",
	}
}

// schemaCodec decodes a payload as one message and encodes it again.
type schemaCodec func(payload json.RawMessage) (json.RawMessage, error)

// codecFor returns the schemaCodec of the message P.
func codecFor[P ocpp16j.Payload]() schemaCodec {
	return func(payload json.RawMessage) (json.RawMessage, error) {
		message, err := ocpp16j.DecodePayload[P](payload)
		if err != nil {
			return nil, err
		}

		return ocpp16j.EncodePayload(message)
	}
}

// schemaCodecs maps the name of each schema, without .json, to the codec
// of its message. The schema of a request has the name of its Action; the
// schema of a confirmation adds the suffix Response.
func schemaCodecs() map[string]schemaCodec {
	codecs := map[string]schemaCodec{}
	add := func(action string, req, conf messageFuncs) {
		codecs[action] = req.codec
		codecs[action+responseSuffix] = conf.codec
	}

	addChargePointMessages(add)
	addCentralSystemMessages(add)
	addSecurityMessages(add)

	return codecs
}

// messageFuncs holds the test functions of one message: its schemaCodec
// for the schema tests and its payloadChecker for FuzzDecodePayload.
type messageFuncs struct {
	codec schemaCodec
	check payloadChecker
}

// messageFor returns the messageFuncs of the message P.
func messageFor[P ocpp16j.Payload]() messageFuncs {
	return messageFuncs{codec: codecFor[P](), check: checkerFor[P]()}
}

// addMessage adds the messageFuncs of the request and the confirmation of
// an Action.
type addMessage func(action string, req, conf messageFuncs)

// addChargePointMessages adds the Actions of chapter 4, Operations Initiated
// by Charge Point. DataTransfer, which both sides can send, is here.
func addChargePointMessages(add addMessage) {
	add("Authorize",
		messageFor[authorize.Req](),
		messageFor[authorize.Conf]())
	add("BootNotification",
		messageFor[bootnotification.Req](),
		messageFor[bootnotification.Conf]())
	add("DataTransfer",
		messageFor[datatransfer.Req](),
		messageFor[datatransfer.Conf]())
	add("DiagnosticsStatusNotification",
		messageFor[diagnosticsstatusnotification.Req](),
		messageFor[diagnosticsstatusnotification.Conf]())
	add("FirmwareStatusNotification",
		messageFor[firmwarestatusnotification.Req](),
		messageFor[firmwarestatusnotification.Conf]())
	add("Heartbeat",
		messageFor[heartbeat.Req](),
		messageFor[heartbeat.Conf]())
	add("MeterValues",
		messageFor[metervalues.Req](),
		messageFor[metervalues.Conf]())
	add("StartTransaction",
		messageFor[starttransaction.Req](),
		messageFor[starttransaction.Conf]())
	add("StatusNotification",
		messageFor[statusnotification.Req](),
		messageFor[statusnotification.Conf]())
	add("StopTransaction",
		messageFor[stoptransaction.Req](),
		messageFor[stoptransaction.Conf]())
}

// addCentralSystemMessages adds the Actions of chapter 5, Operations
// Initiated by Central System.
func addCentralSystemMessages(add addMessage) {
	add("CancelReservation",
		messageFor[cancelreservation.Req](),
		messageFor[cancelreservation.Conf]())
	add("ChangeAvailability",
		messageFor[changeavailability.Req](),
		messageFor[changeavailability.Conf]())
	add("ChangeConfiguration",
		messageFor[changeconfiguration.Req](),
		messageFor[changeconfiguration.Conf]())
	add("ClearCache",
		messageFor[clearcache.Req](),
		messageFor[clearcache.Conf]())
	add("ClearChargingProfile",
		messageFor[clearchargingprofile.Req](),
		messageFor[clearchargingprofile.Conf]())
	add("GetCompositeSchedule",
		messageFor[getcompositeschedule.Req](),
		messageFor[getcompositeschedule.Conf]())
	add("GetConfiguration",
		messageFor[getconfiguration.Req](),
		messageFor[getconfiguration.Conf]())
	add("GetDiagnostics",
		messageFor[getdiagnostics.Req](),
		messageFor[getdiagnostics.Conf]())
	add("GetLocalListVersion",
		messageFor[getlocallistversion.Req](),
		messageFor[getlocallistversion.Conf]())
	add("RemoteStartTransaction",
		messageFor[remotestarttransaction.Req](),
		messageFor[remotestarttransaction.Conf]())
	add("RemoteStopTransaction",
		messageFor[remotestoptransaction.Req](),
		messageFor[remotestoptransaction.Conf]())
	add("ReserveNow",
		messageFor[reservenow.Req](),
		messageFor[reservenow.Conf]())
	add("Reset",
		messageFor[reset.Req](),
		messageFor[reset.Conf]())
	add("SendLocalList",
		messageFor[sendlocallist.Req](),
		messageFor[sendlocallist.Conf]())
	add("SetChargingProfile",
		messageFor[setchargingprofile.Req](),
		messageFor[setchargingprofile.Conf]())
	add("TriggerMessage",
		messageFor[triggermessage.Req](),
		messageFor[triggermessage.Conf]())
	add("UnlockConnector",
		messageFor[unlockconnector.Req](),
		messageFor[unlockconnector.Conf]())
	add("UpdateFirmware",
		messageFor[updatefirmware.Req](),
		messageFor[updatefirmware.Conf]())
}

// addSecurityMessages adds the Actions of the Security Whitepaper, chapter 5.
func addSecurityMessages(add addMessage) {
	add("CertificateSigned",
		messageFor[certificatesigned.Req](),
		messageFor[certificatesigned.Conf]())
	add("DeleteCertificate",
		messageFor[deletecertificate.Req](),
		messageFor[deletecertificate.Conf]())
	add("ExtendedTriggerMessage",
		messageFor[extendedtriggermessage.Req](),
		messageFor[extendedtriggermessage.Conf]())
	add("GetInstalledCertificateIds",
		messageFor[getinstalledcertificateids.Req](),
		messageFor[getinstalledcertificateids.Conf]())
	add("GetLog",
		messageFor[getlog.Req](),
		messageFor[getlog.Conf]())
	add("InstallCertificate",
		messageFor[installcertificate.Req](),
		messageFor[installcertificate.Conf]())
	add("LogStatusNotification",
		messageFor[logstatusnotification.Req](),
		messageFor[logstatusnotification.Conf]())
	add("SecurityEventNotification",
		messageFor[securityeventnotification.Req](),
		messageFor[securityeventnotification.Conf]())
	add("SignCertificate",
		messageFor[signcertificate.Req](),
		messageFor[signcertificate.Conf]())
	add("SignedFirmwareStatusNotification",
		messageFor[signedfirmwarestatusnotification.Req](),
		messageFor[signedfirmwarestatusnotification.Conf]())
	add("SignedUpdateFirmware",
		messageFor[signedupdatefirmware.Req](),
		messageFor[signedupdatefirmware.Conf]())
}

// fieldSet chooses the fields of a generated payload.
type fieldSet int

const (
	// everyField generates every field of the schema.
	everyField fieldSet = iota
	// requiredFields generates the required fields only.
	requiredFields
)

// change describes a payload that differs from the generated one in one
// field: the field at path gets value, or is left out when remove is true,
// or the object at path gets the extra field unknownField when extra is
// true.
type change struct {
	path   string
	value  any
	remove bool
	extra  bool
}

// noChange is the change that leaves the payload as generated.
func noChange() change {
	return change{path: "", value: nil, remove: false, extra: false}
}

// setValue is the change that gives the field at path the value.
func setValue(path string, value any) change {
	return change{path: path, value: value, remove: false, extra: false}
}

// removeField is the change that leaves out the field at path.
func removeField(path string) change {
	return change{path: path, value: nil, remove: true, extra: false}
}

// addExtra is the change that adds unknownField to the object at path.
func addExtra(path string) change {
	return change{path: path, value: nil, remove: false, extra: true}
}

// field is a field of a schema, with its JSON path in the spelling of
// PayloadError.Field.
type field struct {
	path     string
	schema   *schema
	required bool
}

func TestSchemaConformance_everySchemaHasACodec(t *testing.T) {
	t.Parallel()

	names := schemaNames(t)
	codecs := schemaCodecs()

	if len(names) != schemaCount {
		t.Fatalf("got %d schemas, want %d", len(names), schemaCount)
	}

	for _, name := range names {
		if codecs[name] == nil {
			t.Errorf("no codec for the schema %s", name)
		}
	}

	if len(codecs) != schemaCount {
		t.Fatalf("got %d codecs, want %d", len(codecs), schemaCount)
	}
}

// TestSchemaConformance_fuzzSeeds checks that the seeds of
// FuzzDecodePayload are the payloads that these tests build from the
// schemas: for each schema, the payload with every field, then the payload
// with the required fields only when it differs.
func TestSchemaConformance_fuzzSeeds(t *testing.T) {
	t.Parallel()

	seeds := loadFuzzSeeds(t)
	if len(seeds) != schemaCount {
		t.Fatalf("got seeds for %d schemas, want %d", len(seeds), schemaCount)
	}

	for _, name := range schemaNames(t) {
		got := normalizeAll(t, seeds[name])
		want := seedPayloads(t, loadSchema(t, name))

		if !reflect.DeepEqual(got, want) {
			t.Errorf("seeds of %s are %v, want %v", name, got, want)
		}
	}
}

// loadFuzzSeeds decodes the seeds of FuzzDecodePayload, by schema name.
func loadFuzzSeeds(t *testing.T) map[string][]json.RawMessage {
	t.Helper()

	var seeds map[string][]json.RawMessage

	err := json.Unmarshal(payloadSeeds, &seeds)
	if err != nil {
		t.Fatal(err)
	}

	return seeds
}

// seedPayloads returns the seeds that the schema should have: the payload
// with every field, then the payload with the required fields only when it
// differs.
func seedPayloads(t *testing.T, root *schema) []any {
	t.Helper()

	full := normalize(t, marshal(t, build(root, "", everyField, noChange())))
	required := normalize(
		t, marshal(t, build(root, "", requiredFields, noChange())),
	)

	if reflect.DeepEqual(required, full) {
		return []any{full}
	}

	return []any{full, required}
}

// normalizeAll returns normalize of each payload.
func normalizeAll(t *testing.T, payloads []json.RawMessage) []any {
	t.Helper()

	result := make([]any, len(payloads))
	for index, payload := range payloads {
		result[index] = normalize(t, payload)
	}

	return result
}

func TestSchemaConformance(t *testing.T) {
	t.Parallel()

	codecs := schemaCodecs()

	for _, name := range schemaNames(t) {
		root := loadSchema(t, name)
		codec := codecs[name]

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkRoundTrip(t, codec, build(root, "", everyField, noChange()))
			checkRoundTrip(
				t,
				codec,
				build(root, "", requiredFields, noChange()),
			)

			checkObject(t, codec, root, "")

			for _, item := range fields(root, "") {
				checkField(t, codec, root, item)
			}
		})
	}
}

// checkRoundTrip checks that payload decodes and encodes back unchanged.
func checkRoundTrip(t *testing.T, codec schemaCodec, payload any) {
	t.Helper()

	data := marshal(t, payload)

	encoded, err := codec(data)
	if err != nil {
		t.Fatalf("%s: %v", data, err)
	}

	if !reflect.DeepEqual(normalize(t, data), normalize(t, encoded)) {
		t.Fatalf("encoded %s, want %s", encoded, data)
	}
}

// checkObject checks that the object at path rejects a field that its
// schema does not list (additionalProperties is false, errata v1.0 item
// 3.1).
func checkObject(t *testing.T, codec schemaCodec, root *schema, path string) {
	t.Helper()

	expectFault(
		t, codec, root, addExtra(path),
		joinField(path, unknownField), ocpp16j.ErrorCodeFormationViolation,
	)
}

// checkField checks the rules that the schema states for one field.
func checkField(t *testing.T, codec schemaCodec, root *schema, item field) {
	t.Helper()

	path := item.path
	rules := item.schema

	if item.required {
		expectFault(
			t, codec, root, removeField(path),
			path, ocpp16j.ErrorCodeOccurenceConstraintViolation,
		)
	}

	expectFault(
		t, codec, root, setValue(path, wrongType(rules.Type)),
		path, ocpp16j.ErrorCodeTypeConstraintViolation,
	)

	switch rules.Type {
	case jsonObject:
		checkObject(t, codec, root, path)
	case jsonString:
		checkString(t, codec, root, item)
	case jsonInteger:
		expectFault(
			t, codec, root, setValue(path, schemaFraction),
			path, ocpp16j.ErrorCodeTypeConstraintViolation,
		)
	case jsonNumber:
		expectAccepted(t, codec, root, setValue(path, schemaFraction))
	default:
		// An array or a boolean has no other rule in the schemas.
	}
}

// checkString checks the enum, maxLength and format of a string field.
func checkString(t *testing.T, codec schemaCodec, root *schema, item field) {
	t.Helper()

	path := item.path
	rules := item.schema

	for _, value := range rules.Enum {
		expectAccepted(t, codec, root, setValue(path, value))
	}

	if rules.Enum != nil {
		expectFault(
			t, codec, root, setValue(path, notInEnum),
			path, ocpp16j.ErrorCodePropertyConstraintViolation,
		)
	}

	if rules.MaxLength != nil {
		longest := strings.Repeat(schemaFiller, *rules.MaxLength)
		expectAccepted(t, codec, root, setValue(path, longest))
		expectFault(
			t, codec, root, setValue(path, longest+schemaFiller),
			path, ocpp16j.ErrorCodePropertyConstraintViolation,
		)
	}

	if rules.Format == formatDateTime {
		expectFault(
			t, codec, root, setValue(path, notDateTime),
			path, ocpp16j.ErrorCodePropertyConstraintViolation,
		)
	}
}

// expectAccepted checks that the payload with the change has no fault at
// the changed field. A rule that links two fields can still report the
// other field.
func expectAccepted(
	t *testing.T,
	codec schemaCodec,
	root *schema,
	edit change,
) {
	t.Helper()

	data := marshal(t, build(root, "", everyField, edit))

	_, err := codec(data)
	if err == nil {
		return
	}

	for _, fault := range schemaPayloadErrors(t, err) {
		if fault.Field == edit.path {
			t.Errorf("%s: unexpected fault %v", data, fault)
		}
	}
}

// expectFault checks that the payload with the change has a fault at path
// with code.
func expectFault(
	t *testing.T,
	codec schemaCodec,
	root *schema,
	edit change,
	path string,
	code ocpp16j.ErrorCode,
) {
	t.Helper()

	data := marshal(t, build(root, "", everyField, edit))

	_, err := codec(data)
	if err == nil {
		t.Errorf("%s: expected %s at %q, got no error", data, code, path)

		return
	}

	faults := schemaPayloadErrors(t, err)
	if !slices.ContainsFunc(faults, func(fault *ocpp16j.PayloadError) bool {
		return fault.Field == path && fault.ErrorCode == code
	}) {
		t.Errorf("%s: expected %s at %q, got %v", data, code, path, err)
	}
}

// build returns a payload for the schema at path, with the fields that set
// chooses and with the change applied.
func build(rules *schema, path string, set fieldSet, edit change) any {
	if edit.path == path && edit.value != nil {
		return edit.value
	}

	switch rules.Type {
	case jsonObject:
		return buildObject(rules, path, set, edit)
	case jsonArray:
		return []any{build(rules.Items, path+schemaFirstItem, set, edit)}
	default:
		return scalar(rules, path)
	}
}

// buildObject returns the object for the object schema at path, as build
// describes.
func buildObject(
	rules *schema,
	path string,
	set fieldSet,
	edit change,
) map[string]any {
	object := map[string]any{}

	for _, name := range sortedNames(rules) {
		fieldPath := joinField(path, name)
		if included(rules, name, fieldPath, set, edit) {
			object[name] = build(rules.Properties[name], fieldPath, set, edit)
		}
	}

	if edit.extra && edit.path == path {
		object[unknownField] = schemaInteger
	}

	return object
}

// included reports whether the payload that build returns holds the field
// name at fieldPath.
func included(
	rules *schema,
	name, fieldPath string,
	set fieldSet,
	edit change,
) bool {
	if edit.remove && edit.path == fieldPath {
		return false
	}

	return set == everyField || slices.Contains(rules.Required, name)
}

// scalar returns the generated value of a field that is not an object or
// an array.
func scalar(rules *schema, path string) any {
	if value, isSet := fieldValues()[lastName(path)]; isSet {
		return value
	}

	switch {
	case rules.Enum != nil:
		return rules.Enum[firstEnumValue]
	case rules.Format == formatDateTime:
		return schemaDateTime
	case rules.Type == jsonString:
		return schemaText
	case rules.Type == jsonBoolean:
		return true
	default:
		return schemaInteger
	}
}

// fields returns every field of the object schema at path, nested fields
// included, in a stable order.
func fields(rules *schema, path string) []field {
	var result []field

	for _, name := range sortedNames(rules) {
		child := rules.Properties[name]
		fieldPath := joinField(path, name)
		item := field{
			path:     fieldPath,
			schema:   child,
			required: slices.Contains(rules.Required, name),
		}
		result = slices.Concat(
			result, []field{item}, nestedFields(child, fieldPath),
		)
	}

	return result
}

// nestedFields returns the fields inside the field at path: those of an
// object, or the first item of an array and the fields inside it.
func nestedFields(rules *schema, path string) []field {
	switch rules.Type {
	case jsonObject:
		return fields(rules, path)
	case jsonArray:
		itemPath := path + schemaFirstItem
		item := field{path: itemPath, schema: rules.Items, required: false}

		return append([]field{item}, nestedFields(rules.Items, itemPath)...)
	default:
		return nil
	}
}

// wrongType returns a JSON value that is not of the type jsonType.
func wrongType(jsonType string) any {
	switch jsonType {
	case jsonObject:
		return []any{}
	case jsonString:
		return schemaInteger
	default:
		return map[string]any{}
	}
}

// joinField returns the path of the field name inside the object at path.
func joinField(path, name string) string {
	if path == "" {
		return name
	}

	return path + fieldSeparator + name
}

// lastName returns the name of the field at path.
func lastName(path string) string {
	return path[strings.LastIndex(path, fieldSeparator)+len(fieldSeparator):]
}

// sortedNames returns the names of the properties of the schema, sorted.
func sortedNames(rules *schema) []string {
	return slices.Sorted(maps.Keys(rules.Properties))
}

// schemaNames returns the names of the schemas, without .json, sorted.
func schemaNames(t *testing.T) []string {
	t.Helper()

	paths, err := fs.Glob(os.DirFS(schemaDir), "*"+schemaExtension)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(paths))
	for index, path := range paths {
		names[index] = strings.TrimSuffix(path, schemaExtension)
	}

	return names
}

// loadSchema reads the schema with the name.
func loadSchema(t *testing.T, name string) *schema {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS(schemaDir), name+schemaExtension)
	if err != nil {
		t.Fatal(err)
	}

	var result schema

	err = json.Unmarshal(data, &result)
	if err != nil {
		t.Fatal(err)
	}

	return resolve(&result, result.Definitions)
}

// resolve returns the schema with each $ref replaced by its definition.
func resolve(rules *schema, definitions map[string]*schema) *schema {
	if name, isRef := strings.CutPrefix(rules.Ref, definitionPrefix); isRef {
		return resolve(definitions[name], definitions)
	}

	for name, property := range rules.Properties {
		rules.Properties[name] = resolve(property, definitions)
	}

	if rules.Items != nil {
		rules.Items = resolve(rules.Items, definitions)
	}

	return rules
}

// marshal returns the JSON text of value.
func marshal(t *testing.T, value any) json.RawMessage {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// normalize returns the JSON text as a value that reflect.DeepEqual can
// compare, with numbers as json.Number.
func normalize(t *testing.T, data json.RawMessage) any {
	t.Helper()

	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber()

	var value any

	err := decoder.Decode(&value)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

// schemaPayloadErrors returns every *PayloadError in err, the joined error of
// DecodePayload or EncodePayload, or fails the test.
func schemaPayloadErrors(t *testing.T, err error) []*ocpp16j.PayloadError {
	t.Helper()

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		t.Fatalf("expected joined errors, got %v", err)
	}

	causes := joined.Unwrap()
	result := make([]*ocpp16j.PayloadError, len(causes))

	for index, cause := range causes {
		payloadErr, isPayload := errors.AsType[*ocpp16j.PayloadError](cause)
		if !isPayload {
			t.Fatalf("expected a *PayloadError, got %T: %v", cause, cause)
		}

		result[index] = payloadErr
	}

	return result
}
