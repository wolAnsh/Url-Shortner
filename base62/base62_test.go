package base62

import (
	"testing"
)

func TestEncodeBase62(t *testing.T) {
	b := New()

	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0"},
		{-5, "0"},
		{1, "1"},
		{61, "Z"},
		{62, "10"},
		{125, "21"},
		{100000, "q0U"},
	}

	for _, tc := range tests {
		actual := b.EncodeBase62(tc.input)
		if actual != tc.expected {
			t.Errorf("EncodeBase62(%d) = %s; want %s", tc.input, actual, tc.expected)
		}
	}
}

func TestDecodeBase62(t *testing.T) {
	b := New()

	tests := []struct {
		input       string
		expected    int64
		expectError bool
	}{
		{"", 0, true},
		{"invalid!char", 0, true},
		{"0", 0, false},
		{"1", 1, false},
		{"Z", 61, false},
		{"10", 62, false},
		{"21", 125, false},
		{"q0U", 100000, false},
	}

	for _, tc := range tests {
		actual, err := b.DecodeBase62(tc.input)
		if tc.expectError && err == nil {
			t.Errorf("DecodeBase62(%s) expected error, got nil", tc.input)
		}
		if !tc.expectError && err != nil {
			t.Errorf("DecodeBase62(%s) unexpected error: %v", tc.input, err)
		}
		if !tc.expectError && actual != tc.expected {
			t.Errorf("DecodeBase62(%s) = %d; want %d", tc.input, actual, tc.expected)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	b := New()
	for i := int64(1); i <= 500; i++ {
		encoded := b.EncodeBase62(i)
		decoded, err := b.DecodeBase62(encoded)
		if err != nil {
			t.Fatalf("Failed to decode encoded value %s for %d: %v", encoded, i, err)
		}
		if decoded != i {
			t.Fatalf("Roundtrip mismatch: got %d, want %d", decoded, i)
		}
	}
}
