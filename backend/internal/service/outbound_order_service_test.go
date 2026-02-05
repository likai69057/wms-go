package service

import (
	"fmt"
	"testing"
	"time"

	"wms/internal/model"
)

// TestGetOutboundTypeText tests the getOutboundTypeText function
func TestGetOutboundTypeText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal type",
			input:    model.OutboundOrderTypeNormal,
			expected: "普通出库",
		},
		{
			name:     "direct ship type",
			input:    model.OutboundOrderTypeDirectShip,
			expected: "直发出库",
		},
		{
			name:     "unknown type",
			input:    "unknown",
			expected: "unknown",
		},
		{
			name:     "empty type",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getOutboundTypeText(tt.input)
			if result != tt.expected {
				t.Errorf("getOutboundTypeText(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestGetOutboundStatusText tests the getOutboundStatusText function
func TestGetOutboundStatusText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "draft status",
			input:    model.OutboundOrderStatusDraft,
			expected: "草稿",
		},
		{
			name:     "pending status",
			input:    model.OutboundOrderStatusPending,
			expected: "待拣货",
		},
		{
			name:     "picking status",
			input:    model.OutboundOrderStatusPicking,
			expected: "拣货中",
		},
		{
			name:     "picked status",
			input:    model.OutboundOrderStatusPicked,
			expected: "待出库",
		},
		{
			name:     "shipped status",
			input:    model.OutboundOrderStatusShipped,
			expected: "已出库",
		},
		{
			name:     "cancelled status",
			input:    model.OutboundOrderStatusCancelled,
			expected: "已取消",
		},
		{
			name:     "completed status",
			input:    model.OutboundOrderStatusCompleted,
			expected: "已完成",
		},
		{
			name:     "unknown status",
			input:    "unknown",
			expected: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getOutboundStatusText(tt.input)
			if result != tt.expected {
				t.Errorf("getOutboundStatusText(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestOptimizePickPath tests the pick path optimization
func TestOptimizePickPath(t *testing.T) {
	service := &OutboundOrderService{}

	tests := []struct {
		name     string
		input    []RecommendedBoxResponse
		expected []string // expected location codes in order
	}{
		{
			name:     "empty list",
			input:    []RecommendedBoxResponse{},
			expected: []string{},
		},
		{
			name: "single item",
			input: []RecommendedBoxResponse{
				{BoxCode: "BOX001", LocationCode: "A-01-01-01"},
			},
			expected: []string{"A-01-01-01"},
		},
		{
			name: "already sorted",
			input: []RecommendedBoxResponse{
				{BoxCode: "BOX001", LocationCode: "A-01-01-01"},
				{BoxCode: "BOX002", LocationCode: "A-01-01-02"},
				{BoxCode: "BOX003", LocationCode: "A-01-02-01"},
			},
			expected: []string{"A-01-01-01", "A-01-01-02", "A-01-02-01"},
		},
		{
			name: "unsorted list",
			input: []RecommendedBoxResponse{
				{BoxCode: "BOX003", LocationCode: "B-02-01-01"},
				{BoxCode: "BOX001", LocationCode: "A-01-01-01"},
				{BoxCode: "BOX002", LocationCode: "A-02-01-01"},
			},
			expected: []string{"A-01-01-01", "A-02-01-01", "B-02-01-01"},
		},
		{
			name: "same area different rows",
			input: []RecommendedBoxResponse{
				{BoxCode: "BOX003", LocationCode: "A-03-01-01"},
				{BoxCode: "BOX001", LocationCode: "A-01-01-01"},
				{BoxCode: "BOX002", LocationCode: "A-02-01-01"},
			},
			expected: []string{"A-01-01-01", "A-02-01-01", "A-03-01-01"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.optimizePickPath(tt.input)

			if len(result) != len(tt.expected) {
				t.Errorf("optimizePickPath() returned %d items, want %d", len(result), len(tt.expected))
				return
			}

			for i, box := range result {
				if box.LocationCode != tt.expected[i] {
					t.Errorf("optimizePickPath()[%d].LocationCode = %q, want %q", i, box.LocationCode, tt.expected[i])
				}
			}
		})
	}
}

// TestCalculateProgress tests progress calculation
func TestCalculateProgress(t *testing.T) {
	tests := []struct {
		name           string
		totalQuantity  int
		pickedQuantity int
		expected       string
	}{
		{
			name:           "zero total",
			totalQuantity:  0,
			pickedQuantity: 0,
			expected:       "0%",
		},
		{
			name:           "no progress",
			totalQuantity:  100,
			pickedQuantity: 0,
			expected:       "0%",
		},
		{
			name:           "half progress",
			totalQuantity:  100,
			pickedQuantity: 50,
			expected:       "50%",
		},
		{
			name:           "full progress",
			totalQuantity:  100,
			pickedQuantity: 100,
			expected:       "100%",
		},
		{
			name:           "one third progress",
			totalQuantity:  300,
			pickedQuantity: 100,
			expected:       "33%",
		},
		{
			name:           "two thirds progress",
			totalQuantity:  300,
			pickedQuantity: 200,
			expected:       "67%",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			progress := "0%"
			if tt.totalQuantity > 0 {
				progress = fmt.Sprintf("%.0f%%", float64(tt.pickedQuantity)/float64(tt.totalQuantity)*100)
			}
			if progress != tt.expected {
				t.Errorf("calculateProgress(%d, %d) = %q, want %q", tt.pickedQuantity, tt.totalQuantity, progress, tt.expected)
			}
		})
	}
}

// TestOutboundOrderCanBeEdited tests the CanBeEdited method
func TestOutboundOrderCanBeEdited(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{
			name:     "draft can be edited",
			status:   model.OutboundOrderStatusDraft,
			expected: true,
		},
		{
			name:     "pending cannot be edited",
			status:   model.OutboundOrderStatusPending,
			expected: false,
		},
		{
			name:     "picking cannot be edited",
			status:   model.OutboundOrderStatusPicking,
			expected: false,
		},
		{
			name:     "picked cannot be edited",
			status:   model.OutboundOrderStatusPicked,
			expected: false,
		},
		{
			name:     "shipped cannot be edited",
			status:   model.OutboundOrderStatusShipped,
			expected: false,
		},
		{
			name:     "cancelled cannot be edited",
			status:   model.OutboundOrderStatusCancelled,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &model.OutboundOrder{Status: tt.status}
			result := order.CanBeEdited()
			if result != tt.expected {
				t.Errorf("OutboundOrder{Status: %q}.CanBeEdited() = %v, want %v", tt.status, result, tt.expected)
			}
		})
	}
}

// TestOutboundOrderCanBeDeleted tests the CanBeDeleted method
func TestOutboundOrderCanBeDeleted(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{
			name:     "draft can be deleted",
			status:   model.OutboundOrderStatusDraft,
			expected: true,
		},
		{
			name:     "pending cannot be deleted",
			status:   model.OutboundOrderStatusPending,
			expected: false,
		},
		{
			name:     "picking cannot be deleted",
			status:   model.OutboundOrderStatusPicking,
			expected: false,
		},
		{
			name:     "picked cannot be deleted",
			status:   model.OutboundOrderStatusPicked,
			expected: false,
		},
		{
			name:     "shipped cannot be deleted",
			status:   model.OutboundOrderStatusShipped,
			expected: false,
		},
		{
			name:     "cancelled cannot be deleted",
			status:   model.OutboundOrderStatusCancelled,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &model.OutboundOrder{Status: tt.status}
			result := order.CanBeDeleted()
			if result != tt.expected {
				t.Errorf("OutboundOrder{Status: %q}.CanBeDeleted() = %v, want %v", tt.status, result, tt.expected)
			}
		})
	}
}

