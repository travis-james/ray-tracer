package color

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

func TestRoundFloat(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		expected int
	}{
		{
			name:     "clamp to zero",
			value:    -0.5,
			expected: 0,
		},
		{
			name:     "clamp to 255",
			value:    1.0,
			expected: 255,
		},
		{
			name:     "normal",
			value:    0.5,
			expected: 128,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := roundFloat(test.value)
			if got != test.expected {
				t.Fatalf("got: %d, expected: %d", got, test.expected)
			}
		})
	}
}

func TestToString(t *testing.T) {
	expected := "0 128 255"
	c := Color{-0.5, 0.5, 1.5}
	got := c.ToString()
	if got != expected {
		t.Fatalf("got: %s\nexpected: %s", got, expected)
	}
}
