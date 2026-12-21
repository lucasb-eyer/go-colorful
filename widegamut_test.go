package colorful

import (
	"math"
	"testing"
)

// Reference values computed using the CSS Color Level 4 spec's conversion code.
// Each entry maps an sRGB color to its representation in each wide-gamut space.
// White's XyzD50 is CSS Color 4's D50, which it defines from the chromaticity
// (0.3457, 0.3585): https://www.w3.org/TR/css-color-4/#color-conversion-code
var widegamutVals = []struct {
	c         Color
	displayP3 [3]float64
	a98Rgb    [3]float64
	proPhoto  [3]float64
	rec2020   [3]float64
	xyzD50    [3]float64
}{
	// White
	{Color{1.0, 1.0, 1.0},
		[3]float64{1.0, 1.0, 1.0},
		[3]float64{1.0, 1.0, 1.0},
		[3]float64{1.0, 1.0, 1.0},
		[3]float64{1.0, 1.0, 1.0},
		[3]float64{0.3457 / 0.3585, 1, (1 - 0.3457 - 0.3585) / 0.3585},
	},
	// Black
	{Color{0.0, 0.0, 0.0},
		[3]float64{0.0, 0.0, 0.0},
		[3]float64{0.0, 0.0, 0.0},
		[3]float64{0.0, 0.0, 0.0},
		[3]float64{0.0, 0.0, 0.0},
		[3]float64{0.0, 0.0, 0.0},
	},
}

/// Roundtrip tests ///
///////////////////////
// Encode sRGB -> space -> sRGB and verify identity within tolerance.

func TestDisplayP3Roundtrip(t *testing.T) {
	for _, tt := range vals {
		r, g, b := tt.c.DisplayP3()
		c := DisplayP3(r, g, b)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v -> DisplayP3 -> sRGB = %v, want %v", tt.c, c, tt.c)
		}
	}
}

func TestA98RgbRoundtrip(t *testing.T) {
	for _, tt := range vals {
		r, g, b := tt.c.A98Rgb()
		c := A98Rgb(r, g, b)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v -> A98Rgb -> sRGB = %v, want %v", tt.c, c, tt.c)
		}
	}
}

func TestProPhotoRgbRoundtrip(t *testing.T) {
	for _, tt := range vals {
		r, g, b := tt.c.ProPhotoRgb()
		c := ProPhotoRgb(r, g, b)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v -> ProPhotoRgb -> sRGB = %v, want %v", tt.c, c, tt.c)
		}
	}
}

func TestRec2020Roundtrip(t *testing.T) {
	for _, tt := range vals {
		r, g, b := tt.c.Rec2020()
		c := Rec2020(r, g, b)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v -> Rec2020 -> sRGB = %v, want %v", tt.c, c, tt.c)
		}
	}
}

func TestXyzD50Roundtrip(t *testing.T) {
	for _, tt := range vals {
		x, y, z := tt.c.XyzD50()
		c := XyzD50(x, y, z)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v -> XyzD50 -> sRGB = %v, want %v", tt.c, c, tt.c)
		}
	}
}

/// Bradford adaptation roundtrip ///
/////////////////////////////////////

func TestBradfordRoundtrip(t *testing.T) {
	for _, tt := range vals {
		x, y, z := tt.c.Xyz()
		x50, y50, z50 := D65ToD50(x, y, z)
		x65, y65, z65 := D50ToD65(x50, y50, z50)
		if !near(x, x65, exactDelta) || !near(y, y65, exactDelta) || !near(z, z65, exactDelta) {
			t.Errorf("Bradford roundtrip: (%v,%v,%v) -> D50 -> D65 = (%v,%v,%v)", x, y, z, x65, y65, z65)
		}
	}
}

// D50ToD65 must equal the CSS Color 4 D50_to_D65 matrix that D65ToD50 already cites.
func TestBradfordMatchesCSSColor4(t *testing.T) {
	// CSS Color 4 D50_to_D65, https://drafts.csswg.org/css-color-4/conversions.js
	want := [3][3]float64{
		{0.955473421488075, -0.02309845494876471, 0.06325924320057072},
		{-0.0283697093338637, 1.0099953980813041, 0.021041441191917323},
		{0.012314014864481998, -0.020507649298898964, 1.330365926242124},
	}
	basis := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for col := 0; col < 3; col++ {
		xo, yo, zo := D50ToD65(basis[col][0], basis[col][1], basis[col][2])
		got := [3]float64{xo, yo, zo}
		for row := 0; row < 3; row++ {
			if math.Abs(got[row]-want[row][col]) > exactDelta {
				t.Errorf("D50ToD65[%d][%d] = %.16g, want %.16g", row, col, got[row], want[row][col])
			}
		}
	}
}

// D50ToD65 must invert D65ToD50.
func TestBradfordMutualInverse(t *testing.T) {
	basis := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for _, v := range basis {
		x50, y50, z50 := D65ToD50(v[0], v[1], v[2])
		x, y, z := D50ToD65(x50, y50, z50)
		if math.Abs(x-v[0]) > exactDelta || math.Abs(y-v[1]) > exactDelta || math.Abs(z-v[2]) > exactDelta {
			t.Errorf("D65->D50->D65 of %v = (%v, %v, %v), want identity", v, x, y, z)
		}
	}
}

