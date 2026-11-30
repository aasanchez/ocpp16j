package ocpp16j

import (
	"encoding/json"

	types "github.com/aasanchez/ocpp16types"
)

// Sections of OCPP 1.6 chapter 7 for KeyValue and the charging classes.
const (
	sectionKeyValue               = "7.29"
	sectionChargingProfile        = "7.8"
	sectionChargingSchedule       = "7.13"
	sectionChargingSchedulePeriod = "7.14"
)

// keyValueJSON is the JSON form of KeyValue (section 7.29).
type keyValueJSON struct {
	Key      string  `json:"key"`
	Readonly bool    `json:"readonly"`
	Value    *string `json:"value,omitempty"`
}

// chargingProfileJSON is the JSON form of ChargingProfile (section 7.8).
type chargingProfileJSON struct {
	ChargingProfileId      int32        `json:"chargingProfileId"`
	TransactionId          *int32       `json:"transactionId,omitempty"`
	StackLevel             int32        `json:"stackLevel"`
	ChargingProfilePurpose string       `json:"chargingProfilePurpose"`
	ChargingProfileKind    string       `json:"chargingProfileKind"`
	RecurrencyKind         *string      `json:"recurrencyKind,omitempty"`
	ValidFrom              *string      `json:"validFrom,omitempty"`
	ValidTo                *string      `json:"validTo,omitempty"`
	ChargingSchedule       scheduleJSON `json:"chargingSchedule"`
}

// scheduleJSON is the JSON form of ChargingSchedule (section 7.13).
type scheduleJSON struct {
	Duration               *int32       `json:"duration,omitempty"`
	StartSchedule          *string      `json:"startSchedule,omitempty"`
	ChargingRateUnit       string       `json:"chargingRateUnit"`
	ChargingSchedulePeriod []periodJSON `json:"chargingSchedulePeriod"`
	MinChargingRate        *json.Number `json:"minChargingRate,omitempty"`
}

// periodJSON is the JSON form of ChargingSchedulePeriod
// (section 7.14).
type periodJSON struct {
	StartPeriod  int32       `json:"startPeriod"`
	Limit        json.Number `json:"limit"`
	NumberPhases *int32      `json:"numberPhases,omitempty"`
}

// keyValue reads a field of type KeyValue (section 7.29).
func keyValue(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.KeyValue, bool) {
	obj, isObject := parent.child(path, raw, "KeyValue", sectionKeyValue)
	if !isObject {
		return types.KeyValue{}, false
	}

	before := obj.dec.count()
	fields := types.KeyValueFields{
		Key:      required(obj, "key", ciString50()),
		Readonly: required(obj, "readonly", boolean),
		Value:    optional(obj, "value", ciString500()),
	}
	obj.finish()

	return buildClass(obj, before, fields, alwaysValid(types.NewKeyValue))
}

// chargingProfile reads a field of type ChargingProfile (section 7.8).
func chargingProfile(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.ChargingProfile, bool) {
	obj, isObject := parent.child(
		path, raw, "ChargingProfile", sectionChargingProfile,
	)
	if !isObject {
		return types.ChargingProfile{}, false
	}

	before := obj.dec.count()
	fields := types.ChargingProfileFields{
		ChargingProfileId: required(obj, "chargingProfileId", integer),
		TransactionId:     optional(obj, "transactionId", integer),
		StackLevel:        required(obj, "stackLevel", integer),
		ChargingProfilePurpose: required(obj, "chargingProfilePurpose",
			fromText(
				"ChargingProfilePurposeType",
				types.ParseChargingProfilePurposeType,
			)),
		ChargingProfileKind: required(obj, "chargingProfileKind", fromText(
			"ChargingProfileKindType", types.ParseChargingProfileKindType,
		)),
		RecurrencyKind: optional(obj, "recurrencyKind", fromText(
			"RecurrencyKindType", types.ParseRecurrencyKindType,
		)),
		ValidFrom:        optional(obj, "validFrom", dateTime()),
		ValidTo:          optional(obj, "validTo", dateTime()),
		ChargingSchedule: required(obj, "chargingSchedule", chargingSchedule),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewChargingProfile)
}

