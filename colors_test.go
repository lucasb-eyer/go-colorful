package colorful

import (
	"image/color"
	"math"
	"math/rand"
	"strings"
	"testing"
)

var bench_result float64 // Dummy for benchmarks to avoid optimization

// Checks whether the relative error is below eps
func almosteq_eps(v1, v2, eps float64) bool {
	if math.Abs(v1) > delta {
		return math.Abs((v1-v2)/v1) < eps
	}
	return true
}

// Checks whether the relative error is below the 8bit RGB delta, which should be good enough.
const delta = 1.0 / 256.0

// exactDelta is the tolerance for results that are exact up to float64 rounding.
// Rounding error in this package's conversions is a few times 1e-16, so this
// leaves room for error that accumulates across chained conversions.
const exactDelta = 1e-12

func almosteq(v1, v2 float64) bool {
	return almosteq_eps(v1, v2, delta)
}

// Note: the XYZ, L*a*b*, etc. are using D65 white and D50 white if postfixed by "50".
// For D50 white, the colors are first adapted from D65 with the Bradford transform.
// The XYZ, xyY, L*a*b*, L*u*v* and HCL values were computed with colour-science 0.4.7
// (https://www.colour-science.org/), using the sRGB primaries and white of
// IEC 61966-2-1 and the CIE 1931 2° D65 (0.3127, 0.3290) and D50 (0.3457, 0.3585) whites.
var vals = []struct {
	c      Color
	hsl    [3]float64
	hsv    [3]float64
	hex    string
	xyz    [3]float64
	xyy    [3]float64
	lab    [3]float64
	lab50  [3]float64
	luv    [3]float64
	luv50  [3]float64
	hcl    [3]float64
	hcl50  [3]float64
	rgba   [4]uint32
	rgb255 [3]uint8
}{
	{Color{1.0, 1.0, 1.0}, [3]float64{0.0, 0.0, 1.00}, [3]float64{0.0, 0.0, 1.0}, "#ffffff", [3]float64{0.950456, 1.000000, 1.089058}, [3]float64{0.312700, 0.329000, 1.000000}, [3]float64{1.000000, 0.000000, 0.000000}, [3]float64{1.000000, 0.000000, 0.000000}, [3]float64{1.000000, 0.000000, 0.000000}, [3]float64{1.000000, 0.000000, 0.000000}, [3]float64{0.0000, 0.000000, 1.000000}, [3]float64{0.0000, 0.000000, 1.000000}, [4]uint32{65535, 65535, 65535, 65535}, [3]uint8{255, 255, 255}},
	{Color{0.5, 1.0, 1.0}, [3]float64{180.0, 1.0, 0.75}, [3]float64{180.0, 0.5, 1.0}, "#80ffff", [3]float64{0.626334, 0.832874, 1.073865}, [3]float64{0.247262, 0.328800, 0.832874}, [3]float64{0.931401, -0.353261, -0.108929}, [3]float64{0.928008, -0.370565, -0.115243}, [3]float64{0.931401, -0.538992, -0.116308}, [3]float64{0.928008, -0.581032, -0.086154}, [3]float64{197.1373, 0.369674, 0.931401}, [3]float64{197.2753, 0.388071, 0.928008}, [4]uint32{32768, 65535, 65535, 65535}, [3]uint8{128, 255, 255}},
	{Color{1.0, 0.5, 1.0}, [3]float64{300.0, 1.0, 0.75}, [3]float64{300.0, 0.5, 1.0}, "#ff80ff", [3]float64{0.669409, 0.437907, 0.995376}, [3]float64{0.318358, 0.208260, 0.437907}, [3]float64{0.720884, 0.651687, -0.422160}, [3]float64{0.719977, 0.616887, -0.419143}, [3]float64{0.720884, 0.600372, -0.776370}, [3]float64{0.719977, 0.661432, -0.679424}, [3]float64{327.0650, 0.776476, 0.720884}, [3]float64{325.8059, 0.745808, 0.719977}, [4]uint32{65535, 32768, 65535, 65535}, [3]uint8{255, 128, 255}},
	{Color{1.0, 1.0, 0.5}, [3]float64{60.0, 1.0, 0.75}, [3]float64{60.0, 0.5, 1.0}, "#ffff80", [3]float64{0.808605, 0.943260, 0.341979}, [3]float64{0.386182, 0.450492, 0.943260}, [3]float64{0.977632, -0.165842, 0.602038}, [3]float64{0.981277, -0.121746, 0.600052}, [3]float64{0.977632, 0.057583, 0.798309}, [3]float64{0.981277, 0.060392, 0.638048}, [3]float64{105.4012, 0.624463, 0.977632}, [3]float64{101.4692, 0.612278, 0.981277}, [4]uint32{65535, 65535, 32768, 65535}, [3]uint8{255, 255, 128}},
	{Color{0.5, 0.5, 1.0}, [3]float64{240.0, 1.0, 0.75}, [3]float64{240.0, 0.5, 1.0}, "#8080ff", [3]float64{0.345287, 0.270781, 0.980182}, [3]float64{0.216311, 0.169636, 0.270781}, [3]float64{0.590466, 0.332916, -0.637092}, [3]float64{0.581967, 0.259374, -0.647612}, [3]float64{0.590466, -0.075656, -1.048861}, [3]float64{0.581967, -0.088346, -0.933388}, [3]float64{297.5895, 0.718832, 0.590466}, [3]float64{291.8265, 0.697622, 0.581967}, [4]uint32{32768, 32768, 65535, 65535}, [3]uint8{128, 128, 255}},
	{Color{1.0, 0.5, 0.5}, [3]float64{0.0, 1.0, 0.75}, [3]float64{0.0, 0.5, 1.0}, "#ff8080", [3]float64{0.527559, 0.381167, 0.248296}, [3]float64{0.455963, 0.329438, 0.381167}, [3]float64{0.681065, 0.483847, 0.228304}, [3]float64{0.686724, 0.494694, 0.239289}, [3]float64{0.681065, 0.921382, 0.198824}, [3]float64{0.686724, 0.955884, 0.141736}, [3]float64{25.2603, 0.535005, 0.681065}, [3]float64{25.8135, 0.549529, 0.686724}, [4]uint32{65535, 32768, 32768, 65535}, [3]uint8{255, 128, 128}},
	{Color{0.5, 1.0, 0.5}, [3]float64{120.0, 1.0, 0.75}, [3]float64{120.0, 0.5, 1.0}, "#80ff80", [3]float64{0.484483, 0.776134, 0.326785}, [3]float64{0.305205, 0.488933, 0.776134}, [3]float64{0.906032, -0.600866, 0.499028}, [3]float64{0.906650, -0.556485, 0.490561}, [3]float64{0.906032, -0.588609, 0.761159}, [3]float64{0.906650, -0.609154, 0.625724}, [3]float64{140.2899, 0.781069, 0.906032}, [3]float64{138.6027, 0.741839, 0.906650}, [4]uint32{32768, 65535, 32768, 65535}, [3]uint8{128, 255, 128}},
	{Color{0.5, 0.5, 0.5}, [3]float64{0.0, 0.0, 0.50}, [3]float64{0.0, 0.0, 0.5}, "#808080", [3]float64{0.203437, 0.214041, 0.233103}, [3]float64{0.312700, 0.329000, 0.214041}, [3]float64{0.533890, 0.000000, 0.000000}, [3]float64{0.533890, 0.000000, 0.000000}, [3]float64{0.533890, 0.000000, 0.000000}, [3]float64{0.533890, 0.000000, 0.000000}, [3]float64{0.0000, 0.000000, 0.533890}, [3]float64{0.0000, 0.000000, 0.533890}, [4]uint32{32768, 32768, 32768, 65535}, [3]uint8{128, 128, 128}},
	{Color{0.0, 1.0, 1.0}, [3]float64{180.0, 1.0, 0.50}, [3]float64{180.0, 1.0, 1.0}, "#00ffff", [3]float64{0.538065, 0.787361, 1.069727}, [3]float64{0.224647, 0.328731, 0.787361}, [3]float64{0.911148, -0.480789, -0.141290}, [3]float64{0.906660, -0.506565, -0.149617}, [3]float64{0.911148, -0.704644, -0.152054}, [3]float64{0.906660, -0.762590, -0.113075}, [3]float64{196.3765, 0.501120, 0.911148}, [3]float64{196.4548, 0.528198, 0.906660}, [4]uint32{0, 65535, 65535, 65535}, [3]uint8{0, 255, 255}},
	{Color{1.0, 0.0, 1.0}, [3]float64{300.0, 1.0, 0.50}, [3]float64{300.0, 1.0, 1.0}, "#ff00ff", [3]float64{0.592872, 0.284831, 0.969863}, [3]float64{0.320893, 0.154166, 0.284831}, [3]float64{0.603227, 0.982374, -0.608289}, [3]float64{0.601689, 0.935396, -0.605008}, [3]float64{0.603227, 0.840556, -1.086964}, [3]float64{0.601689, 0.948746, -0.974553}, [3]float64{328.2341, 1.155455, 0.603227}, [3]float64{327.1055, 1.114002, 0.601689}, [4]uint32{65535, 0, 65535, 65535}, [3]uint8{255, 0, 255}},
	{Color{1.0, 1.0, 0.0}, [3]float64{60.0, 1.0, 0.50}, [3]float64{60.0, 1.0, 1.0}, "#ffff00", [3]float64{0.769975, 0.927808, 0.138526}, [3]float64{0.419306, 0.505257, 0.927808}, [3]float64{0.971386, -0.215600, 0.944838}, [3]float64{0.976070, -0.157498, 0.933936}, [3]float64{0.971386, 0.077042, 1.068081}, [3]float64{0.976070, 0.079859, 0.843720}, [3]float64{102.8541, 0.969125, 0.971386}, [3]float64{99.5723, 0.947123, 0.976070}, [4]uint32{65535, 65535, 0, 65535}, [3]uint8{255, 255, 0}},
	{Color{0.0, 0.0, 1.0}, [3]float64{240.0, 1.0, 0.50}, [3]float64{240.0, 1.0, 1.0}, "#0000ff", [3]float64{0.180481, 0.072192, 0.950532}, [3]float64{0.150000, 0.060000, 0.072192}, [3]float64{0.323009, 0.791953, -1.078555}, [3]float64{0.295683, 0.682874, -1.120297}, [3]float64{0.323009, -0.094024, -1.303511}, [3]float64{0.295683, -0.115443, -1.219672}, [3]float64{306.2888, 1.338084, 0.323009}, [3]float64{301.3643, 1.312014, 0.295683}, [4]uint32{0, 0, 65535, 65535}, [3]uint8{0, 0, 255}},
	{Color{0.0, 1.0, 0.0}, [3]float64{120.0, 1.0, 0.50}, [3]float64{120.0, 1.0, 1.0}, "#00ff00", [3]float64{0.357584, 0.715169, 0.119195}, [3]float64{0.300000, 0.600000, 0.715169}, [3]float64{0.877355, -0.861816, 0.831866}, [3]float64{0.878185, -0.792711, 0.809946}, [3]float64{0.877355, -0.830671, 1.074181}, [3]float64{0.878185, -0.849261, 0.872362}, [3]float64{136.0131, 1.197801, 0.877355}, [3]float64{134.3839, 1.133315, 0.878185}, [4]uint32{0, 65535, 0, 65535}, [3]uint8{0, 255, 0}},
	{Color{1.0, 0.0, 0.0}, [3]float64{0.0, 1.0, 0.50}, [3]float64{0.0, 1.0, 1.0}, "#ff0000", [3]float64{0.412391, 0.212639, 0.019331}, [3]float64{0.640000, 0.330000, 0.212639}, [3]float64{0.532371, 0.800901, 0.672033}, [3]float64{0.542905, 0.808049, 0.698910}, [3]float64{0.532371, 1.750098, 0.377651}, [3]float64{0.542905, 1.750358, 0.259539}, [3]float64{39.9999, 1.045500, 0.532371}, [3]float64{40.8577, 1.068372, 0.542905}, [4]uint32{65535, 0, 0, 65535}, [3]uint8{255, 0, 0}},
	{Color{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.00}, [3]float64{0.0, 0.0, 0.0}, "#000000", [3]float64{0.000000, 0.000000, 0.000000}, [3]float64{0.312700, 0.329000, 0.000000}, [3]float64{0.000000, 0.000000, 0.000000}, [3]float64{0.000000, 0.000000, 0.000000}, [3]float64{0.000000, 0.000000, 0.000000}, [3]float64{0.000000, 0.000000, 0.000000}, [3]float64{0.0000, 0.000000, 0.000000}, [3]float64{0.0000, 0.000000, 0.000000}, [4]uint32{0, 0, 0, 65535}, [3]uint8{0, 0, 0}},
}

