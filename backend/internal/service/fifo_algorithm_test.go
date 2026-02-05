package service

import (
	"sort"
	"testing"
	"time"
)

// TestFIFOSortingPriority tests the FIFO sorting priority
// Priority: 1. Near-expiry boxes, 2. Earlier batch, 3. Earlier creation time
func TestFIFOSortingPriority(t *testing.T) {
	today := time.Now().Truncate(24 * time.Hour)
	warningDays := 30
	nearExpiryDate := today.AddDate(0, 0, warningDays)

	type testBox struct {
		code         string
		expiryDate   *time.Time
		batchNo      string
		createdAt    time.Time
		isNearExpiry bool
	}

	// Helper to create expiry date pointer
	makeExpiry := func(days int) *time.Time {
		d := today.AddDate(0, 0, days)
		return &d
	}

	tests := []struct {
		name     string
		boxes    []testBox
		expected []string // expected order of box codes
	}{
		{
			name: "near expiry first",
			boxes: []testBox{
				{code: "BOX1", expiryDate: makeExpiry(60), batchNo: "B001", createdAt: today},
				{code: "BOX2", expiryDate: makeExpiry(15), batchNo: "B002", createdAt: today}, // near expiry
			},
			expected: []string{"BOX2", "BOX1"},
		},
		{
			name: "same expiry status - earlier batch first",
			boxes: []testBox{
				{code: "BOX1", expiryDate: makeExpiry(60), batchNo: "B003", createdAt: today},
				{code: "BOX2", expiryDate: makeExpiry(60), batchNo: "B001", createdAt: today},
				{code: "BOX3", expiryDate: makeExpiry(60), batchNo: "B002", createdAt: today},
			},
			expected: []string{"BOX2", "BOX3", "BOX1"},
		},
		{
			name: "same batch - earlier creation first",
			boxes: []testBox{
				{code: "BOX1", expiryDate: makeExpiry(60), batchNo: "B001", createdAt: today.AddDate(0, 0, -1)},
				{code: "BOX2", expiryDate: makeExpiry(60), batchNo: "B001", createdAt: today.AddDate(0, 0, -3)},
				{code: "BOX3", expiryDate: makeExpiry(60), batchNo: "B001", createdAt: today.AddDate(0, 0, -2)},
			},
			expected: []string{"BOX2", "BOX3", "BOX1"},
		},
		{
			name: "no expiry date - sort by batch and creation",
			boxes: []testBox{
				{code: "BOX1", expiryDate: nil, batchNo: "B002", createdAt: today},
				{code: "BOX2", expiryDate: nil, batchNo: "B001", createdAt: today},
			},
			expected: []string{"BOX2", "BOX1"},
		},
		{
			name: "mixed expiry - near expiry always first",
			boxes: []testBox{
				{code: "BOX1", expiryDate: nil, batchNo: "B001", createdAt: today.AddDate(0, 0, -10)},
				{code: "BOX2", expiryDate: makeExpiry(20), batchNo: "B003", createdAt: today}, // near expiry
				{code: "BOX3", expiryDate: makeExpiry(90), batchNo: "B002", createdAt: today.AddDate(0, 0, -5)},
			},
			expected: []string{"BOX2", "BOX1", "BOX3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Sort boxes using FIFO algorithm
			boxes := make([]testBox, len(tt.boxes))
			copy(boxes, tt.boxes)

			sort.Slice(boxes, func(i, j int) bool {
				// Priority 1: Near-expiry boxes first
				iNearExpiry := boxes[i].expiryDate != nil && boxes[i].expiryDate.Before(nearExpiryDate)
				jNearExpiry := boxes[j].expiryDate != nil && boxes[j].expiryDate.Before(nearExpiryDate)

				if iNearExpiry != jNearExpiry {
					return iNearExpiry // near expiry comes first
				}

				// Priority 2: Earlier batch number
				if boxes[i].batchNo != boxes[j].batchNo {
					return boxes[i].batchNo < boxes[j].batchNo
				}

				// Priority 3: Earlier creation time
				return boxes[i].createdAt.Before(boxes[j].createdAt)
			})

			// Verify order
			for i, box := range boxes {
				if box.code != tt.expected[i] {
					t.Errorf("position %d: got %s, want %s", i, box.code, tt.expected[i])
				}
			}
		})
	}
}

// TestAccumulateQuantity tests the quantity accumulation logic
func TestAccumulateQuantity(t *testing.T) {
	type box struct {
		code     string
		quantity int
	}

	tests := []struct {
		name          string
		boxes         []box
		requiredQty   int
		expectedBoxes []string
	}{
		{
			name: "exact match single box",
			boxes: []box{
				{code: "BOX1", quantity: 100},
			},
			requiredQty:   100,
			expectedBoxes: []string{"BOX1"},
		},
		{
			name: "need multiple boxes",
			boxes: []box{
				{code: "BOX1", quantity: 50},
				{code: "BOX2", quantity: 50},
				{code: "BOX3", quantity: 50},
			},
			requiredQty:   100,
			expectedBoxes: []string{"BOX1", "BOX2"},
		},
		{
			name: "first box exceeds requirement",
			boxes: []box{
				{code: "BOX1", quantity: 200},
				{code: "BOX2", quantity: 100},
			},
			requiredQty:   50,
			expectedBoxes: []string{"BOX1"},
		},
		{
			name: "need all boxes",
			boxes: []box{
				{code: "BOX1", quantity: 30},
				{code: "BOX2", quantity: 30},
				{code: "BOX3", quantity: 40},
			},
			requiredQty:   100,
			expectedBoxes: []string{"BOX1", "BOX2", "BOX3"},
		},
		{
			name: "insufficient stock",
			boxes: []box{
				{code: "BOX1", quantity: 30},
				{code: "BOX2", quantity: 30},
			},
			requiredQty:   100,
			expectedBoxes: []string{"BOX1", "BOX2"}, // return all available
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result []string
			accumulated := 0

			for _, box := range tt.boxes {
				if accumulated >= tt.requiredQty {
					break
				}
				result = append(result, box.code)
				accumulated += box.quantity
			}

			if len(result) != len(tt.expectedBoxes) {
				t.Errorf("got %d boxes, want %d boxes", len(result), len(tt.expectedBoxes))
				return
			}

			for i, code := range result {
				if code != tt.expectedBoxes[i] {
					t.Errorf("position %d: got %s, want %s", i, code, tt.expectedBoxes[i])
				}
			}
		})
	}
}

