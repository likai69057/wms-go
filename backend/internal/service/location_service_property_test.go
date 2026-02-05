package service

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// ============================================================================
// Feature: warehouse-management-system, Property 13: 库位编码格式正确性
// Validates: Requirements 3.2
//
// Property: For any created location, its code should be automatically generated
// in the format "{Zone}-{Row}-{Shelf}-{Level}" (e.g., A-01-02-03).
// ============================================================================

// locationCodeFormatRegex validates the location code format: Zone-Row-Shelf-Level
// Each component is separated by a hyphen
var locationCodeFormatRegex = regexp.MustCompile(`^[A-Za-z0-9]+-[A-Za-z0-9]+-[A-Za-z0-9]+-[A-Za-z0-9]+$`)

// zoneGen generates valid zone values (single letter or alphanumeric)
func zoneGen() gopter.Gen {
	return gen.OneConstOf("A", "B", "C", "D", "E", "F", "G", "H", "Z1", "Z2")
}

// rowGen generates valid row values (numeric strings, typically 2 digits)
func rowGen() gopter.Gen {
	return gen.IntRange(1, 99).Map(func(n int) string {
		return fmt.Sprintf("%02d", n)
	})
}

// shelfGen generates valid shelf values (numeric strings, typically 2 digits)
func shelfGen() gopter.Gen {
	return gen.IntRange(1, 99).Map(func(n int) string {
		return fmt.Sprintf("%02d", n)
	})
}

// levelGen generates valid level values (numeric strings, typically 2 digits)
func levelGen() gopter.Gen {
	return gen.IntRange(1, 99).Map(func(n int) string {
		return fmt.Sprintf("%02d", n)
	})
}

// TestProperty_13_LocationCodeFormat_GeneratedCodeMatchesFormat tests that
// the GenerateLocationCode function produces codes in the correct format
func TestProperty_13_LocationCodeFormat_GeneratedCodeMatchesFormat(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any valid zone, row, shelf, level inputs,
	// GenerateLocationCode should produce a code in format "Zone-Row-Shelf-Level"
	properties.Property("Generated location code matches format Zone-Row-Shelf-Level", prop.ForAll(
		func(zone, row, shelf, level string) bool {
			// Generate the location code
			code := model.GenerateLocationCode(zone, row, shelf, level)

			// Verify the code matches the expected format
			if !locationCodeFormatRegex.MatchString(code) {
				return false
			}

			// Verify the code contains exactly 3 hyphens (4 parts)
			parts := strings.Split(code, "-")
			if len(parts) != 4 {
				return false
			}

			// Verify each part matches the input
			return parts[0] == zone && parts[1] == row && parts[2] == shelf && parts[3] == level
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_13_LocationCodeFormat_ComponentsPreserved tests that
// the generated code preserves all input components
func TestProperty_13_LocationCodeFormat_ComponentsPreserved(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: The generated code should contain all input components in order
	properties.Property("Generated code preserves all input components", prop.ForAll(
		func(zone, row, shelf, level string) bool {
			code := model.GenerateLocationCode(zone, row, shelf, level)

			// The code should be exactly "zone-row-shelf-level"
			expected := fmt.Sprintf("%s-%s-%s-%s", zone, row, shelf, level)
			return code == expected
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_13_LocationCodeFormat_UniqueInputsProduceUniqueCodes tests that
// different inputs produce different codes
func TestProperty_13_LocationCodeFormat_UniqueInputsProduceUniqueCodes(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Different input combinations should produce different codes
	properties.Property("Different inputs produce different codes", prop.ForAll(
		func(zone1, row1, shelf1, level1, zone2, row2, shelf2, level2 string) bool {
			code1 := model.GenerateLocationCode(zone1, row1, shelf1, level1)
			code2 := model.GenerateLocationCode(zone2, row2, shelf2, level2)

			// If any input differs, codes should differ
			inputsDiffer := zone1 != zone2 || row1 != row2 || shelf1 != shelf2 || level1 != level2

			if inputsDiffer {
				return code1 != code2
			}
			// If all inputs are same, codes should be same
			return code1 == code2
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_13_LocationCodeFormat_HyphenSeparator tests that
// the code uses hyphen as separator
func TestProperty_13_LocationCodeFormat_HyphenSeparator(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: The generated code should use hyphen as separator
	properties.Property("Generated code uses hyphen as separator", prop.ForAll(
		func(zone, row, shelf, level string) bool {
			code := model.GenerateLocationCode(zone, row, shelf, level)

			// Count hyphens - should be exactly 3
			hyphenCount := strings.Count(code, "-")
			return hyphenCount == 3
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_13_LocationCodeFormat_ParseableCode tests that
// the generated code can be parsed back to its components
func TestProperty_13_LocationCodeFormat_ParseableCode(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: The generated code should be parseable back to original components
	properties.Property("Generated code is parseable back to components", prop.ForAll(
		func(zone, row, shelf, level string) bool {
			code := model.GenerateLocationCode(zone, row, shelf, level)

			// Parse the code
			parts := strings.Split(code, "-")
			if len(parts) != 4 {
				return false
			}

			// Verify parsed components match original inputs
			parsedZone := parts[0]
			parsedRow := parts[1]
			parsedShelf := parts[2]
			parsedLevel := parts[3]

			return parsedZone == zone &&
				parsedRow == row &&
				parsedShelf == shelf &&
				parsedLevel == level
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_13_LocationCodeFormat_Deterministic tests that
// the same inputs always produce the same code
func TestProperty_13_LocationCodeFormat_Deterministic(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Same inputs should always produce the same code (deterministic)
	properties.Property("Code generation is deterministic", prop.ForAll(
		func(zone, row, shelf, level string) bool {
			// Generate code multiple times with same inputs
			code1 := model.GenerateLocationCode(zone, row, shelf, level)
			code2 := model.GenerateLocationCode(zone, row, shelf, level)
			code3 := model.GenerateLocationCode(zone, row, shelf, level)

			// All should be identical
			return code1 == code2 && code2 == code3
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_13_LocationCodeFormat_NoExtraCharacters tests that
// the generated code contains only the input components and hyphens
func TestProperty_13_LocationCodeFormat_NoExtraCharacters(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: The generated code should have exact length of components + 3 hyphens
	properties.Property("Generated code has no extra characters", prop.ForAll(
		func(zone, row, shelf, level string) bool {
			code := model.GenerateLocationCode(zone, row, shelf, level)

			// Expected length = sum of component lengths + 3 hyphens
			expectedLen := len(zone) + len(row) + len(shelf) + len(level) + 3
			return len(code) == expectedLen
		},
		zoneGen(),
		rowGen(),
		shelfGen(),
		levelGen(),
	))

	properties.TestingRun(t)
}