// For testing short-hex values, since the above contains colors which don't
// have corresponding short hexes.
var shorthexvals = []struct {
	c   Color
	hex string
}{
	{Color{1.0, 1.0, 1.0}, "#fff"},
	{Color{0.6, 1.0, 1.0}, "#9ff"},
	{Color{1.0, 0.6, 1.0}, "#f9f"},
	{Color{1.0, 1.0, 0.6}, "#ff9"},
	{Color{0.6, 0.6, 1.0}, "#99f"},
	{Color{1.0, 0.6, 0.6}, "#f99"},
	{Color{0.6, 1.0, 0.6}, "#9f9"},
	{Color{0.6, 0.6, 0.6}, "#999"},
	{Color{0.0, 1.0, 1.0}, "#0ff"},
	{Color{1.0, 0.0, 1.0}, "#f0f"},
	{Color{1.0, 1.0, 0.0}, "#ff0"},
	{Color{0.0, 0.0, 1.0}, "#00f"},
	{Color{0.0, 1.0, 0.0}, "#0f0"},
	{Color{1.0, 0.0, 0.0}, "#f00"},
	{Color{0.0, 0.0, 0.0}, "#000"},
}

/// RGBA ///
////////////

func TestRGBAConversion(t *testing.T) {
	for i, tt := range vals {
		r, g, b, a := tt.c.RGBA()
		if r != tt.rgba[0] || g != tt.rgba[1] || b != tt.rgba[2] || a != tt.rgba[3] {
			t.Errorf("%v. %v.RGBA() => (%v), want %v (delta %v)", i, tt.c, []uint32{r, g, b, a}, tt.rgba, delta)
		}
	}
}

