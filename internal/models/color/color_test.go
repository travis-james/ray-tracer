package models

import "testing"

func TestAddColors(t *testing.T) {
	c1 := Color{
		Red:   0.9,
		Green: 0.6,
		Blue:  0.75,
	}
	c2 := Color{
		Red:   0.7,
		Green: 0.1,
		Blue:  0.25,
	}
	expected := Color{1.6, 0.7, 1.0}
	got := c1.Add(c2)
	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected %+v", got, expected)
	}
}

func TestSubtractColors(t *testing.T) {
	c1 := Color{
		Red:   0.9,
		Green: 0.6,
		Blue:  0.75,
	}
	c2 := Color{
		Red:   0.7,
		Green: 0.1,
		Blue:  0.25,
	}
	expected := Color{0.2, 0.5, 0.5}
	got := c1.Subtract(c2)
	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected %+v", got, expected)
	}
}

func TestMultiplyScalar(t *testing.T) {
	c1 := Color{
		Red:   0.2,
		Green: 0.3,
		Blue:  0.4,
	}
	expected := Color{0.4, 0.6, 0.8}
	got := c1.MultiplyScalar(2)
	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected %+v", got, expected)
	}
}

func TestMultiplyColor(t *testing.T) {
	c1 := Color{
		Red:   1,
		Green: 0.2,
		Blue:  0.4,
	}
	c2 := Color{
		Red:   0.9,
		Green: 1,
		Blue:  0.1,
	}
	expected := Color{0.9, 0.2, 0.04}
	got := c1.MultiplyColor(c2)
	if !got.Equals(expected) {
		t.Fatalf("got: %+v, expected %+v", got, expected)
	}
}
