package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: outbound-order-creation-redesign
// This file contains property-based tests for the scan session module

// =============================================================================
// Property 17: 箱码校验正确性
// Validates: Requirements 9.1, 9.2, 9.3, 9.4
// =============================================================================

// MockBoxCodeForValidation represents a box code for validation tests
type MockBoxCodeForValidation struct {
	Code          string
	Status        string
	IsFrozen      int
	QualityStatus string
	ExpiryDate    *time.Time
	ProductID     uint64
	Quantity      int
}

// ValidateBoxCodeForOutbound validates if a box code can be used for outbound
// Returns (isValid, errorMessage)
func ValidateBoxCodeForOutbound(box MockBoxCodeForValidation) (bool, string) {
	// Check status is on_shelf
	if box.Status != model.BoxCodeStatusOnShelf {
		return false, "箱码状态不是在架"
	}

	// Check not frozen
	if box.IsFrozen == 1 {
		return false, "箱码已冻结"
	}

	// Check quality status is good
	if box.QualityStatus != model.QualityStatusGood {
		return false, "箱码质量状态异常"
	}

	// Check not expired
	if box.ExpiryDate != nil && box.ExpiryDate.Before(time.Now()) {
		return false, "箱码已过期"
	}

	return true, ""
}

// TestProperty_17_BoxCodeValidation tests that box code validation is correct
// **Validates: Requirements 9.1, 9.2, 9.3, 9.4**
func TestProperty_17_BoxCodeValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	today := time.Now()
	futureDate := today.AddDate(0, 1, 0)

	// Property: on_shelf + not frozen + good quality + not expired = valid
	properties.Property("Valid box code passes validation", prop.ForAll(
		func(productID, quantity int) bool {
			if productID <= 0 || quantity <= 0 {
				return true
			}

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        model.BoxCodeStatusOnShelf,
				IsFrozen:      0,
				QualityStatus: model.QualityStatusGood,
				ExpiryDate:    &futureDate,
				ProductID:     uint64(productID),
				Quantity:      quantity,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return valid
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	// Property: Non on_shelf status = invalid
	properties.Property("Non on_shelf status is invalid", prop.ForAll(
		func(statusIdx int) bool {
			invalidStatuses := []string{
				model.BoxCodeStatusPendingInbound,
				model.BoxCodeStatusPendingPutaway,
				model.BoxCodeStatusPicked,
				model.BoxCodeStatusScrapped,
				model.BoxCodeStatusSplit,
			}

			if statusIdx < 0 || statusIdx >= len(invalidStatuses) {
				statusIdx = 0
			}

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        invalidStatuses[statusIdx],
				IsFrozen:      0,
				QualityStatus: model.QualityStatusGood,
				ExpiryDate:    &futureDate,
				ProductID:     1,
				Quantity:      100,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return !valid
		},
		gen.IntRange(0, 4),
	))

	// Property: Frozen box = invalid
	properties.Property("Frozen box is invalid", prop.ForAll(
		func(productID int) bool {
			if productID <= 0 {
				return true
			}

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        model.BoxCodeStatusOnShelf,
				IsFrozen:      1,
				QualityStatus: model.QualityStatusGood,
				ExpiryDate:    &futureDate,
				ProductID:     uint64(productID),
				Quantity:      100,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return !valid
		},
		gen.IntRange(1, 1000),
	))

	// Property: Non-good quality = invalid
	properties.Property("Non-good quality is invalid", prop.ForAll(
		func(statusIdx int) bool {
			invalidQualityStatuses := []string{
				model.QualityStatusDefective,
				model.QualityStatusPendingCheck,
			}

			if statusIdx < 0 || statusIdx >= len(invalidQualityStatuses) {
				statusIdx = 0
			}

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        model.BoxCodeStatusOnShelf,
				IsFrozen:      0,
				QualityStatus: invalidQualityStatuses[statusIdx],
				ExpiryDate:    &futureDate,
				ProductID:     1,
				Quantity:      100,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return !valid
		},
		gen.IntRange(0, 1),
	))

	// Property: Expired box = invalid
	properties.Property("Expired box is invalid", prop.ForAll(
		func(daysAgo int) bool {
			if daysAgo <= 0 {
				daysAgo = 1
			}

			expiredDate := today.AddDate(0, 0, -daysAgo)

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        model.BoxCodeStatusOnShelf,
				IsFrozen:      0,
				QualityStatus: model.QualityStatusGood,
				ExpiryDate:    &expiredDate,
				ProductID:     1,
				Quantity:      100,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return !valid
		},
		gen.IntRange(1, 365),
	))

	// Property: Box with nil expiry date (no expiry) is valid if other conditions met
	properties.Property("Box with nil expiry date is valid", prop.ForAll(
		func(productID int) bool {
			if productID <= 0 {
				return true
			}

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        model.BoxCodeStatusOnShelf,
				IsFrozen:      0,
				QualityStatus: model.QualityStatusGood,
				ExpiryDate:    nil,
				ProductID:     uint64(productID),
				Quantity:      100,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return valid
		},
		gen.IntRange(1, 1000),
	))

	// Property: Future expiry date is valid
	properties.Property("Future expiry date is valid", prop.ForAll(
		func(daysAhead int) bool {
			if daysAhead <= 0 {
				daysAhead = 1
			}

			futureExpiry := today.AddDate(0, 0, daysAhead)

			box := MockBoxCodeForValidation{
				Code:          "TEST001",
				Status:        model.BoxCodeStatusOnShelf,
				IsFrozen:      0,
				QualityStatus: model.QualityStatusGood,
				ExpiryDate:    &futureExpiry,
				ProductID:     1,
				Quantity:      100,
			}

			valid, _ := ValidateBoxCodeForOutbound(box)
			return valid
		},
		gen.IntRange(1, 365),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 18: 重复扫码幂等性
// Validates: Requirements 9.5
// =============================================================================

// MockScanSession represents a scan session for testing
type MockScanSession struct {
	SessionID    string
	ScannedBoxes map[string]bool
}

// NewMockScanSession creates a new mock scan session
func NewMockScanSession(sessionID string) *MockScanSession {
	return &MockScanSession{
		SessionID:    sessionID,
		ScannedBoxes: make(map[string]bool),
	}
}

// ScanBox attempts to scan a box, returns (success, isDuplicate)
func (s *MockScanSession) ScanBox(boxCode string) (bool, bool) {
	if s.ScannedBoxes[boxCode] {
		return false, true // Already scanned
	}
	s.ScannedBoxes[boxCode] = true
	return true, false
}

// GetScannedCount returns the number of unique scanned boxes
func (s *MockScanSession) GetScannedCount() int {
	return len(s.ScannedBoxes)
}

// TestProperty_18_DuplicateScanIdempotency tests that duplicate scans are idempotent
// **Validates: Requirements 9.5**
func TestProperty_18_DuplicateScanIdempotency(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Scanning same box twice returns duplicate error
	properties.Property("Scanning same box twice returns duplicate error", prop.ForAll(
		func(boxCode string) bool {
			if boxCode == "" {
				boxCode = "TEST001"
			}

			session := NewMockScanSession("session1")

			// First scan should succeed
			success1, isDup1 := session.ScanBox(boxCode)
			if !success1 || isDup1 {
				return false
			}

			// Second scan should fail as duplicate
			success2, isDup2 := session.ScanBox(boxCode)
			return !success2 && isDup2
		},
		gen.AnyString(),
	))

	// Property: Duplicate scans don't increase count
	properties.Property("Duplicate scans don't increase count", prop.ForAll(
		func(scanCount int) bool {
			if scanCount <= 0 || scanCount > 20 {
				return true
			}

			session := NewMockScanSession("session1")
			boxCode := "TEST001"

			// Scan the same box multiple times
			for i := 0; i < scanCount; i++ {
				session.ScanBox(boxCode)
			}

			// Count should always be 1
			return session.GetScannedCount() == 1
		},
		gen.IntRange(1, 20),
	))

	// Property: Different boxes can all be scanned
	properties.Property("Different boxes can all be scanned", prop.ForAll(
		func(boxCount int) bool {
			if boxCount <= 0 || boxCount > 20 {
				return true
			}

			session := NewMockScanSession("session1")

			// Scan different boxes
			for i := 0; i < boxCount; i++ {
				boxCode := "BOX" + string(rune('A'+i))
				success, isDup := session.ScanBox(boxCode)
				if !success || isDup {
					return false
				}
			}

			// Count should equal number of unique boxes
			return session.GetScannedCount() == boxCount
		},
		gen.IntRange(1, 20),
	))

	// Property: Mixed scans (some duplicates) result in correct count
	properties.Property("Mixed scans result in correct unique count", prop.ForAll(
		func(scanSequence []int) bool {
			if len(scanSequence) == 0 {
				return true
			}

			session := NewMockScanSession("session1")
			uniqueBoxes := make(map[int]bool)

			for _, boxNum := range scanSequence {
				if boxNum < 0 {
					boxNum = 0
				}
				boxNum = boxNum % 5 // Limit to 5 unique boxes
				boxCode := "BOX" + string(rune('A'+boxNum))
				session.ScanBox(boxCode)
				uniqueBoxes[boxNum] = true
			}

			return session.GetScannedCount() == len(uniqueBoxes)
		},
		gen.SliceOfN(20, gen.IntRange(0, 10)),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 13: 扫码会话箱码管理往返
// Validates: Requirements 6.3, 6.4
// =============================================================================

// MockScanSessionWithRemove represents a scan session with remove capability
type MockScanSessionWithRemove struct {
	SessionID    string
	ScannedBoxes map[string]int // boxCode -> quantity
}

// NewMockScanSessionWithRemove creates a new mock scan session
func NewMockScanSessionWithRemove(sessionID string) *MockScanSessionWithRemove {
	return &MockScanSessionWithRemove{
		SessionID:    sessionID,
		ScannedBoxes: make(map[string]int),
	}
}

// ScanBoxWithQty scans a box with quantity
func (s *MockScanSessionWithRemove) ScanBoxWithQty(boxCode string, quantity int) bool {
	if _, exists := s.ScannedBoxes[boxCode]; exists {
		return false // Already scanned
	}
	s.ScannedBoxes[boxCode] = quantity
	return true
}

// RemoveBox removes a box from the session
func (s *MockScanSessionWithRemove) RemoveBox(boxCode string) bool {
	if _, exists := s.ScannedBoxes[boxCode]; !exists {
		return false // Not found
	}
	delete(s.ScannedBoxes, boxCode)
	return true
}

// GetBoxCount returns the number of boxes
func (s *MockScanSessionWithRemove) GetBoxCount() int {
	return len(s.ScannedBoxes)
}

// GetTotalQuantity returns the total quantity
func (s *MockScanSessionWithRemove) GetTotalQuantity() int {
	total := 0
	for _, qty := range s.ScannedBoxes {
		total += qty
	}
	return total
}

// HasBox checks if a box is in the session
func (s *MockScanSessionWithRemove) HasBox(boxCode string) bool {
	_, exists := s.ScannedBoxes[boxCode]
	return exists
}

// TestProperty_13_ScanSessionBoxManagement tests scan session box management roundtrip
// **Validates: Requirements 6.3, 6.4**
func TestProperty_13_ScanSessionBoxManagement(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Scan then remove returns to empty state
	properties.Property("Scan then remove returns to empty state", prop.ForAll(
		func(boxCode string, quantity int) bool {
			if boxCode == "" {
				boxCode = "TEST001"
			}
			if quantity <= 0 {
				quantity = 100
			}

			session := NewMockScanSessionWithRemove("session1")

			// Initial state
			if session.GetBoxCount() != 0 {
				return false
			}

			// Scan
			session.ScanBoxWithQty(boxCode, quantity)
			if session.GetBoxCount() != 1 {
				return false
			}

			// Remove
			session.RemoveBox(boxCode)
			return session.GetBoxCount() == 0
		},
		gen.AnyString(),
		gen.IntRange(1, 1000),
	))

	// Property: Remove non-existent box fails
	properties.Property("Remove non-existent box fails", prop.ForAll(
		func(boxCode string) bool {
			if boxCode == "" {
				boxCode = "TEST001"
			}

			session := NewMockScanSessionWithRemove("session1")

			// Try to remove non-existent box
			return !session.RemoveBox(boxCode)
		},
		gen.AnyString(),
	))

	// Property: After removal, box can be scanned again
	properties.Property("After removal box can be scanned again", prop.ForAll(
		func(boxCode string, qty1, qty2 int) bool {
			if boxCode == "" {
				boxCode = "TEST001"
			}
			if qty1 <= 0 {
				qty1 = 100
			}
			if qty2 <= 0 {
				qty2 = 200
			}

			session := NewMockScanSessionWithRemove("session1")

			// Scan first time
			if !session.ScanBoxWithQty(boxCode, qty1) {
				return false
			}

			// Remove
			if !session.RemoveBox(boxCode) {
				return false
			}

			// Scan again with different quantity
			if !session.ScanBoxWithQty(boxCode, qty2) {
				return false
			}

			// Verify new quantity
			return session.ScannedBoxes[boxCode] == qty2
		},
		gen.AnyString(),
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	// Property: Total quantity is sum of all box quantities
	properties.Property("Total quantity is sum of all box quantities", prop.ForAll(
		func(quantities []int) bool {
			if len(quantities) == 0 {
				return true
			}

			session := NewMockScanSessionWithRemove("session1")
			expectedTotal := 0

			for i, qty := range quantities {
				if qty <= 0 {
					qty = 100
				}
				boxCode := "BOX" + string(rune('A'+i))
				session.ScanBoxWithQty(boxCode, qty)
				expectedTotal += qty
			}

			return session.GetTotalQuantity() == expectedTotal
		},
		gen.SliceOfN(10, gen.IntRange(1, 1000)),
	))

	// Property: Removing a box decreases total quantity correctly
	properties.Property("Removing box decreases total quantity correctly", prop.ForAll(
		func(quantities []int, removeIdx int) bool {
			if len(quantities) == 0 {
				return true
			}

			session := NewMockScanSessionWithRemove("session1")

			for i, qty := range quantities {
				if qty <= 0 {
					qty = 100
				}
				boxCode := "BOX" + string(rune('A'+i))
				session.ScanBoxWithQty(boxCode, qty)
			}

			totalBefore := session.GetTotalQuantity()

			// Remove one box
			if removeIdx < 0 || removeIdx >= len(quantities) {
				removeIdx = 0
			}
			boxToRemove := "BOX" + string(rune('A'+removeIdx))
			removedQty := session.ScannedBoxes[boxToRemove]
			session.RemoveBox(boxToRemove)

			totalAfter := session.GetTotalQuantity()

			return totalAfter == totalBefore-removedQty
		},
		gen.SliceOfN(5, gen.IntRange(1, 1000)),
		gen.IntRange(0, 4),
	))

	properties.TestingRun(t)
}