// TestBoxCodeFiltering tests the box code filtering logic
func TestBoxCodeFiltering(t *testing.T) {
	today := time.Now().Truncate(24 * time.Hour)

	type box struct {
		code          string
		status        string
		isFrozen      bool
		qualityStatus string
		quantity      int
		expiryDate    *time.Time
	}

	// Helper to create expiry date pointer
	makeExpiry := func(days int) *time.Time {
		d := today.AddDate(0, 0, days)
		return &d
	}

	tests := []struct {
		name     string
		boxes    []box
		expected []string // expected box codes that pass filter
	}{
		{
			name: "filter frozen boxes",
			boxes: []box{
				{code: "BOX1", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX2", status: "on_shelf", isFrozen: true, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
			},
			expected: []string{"BOX1"},
		},
		{
			name: "filter non-on_shelf status",
			boxes: []box{
				{code: "BOX1", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX2", status: "picked", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX3", status: "shipped", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
			},
			expected: []string{"BOX1"},
		},
		{
			name: "filter bad quality",
			boxes: []box{
				{code: "BOX1", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX2", status: "on_shelf", isFrozen: false, qualityStatus: "pending", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX3", status: "on_shelf", isFrozen: false, qualityStatus: "defective", quantity: 100, expiryDate: makeExpiry(30)},
			},
			expected: []string{"BOX1"},
		},
		{
			name: "filter expired boxes",
			boxes: []box{
				{code: "BOX1", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX2", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(-1)}, // expired
			},
			expected: []string{"BOX1"},
		},
		{
			name: "filter zero quantity",
			boxes: []box{
				{code: "BOX1", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
				{code: "BOX2", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 0, expiryDate: makeExpiry(30)},
			},
			expected: []string{"BOX1"},
		},
		{
			name: "no expiry date is valid",
			boxes: []box{
				{code: "BOX1", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: nil},
				{code: "BOX2", status: "on_shelf", isFrozen: false, qualityStatus: "good", quantity: 100, expiryDate: makeExpiry(30)},
			},
			expected: []string{"BOX1", "BOX2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result []string

			for _, box := range tt.boxes {
				// Apply filters
				if box.status != "on_shelf" {
					continue
				}
				if box.isFrozen {
					continue
				}
				if box.qualityStatus != "good" {
					continue
				}
				if box.quantity <= 0 {
					continue
				}
				if box.expiryDate != nil && box.expiryDate.Before(today) {
					continue
				}

				result = append(result, box.code)
			}

			if len(result) != len(tt.expected) {
				t.Errorf("got %d boxes, want %d boxes", len(result), len(tt.expected))
				return
			}

			for i, code := range result {
				if code != tt.expected[i] {
					t.Errorf("position %d: got %s, want %s", i, code, tt.expected[i])
				}
			}
		})
	}
}

// TestPickQuantityValidation tests pick quantity validation
func TestPickQuantityValidation(t *testing.T) {
	tests := []struct {
		name           string
		requiredQty    int
		pickedQty      int
		pickQty        int
		expectedValid  bool
		expectedReason string
	}{
		{
			name:          "valid pick within remaining",
			requiredQty:   100,
			pickedQty:     50,
			pickQty:       30,
			expectedValid: true,
		},
		{
			name:          "valid pick exact remaining",
			requiredQty:   100,
			pickedQty:     50,
			pickQty:       50,
			expectedValid: true,
		},
		{
			name:           "invalid pick exceeds remaining",
			requiredQty:    100,
			pickedQty:      50,
			pickQty:        60,
			expectedValid:  false,
			expectedReason: "exceeds remaining",
		},
		{
			name:           "invalid zero pick",
			requiredQty:    100,
			pickedQty:      0,
			pickQty:        0,
			expectedValid:  false,
			expectedReason: "zero quantity",
		},
		{
			name:           "invalid negative pick",
			requiredQty:    100,
			pickedQty:      0,
			pickQty:        -10,
			expectedValid:  false,
			expectedReason: "negative quantity",
		},
		{
			name:           "already fully picked",
			requiredQty:    100,
			pickedQty:      100,
			pickQty:        10,
			expectedValid:  false,
			expectedReason: "already fully picked",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			remainingQty := tt.requiredQty - tt.pickedQty
			var valid bool
			var reason string

			if tt.pickQty <= 0 {
				valid = false
				if tt.pickQty < 0 {
					reason = "negative quantity"
				} else {
					reason = "zero quantity"
				}
			} else if remainingQty <= 0 {
				valid = false
				reason = "already fully picked"
			} else if tt.pickQty > remainingQty {
				valid = false
				reason = "exceeds remaining"
			} else {
				valid = true
			}

			if valid != tt.expectedValid {
				t.Errorf("valid = %v, want %v", valid, tt.expectedValid)
			}
			if !valid && reason != tt.expectedReason {
				t.Errorf("reason = %q, want %q", reason, tt.expectedReason)
			}
		})
	}
}
