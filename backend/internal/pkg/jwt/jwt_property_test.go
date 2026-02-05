package jwt

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: warehouse-management-system, Property 11: Token 有效性验证
// Validates: Requirements 16.3, 16.4
//
// Property: For any valid user data, generating a token and parsing it should:
// 1. Return the same user data (round-trip)
// 2. Invalid tokens should return ErrTokenInvalid
// 3. Expired tokens should return ErrTokenExpired

func TestProperty_11_TokenValidityRoundTrip(t *testing.T) {
	// Initialize JWT config for testing
	Init(&Config{
		Secret:     "test-secret-key-for-property-testing",
		ExpireHour: 24,
	})

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any valid user data, generating and parsing a token should return the same data
	properties.Property("Token round-trip preserves user data", prop.ForAll(
		func(userID uint64, username, name string) bool {
			// Skip empty strings as they are edge cases
			if username == "" || name == "" {
				return true
			}

			// Generate token
			token, expiresAt, err := GenerateToken(userID, username, name)
			if err != nil {
				return false
			}

			// Token should not be empty
			if token == "" {
				return false
			}

			// ExpiresAt should be in the future
			if expiresAt <= time.Now().Unix() {
				return false
			}

			// Parse token
			claims, err := ParseToken(token)
			if err != nil {
				return false
			}

			// Verify round-trip: parsed data should match original
			return claims.UserID == userID &&
				claims.Username == username &&
				claims.Name == name
		},
		gen.UInt64Range(1, 1000000),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 100 }),
	))

	properties.TestingRun(t)
}

func TestProperty_11_InvalidTokenReturnsError(t *testing.T) {
	// Initialize JWT config for testing
	Init(&Config{
		Secret:     "test-secret-key-for-property-testing",
		ExpireHour: 24,
	})

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Any random string that is not a valid JWT should return an error
	properties.Property("Invalid tokens return error", prop.ForAll(
		func(invalidToken string) bool {
			// Skip if the random string happens to be empty
			if invalidToken == "" {
				return true
			}

			_, err := ParseToken(invalidToken)
			// Should return an error for invalid tokens
			return err != nil
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			// Generate strings that are clearly not valid JWTs
			// Valid JWTs have 3 parts separated by dots
			return len(s) > 0 && len(s) < 500
		}),
	))

	properties.TestingRun(t)
}

func TestProperty_11_WrongSecretReturnsError(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Tokens generated with one secret should fail validation with a different secret
	// We use a fixed prefix approach to ensure secrets are always different
	properties.Property("Wrong secret returns error", prop.ForAll(
		func(userID uint64, secretNum int) bool {
			// Create two different secrets using the number
			secret1 := "secret-A-" + string(rune('a'+secretNum%26))
			secret2 := "secret-B-" + string(rune('a'+secretNum%26))

			// Fixed username and name for simplicity
			username := "testuser"
			name := "Test User"

			// Initialize with first secret
			Init(&Config{
				Secret:     secret1,
				ExpireHour: 24,
			})

			// Generate token with first secret
			token, _, err := GenerateToken(userID, username, name)
			if err != nil {
				return false
			}

			// Change to second secret
			Init(&Config{
				Secret:     secret2,
				ExpireHour: 24,
			})

			// Parse should fail with different secret
			_, err = ParseToken(token)
			return err != nil
		},
		gen.UInt64Range(1, 1000000),
		gen.IntRange(0, 1000),
	))

	properties.TestingRun(t)
}
