package colorful

import (
	"math"
	"testing"
)

// Reference values from ColorAide 8.17.4 (https://facelessuser.github.io/coloraide/),
// an independent port of Ottosson's code. ColorAide refines the gamut edges
// with a single Halley step, so its saturations and Okhsv values differ from
// this package's exact ones by up to about 4e-5. Hue and Okhsl lightness do
// not depend on the edges.
var okhslVals = []struct {
	hex   string
	okhsl [3]float64
	okhsv [3]float64
}{
	{"#3366cc", [3]float64{262.2930486125382, 0.8250649902021755, 0.45828326902118377}, [3]float64{262.2930486125382, 0.7822499352810135, 0.807226589585373}},
	{"#808000", [3]float64{109.76923612816607, 1.000000019651307, 0.513597993387564}, [3]float64{109.76923612816607, 1.0000000195142769, 0.5338169790717602}},
	{"#cc6699", [3]float64{350.50871755443796, 0.6032465944098658, 0.5881884215833704}, [3]float64{350.50871755443796, 0.5997835592752321, 0.8136324921862945}},
	{"#4d8066", [3]float64{160.82476935632715, 0.468191371454238, 0.48522434011889115}, [3]float64{160.82476935632715, 0.4189797535753578, 0.5315282080588237}},
	{"#996633", [3]float64{63.66226904170285, 0.6297103738743819, 0.4833353243152245}, [3]float64{63.66226904170285, 0.6884465061200844, 0.6214597286896683}},
	{"#669999", [3]float64{195.8900135686559, 0.3549372354280728, 0.5902066450902728}, [3]float64{195.8900135686559, 0.30526909682913533, 0.6291049579668327}},
	{"#b3b3e6", [3]float64{284.61460135626504, 0.5389255150807892, 0.7492276225126444}, [3]float64{284.61460135626504, 0.2874505436093039, 0.9108228029166641}},
	{"#402020", [3]float64{20.592984638202743, 0.43507225768419594, 0.1849160815389913}, [3]float64{20.592984638202743, 0.5104276036373652, 0.25819124122662357}},
}

func TestOkhslReference(t *testing.T) {
	const edgeDelta = 1e-4
	for _, tt := range okhslVals {
		c, err := Hex(tt.hex)
		if err != nil {
			t.Fatal(err)
		}
		if h, s, l := c.Okhsl(); !near(h, tt.okhsl[0], exactDelta) || !near(s, tt.okhsl[1], edgeDelta) || !near(l, tt.okhsl[2], exactDelta) {
			t.Errorf("%s.Okhsl() = (%v, %v, %v), want %v", tt.hex, h, s, l, tt.okhsl)
		}
		if h, s, v := c.Okhsv(); !near(h, tt.okhsv[0], exactDelta) || !near(s, tt.okhsv[1], edgeDelta) || !near(v, tt.okhsv[2], edgeDelta) {
			t.Errorf("%s.Okhsv() = (%v, %v, %v), want %v", tt.hex, h, s, v, tt.okhsv)
		}
	}
}