/// RGB255 ///
////////////

func TestRGB255Conversion(t *testing.T) {
	for i, tt := range vals {
		r, g, b := tt.c.RGB255()
		if r != tt.rgb255[0] || g != tt.rgb255[1] || b != tt.rgb255[2] {
			t.Errorf("%v. %v.RGB255() => (%v), want %v (delta %v)", i, tt.c, []uint8{r, g, b}, tt.rgb255, delta)
		}
	}
}

/// HSV ///
///////////

func TestHsvCreation(t *testing.T) {
	for i, tt := range vals {
		c := Hsv(tt.hsv[0], tt.hsv[1], tt.hsv[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Hsv(%v) => (%v), want %v (delta %v)", i, tt.hsv, c, tt.c, delta)
		}
	}
}

func TestHsvConversion(t *testing.T) {
	for i, tt := range vals {
		h, s, v := tt.c.Hsv()
		if !almosteq(h, tt.hsv[0]) || !almosteq(s, tt.hsv[1]) || !almosteq(v, tt.hsv[2]) {
			t.Errorf("%v. %v.Hsv() => (%v), want %v (delta %v)", i, tt.c, []float64{h, s, v}, tt.hsv, delta)
		}
	}
}

/// HSL ///
///////////

func TestHslCreation(t *testing.T) {
	for i, tt := range vals {
		c := Hsl(tt.hsl[0], tt.hsl[1], tt.hsl[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Hsl(%v) => (%v), want %v (delta %v)", i, tt.hsl, c, tt.c, delta)
		}
	}
}

func TestHslConversion(t *testing.T) {
	for i, tt := range vals {
		h, s, l := tt.c.Hsl()
		if !almosteq(h, tt.hsl[0]) || !almosteq(s, tt.hsl[1]) || !almosteq(l, tt.hsl[2]) {
			t.Errorf("%v. %v.Hsl() => (%v), want %v (delta %v)", i, tt.c, []float64{h, s, l}, tt.hsl, delta)
		}
	}
}

/// Hex ///
///////////

func TestHexCreation(t *testing.T) {
	for i, tt := range vals {
		c, err := Hex(tt.hex)
		if err != nil || !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Hex(%v) => (%v), want %v (delta %v)", i, tt.hex, c, tt.c, delta)
		}
	}
}

func TestHEXCreation(t *testing.T) {
	for i, tt := range vals {
		c, err := Hex(strings.ToUpper(tt.hex))
		if err != nil || !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. HEX(%v) => (%v), want %v (delta %v)", i, strings.ToUpper(tt.hex), c, tt.c, delta)
		}
	}
}

func TestShortHexCreation(t *testing.T) {
	for i, tt := range shorthexvals {
		c, err := Hex(tt.hex)
		if err != nil || !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Hex(%v) => (%v), want %v (delta %v)", i, tt.hex, c, tt.c, delta)
		}
	}
}

func TestShortHEXCreation(t *testing.T) {
	for i, tt := range shorthexvals {
		c, err := Hex(strings.ToUpper(tt.hex))
		if err != nil || !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Hex(%v) => (%v), want %v (delta %v)", i, strings.ToUpper(tt.hex), c, tt.c, delta)
		}
	}
}

func TestHexConversion(t *testing.T) {
	for i, tt := range vals {
		hex := tt.c.Hex()
		if hex != tt.hex {
			t.Errorf("%v. %v.Hex() => (%v), want %v (delta %v)", i, tt.c, hex, tt.hex, delta)
		}
	}
}

func BenchmarkHex(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Hex("#FFFFFF"); err != nil {
			b.Errorf("Hex failed: %v", err)
		}
	}
}

/// Linear ///
//////////////