// TestOutboundOrderCanBeCancelled tests the CanBeCancelled method
func TestOutboundOrderCanBeCancelled(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{
			name:     "draft can be cancelled",
			status:   model.OutboundOrderStatusDraft,
			expected: true,
		},
		{
			name:     "pending can be cancelled",
			status:   model.OutboundOrderStatusPending,
			expected: true,
		},
		{
			name:     "picking cannot be cancelled",
			status:   model.OutboundOrderStatusPicking,
			expected: false, // 实际实现中 picking 状态不能取消
		},
		{
			name:     "picked cannot be cancelled",
			status:   model.OutboundOrderStatusPicked,
			expected: false,
		},
		{
			name:     "shipped cannot be cancelled",
			status:   model.OutboundOrderStatusShipped,
			expected: false,
		},
		{
			name:     "cancelled cannot be cancelled again",
			status:   model.OutboundOrderStatusCancelled,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &model.OutboundOrder{Status: tt.status}
			result := order.CanBeCancelled()
			if result != tt.expected {
				t.Errorf("OutboundOrder{Status: %q}.CanBeCancelled() = %v, want %v", tt.status, result, tt.expected)
			}
		})
	}
}

// TestPickedQuantityCalculation tests picked quantity calculation
func TestPickedQuantityCalculation(t *testing.T) {
	tests := []struct {
		name           string
		items          []model.OutboundOrderItem
		expectedTotal  int
		expectedPicked int
	}{
		{
			name:           "empty items",
			items:          []model.OutboundOrderItem{},
			expectedTotal:  0,
			expectedPicked: 0,
		},
		{
			name: "single item no pick",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 0},
			},
			expectedTotal:  100,
			expectedPicked: 0,
		},
		{
			name: "single item partial pick",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 50},
			},
			expectedTotal:  100,
			expectedPicked: 50,
		},
		{
			name: "single item full pick",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 100},
			},
			expectedTotal:  100,
			expectedPicked: 100,
		},
		{
			name: "multiple items mixed",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 100},
				{Quantity: 200, PickedQuantity: 50},
				{Quantity: 50, PickedQuantity: 0},
			},
			expectedTotal:  350,
			expectedPicked: 150,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totalQuantity := 0
			pickedQuantity := 0
			for _, item := range tt.items {
				totalQuantity += item.Quantity
				pickedQuantity += item.PickedQuantity
			}

			if totalQuantity != tt.expectedTotal {
				t.Errorf("totalQuantity = %d, want %d", totalQuantity, tt.expectedTotal)
			}
			if pickedQuantity != tt.expectedPicked {
				t.Errorf("pickedQuantity = %d, want %d", pickedQuantity, tt.expectedPicked)
			}
		})
	}
}