// chargingSchedule reads a field of type ChargingSchedule (section 7.13).
func chargingSchedule(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.ChargingSchedule, bool) {
	obj, isObject := parent.child(
		path, raw, "ChargingSchedule", sectionChargingSchedule,
	)
	if !isObject {
		return types.ChargingSchedule{}, false
	}

	before := obj.dec.count()
	fields := types.ChargingScheduleFields{
		Duration:      optional(obj, "duration", integer),
		StartSchedule: optional(obj, "startSchedule", dateTime()),
		ChargingRateUnit: required(obj, "chargingRateUnit", fromText(
			"ChargingRateUnitType", types.ParseChargingRateUnitType,
		)),
		ChargingSchedulePeriod: required(obj, "chargingSchedulePeriod", list(
			"ChargingSchedulePeriod", chargingSchedulePeriod,
		)),
		MinChargingRate: optional(obj, "minChargingRate", decimal),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewChargingSchedule)
}

// chargingSchedulePeriod reads a field of type ChargingSchedulePeriod
// (section 7.14).
func chargingSchedulePeriod(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.ChargingSchedulePeriod, bool) {
	obj, isObject := parent.child(
		path, raw, "ChargingSchedulePeriod", sectionChargingSchedulePeriod,
	)
	if !isObject {
		return types.ChargingSchedulePeriod{}, false
	}

	before := obj.dec.count()
	fields := types.ChargingSchedulePeriodFields{
		StartPeriod:  required(obj, "startPeriod", integer),
		Limit:        required(obj, "limit", decimal),
		NumberPhases: optional(obj, "numberPhases", integer),
	}
	obj.finish()

	return buildClass(obj, before, fields, types.NewChargingSchedulePeriod)
}

// encodeKeyValues returns the JSON form of values.
func encodeKeyValues(values []types.KeyValue) []keyValueJSON {
	result := make([]keyValueJSON, len(values))

	for index, value := range values {
		result[index] = keyValueJSON{
			Key:      value.Key().String(),
			Readonly: value.Readonly(),
			Value:    optionalString(value.Value()),
		}
	}

	return result
}

// encodeChargingProfile returns the JSON form of profile.
func encodeChargingProfile(
	profile types.ChargingProfile,
) chargingProfileJSON {
	return chargingProfileJSON{
		ChargingProfileId:      profile.ChargingProfileId().Value(),
		TransactionId:          optionalInteger(profile.TransactionId()),
		StackLevel:             profile.StackLevel().Value(),
		ChargingProfilePurpose: string(profile.ChargingProfilePurpose()),
		ChargingProfileKind:    string(profile.ChargingProfileKind()),
		RecurrencyKind:         optionalEnum(profile.RecurrencyKind()),
		ValidFrom:              optionalString(profile.ValidFrom()),
		ValidTo:                optionalString(profile.ValidTo()),
		ChargingSchedule: encodeChargingSchedule(
			profile.ChargingSchedule(),
		),
	}
}

// encodeChargingSchedule returns the JSON form of schedule.
func encodeChargingSchedule(schedule types.ChargingSchedule) scheduleJSON {
	periods := schedule.ChargingSchedulePeriod()
	periodsJSON := make([]periodJSON, len(periods))

	for index, period := range periods {
		periodsJSON[index] = periodJSON{
			StartPeriod:  period.StartPeriod().Value(),
			Limit:        json.Number(period.Limit().String()),
			NumberPhases: optionalInteger(period.NumberPhases()),
		}
	}

	var minChargingRate *json.Number

	if rate := schedule.MinChargingRate(); rate != nil {
		number := json.Number(rate.String())
		minChargingRate = &number
	}

	return scheduleJSON{
		Duration:               optionalInteger(schedule.Duration()),
		StartSchedule:          optionalString(schedule.StartSchedule()),
		ChargingRateUnit:       string(schedule.ChargingRateUnit()),
		ChargingSchedulePeriod: periodsJSON,
		MinChargingRate:        minChargingRate,
	}
}
