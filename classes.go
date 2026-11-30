package ocpp16j

import (
	"encoding/json"

	types "github.com/aasanchez/ocpp16types"
)

// Sections of OCPP 1.6 chapter 7 for the classes that a Payload holds.
const (
	sectionIdTagInfo    = "7.27"
	sectionMeterValue   = "7.33"
	sectionSampledValue = "7.43"
)

// celciusSpelling is the spelling of Celsius in the original MeterValues
// and StopTransaction schemas. Errata v1.0, item 2.1: "We advise
// implementers of an OCPP 1.6 JSON Central System to add the correct
// spelling (Celsius) to the enumeration. This way your implementation will
// support both the correct and the incorrect spellings."
//
//nolint:misspell // The errata spelling is the point of this constant.
const celciusSpelling = "Celcius"

// idTagInfoJSON is the JSON form of IdTagInfo (section 7.27).
type idTagInfoJSON struct {
	ExpiryDate  *string `json:"expiryDate,omitempty"`
	ParentIdTag *string `json:"parentIdTag,omitempty"`
	Status      string  `json:"status"`
}

// meterValueJSON is the JSON form of MeterValue (section 7.33).
type meterValueJSON struct {
	Timestamp    string             `json:"timestamp"`
	SampledValue []sampledValueJSON `json:"sampledValue"`
}

// sampledValueJSON is the JSON form of SampledValue (section 7.43).
type sampledValueJSON struct {
	Value     string  `json:"value"`
	Context   *string `json:"context,omitempty"`
	Format    *string `json:"format,omitempty"`
	Measurand *string `json:"measurand,omitempty"`
	Phase     *string `json:"phase,omitempty"`
	Location  *string `json:"location,omitempty"`
	Unit      *string `json:"unit,omitempty"`
}

// idTagInfo reads a field of type IdTagInfo (section 7.27).
func idTagInfo(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.IdTagInfo, bool) {
	obj, isObject := parent.child(path, raw, "IdTagInfo", sectionIdTagInfo)
	if !isObject {
		return types.IdTagInfo{}, false
	}

	before := obj.dec.count()
	fields := types.IdTagInfoFields{
		ExpiryDate:  optional(obj, "expiryDate", dateTime()),
		ParentIdTag: optional(obj, "parentIdTag", idToken()),
		Status: required(obj, "status", fromText(
			"AuthorizationStatus", types.ParseAuthorizationStatus,
		)),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewIdTagInfo)
}

// meterValue reads a field of type MeterValue (section 7.33).
func meterValue(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.MeterValue, bool) {
	obj, isObject := parent.child(path, raw, "MeterValue", sectionMeterValue)
	if !isObject {
		return types.MeterValue{}, false
	}

	before := obj.dec.count()
	fields := types.MeterValueFields{
		Timestamp: required(obj, "timestamp", dateTime()),
		SampledValue: required(
			obj, "sampledValue", list("SampledValue", sampledValue),
		),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewMeterValue)
}

// meterValues reads a list of MeterValue.
func meterValues() valueParser[[]types.MeterValue] {
	return list("MeterValue", meterValue)
}

// sampledValue reads a field of type SampledValue (section 7.43). It reads
// the unit "Celcius" as Celsius (errata v1.0, item 2.1).
//
//nolint:misspell // The spelling of errata v1.0, item 2.1.
func sampledValue(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.SampledValue, bool) {
	obj, isObject := parent.child(
		path, raw, "SampledValue", sectionSampledValue,
	)
	if !isObject {
		return types.SampledValue{}, false
	}

	before := obj.dec.count()
	fields := types.SampledValueFields{
		Value: required(obj, "value", text(typeString)),
		Context: optional(obj, "context", fromText(
			"ReadingContext", types.ParseReadingContext,
		)),
		Format: optional(obj, "format", fromText(
			"ValueFormat", types.ParseValueFormat,
		)),
		Measurand: optional(obj, "measurand", fromText(
			"Measurand", types.ParseMeasurand,
		)),
		Phase: optional(obj, "phase", fromText("Phase", types.ParsePhase)),
		Location: optional(obj, "location", fromText(
			"Location", types.ParseLocation,
		)),
		Unit: optional(obj, "unit", fromText("UnitOfMeasure", parseUnit)),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewSampledValue)
}

// buildClass returns the value that build makes from fields, the fields of
// the class at obj. It returns false without calling build if a field of o
// had a fault since the count before.
//
//nolint:ireturn // T is the type of the class.
func buildClass[F, T any](
	obj *object,
	before int,
	fields F,
	build func(F) (T, error),
) (T, bool) {
	if obj.dec.count() != before {
		var zero T

		return zero, false
	}

	value, err := build(fields)
	if err != nil {
		obj.dec.buildFaults(obj.path, obj.section, err)

		return value, false
	}

	return value, true
}

// parseUnit returns the UnitOfMeasure in input, and reads "Celcius" as
// Celsius (errata v1.0, item 2.1).
//
//nolint:misspell // The spelling of errata v1.0, item 2.1.
func parseUnit(input string) (types.UnitOfMeasure, error) {
	if input == celciusSpelling {
		return types.UnitOfMeasureCelsius, nil
	}

	return types.ParseUnitOfMeasure(input)
}

// encodeIdTagInfo returns the JSON form of info.
func encodeIdTagInfo(info types.IdTagInfo) idTagInfoJSON {
	return idTagInfoJSON{
		ExpiryDate:  optionalString(info.ExpiryDate()),
		ParentIdTag: optionalString(info.ParentIdTag()),
		Status:      string(info.Status()),
	}
}

// encodeMeterValueList returns the JSON form of values.
func encodeMeterValueList(values []types.MeterValue) []meterValueJSON {
	result := make([]meterValueJSON, len(values))

	for index, value := range values {
		samples := value.SampledValue()
		sampled := make([]sampledValueJSON, len(samples))

		for sampleIndex, sample := range samples {
			sampled[sampleIndex] = sampledValueJSON{
				Value:     sample.Value(),
				Context:   optionalEnum(sample.Context()),
				Format:    optionalEnum(sample.Format()),
				Measurand: optionalEnum(sample.Measurand()),
				Phase:     optionalEnum(sample.Phase()),
				Location:  optionalEnum(sample.Location()),
				Unit:      optionalEnum(sample.Unit()),
			}
		}

		result[index] = meterValueJSON{
			Timestamp:    value.Timestamp().String(),
			SampledValue: sampled,
		}
	}

	return result
}

// optionalString returns the text of value, or nil.
func optionalString[T interface{ String() string }](value *T) *string {
	if value == nil {
		return nil
	}

	result := (*value).String()

	return &result
}

// optionalEnum returns the text of the enumeration value, or nil.
func optionalEnum[E ~string](value *E) *string {
	if value == nil {
		return nil
	}

	result := string(*value)

	return &result
}

// optionalInteger returns the number in value, or nil.
func optionalInteger(value *types.Integer) *int32 {
	if value == nil {
		return nil
	}

	result := value.Value()

	return &result
}

// valueOrNil returns the value that value points to, or the zero value.
//
//nolint:ireturn // T is the type of the field.
func valueOrNil[T any](value *T) T {
	if value == nil {
		var zero T

		return zero
	}

	return *value
}
