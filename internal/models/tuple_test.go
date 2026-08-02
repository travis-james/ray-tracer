package models

import (
	"fmt"
	"math"
	"testing"
)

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
				t.Fatalf("got: %+v, expected: %+v", got, test.expected)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	p := Point(3, -2, 5)
	v := Vector(-2, 3, 1)
	expected := Tuple{1, 1, 6, 1}
	got := p.Add(v)

	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected: %+v", got, expected)
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		testName string
		t1       Tuple
		t2       Tuple
		expected Tuple
	}{
		{
			testName: "subtracting two points",
			t1:       Point(3, 2, 1),
			t2:       Point(5, 6, 7),
			expected: Vector(-2, -4, -6),
		},
		{
			testName: "subtracting a vector from a point",
			t1:       Point(3, 2, 1),
			t2:       Vector(5, 6, 7),
			expected: Point(-2, -4, -6),
		},
		{
			testName: "subtracting two vectors",
			t1:       Vector(3, 2, 1),
			t2:       Vector(5, 6, 7),
			expected: Vector(-2, -4, -6),
		},
	}

	for _, test := range tests {
		got := test.t1.Subtract(test.t2)
		if !got.Equals(test.expected) {
			t.Fatalf("got: %+v, expected: %+v", got, test.expected)
		}
	}
}

func TestNegate(t *testing.T) {
	tup := Tuple{1, -2, 3, -4}
	expected := Tuple{-1, 2, -3, 4}
	got := tup.Negate()

	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected: %+v", got, expected)
	}
}

func TestMultiply(t *testing.T) {
	tup := Tuple{1, -2, 3, -4}
	expected := Tuple{3.5, -7, 10.5, -14}
	got := tup.Multiply(3.5)

	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected: %+v", got, expected)
	}
}

func TestDivide(t *testing.T) {
	tup := Tuple{1, -2, 3, -4}
	expected := Tuple{0.5, -1, 1.5, -2}
	got := tup.Divide(2)

	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected: %+v", got, expected)
	}
}

func TestMagnitude(t *testing.T) {
	tests := []struct {
		v        Tuple
		expected float64
	}{
		{
			v:        Vector(0, 1, 0),
			expected: 1,
		},
		{
			v:        Vector(0, 0, 1),
			expected: 1,
		},
		{
			v:        Vector(1, 2, 3),
			expected: math.Sqrt(14),
		},
		{
			v:        Vector(-1, -2, -3),
			expected: math.Sqrt(14),
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			got := test.v.Magnitude()
			if got != test.expected {
				t.Fatalf("got: %f, expected: %f", got, test.expected)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		v        Tuple
		expected Tuple
	}{
		{
			v:        Vector(4, 0, 0),
			expected: Vector(1, 0, 0),
		},
		{
			v:        Vector(1, 2, 3),
			expected: Vector(1/math.Sqrt(14), 2/math.Sqrt(14), 3/math.Sqrt(14)),
		},
		{
			v:        Vector(4, 0, 0),
			expected: Vector(1, 0, 0),
		},
	}
	for i, test := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			got := test.v.Normalize()
			if !got.Equals(test.expected) {
				t.Fatalf("got: %+v, expected: %+v", got, test.expected)
			}
		})
	}
}

func TestDotProduct(t *testing.T) {
	var (
		v1               = Vector(1, 2, 3)
		v2               = Vector(2, 3, 4)
		expected float64 = 20
	)
	got := v1.DotProduct(v2)
	if got != expected {
		t.Fatalf("got: %f, expected: %f", got, expected)
	}
}

func TestCrossProduct(t *testing.T) {
	var (
		v1       = Vector(1, 2, 3)
		v2       = Vector(2, 3, 4)
		expected = Vector(-1, 2, -1)
	)
	got := v1.CrossProduct(v2)
	if !got.Equals(expected) {
		t.Fatalf("v1xv2 got: %+v, expected: %+v", got, expected)
	}
	expected = Vector(1, -2, 1)
	got = v2.CrossProduct(v1)
	if !got.Equals(expected) {
		t.Fatalf("v2xv1 got: %+v, expected: %+v", got, expected)
	}
}
