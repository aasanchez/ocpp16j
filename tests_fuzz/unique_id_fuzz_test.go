//go:build fuzz

package fuzz

import (
	"strings"
	"testing"

	ocpp16json "github.com/aasanchez/ocpp16j"
)

const (
	// maxUniqueIdLength is the maximum length of a UniqueId (Table 3).
	maxUniqueIdLength = 36
	// oneCharacter is the shortest valid UniqueId seed.
	oneCharacter = "a"
	// oneMore is the step from a length to the next length.
	oneMore = 1
	// nullSeed is the JSON literal null, used as a seed text.
	nullSeed = "null"
)

// FuzzNewUniqueId feeds random strings to NewUniqueId and
// verifies: never panics, accepts only valid inputs, rejects
// invalid inputs, and round-trips through String().
func FuzzNewUniqueId(f *testing.F) {
	for _, seed := range uniqueIdSeeds() {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		uniqueId, err := ocpp16json.NewUniqueId(input)

		shouldBeValid := input != "" &&
			len(input) <= maxUniqueIdLength

		if (err == nil) != shouldBeValid {
			t.Fatalf(
				"input %q (len=%d): valid=%t, err=%v",
				input, len(input), shouldBeValid, err,
			)
		}

		if err == nil && uniqueId.String() != input {
			t.Fatalf(
				"round-trip failed: %q vs %q",
				input, uniqueId.String(),
			)
		}
	})
}

// uniqueIdSeeds returns valid, boundary and special-character
// seeds for FuzzNewUniqueId.
func uniqueIdSeeds() []string {
	return []string{
		"19223201",
		"550e8400-e29b-41d4-a716-446655440000",
		oneCharacter,
		strings.Repeat(oneCharacter, maxUniqueIdLength),
		"",
		strings.Repeat(oneCharacter, maxUniqueIdLength+oneMore),
		strings.Repeat(oneCharacter, maxUniqueIdLength-oneMore),
		"id with spaces",
		"id\twith\ttabs",
		"id\nwith\nnewlines",
		"ñoño",
		"\xff\xfe invalid UTF-8",
		"\x00\x01\x02",
		nullSeed,
		"{}",
	}
}
