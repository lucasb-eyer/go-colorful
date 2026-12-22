package colorful

import "testing"

// TestSortSimple tests the sorting of a small set of colors.
func TestSortSimple(t *testing.T) {
	// Sort a list of reds and blues.
	in := make([]Color, 0, 6)
	for i := 0; i < 3; i++ {
		in = append(in, Color{1.0 - float64(i+1)*0.25, 0.0, 0.0}) // Reds
		in = append(in, Color{0.0, 0.0, 1.0 - float64(i+1)*0.25}) // Blues
	}
	out := Sorted(in)

	// Ensure the output matches what we expected.
	exp := []Color{
		{R: 0.25, G: 0.0, B: 0},
		{R: 0.50, G: 0.0, B: 0},
		{R: 0.75, G: 0.0, B: 0},
		{R: 0.0, G: 0.0, B: 0.25},
		{R: 0.0, G: 0.0, B: 0.50},
		{R: 0.0, G: 0.0, B: 0.75},
	}
	for i, e := range exp {
		if out[i] != e {
			t.Fatalf("Expected %v but saw %v", e, out[i])
		}
	}
}

// Duplicate colors give many equal distances, which must not make the order
// change from call to call.
func TestSortIsDeterministic(t *testing.T) {
	var in []Color
	for i := 0; i < 2; i++ {
		for r := 0.0; r <= 1; r += 0.5 {
			for g := 0.0; g <= 1; g += 0.5 {
				for b := 0.0; b <= 1; b += 0.5 {
					in = append(in, Color{r, g, b})
				}
			}
		}
	}
	want := Sorted(in)
	for i := 0; i < 20; i++ {
		for j, c := range Sorted(in) {
			if c != want[j] {
				t.Fatalf("Call %v returned %v at index %v, want %v", i+2, c, j, want[j])
			}
		}
	}
}