/// Reference value tests ///
/////////////////////////////

func TestDisplayP3WhiteBlack(t *testing.T) {
	for i, tt := range widegamutVals {
		r, g, b := tt.c.DisplayP3()
		if !near(r, tt.displayP3[0], exactDelta) || !near(g, tt.displayP3[1], exactDelta) || !near(b, tt.displayP3[2], exactDelta) {
			t.Errorf("%v. %v.DisplayP3() => (%v, %v, %v), want %v", i, tt.c, r, g, b, tt.displayP3)
		}
	}
}

func TestA98RgbWhiteBlack(t *testing.T) {
	for i, tt := range widegamutVals {
		r, g, b := tt.c.A98Rgb()
		if !near(r, tt.a98Rgb[0], exactDelta) || !near(g, tt.a98Rgb[1], exactDelta) || !near(b, tt.a98Rgb[2], exactDelta) {
			t.Errorf("%v. %v.A98Rgb() => (%v, %v, %v), want %v", i, tt.c, r, g, b, tt.a98Rgb)
		}
	}
}

func TestProPhotoRgbWhiteBlack(t *testing.T) {
	for i, tt := range widegamutVals {
		r, g, b := tt.c.ProPhotoRgb()
		if !near(r, tt.proPhoto[0], exactDelta) || !near(g, tt.proPhoto[1], exactDelta) || !near(b, tt.proPhoto[2], exactDelta) {
			t.Errorf("%v. %v.ProPhotoRgb() => (%v, %v, %v), want %v", i, tt.c, r, g, b, tt.proPhoto)
		}
	}
}

func TestRec2020WhiteBlack(t *testing.T) {
	for i, tt := range widegamutVals {
		r, g, b := tt.c.Rec2020()
		if !near(r, tt.rec2020[0], exactDelta) || !near(g, tt.rec2020[1], exactDelta) || !near(b, tt.rec2020[2], exactDelta) {
			t.Errorf("%v. %v.Rec2020() => (%v, %v, %v), want %v", i, tt.c, r, g, b, tt.rec2020)
		}
	}
}

func TestXyzD50WhiteBlack(t *testing.T) {
	for i, tt := range widegamutVals {
		x, y, z := tt.c.XyzD50()
		if !near(x, tt.xyzD50[0], exactDelta) || !near(y, tt.xyzD50[1], exactDelta) || !near(z, tt.xyzD50[2], exactDelta) {
			t.Errorf("%v. %v.XyzD50() => (%v, %v, %v), want %v", i, tt.c, x, y, z, tt.xyzD50)
		}
	}
}

/// Transfer function tests ///
///////////////////////////////

func TestA98TransferRoundtrip(t *testing.T) {
	for v := 0.0; v <= 1.0; v += 0.01 {
		lin := linearizeA98(v)
		back := delinearizeA98(lin)
		if math.Abs(v-back) > exactDelta {
			t.Errorf("A98 transfer roundtrip: %v -> %v -> %v", v, lin, back)
		}
	}
}

func TestProPhotoTransferRoundtrip(t *testing.T) {
	for v := 0.0; v <= 1.0; v += 0.01 {
		lin := linearizeProPhoto(v)
		back := delinearizeProPhoto(lin)
		if math.Abs(v-back) > exactDelta {
			t.Errorf("ProPhoto transfer roundtrip: %v -> %v -> %v", v, lin, back)
		}
	}
}

func TestRec2020TransferRoundtrip(t *testing.T) {
	for v := 0.0; v <= 1.0; v += 0.01 {
		lin := linearizeRec2020(v)
		back := delinearizeRec2020(lin)
		if math.Abs(v-back) > exactDelta {
			t.Errorf("Rec2020 transfer roundtrip: %v -> %v -> %v", v, lin, back)
		}
	}
}

/// sRGB primary roundtrip through each space ///
//////////////////////////////////////////////////
// sRGB red, green, blue through each wide-gamut space.

func TestSRGBPrimariesDisplayP3(t *testing.T) {
	primaries := []Color{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}
	for _, c := range primaries {
		r, g, b := c.DisplayP3()
		back := DisplayP3(r, g, b)
		if !nearColor(back, c, exactDelta) {
			t.Errorf("sRGB primary %v through DisplayP3 (%v,%v,%v) = %v", c, r, g, b, back)
		}
	}
}

func TestSRGBPrimariesA98Rgb(t *testing.T) {
	primaries := []Color{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}
	for _, c := range primaries {
		r, g, b := c.A98Rgb()
		back := A98Rgb(r, g, b)
		if !nearColor(back, c, exactDelta) {
			t.Errorf("sRGB primary %v through A98Rgb (%v,%v,%v) = %v", c, r, g, b, back)
		}
	}
}

