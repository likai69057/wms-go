package service

import (
	"regexp"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: warehouse-management-system, Property 3: 箱码格式正确性
// Validates: Requirements 6.5
//
// Property: For any inbound operation, the generated box code should follow
// the format "{productCode}-{batchNo}-{sequence}" where:
// - productCode: the product code from the product table
// - batchNo: the inbound date in YYYYMMDD format
// - sequence: a 4-digit number starting from 0001

// productCodeGen generates valid product codes (alphanumeric, 3-20 chars)
func boxCodeProductCodeGen() gopter.Gen {
	return gen.IntRange(1, 999999).Map(func(n int) string {
		return "PRD" + padLeft(n, 6)
	})
}

// padLeft pads a number with leading zeros to the specified width
func padLeft(n int, width int) string {
	result := make([]byte, width)
	for i := width - 1; i >= 0; i-- {
		result[i] = byte('0' + n%10)
		n /= 10
	}
	return string(result)
}

// batchNoGen generates valid batch numbers (YYYYMMDD format)
func batchNoGen() gopter.Gen {
	// Generate year (2020-2030), month (1-12), day (1-28 to avoid invalid dates)
	return gen.IntRange(20200101, 20301231).Map(func(n int) string {
		year := n / 10000
		month := (n / 100) % 100
		day := n % 100

		// Normalize to valid date ranges
		if month < 1 {
			month = 1
		} else if month > 12 {
			month = 12
		}
		if day < 1 {
			day = 1
		} else if day > 28 {
			day = 28
		}

		return padLeft(year, 4) + padLeft(month, 2) + padLeft(day, 2)
	})
}

// sequenceGen generates valid sequence numbers (1-9999)
func sequenceGen() gopter.Gen {
	return gen.IntRange(1, 9999)
}

// TestProperty_3_BoxCodeFormat_GeneratedCodeMatchesPattern tests that
// generated box codes match the expected pattern
func TestProperty_3_BoxCodeFormat_GeneratedCodeMatchesPattern(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: For any valid product code, batch number, and sequence,
	// the generated box code should match the pattern {productCode}-{batchNo}-{sequence}
	properties.Property("Generated box code matches expected pattern", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)

			// Expected format: {productCode}-{batchNo}-{4-digit sequence}
			expectedPattern := regexp.MustCompile(`^[A-Za-z0-9]+-\d{8}-\d{4}$`)
			return expectedPattern.MatchString(code)
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_3_BoxCodeFormat_ContainsProductCode tests that
// generated box codes contain the product code
func TestProperty_3_BoxCodeFormat_ContainsProductCode(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: The generated box code should start with the product code
	properties.Property("Box code starts with product code", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)

			// The code should start with productCode followed by a hyphen
			expectedPrefix := productCode + "-"
			return len(code) > len(expectedPrefix) && code[:len(expectedPrefix)] == expectedPrefix
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_3_BoxCodeFormat_ContainsBatchNo tests that
// generated box codes contain the batch number
func TestProperty_3_BoxCodeFormat_ContainsBatchNo(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: The generated box code should contain the batch number
	properties.Property("Box code contains batch number", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)

			// The code should contain the batch number between hyphens
			expectedMiddle := "-" + batchNo + "-"
			return containsSubstring(code, expectedMiddle)
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// containsSubstring checks if a string contains a substring
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestProperty_3_BoxCodeFormat_SequenceIs4Digits tests that
// the sequence part is always 4 digits
func TestProperty_3_BoxCodeFormat_SequenceIs4Digits(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: The sequence part should always be 4 digits (zero-padded)
	properties.Property("Sequence is always 4 digits", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)

			// The last 4 characters should be digits
			if len(code) < 4 {
				return false
			}
			seqPart := code[len(code)-4:]
			for _, c := range seqPart {
				if c < '0' || c > '9' {
					return false
				}
			}
			return true
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_3_BoxCodeFormat_BatchNoIs8Digits tests that
// the batch number is always 8 digits (YYYYMMDD)
func TestProperty_3_BoxCodeFormat_BatchNoIs8Digits(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: The batch number should be 8 digits in YYYYMMDD format
	properties.Property("Batch number is 8 digits YYYYMMDD format", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)

			// Extract batch number: between first hyphen and last hyphen before sequence
			// Format: {productCode}-{batchNo}-{sequence}
			parts := splitByHyphen(code)
			if len(parts) < 3 {
				return false
			}

			// Batch number is the second-to-last part
			batchPart := parts[len(parts)-2]

			// Should be exactly 8 digits
			if len(batchPart) != 8 {
				return false
			}
			for _, c := range batchPart {
				if c < '0' || c > '9' {
					return false
				}
			}
			return true
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// splitByHyphen splits a string by hyphens
func splitByHyphen(s string) []string {
	var parts []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '-' {
			if i > start {
				parts = append(parts, s[start:i])
			}
			start = i + 1
		}
	}
	return parts
}

// TestProperty_3_BoxCodeFormat_ParseRoundTrip tests that
// parsing a generated box code returns the original components
func TestProperty_3_BoxCodeFormat_ParseRoundTrip(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: Parsing a generated box code should return the original components
	properties.Property("Parse round-trip preserves components", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)

			parsedProductCode, parsedBatchNo, parsedSequence, err := service.ParseBoxCode(code)
			if err != nil {
				return false
			}

			return parsedProductCode == productCode &&
				parsedBatchNo == batchNo &&
				parsedSequence == sequence
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_3_BoxCodeFormat_ValidateAcceptsGeneratedCodes tests that
// the validation function accepts all generated codes
func TestProperty_3_BoxCodeFormat_ValidateAcceptsGeneratedCodes(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: All generated box codes should pass validation
	properties.Property("Generated codes pass validation", prop.ForAll(
		func(productCode string, batchNo string, sequence int) bool {
			code := service.GenerateBoxCode(productCode, batchNo, sequence)
			return service.ValidateBoxCodeFormat(code)
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_3_BoxCodeFormat_UniqueForDifferentSequences tests that
// different sequences produce different box codes
func TestProperty_3_BoxCodeFormat_UniqueForDifferentSequences(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: Different sequences should produce different box codes
	properties.Property("Different sequences produce different codes", prop.ForAll(
		func(productCode string, batchNo string, seq1 int, seq2 int) bool {
			if seq1 == seq2 {
				return true // Skip if sequences are the same
			}

			code1 := service.GenerateBoxCode(productCode, batchNo, seq1)
			code2 := service.GenerateBoxCode(productCode, batchNo, seq2)

			return code1 != code2
		},
		boxCodeProductCodeGen(),
		batchNoGen(),
		sequenceGen(),
		sequenceGen(),
	))

	properties.TestingRun(t)
}
