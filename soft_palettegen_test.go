package colorful

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

// This is really difficult to test, if you've got a good idea, pull request!

// Check if it returns all valid and enough colors.
func TestColorCount(t *testing.T) {
	fmt.Printf("Testing up to %v palettes may take a while...\n", 100)
	for i := 0; i < 100; i++ {
		//pal, err := SoftPaletteEx(i, SoftPaletteGenSettings{nil, 50, true})
		pal, err := SoftPalette(i)
		if err != nil {
			t.Errorf("Error: %v", err)
		}

		// Check the color count of the palette
		if len(pal) != i {
			t.Errorf("Requested %v colors but got %v", i, len(pal))
		}

		// Also check whether all colors exist in RGB space.
		for icol, col := range pal {
			if !col.IsValid() {
				t.Errorf("Color %v in palette of %v is invalid: %v", icol, len(pal), col)
			}
		}
	}
	fmt.Println("Done with that, but more tests to run.")
}

// Check if it errors-out on an impossible constraint
func TestImpossibleConstraint(t *testing.T) {
	never := func(l, a, b float64) bool { return false }

	pal, err := SoftPaletteEx(10, SoftPaletteSettings{never, 50, true})
	if err == nil || pal != nil {
		t.Error("Should error-out on impossible constraint!")
	}
}

// Check whether the constraint is respected
func TestConstraint(t *testing.T) {
	octant := func(l, a, b float64) bool { return l <= 0.5 && a <= 0.0 && b <= 0.0 }

	pal, err := SoftPaletteEx(100, SoftPaletteSettings{octant, 50, true})
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// Check ALL the colors!
	for icol, col := range pal {
		if !col.IsValid() {
			t.Errorf("Color %v in constrained palette is invalid: %v", icol, col)
		}

		l, a, b := col.Lab()
		if l > 0.5+exactDelta || a > exactDelta || b > exactDelta {
			t.Errorf("Color %v in constrained palette violates the constraint: %v (lab: %v)", icol, col, [3]float64{l, a, b})
		}
	}
}

func TestSoftPaletteConstrainedMean(t *testing.T) {
	grays := func(l, a, b float64) bool {
		return math.Abs(a)+math.Abs(b) < 1e-6 &&
			(math.Abs(l-0.2) < 1e-6 || math.Abs(l-0.4) < 1e-6 || math.Abs(l-0.8) < 1e-6)
	}
	for _, iterations := range []int{1, 10} {
		palette, err := SoftPaletteExWithRand(1, SoftPaletteSettings{
			CheckColor: grays,
			Iterations: iterations,
		}, rand.New(rand.NewSource(1)))
		if err != nil {
			t.Fatal(err)
		}
		// The mean is about 0.467. The closest allowed lightness is 0.4.
		l, _, _ := palette[0].Lab()
		if math.Abs(l-0.4) > 1e-6 {
			t.Errorf("after %d iterations: lightness = %v, want 0.4", iterations, l)
		}
	}
}

// The samples must reach black, white and the most saturated blues.
func TestSoftPaletteCoversGamut(t *testing.T) {
	for _, tt := range []struct {
		name  string
		check func(l, a, b float64) bool
	}{
		{"black", func(l, a, b float64) bool { return l < 0.005 }},
		{"white", func(l, a, b float64) bool { return l > 0.995 }},
		{"saturated blue", func(l, a, b float64) bool { return b < -1.001 }},
	} {
		if _, err := SoftPaletteEx(1, SoftPaletteSettings{CheckColor: tt.check, Iterations: 5, ManySamples: true}); err != nil {
			t.Errorf("No palette for %s: %v", tt.name, err)
		}
	}
}