func TestSRGBPrimariesProPhotoRgb(t *testing.T) {
	primaries := []Color{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}
	for _, c := range primaries {
		r, g, b := c.ProPhotoRgb()
		back := ProPhotoRgb(r, g, b)
		if !nearColor(back, c, exactDelta) {
			t.Errorf("sRGB primary %v through ProPhotoRgb (%v,%v,%v) = %v", c, r, g, b, back)
		}
	}
}

func TestSRGBPrimariesRec2020(t *testing.T) {
	primaries := []Color{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}
	for _, c := range primaries {
		r, g, b := c.Rec2020()
		back := Rec2020(r, g, b)
		if !nearColor(back, c, exactDelta) {
			t.Errorf("sRGB primary %v through Rec2020 (%v,%v,%v) = %v", c, r, g, b, back)
		}
	}
}

/// Blend endpoint tests ///
////////////////////////////

func TestBlendDisplayP3Endpoints(t *testing.T) {
	c1, _ := Hex("#1a1a46")
	c2, _ := Hex("#666666")
	if b := c1.BlendDisplayP3(c2, 0).Hex(); b != c1.Hex() {
		t.Errorf("BlendDisplayP3 t=0: got %v, want %v", b, c1.Hex())
	}
	if b := c1.BlendDisplayP3(c2, 1).Hex(); b != c2.Hex() {
		t.Errorf("BlendDisplayP3 t=1: got %v, want %v", b, c2.Hex())
	}
}

func TestBlendA98RgbEndpoints(t *testing.T) {
	c1, _ := Hex("#1a1a46")
	c2, _ := Hex("#666666")
	if b := c1.BlendA98Rgb(c2, 0).Hex(); b != c1.Hex() {
		t.Errorf("BlendA98Rgb t=0: got %v, want %v", b, c1.Hex())
	}
	if b := c1.BlendA98Rgb(c2, 1).Hex(); b != c2.Hex() {
		t.Errorf("BlendA98Rgb t=1: got %v, want %v", b, c2.Hex())
	}
}

func TestBlendProPhotoRgbEndpoints(t *testing.T) {
	c1, _ := Hex("#1a1a46")
	c2, _ := Hex("#666666")
	if b := c1.BlendProPhotoRgb(c2, 0).Hex(); b != c1.Hex() {
		t.Errorf("BlendProPhotoRgb t=0: got %v, want %v", b, c1.Hex())
	}
	if b := c1.BlendProPhotoRgb(c2, 1).Hex(); b != c2.Hex() {
		t.Errorf("BlendProPhotoRgb t=1: got %v, want %v", b, c2.Hex())
	}
}

func TestBlendRec2020Endpoints(t *testing.T) {
	c1, _ := Hex("#1a1a46")
	c2, _ := Hex("#666666")
	if b := c1.BlendRec2020(c2, 0).Hex(); b != c1.Hex() {
		t.Errorf("BlendRec2020 t=0: got %v, want %v", b, c1.Hex())
	}
	if b := c1.BlendRec2020(c2, 1).Hex(); b != c2.Hex() {
		t.Errorf("BlendRec2020 t=1: got %v, want %v", b, c2.Hex())
	}
}

/// XYZ D50 consistency with the D50 white point ///
/////////////////////////////////////////////////////

// sRGB white converted to XYZ D50 must land exactly on D50.
func TestXyzD50ConsistentWithLabD50(t *testing.T) {
	x, y, z := Color{1, 1, 1}.XyzD50()
	if math.Abs(x-D50[0]) > exactDelta || math.Abs(y-D50[1]) > exactDelta || math.Abs(z-D50[2]) > exactDelta {
		t.Errorf("White XyzD50() = (%v, %v, %v), want %v", x, y, z, D50)
	}
}

// bradfordAdapt must agree with the CSS Color 4 D65ToD50 and D50ToD65 matrices.
func TestBradfordAdaptMatchesCSS(t *testing.T) {
	for _, xyz := range [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {0.2, 0.5, 0.9}} {
		x1, y1, z1 := bradfordAdapt(xyz[0], xyz[1], xyz[2], D65, D50)
		x2, y2, z2 := D65ToD50(xyz[0], xyz[1], xyz[2])
		if math.Abs(x1-x2) > exactDelta || math.Abs(y1-y2) > exactDelta || math.Abs(z1-z2) > exactDelta {
			t.Errorf("bradfordAdapt(%v, D65, D50) == %v, want %v", xyz, [3]float64{x1, y1, z1}, [3]float64{x2, y2, z2})
		}
		x1, y1, z1 = bradfordAdapt(xyz[0], xyz[1], xyz[2], D50, D65)
		x2, y2, z2 = D50ToD65(xyz[0], xyz[1], xyz[2])
		if math.Abs(x1-x2) > exactDelta || math.Abs(y1-y2) > exactDelta || math.Abs(z1-z2) > exactDelta {
			t.Errorf("bradfordAdapt(%v, D50, D65) == %v, want %v", xyz, [3]float64{x1, y1, z1}, [3]float64{x2, y2, z2})
		}
	}
}