// LinearRgb itself is implicitly tested by XYZ conversions below (they use it).
// So what we do here is just test that the FastLinearRgb approximation is "good enough"
func TestFastLinearRgb(t *testing.T) {
	const eps = 6.0 / 255.0 // We want that "within 6 RGB values total" is "good enough".

	for r := 0.0; r < 256.0; r++ {
		for g := 0.0; g < 256.0; g++ {
			for b := 0.0; b < 256.0; b++ {
				c := Color{r / 255.0, g / 255.0, b / 255.0}
				r_want, g_want, b_want := c.LinearRgb()
				r_appr, g_appr, b_appr := c.FastLinearRgb()
				dr, dg, db := math.Abs(r_want-r_appr), math.Abs(g_want-g_appr), math.Abs(b_want-b_appr)
				if dr+dg+db > eps {
					t.Errorf("FastLinearRgb not precise enough for %v: differences are (%v, %v, %v), allowed total difference is %v", c, dr, dg, db, eps)
					return
				}

				c_want := LinearRgb(r/255.0, g/255.0, b/255.0)
				c_appr := FastLinearRgb(r/255.0, g/255.0, b/255.0)
				dr, dg, db = math.Abs(c_want.R-c_appr.R), math.Abs(c_want.G-c_appr.G), math.Abs(c_want.B-c_appr.B)
				if dr+dg+db > eps {
					t.Errorf("FastLinearRgb not precise enough for (%v, %v, %v): differences are (%v, %v, %v), allowed total difference is %v", r, g, b, dr, dg, db, eps)
					return
				}
			}
		}
	}
}

// Also include some benchmarks to make sure the `Fast` versions are actually significantly faster!
// (Sounds silly, but the original ones weren't!)

func BenchmarkColorToLinear(bench *testing.B) {
	var r, g, b float64
	for n := 0; n < bench.N; n++ {
		r, g, b = Color{rand.Float64(), rand.Float64(), rand.Float64()}.LinearRgb()
	}
	bench_result = r + g + b
}

func BenchmarkFastColorToLinear(bench *testing.B) {
	var r, g, b float64
	for n := 0; n < bench.N; n++ {
		r, g, b = Color{rand.Float64(), rand.Float64(), rand.Float64()}.FastLinearRgb()
	}
	bench_result = r + g + b
}

func BenchmarkLinearToColor(bench *testing.B) {
	var c Color
	for n := 0; n < bench.N; n++ {
		c = LinearRgb(rand.Float64(), rand.Float64(), rand.Float64())
	}
	bench_result = c.R + c.G + c.B
}

func BenchmarkFastLinearToColor(bench *testing.B) {
	var c Color
	for n := 0; n < bench.N; n++ {
		c = FastLinearRgb(rand.Float64(), rand.Float64(), rand.Float64())
	}
	bench_result = c.R + c.G + c.B
}

