package utils

import (
	"fmt"
	"testing"
)

func TestFloatsAreEqual(t *testing.T) {
	tests := []struct {
		a        float64
		b        float64
		expected bool
	}{
		{
			3.004,
			3.004,
			true,
		},
		{
			3.00000004,
			3.00000004,
			true,
		},
		{
			3.0004,
			3.0002,
			false,
		},
	}
	for _, test := range tests {
		t.Run(fmt.Sprintf("%f", test.a), func(t *testing.T) {
			got := FloatsAreEqual(test.a, test.b)
			if got != test.expected {
				t.Fatalf("got: %v, expected: %v", got, test.expected)
			}
		})
	}
}
