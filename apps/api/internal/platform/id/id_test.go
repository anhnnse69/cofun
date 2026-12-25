package id

import "testing"

/**
 * TestGeneratorProducesUniqueDecimalStrings verifies Snowflake-like IDs are non-empty and unique across rapid calls.
 */
func TestGeneratorProducesUniqueDecimalStrings(t *testing.T) {
	gen := NewGenerator()
	seen := make(map[string]struct{}, 128)
	for i := 0; i < 128; i++ {
		val := gen.NewString()
		if val == "" {
			t.Fatalf("expected non-empty id")
		}
		if _, exists := seen[val]; exists {
			t.Fatalf("duplicate id generated: %s", val)
		}
		seen[val] = struct{}{}
	}
}