// / XYZ ///
// /////////
func TestXyzCreation(t *testing.T) {
	for i, tt := range vals {
		c := Xyz(tt.xyz[0], tt.xyz[1], tt.xyz[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Xyz(%v) => (%v), want %v (delta %v)", i, tt.xyz, c, tt.c, delta)
		}
	}
}

func TestXyzConversion(t *testing.T) {
	for i, tt := range vals {
		x, y, z := tt.c.Xyz()
		if !almosteq(x, tt.xyz[0]) || !almosteq(y, tt.xyz[1]) || !almosteq(z, tt.xyz[2]) {
			t.Errorf("%v. %v.Xyz() => (%v), want %v (delta %v)", i, tt.c, [3]float64{x, y, z}, tt.xyz, delta)
		}
	}
}

// / xyY ///
// /////////
func TestXyyCreation(t *testing.T) {
	for i, tt := range vals {
		c := Xyy(tt.xyy[0], tt.xyy[1], tt.xyy[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Xyy(%v) => (%v), want %v (delta %v)", i, tt.xyy, c, tt.c, delta)
		}
	}
}

func TestXyyConversion(t *testing.T) {
	for i, tt := range vals {
		x, y, Y := tt.c.Xyy()
		if !almosteq(x, tt.xyy[0]) || !almosteq(y, tt.xyy[1]) || !almosteq(Y, tt.xyy[2]) {
			t.Errorf("%v. %v.Xyy() => (%v), want %v (delta %v)", i, tt.c, [3]float64{x, y, Y}, tt.xyy, delta)
		}
	}
}

// / L*a*b* ///
// ////////////
func TestLabCreation(t *testing.T) {
	for i, tt := range vals {
		c := Lab(tt.lab[0], tt.lab[1], tt.lab[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Lab(%v) => (%v), want %v (delta %v)", i, tt.lab, c, tt.c, delta)
		}
	}
}

func TestLabConversion(t *testing.T) {
	for i, tt := range vals {
		l, a, b := tt.c.Lab()
		if !almosteq(l, tt.lab[0]) || !almosteq(a, tt.lab[1]) || !almosteq(b, tt.lab[2]) {
			t.Errorf("%v. %v.Lab() => (%v), want %v (delta %v)", i, tt.c, [3]float64{l, a, b}, tt.lab, delta)
		}
	}
}

func TestLabWhiteRefCreation(t *testing.T) {
	for i, tt := range vals {
		c := LabWhiteRef(tt.lab50[0], tt.lab50[1], tt.lab50[2], D50)
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. LabWhiteRef(%v, D50) => (%v), want %v (delta %v)", i, tt.lab50, c, tt.c, delta)
		}
	}
}

func TestLabWhiteRefConversion(t *testing.T) {
	for i, tt := range vals {
		l, a, b := tt.c.LabWhiteRef(D50)
		if !almosteq(l, tt.lab50[0]) || !almosteq(a, tt.lab50[1]) || !almosteq(b, tt.lab50[2]) {
			t.Errorf("%v. %v.LabWhiteRef(D50) => (%v), want %v (delta %v)", i, tt.c, [3]float64{l, a, b}, tt.lab50, delta)
		}
	}
}

// / L*u*v* ///
// ////////////
func TestLuvCreation(t *testing.T) {
	for i, tt := range vals {
		c := Luv(tt.luv[0], tt.luv[1], tt.luv[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Luv(%v) => (%v), want %v (delta %v)", i, tt.luv, c, tt.c, delta)
		}
	}
}

func TestLuvConversion(t *testing.T) {
	for i, tt := range vals {
		l, u, v := tt.c.Luv()
		if !almosteq(l, tt.luv[0]) || !almosteq(u, tt.luv[1]) || !almosteq(v, tt.luv[2]) {
			t.Errorf("%v. %v.Luv() => (%v), want %v (delta %v)", i, tt.c, [3]float64{l, u, v}, tt.luv, delta)
		}
	}
}

func TestLuvWhiteRefCreation(t *testing.T) {
	for i, tt := range vals {
		c := LuvWhiteRef(tt.luv50[0], tt.luv50[1], tt.luv50[2], D50)
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. LuvWhiteRef(%v, D50) => (%v), want %v (delta %v)", i, tt.luv50, c, tt.c, delta)
		}
	}
}

func TestLuvWhiteRefConversion(t *testing.T) {
	for i, tt := range vals {
		l, u, v := tt.c.LuvWhiteRef(D50)
		if !almosteq(l, tt.luv50[0]) || !almosteq(u, tt.luv50[1]) || !almosteq(v, tt.luv50[2]) {
			t.Errorf("%v. %v.LuvWhiteRef(D50) => (%v), want %v (delta %v)", i, tt.c, [3]float64{l, u, v}, tt.luv50, delta)
		}
	}
}

// / HCL ///
// /////////
// CIE-L*a*b* in polar coordinates.
func TestHclCreation(t *testing.T) {
	for i, tt := range vals {
		c := Hcl(tt.hcl[0], tt.hcl[1], tt.hcl[2])
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. Hcl(%v) => (%v), want %v (delta %v)", i, tt.hcl, c, tt.c, delta)
		}
	}
}

func TestHclConversion(t *testing.T) {
	for i, tt := range vals {
		h, c, l := tt.c.Hcl()
		if !almosteq(h, tt.hcl[0]) || !almosteq(c, tt.hcl[1]) || !almosteq(l, tt.hcl[2]) {
			t.Errorf("%v. %v.Hcl() => (%v), want %v (delta %v)", i, tt.c, [3]float64{h, c, l}, tt.hcl, delta)
		}
	}
}

func TestHclWhiteRefCreation(t *testing.T) {
	for i, tt := range vals {
		c := HclWhiteRef(tt.hcl50[0], tt.hcl50[1], tt.hcl50[2], D50)
		if !c.AlmostEqualRgb(tt.c) {
			t.Errorf("%v. HclWhiteRef(%v, D50) => (%v), want %v (delta %v)", i, tt.hcl50, c, tt.c, delta)
		}
	}
}

func TestHclWhiteRefConversion(t *testing.T) {
	for i, tt := range vals {
		h, c, l := tt.c.HclWhiteRef(D50)
		if !almosteq(h, tt.hcl50[0]) || !almosteq(c, tt.hcl50[1]) || !almosteq(l, tt.hcl50[2]) {
			t.Errorf("%v. %v.HclWhiteRef(D50) => (%v), want %v (delta %v)", i, tt.c, [3]float64{h, c, l}, tt.hcl50, delta)
		}
	}
}

// / Oklab ///
// ///////////

func TestRgbToOkLab(t *testing.T) {
	for i, tCase := range []struct {
		R, G, B float64
		l, a, b float64
	}{
		{1, 1, 1, 1.000, 0.000, 0.000},            // white
		{1, 0, 0, 0.627955, 0.224863, 0.125846},   // red
		{0, 1, 0, 0.86644, -0.233888, 0.179498},   // lime
		{0, 0, 1, 0.452014, -0.032457, -0.311528}, // blue
		{0, 1, 1, 0.905399, -0.149444, -0.039398}, // cyan
		{1, 0, 1, 0.701674, 0.274566, -0.169156},  // magenta
		{1, 1, 0, 0.967983, -0.071369, 0.198570},  // yellow
		{0, 0, 0, 0.000000, 0.000000, 0.000000},   // black
	} {
		l, a, b := XyzToOkLab(LinearRgb(tCase.R, tCase.G, tCase.B).Xyz())
		if !almosteq(l, tCase.l) {
			t.Errorf("%v. RgbToOklab => (%v), want %v (l)", i, l, tCase.l)
		}
		if !almosteq(a, tCase.a) {
			t.Errorf("%v. RgbToOklab => (%v), want %v (a)", i, a, tCase.a)
		}
		if !almosteq(b, tCase.b) {
			t.Errorf("%v. RgbToOklab => (%v), want %v (b)", i, b, tCase.b)
		}
	}
}

// https://bottosson.github.io/posts/oklab/#table-of-example-xyz-and-oklab-pairs
var xyzOklabPairs = []struct {
	x, y, z float64
	l, a, b float64
}{
	{0.950, 1.000, 1.089, 1.000, 0.000, 0.000},
	{1.000, 0.000, 0.000, 0.450, 1.236, -0.019},
	{0.000, 1.000, 0.000, 0.922, -0.671, 0.263},
	{0.000, 0.000, 1.000, 0.153, -1.415, -0.449},
}

func TestXyzToOkLab(t *testing.T) {
	for i, tCase := range xyzOklabPairs {
		l, a, b := XyzToOkLab(tCase.x, tCase.y, tCase.z)
		if !almosteq(l, tCase.l) {
			t.Errorf("%v. XyzToOklab => (%v), want %v (l)", i, l, tCase.l)
		}
		if !almosteq(a, tCase.a) {
			t.Errorf("%v. XyzToOklab => (%v), want %v (a)", i, a, tCase.a)
		}
		if !almosteq(b, tCase.b) {
			t.Errorf("%v. XyzToOklab => (%v), want %v (b)", i, b, tCase.b)
		}
	}
}

// XyzToOkLab and OkLabToXyz must be mutual inverses.
func TestOkLabRoundTrip(t *testing.T) {
	for r := 0; r < 256; r += 8 {
		for g := 0; g < 256; g += 8 {
			for b := 0; b < 256; b += 8 {
				c := Color{float64(r) / 255, float64(g) / 255, float64(b) / 255}
				l, a, bb := c.OkLab()
				back := OkLab(l, a, bb)
				if math.Abs(back.R-c.R) > exactDelta || math.Abs(back.G-c.G) > exactDelta || math.Abs(back.B-c.B) > exactDelta {
					t.Errorf("OkLab round-trip %v -> %v", c, back)
				}
			}
		}
	}

	l, a, b := Color{1, 1, 1}.OkLab()
	if math.Abs(l-1) > exactDelta || math.Abs(a) > exactDelta || math.Abs(b) > exactDelta {
		t.Errorf("OkLab(white) = %v %v %v, want 1 0 0", l, a, b)
	}
}

func TestOklabToXyz(t *testing.T) {
	for i, tCase := range xyzOklabPairs {
		x, y, z := OkLabToXyz(tCase.l, tCase.a, tCase.b)
		if !almosteq(x, tCase.x) {
			t.Errorf("%v. OklabToXyz => (%v), want %v (x)", i, x, tCase.x)
		}
		if !almosteq(y, tCase.y) {
			t.Errorf("%v. OklabToXyz => (%v), want %v (y)", i, y, tCase.y)
		}
		if !almosteq(z, tCase.z) {
			t.Errorf("%v. OklabToXyz => (%v), want %v (z)", i, z, tCase.z)
		}
	}
}

var OkPairs = []struct {
	lab [3]float64
	lch [3]float64
}{
	{
		[3]float64{55.0, 0.17, -0.14},   // oklab
		[3]float64{55.0, 0.22, 320.528}, // oklch
	},
	{
		[3]float64{90.0, 0.32, 0.00}, // oklab
		[3]float64{90.0, 0.32, 0.0},  // oklch
	},
	{
		[3]float64{10.0, 0.00, -0.40}, // oklab
		[3]float64{10.0, 0.40, 270.0}, // oklch
	},
}

func TestOkLabToOkLch(t *testing.T) {
	for i, tc := range OkPairs {
		l, c, h := OkLabToOkLch(tc.lab[0], tc.lab[1], tc.lab[2])
		if !almosteq(l, tc.lch[0]) {
			t.Errorf("%d. l returned %v, expected %v", i, l, tc.lch[0])
		}

		if !almosteq(c, tc.lch[1]) {
			t.Errorf("%d. c returned %v, expected %v", i, c, tc.lch[1])
		}

		if !almosteq(h, tc.lch[2]) {
			t.Errorf("%d. h returned %v, expected %v", i, h, tc.lch[2])
		}
	}
}

func TestOkLchToOkLab(t *testing.T) {
	for i, tc := range OkPairs {
		l, a, b := OkLchToOkLab(tc.lch[0], tc.lch[1], tc.lch[2])
		if !almosteq(l, tc.lab[0]) {
			t.Errorf("%d. l returned %v, expected %v", i, l, tc.lab[0])
		}

		if !almosteq(a, tc.lab[1]) {
			t.Errorf("%d. a returned %v, expected %v", i, a, tc.lab[1])
		}

		if !almosteq(b, tc.lab[2]) {
			t.Errorf("%d. b returned %v, expected %v", i, b, tc.lab[2])
		}
	}
}

/// Test distances ///
//////////////////////

// Ground-truth from http://www.brucelindbloom.com/index.html?ColorDifferenceCalcHelp.html
var dists = []struct {
	c1  Color
	c2  Color
	d76 float64 // That's also dLab
	d94 float64
	d00 float64
}{
	{Color{1.0, 1.0, 1.0}, Color{1.0, 1.0, 1.0}, 0.0, 0.0, 0.0},
	{Color{0.0, 0.0, 0.0}, Color{0.0, 0.0, 0.0}, 0.0, 0.0, 0.0},

	// Just pairs of values of the table way above.
	{Lab(1.000000, 0.000000, 0.000000), Lab(0.931390, -0.353319, -0.108946), 0.37604638, 0.37604638, 0.23528129},
	{Lab(0.720892, 0.651673, -0.422133), Lab(0.977637, -0.165795, 0.602017), 1.33531088, 0.65466377, 0.75175896},
	{Lab(0.590453, 0.332846, -0.637099), Lab(0.681085, 0.483884, 0.228328), 0.88317072, 0.42541075, 0.37688153},
	{Lab(0.906026, -0.600870, 0.498993), Lab(0.533890, 0.000000, 0.000000), 0.86517280, 0.41038323, 0.39960503},
	{Lab(0.911132, -0.480875, -0.141312), Lab(0.603242, 0.982343, -0.608249), 1.56647162, 0.87431457, 0.57983482},
	{Lab(0.971393, -0.215537, 0.944780), Lab(0.322970, 0.791875, -1.078602), 2.35146891, 1.11858192, 1.03426977},
	{Lab(0.877347, -0.861827, 0.831793), Lab(0.532408, 0.800925, 0.672032), 1.70565338, 0.68800270, 0.86608245},
}

func TestLabDistance(t *testing.T) {
	for i, tt := range dists {
		d := tt.c1.DistanceCIE76(tt.c2)
		if !almosteq(d, tt.d76) {
			t.Errorf("%v. %v.DistanceCIE76(%v) => (%v), want %v (delta %v)", i, tt.c1, tt.c2, d, tt.d76, delta)
		}
	}
}

func TestCIE94Distance(t *testing.T) {
	for i, tt := range dists {
		d := tt.c1.DistanceCIE94(tt.c2)
		if !almosteq(d, tt.d94) {
			t.Errorf("%v. %v.DistanceCIE94(%v) => (%v), want %v (delta %v)", i, tt.c1, tt.c2, d, tt.d94, delta)
		}
	}
}

func TestCIEDE2000Distance(t *testing.T) {
	for i, tt := range dists {
		d := tt.c1.DistanceCIEDE2000(tt.c2)
		if !almosteq(d, tt.d00) {
			t.Errorf("%v. %v.DistanceCIEDE2000(%v) => (%v), want %v (delta %v)", i, tt.c1, tt.c2, d, tt.d00, delta)
		}
	}
}

/// Test utilities ///
//////////////////////

func TestClamp(t *testing.T) {
	c_orig := Color{1.1, -0.1, 0.5}
	c_want := Color{1.0, 0.0, 0.5}
	if c_orig.Clamped() != c_want {
		t.Errorf("%v.Clamped() => %v, want %v", c_orig, c_orig.Clamped(), c_want)
	}
}

func TestMakeColor(t *testing.T) {
	c_orig_nrgba := color.NRGBA{123, 45, 67, 255}
	c_ours, ok := MakeColor(c_orig_nrgba)
	r, g, b := c_ours.RGB255()
	if r != 123 || g != 45 || b != 67 || !ok {
		t.Errorf("NRGBA->Colorful->RGB255 error: %v became (%v, %v, %v, %t)", c_orig_nrgba, r, g, b, ok)
	}

	c_orig_nrgba64 := color.NRGBA64{123 << 8, 45 << 8, 67 << 8, 0xffff}
	c_ours, ok = MakeColor(c_orig_nrgba64)
	r, g, b = c_ours.RGB255()
	if r != 123 || g != 45 || b != 67 || !ok {
		t.Errorf("NRGBA64->Colorful->RGB255 error: %v became (%v, %v, %v, %t)", c_orig_nrgba64, r, g, b, ok)
	}

	c_orig_gray := color.Gray{123}
	c_ours, ok = MakeColor(c_orig_gray)
	r, g, b = c_ours.RGB255()
	if r != 123 || g != 123 || b != 123 || !ok {
		t.Errorf("Gray->Colorful->RGB255 error: %v became (%v, %v, %v, %t)", c_orig_gray, r, g, b, ok)
	}

	c_orig_gray16 := color.Gray16{123 << 8}
	c_ours, ok = MakeColor(c_orig_gray16)
	r, g, b = c_ours.RGB255()
	if r != 123 || g != 123 || b != 123 || !ok {
		t.Errorf("Gray16->Colorful->RGB255 error: %v became (%v, %v, %v, %t)", c_orig_gray16, r, g, b, ok)
	}

	c_orig_rgba := color.RGBA{255, 255, 255, 0}
	c_ours, ok = MakeColor(c_orig_rgba)
	r, g, b = c_ours.RGB255()
	if r != 0 || g != 0 || b != 0 || ok {
		t.Errorf("RGBA->Colorful->RGB255 error: %v became (%v, %v, %v, %t)", c_orig_rgba, r, g, b, ok)
	}
}

/// Issues raised on github ///
///////////////////////////////

// https://github.com/lucasb-eyer/go-colorful/issues/11
func TestIssue11(t *testing.T) {
	c1hex := "#1a1a46"
	c2hex := "#666666"

	c1, _ := Hex(c1hex)
	c2, _ := Hex(c2hex)

	blend := c1.BlendHsv(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --Hsv-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendHsv(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --Hsv-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendLuv(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --Luv-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendLuv(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --Luv-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendRgb(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --Rgb-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendRgb(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --Rgb-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendLinearRgb(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --LinearRgb-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendLinearRgb(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --LinearRgb-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendLab(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --Lab-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendLab(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --Lab-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendHcl(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --Hcl-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendHcl(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --Hcl-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendLuvLCh(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --LuvLCh-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendLuvLCh(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --LuvLCh-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendOkLab(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --OkLab-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendOkLab(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --OkLab-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}

	blend = c1.BlendOkLch(c2, 0).Hex()
	if blend != c1hex {
		t.Errorf("Issue11: %v --OkLch-> %v = %v, want %v", c1hex, c2hex, blend, c1hex)
	}
	blend = c1.BlendOkLch(c2, 1).Hex()
	if blend != c2hex {
		t.Errorf("Issue11: %v --OkLch-> %v = %v, want %v", c1hex, c2hex, blend, c2hex)
	}
}

// For testing angular interpolation internal function
// NOTE: They are being tested in both directions.
var anglevals = []struct {
	a0 float64
	a1 float64
	t  float64
	at float64
}{
	{0.0, 1.0, 0.0, 0.0},
	{0.0, 1.0, 0.25, 0.25},
	{0.0, 1.0, 0.5, 0.5},
	{0.0, 1.0, 1.0, 1.0},
	{0.0, 90.0, 0.0, 0.0},
	{0.0, 90.0, 0.25, 22.5},
	{0.0, 90.0, 0.5, 45.0},
	{0.0, 90.0, 1.0, 90.0},
	{0.0, 178.0, 0.0, 0.0}, // Exact 0-180 is ambiguous.
	{0.0, 178.0, 0.25, 44.5},
	{0.0, 178.0, 0.5, 89.0},
	{0.0, 178.0, 1.0, 178.0},
	{0.0, 182.0, 0.0, 0.0}, // Exact 0-180 is ambiguous.
	{0.0, 182.0, 0.25, 315.5},
	{0.0, 182.0, 0.5, 271.0},
	{0.0, 182.0, 1.0, 182.0},
	{0.0, 270.0, 0.0, 0.0},
	{0.0, 270.0, 0.25, 337.5},
	{0.0, 270.0, 0.5, 315.0},
	{0.0, 270.0, 1.0, 270.0},
	{0.0, 359.0, 0.0, 0.0},
	{0.0, 359.0, 0.25, 359.75},
	{0.0, 359.0, 0.5, 359.5},
	{0.0, 359.0, 1.0, 359.0},
}

func TestInterpolation(t *testing.T) {
	// Forward
	for i, tt := range anglevals {
		res := interp_angle(tt.a0, tt.a1, tt.t)
		if !almosteq_eps(res, tt.at, 1e-15) {
			t.Errorf("%v. interp_angle(%v, %v, %v) => (%v), want %v", i, tt.a0, tt.a1, tt.t, res, tt.at)
		}
	}
	// Backward
	for i, tt := range anglevals {
		res := interp_angle(tt.a1, tt.a0, 1.0-tt.t)
		if !almosteq_eps(res, tt.at, 1e-15) {
			t.Errorf("%v. interp_angle(%v, %v, %v) => (%v), want %v", i, tt.a1, tt.a0, 1.0-tt.t, res, tt.at)
		}
	}
}

// Grays must have no chroma, which requires D65 to be the white point that the
// sRGB-to-XYZ matrix maps R=G=B=1 to.
func TestGraysAreNeutral(t *testing.T) {
	for i := 0; i <= 255; i++ {
		v := float64(i) / 255.0
		gray := Color{v, v, v}
		if _, c, _ := gray.Hcl(); c > exactDelta {
			t.Errorf("%v.Hcl() chroma == %v, want 0", gray, c)
		}
		if _, c, _ := gray.LuvLCh(); c > exactDelta {
			t.Errorf("%v.LuvLCh() chroma == %v, want 0", gray, c)
		}
		if _, c, _ := gray.HclWhiteRef(D50); c > exactDelta {
			t.Errorf("%v.HclWhiteRef(D50) chroma == %v, want 0", gray, c)
		}
		if _, c, _ := gray.LuvLChWhiteRef(D50); c > exactDelta {
			t.Errorf("%v.LuvLChWhiteRef(D50) chroma == %v, want 0", gray, c)
		}
	}
}

// Hues on the axes and diagonals of the a/b plane must round-trip (#91).
func TestCylindricalHueRoundTrip(t *testing.T) {
	hueDiff := func(h1, h2 float64) float64 {
		d := math.Abs(h1 - h2)
		return math.Min(d, 360-d)
	}
	for _, hue := range []float64{0, 44, 45, 46, 90, 135, 180, 225, 270, 315} {
		if h, c, l := Hcl(hue, 0.3, 0.6).Hcl(); hueDiff(h, hue) > exactDelta || math.Abs(c-0.3) > exactDelta || math.Abs(l-0.6) > exactDelta {
			t.Errorf("Hcl(%v, 0.3, 0.6).Hcl() = (%v, %v, %v)", hue, h, c, l)
		}
		if l, c, h := LuvLCh(0.6, 0.3, hue).LuvLCh(); hueDiff(h, hue) > exactDelta || math.Abs(c-0.3) > exactDelta || math.Abs(l-0.6) > exactDelta {
			t.Errorf("LuvLCh(0.6, 0.3, %v).LuvLCh() = (%v, %v, %v)", hue, l, c, h)
		}
		if l, c, h := OkLch(0.6, 0.1, hue).OkLch(); hueDiff(h, hue) > exactDelta || math.Abs(c-0.1) > exactDelta || math.Abs(l-0.6) > exactDelta {
			t.Errorf("OkLch(0.6, 0.1, %v).OkLch() = (%v, %v, %v)", hue, l, c, h)
		}
	}
}

// Grays have no hue, and report hue 0 in every cylindrical space.
func TestGrayHueIsZero(t *testing.T) {
	for i := 0; i <= 255; i++ {
		v := float64(i) / 255.0
		gray := Color{v, v, v}
		if h, _, _ := gray.Hcl(); h != 0 {
			t.Errorf("%v.Hcl() hue == %v, want 0", gray, h)
		}
		if _, _, h := gray.LuvLCh(); h != 0 {
			t.Errorf("%v.LuvLCh() hue == %v, want 0", gray, h)
		}
		if _, _, h := gray.OkLch(); h != 0 {
			t.Errorf("%v.OkLch() hue == %v, want 0", gray, h)
		}
	}
}

// Blending a gray with a color must keep the color's hue instead of sweeping
// through hue 0, in both directions. Lab(0.5, 0, 0) is a gray whose RGB
// components differ by rounding error.
func TestBlendWithGray(t *testing.T) {
	type lch struct {
		name  string
		get   func(Color) (l, c, h float64)
		make  func(l, c, h float64) Color
		blend func(Color, Color, float64) Color
	}
	spaces := []lch{
		{"Hcl", func(c Color) (float64, float64, float64) { h, ch, l := c.Hcl(); return l, ch, h },
			func(l, c, h float64) Color { return Hcl(h, c, l) }, Color.BlendHcl},
		{"LuvLCh", Color.LuvLCh, LuvLCh, Color.BlendLuvLCh},
		{"OkLch", Color.OkLch, OkLch, Color.BlendOkLch},
	}
	grays := []Color{{0, 0, 0}, {0.5, 0.5, 0.5}, {1, 1, 1}, Lab(0.5, 0, 0)}
	accent, _ := Hex("#0066ff")
	for _, sp := range spaces {
		for _, gray := range grays {
			grayL, grayC, _ := sp.get(gray)
			accentL, accentC, accentH := sp.get(accent)
			want := sp.make((grayL+accentL)/2, (grayC+accentC)/2, accentH)
			for _, got := range []Color{sp.blend(gray, accent, 0.5), sp.blend(accent, gray, 0.5)} {
				if math.Abs(got.R-want.R) > exactDelta || math.Abs(got.G-want.G) > exactDelta || math.Abs(got.B-want.B) > exactDelta {
					t.Errorf("%s blend of %v and %v == %v, want %v", sp.name, gray, accent, got, want)
				}
			}
		}
	}
}

// Components outside [0..1] must clamp instead of wrapping around.
func TestOutOfGamutOutputClamps(t *testing.T) {
	for _, tt := range []struct {
		c    Color
		hex  string
		rgb  [3]uint8
		rgba [3]uint32
	}{
		{Color{0.5, 1.0079, -0.01}, "#80ff00", [3]uint8{128, 255, 0}, [3]uint32{32768, 65535, 0}},
		{Color{-3, 2, 1e9}, "#00ffff", [3]uint8{0, 255, 255}, [3]uint32{0, 65535, 65535}},
	} {
		if got := tt.c.Hex(); got != tt.hex {
			t.Errorf("%v.Hex() == %v, want %v", tt.c, got, tt.hex)
		}
		if r, g, b := tt.c.RGB255(); [3]uint8{r, g, b} != tt.rgb {
			t.Errorf("%v.RGB255() == %v, want %v", tt.c, [3]uint8{r, g, b}, tt.rgb)
		}
		if r, g, b, a := tt.c.RGBA(); [3]uint32{r, g, b} != tt.rgba || a != 0xffff {
			t.Errorf("%v.RGBA() == %v, want %v", tt.c, [4]uint32{r, g, b, a}, tt.rgba)
		}
	}
}
