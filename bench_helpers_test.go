//go:build !functional && !integration

package ocpp16j_test

// Sample wire messages that the benchmarks share. They follow the
// examples of OCPP-J 1.6 sections 4.2.1 to 4.2.3.
const (
	callMinimal = `[2,"1","Heartbeat",{}]`
	callSmall   = `[2,"19223201","BootNotification",` +
		`{"chargePointVendor":"VendorX","chargePointModel":"Model1"}]`
	callMedium = `[2,"19223201","StartTransaction",` +
		`{"connectorId":1,"idTag":"RFID-ABC123","meterStart":0,` +
		`"timestamp":"2024-01-15T08:00:00Z"}]`
	callResultSmall = `[3,"19223201",{"status":"Accepted"}]`
	callErrorSmall  = `[4,"162376037","NotSupported",` +
		`"SendLocalList.req not implemented",{}]`
	invalidJSON = `not json at all`

	// sampleUniqueId is the UniqueId of the spec examples.
	sampleUniqueId = "19223201"
	// largeValueLength is the length of the string in the large payload.
	largeValueLength = 4096
)