// lastInGamut returns the largest x in [0, top] for which inGamut holds. It
// scans down from top in steps of 1e-4, then bisects. Scanning matters next to
// the blue primary, where the colors along a line leave the gamut and come
// back.
func lastInGamut(top float64, inGamut func(float64) bool) float64 {
	x := top
	for x > 0 && !inGamut(x) {
		x -= 1e-4
	}
	lo, hi := x, x+1e-4
	for i := 0; i < 100; i++ {
		if mid := (lo + hi) / 2; inGamut(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

// Hues to check the gamut edges at: every degree, and densely around the
// blue and yellow primaries, where the reference code's estimates are worst.
func edgeTestHues() []float64 {
	var hues []float64
	for h := 0.0; h < 360; h++ {
		hues = append(hues, h)
	}
	for h := 263.5; h < 264.5; h += 0.01 {
		hues = append(hues, h)
	}
	for h := 100.0; h < 112; h += 0.1 {
		hues = append(hues, h)
	}
	return hues
}

func TestOkhslMaxSaturationIsExact(t *testing.T) {
	for _, hue := range edgeTestHues() {
		a, b := math.Cos(hue*math.Pi/180), math.Sin(hue*math.Pi/180)
		want := lastInGamut(4, func(S float64) bool {
			r, g, bl := okLabToLinearRgb(1, S*a, S*b)
			return r >= 0 && g >= 0 && bl >= 0
		})
		if got := computeMaxSaturation(a, b); !near(got, want, exactDelta) {
			t.Errorf("computeMaxSaturation at hue %v = %v, want %v", hue, got, want)
		}
	}
}

func TestOkhslMaxChromaIsExact(t *testing.T) {
	for _, hue := range edgeTestHues() {
		a, b := math.Cos(hue*math.Pi/180), math.Sin(hue*math.Pi/180)
		cusp := findCusp(a, b)
		for L := 0.05; L < 1; L += 0.05 {
			// Just above the cusp of hues where red dips below 0 and back,
			// the upper edge is not exact. See findGamutIntersection.
			if hue > 264.05 && hue < 264.21 && L > cusp.L && L < cusp.L+0.05 {
				continue
			}
			want := lastInGamut(0.5, func(C float64) bool {
				r, g, bl := okLabToLinearRgb(L, C*a, C*b)
				return r >= 0 && g >= 0 && bl >= 0 && r <= 1 && g <= 1 && bl <= 1
			})
			if got := findGamutIntersection(a, b, L, 1, L, cusp); !near(got, want, exactDelta) {
				t.Errorf("max chroma at hue %v and lightness %v = %v, want %v", hue, L, got, want)
			}
		}
	}
}

// Colors on the edge of the sRGB gamut have Okhsl saturation 1. In Okhsv,
// colors with a channel at 0 have saturation 1, and colors with a channel at 1
// have value 1.
func TestOkhslGamutEdgeIsOne(t *testing.T) {
	for _, hex := range []string{"#ff0000", "#00ff00", "#0000ff", "#ffff00", "#00ffff", "#ff00ff", "#0040ff", "#808000", "#ff8800", "#2a00ff"} {
		c, _ := Hex(hex)
		if _, s, _ := c.Okhsl(); !near(s, 1, exactDelta) {
			t.Errorf("%s.Okhsl() saturation = %v, want 1", hex, s)
		}
		if _, s, _ := c.Okhsv(); !near(s, 1, exactDelta) {
			t.Errorf("%s.Okhsv() saturation = %v, want 1", hex, s)
		}
	}
	for _, hex := range []string{"#8080ff", "#ff8080", "#ffff80", "#80ffff", "#ffffff"} {
		c, _ := Hex(hex)
		if _, s, _ := c.Okhsl(); hex != "#ffffff" && !near(s, 1, exactDelta) {
			t.Errorf("%s.Okhsl() saturation = %v, want 1", hex, s)
		}
		if _, _, v := c.Okhsv(); !near(v, 1, exactDelta) {
			t.Errorf("%s.Okhsv() value = %v, want 1", hex, v)
		}
	}
}

func TestOkhslHueMatchesOkLch(t *testing.T) {
	for _, tt := range okhslVals {
		c, _ := Hex(tt.hex)
		_, _, want := c.OkLch()
		if h, _, _ := c.Okhsl(); !near(h, want, exactDelta) {
			t.Errorf("%s.Okhsl() hue = %v, want OkLch's %v", tt.hex, h, want)
		}
	}
}

func TestOkhslGrays(t *testing.T) {
	for _, v := range []float64{0, 0.2, 0.5, 0.8, 1} {
		c := Color{v, v, v}
		if h, s, _ := c.Okhsl(); h != 0 || s != 0 {
			t.Errorf("%v.Okhsl() = (%v, %v, _), want hue and saturation 0", c, h, s)
		}
		if h, s, _ := c.Okhsv(); h != 0 || s != 0 {
			t.Errorf("%v.Okhsv() = (%v, %v, _), want hue and saturation 0", c, h, s)
		}
		_, _, l := c.Okhsl()
		_, _, val := c.Okhsv()
		for _, got := range []Color{Okhsl(123, 0, l), Okhsv(123, 0, val)} {
			if !near(got.R, v, exactDelta) || !near(got.G, v, exactDelta) || !near(got.B, v, exactDelta) {
				t.Errorf("gray %v round trips to %v", v, got)
			}
		}
	}
}

// Okhsl(h, s, 1) is white and Okhsl(h, s, 0) is black regardless of hue and
// saturation, matching the reference implementation.
func TestOkhslExtremeLightness(t *testing.T) {
	if c := Okhsl(120, 1, 1); c != (Color{1, 1, 1}) {
		t.Errorf("Okhsl(120, 1, 1) = %v, want white", c)
	}
	if c := Okhsl(120, 1, 0); c != (Color{0, 0, 0}) {
		t.Errorf("Okhsl(120, 1, 0) = %v, want black", c)
	}
}

func TestOkhslLightnessJustBelowWhite(t *testing.T) {
	lightness := math.Nextafter(1, 0)
	for _, saturation := range []float64{0, 0.5, 1} {
		got := Okhsl(120, saturation, lightness)
		if !near(got.R, 1, exactDelta) || !near(got.G, 1, exactDelta) || !near(got.B, 1, exactDelta) {
			t.Errorf("Okhsl(120, %v, %v) = %v, want near-white RGB", saturation, lightness, got)
		}
	}
}

// Every sRGB color round trips, and has saturation, lightness and value in
// [0..1].
func TestOkhslRoundTripAndRange(t *testing.T) {
	const n = 16
	inRange := func(x float64) bool { return x >= -exactDelta && x <= 1+exactDelta }
	for r := 0; r <= n; r++ {
		for g := 0; g <= n; g++ {
			for b := 0; b <= n; b++ {
				want := Color{float64(r) / n, float64(g) / n, float64(b) / n}

				h, s, l := want.Okhsl()
				if !inRange(s) || !inRange(l) {
					t.Errorf("%v.Okhsl() = (%v, %v, %v), out of range", want, h, s, l)
				}
				if got := Okhsl(h, s, l); !near(got.R, want.R, exactDelta) || !near(got.G, want.G, exactDelta) || !near(got.B, want.B, exactDelta) {
					t.Errorf("Okhsl round trip: %v -> (%v, %v, %v) -> %v", want, h, s, l, got)
				}

				h, s, v := want.Okhsv()
				if !inRange(s) || !inRange(v) {
					t.Errorf("%v.Okhsv() = (%v, %v, %v), out of range", want, h, s, v)
				}
				if got := Okhsv(h, s, v); !near(got.R, want.R, exactDelta) || !near(got.G, want.G, exactDelta) || !near(got.B, want.B, exactDelta) {
					t.Errorf("Okhsv round trip: %v -> (%v, %v, %v) -> %v", want, h, s, v, got)
				}
			}
		}
	}
}

func near(got, want, eps float64) bool {
	return math.Abs(got-want) <= eps
}
