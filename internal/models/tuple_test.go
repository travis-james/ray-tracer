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
			got := test.tuple.IsVector()
			if got != test.expected {
				t.Fatalf("got: %v, expected: %v", got, test.expected)
			}
		})
	}
}

func TestAddTuple(t *testing.T) {
	p := Point(3, -2, 5)
	v := Vector(-2, 3, 1)
	expected := Tuple{1, 1, 6, 1}
	got := p.Add(v)

	if !got.Equals(expected) {
		t.Fatalf("got: %v, expected: %v", got, expected)
	}
}
