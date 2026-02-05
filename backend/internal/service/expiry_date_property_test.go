package service

import (
	"reflect"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: warehouse-management-system, Property 4: 过期日期计算正确性
// Validates: Requirements 6.6
//
// Property: For any product with a shelf life, the generated box code's expiry date
// should equal the production date plus the shelf life days.
// THE 入库管理模块 SHALL 根据生产日期和保质期自动计算过期日期

// productionDateGen generates valid production dates within a reasonable range
func productionDateGen() gopter.Gen {
	// Generate dates from 2020-01-01 to 2030-12-31
	startDate := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC)

	return gen.Int64Range(startDate.Unix(), endDate.Unix()).Map(func(ts int64) time.Time {
		return time.Unix(ts, 0).UTC().Truncate(24 * time.Hour)
	})
}

// shelfLifeDaysGen generates valid shelf life days (positive integers)
func shelfLifeDaysGen() gopter.Gen {
	// Shelf life can range from 1 day to 3 years (1095 days)
	return gen.IntRange(1, 1095)
}

// nilShelfLifeGen generates nil shelf life (for products without expiry)
func nilShelfLifeGen() gopter.Gen {
	return gen.Const((*int)(nil))
}

// zeroOrNegativeShelfLifeGen generates zero or negative shelf life days
func zeroOrNegativeShelfLifeGen() gopter.Gen {
	return gen.IntRange(-365, 0)
}

// TestProperty_4_ExpiryDateCalculation_CorrectCalculation tests that
// expiry date equals production date plus shelf life days
func TestProperty_4_ExpiryDateCalculation_CorrectCalculation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: For any production date and positive shelf life days,
	// expiry date = production date + shelf life days
	properties.Property("Expiry date equals production date plus shelf life days", prop.ForAll(
		func(productionDate time.Time, shelfLifeDays int) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, &shelfLifeDays)

			if expiryDate == nil {
				return false // Should not be nil for positive shelf life
			}

			// Calculate expected expiry date
			expectedExpiryDate := productionDate.AddDate(0, 0, shelfLifeDays)

			// Compare dates (truncate to day precision)
			return expiryDate.Year() == expectedExpiryDate.Year() &&
				expiryDate.Month() == expectedExpiryDate.Month() &&
				expiryDate.Day() == expectedExpiryDate.Day()
		},
		productionDateGen(),
		shelfLifeDaysGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_4_ExpiryDateCalculation_NilForNoShelfLife tests that
// expiry date is nil when shelf life is nil
func TestProperty_4_ExpiryDateCalculation_NilForNoShelfLife(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: When shelf life is nil, expiry date should be nil
	properties.Property("Expiry date is nil when shelf life is nil", prop.ForAll(
		func(productionDate time.Time) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, nil)
			return expiryDate == nil
		},
		productionDateGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_4_ExpiryDateCalculation_NilForZeroOrNegativeShelfLife tests that
// expiry date is nil when shelf life is zero or negative
func TestProperty_4_ExpiryDateCalculation_NilForZeroOrNegativeShelfLife(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: When shelf life is zero or negative, expiry date should be nil
	properties.Property("Expiry date is nil when shelf life is zero or negative", prop.ForAll(
		func(productionDate time.Time, shelfLifeDays int) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, &shelfLifeDays)
			return expiryDate == nil
		},
		productionDateGen(),
		zeroOrNegativeShelfLifeGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_4_ExpiryDateCalculation_ExpiryAfterProduction tests that
// expiry date is always after production date for positive shelf life
func TestProperty_4_ExpiryDateCalculation_ExpiryAfterProduction(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: Expiry date should always be after production date
	properties.Property("Expiry date is after production date", prop.ForAll(
		func(productionDate time.Time, shelfLifeDays int) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, &shelfLifeDays)

			if expiryDate == nil {
				return false
			}

			return expiryDate.After(productionDate)
		},
		productionDateGen(),
		shelfLifeDaysGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_4_ExpiryDateCalculation_DaysDifference tests that
// the difference between expiry and production date equals shelf life days
func TestProperty_4_ExpiryDateCalculation_DaysDifference(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Property: The number of days between production and expiry should equal shelf life
	properties.Property("Days difference equals shelf life days", prop.ForAll(
		func(productionDate time.Time, shelfLifeDays int) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, &shelfLifeDays)

			if expiryDate == nil {
				return false
			}

			// Calculate the difference in days
			duration := expiryDate.Sub(productionDate)
			daysDiff := int(duration.Hours() / 24)

			return daysDiff == shelfLifeDays
		},
		productionDateGen(),
		shelfLifeDaysGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_4_ExpiryDateCalculation_MonthBoundary tests that
// expiry date calculation correctly handles month boundaries
func TestProperty_4_ExpiryDateCalculation_MonthBoundary(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Generate dates near end of month
	endOfMonthDateGen := gen.IntRange(1, 12).FlatMap(func(month interface{}) gopter.Gen {
		m := month.(int)
		// Use day 28-31 depending on month
		maxDay := 28
		if m == 1 || m == 3 || m == 5 || m == 7 || m == 8 || m == 10 || m == 12 {
			maxDay = 31
		} else if m == 4 || m == 6 || m == 9 || m == 11 {
			maxDay = 30
		}
		return gen.IntRange(25, maxDay).Map(func(day int) time.Time {
			return time.Date(2024, time.Month(m), day, 0, 0, 0, 0, time.UTC)
		})
	}, reflect.TypeOf(time.Time{}))

	// Property: Expiry calculation should correctly handle month boundaries
	properties.Property("Month boundary handling is correct", prop.ForAll(
		func(productionDate time.Time, shelfLifeDays int) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, &shelfLifeDays)

			if expiryDate == nil {
				return false
			}

			// Verify by calculating expected date
			expectedExpiryDate := productionDate.AddDate(0, 0, shelfLifeDays)

			return expiryDate.Year() == expectedExpiryDate.Year() &&
				expiryDate.Month() == expectedExpiryDate.Month() &&
				expiryDate.Day() == expectedExpiryDate.Day()
		},
		endOfMonthDateGen,
		gen.IntRange(1, 60), // Test with 1-60 days shelf life
	))

	properties.TestingRun(t)
}

// TestProperty_4_ExpiryDateCalculation_YearBoundary tests that
// expiry date calculation correctly handles year boundaries
func TestProperty_4_ExpiryDateCalculation_YearBoundary(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	service := NewBoxCodeService()

	// Generate dates near end of year (December)
	endOfYearDateGen := gen.IntRange(2020, 2030).FlatMap(func(year interface{}) gopter.Gen {
		y := year.(int)
		return gen.IntRange(1, 31).Map(func(day int) time.Time {
			return time.Date(y, 12, day, 0, 0, 0, 0, time.UTC)
		})
	}, reflect.TypeOf(time.Time{}))

	// Property: Expiry calculation should correctly handle year boundaries
	properties.Property("Year boundary handling is correct", prop.ForAll(
		func(productionDate time.Time, shelfLifeDays int) bool {
			expiryDate := service.CalculateExpiryDate(productionDate, &shelfLifeDays)

			if expiryDate == nil {
				return false
			}

			// Verify by calculating expected date
			expectedExpiryDate := productionDate.AddDate(0, 0, shelfLifeDays)

			return expiryDate.Year() == expectedExpiryDate.Year() &&
				expiryDate.Month() == expectedExpiryDate.Month() &&
				expiryDate.Day() == expectedExpiryDate.Day()
		},
		endOfYearDateGen,
		gen.IntRange(1, 365), // Test with 1-365 days shelf life
	))

	properties.TestingRun(t)
}
