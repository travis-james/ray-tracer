package models

import "testing"

func TestTupleIsVectorOrPoint(t *testing.T) {
	tests := []struct {
		testName string
		tuple    Tuple
		expected bool
	}{
		{
			testName: "is a point",
			tuple: Tuple{
				W: 1.0,
			},
			expected: false,
		},
		{
			testName: "is a vector",
			tuple: Tuple{
				W: 0.0,
			},
			expected: true,
		},
	}

	for _, test := range tests {
		t.Run(test.testName, func(t *testing.T) {
			got := test.tuple.isVector()
			if got != test.expected {
				t.Fatalf("got: %v, expected: %v", got, test.expected)
			}
		})
	}
}