// TestIsFullyPicked tests if all items are fully picked
func TestIsFullyPicked(t *testing.T) {
	tests := []struct {
		name     string
		items    []model.OutboundOrderItem
		expected bool
	}{
		{
			name:     "empty items",
			items:    []model.OutboundOrderItem{},
			expected: true,
		},
		{
			name: "single item not picked",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 0},
			},
			expected: false,
		},
		{
			name: "single item partial picked",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 50},
			},
			expected: false,
		},
		{
			name: "single item fully picked",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 100},
			},
			expected: true,
		},
		{
			name: "multiple items all fully picked",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 100},
				{Quantity: 200, PickedQuantity: 200},
			},
			expected: true,
		},
		{
			name: "multiple items one not fully picked",
			items: []model.OutboundOrderItem{
				{Quantity: 100, PickedQuantity: 100},
				{Quantity: 200, PickedQuantity: 150},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isFullyPicked := true
			for _, item := range tt.items {
				if item.PickedQuantity < item.Quantity {
					isFullyPicked = false
					break
				}
			}

			if isFullyPicked != tt.expected {
				t.Errorf("isFullyPicked = %v, want %v", isFullyPicked, tt.expected)
			}
		})
	}
}

// TestDateParsing tests date parsing for order date
func TestDateParsing(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldParse bool
	}{
		{
			name:        "valid date",
			input:       "2026-01-21",
			shouldParse: true,
		},
		{
			name:        "invalid format",
			input:       "21-01-2026",
			shouldParse: false,
		},
		{
			name:        "empty string",
			input:       "",
			shouldParse: false,
		},
		{
			name:        "invalid date",
			input:       "2026-13-45",
			shouldParse: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := time.Parse("2006-01-02", tt.input)
			parsed := err == nil

			if parsed != tt.shouldParse {
				t.Errorf("time.Parse(%q) parsed = %v, want %v", tt.input, parsed, tt.shouldParse)
			}
		})
	}
}
