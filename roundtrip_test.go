package colorful

import (
	"math"
	"testing"
)

// roundTripColors returns a grid of sRGB colors, including black, white, the
// primaries and secondaries, and grays.
func roundTripColors() []Color {
	var cols []Color
	for r := 0; r <= 255; r += 15 {
		for g := 0; g <= 255; g += 15 {
			for b := 0; b <= 255; b += 15 {
				cols = append(cols, Color{float64(r) / 255, float64(g) / 255, float64(b) / 255})
			}
		}
	}
	return cols
}

func nearColor(c1, c2 Color, eps float64) bool {
	return math.Abs(c1.R-c2.R) <= eps && math.Abs(c1.G-c2.G) <= eps && math.Abs(c1.B-c2.B) <= eps
}

// Converting to each color space and back must give the same color, up to
// floating point rounding. Golden values alone can miss a forward and inverse
// conversion that do not match.
func TestRoundTrip(t *testing.T) {
	spaces := []struct {
		name string
		f    func(Color) Color
	}{
		{"Hex", func(c Color) Color { c, _ = Hex(c.Hex()); return c }},
		{"LinearRgb", func(c Color) Color { return LinearRgb(c.LinearRgb()) }},
		{"Hsv", func(c Color) Color { return Hsv(c.Hsv()) }},
		{"Hsl", func(c Color) Color { return Hsl(c.Hsl()) }},
		{"Xyz", func(c Color) Color { return Xyz(c.Xyz()) }},
		{"Xyy", func(c Color) Color { return Xyy(c.Xyy()) }},
		{"Lab", func(c Color) Color { return Lab(c.Lab()) }},
		{"Luv", func(c Color) Color { return Luv(c.Luv()) }},
		{"Hcl", func(c Color) Color { return Hcl(c.Hcl()) }},
		{"LuvLCh", func(c Color) Color { return LuvLCh(c.LuvLCh()) }},
		{"LabWhiteRef(D50)", func(c Color) Color { l, a, b := c.LabWhiteRef(D50); return LabWhiteRef(l, a, b, D50) }},
		{"LuvWhiteRef(D50)", func(c Color) Color { l, u, v := c.LuvWhiteRef(D50); return LuvWhiteRef(l, u, v, D50) }},
		{"HclWhiteRef(D50)", func(c Color) Color { h, ch, l := c.HclWhiteRef(D50); return HclWhiteRef(h, ch, l, D50) }},
		{"LuvLChWhiteRef(D50)", func(c Color) Color { l, ch, h := c.LuvLChWhiteRef(D50); return LuvLChWhiteRef(l, ch, h, D50) }},
		{"OkLab", func(c Color) Color { return OkLab(c.OkLab()) }},
		{"OkLch", func(c Color) Color { return OkLch(c.OkLch()) }},
		{"Okhsl", func(c Color) Color { return Okhsl(c.Okhsl()) }},
		{"Okhsv", func(c Color) Color { return Okhsv(c.Okhsv()) }},
		{"HSLuv", func(c Color) Color { return HSLuv(c.HSLuv()) }},
		{"HPLuv", func(c Color) Color { return HPLuv(c.HPLuv()) }},
		{"XyzD50", func(c Color) Color { return XyzD50(c.XyzD50()) }},
		{"DisplayP3", func(c Color) Color { return DisplayP3(c.DisplayP3()) }},
		{"A98Rgb", func(c Color) Color { return A98Rgb(c.A98Rgb()) }},
		{"ProPhotoRgb", func(c Color) Color { return ProPhotoRgb(c.ProPhotoRgb()) }},
		{"Rec2020", func(c Color) Color { return Rec2020(c.Rec2020()) }},
	}
	cols := roundTripColors()
	for _, sp := range spaces {
		failures := 0
		for _, c := range cols {
			if got := sp.f(c); !nearColor(got, c, exactDelta) {
				if failures < 5 {
					t.Errorf("%s round trip: %v -> %v", sp.name, c, got)
				}
				failures++
			}
		}
		if failures > 5 {
			t.Errorf("%s round trip: %d more failures", sp.name, failures-5)
		}
	}
}

// Every blend gives c1 at t = 0 and c2 at t = 1, up to floating point rounding.
func TestBlendEndpoints(t *testing.T) {
	blends := []struct {
		name string
		f    func(c1, c2 Color, t float64) Color
	}{
		{"BlendRgb", Color.BlendRgb},
		{"BlendLinearRgb", Color.BlendLinearRgb},
		{"BlendHsv", Color.BlendHsv},
		{"BlendLab", Color.BlendLab},
		{"BlendLuv", Color.BlendLuv},
		{"BlendHcl", Color.BlendHcl},
		{"BlendLuvLCh", Color.BlendLuvLCh},
		{"BlendOkLab", Color.BlendOkLab},
		{"BlendOkLch", Color.BlendOkLch},
		{"BlendDisplayP3", Color.BlendDisplayP3},
		{"BlendA98Rgb", Color.BlendA98Rgb},
		{"BlendProPhotoRgb", Color.BlendProPhotoRgb},
		{"BlendRec2020", Color.BlendRec2020},
	}
	cols := roundTripColors()
	for _, bl := range blends {
		failures := 0
		for i, c1 := range cols {
			// Pair each color with one far away in the grid.
			c2 := cols[(i*7919+len(cols)/2)%len(cols)]
			for _, end := range []struct {
				t    float64
				want Color
			}{{0, c1}, {1, c2}} {
				if got := bl.f(c1, c2, end.t); !nearColor(got, end.want, exactDelta) {
					if failures < 5 {
						t.Errorf("%v.%s(%v, %v) = %v, want %v", c1, bl.name, c2, end.t, got, end.want)
					}
					failures++
				}
			}
		}
		if failures > 5 {
			t.Errorf("%s: %d more failures", bl.name, failures-5)
		}
	}
}

// White maps to each space's white point. This catches constants that
// disagree in both directions alike, which a round trip cannot.
func TestWhiteMapsToWhitePoint(t *testing.T) {
	check := func(name string, want [3]float64, x, y, z float64) {
		if math.Abs(x-want[0]) > exactDelta || math.Abs(y-want[1]) > exactDelta || math.Abs(z-want[2]) > exactDelta {
			t.Errorf("white in %s = (%v, %v, %v), want %v", name, x, y, z, want)
		}
	}
	white := Color{1, 1, 1}
	x, y, z := white.Xyz()
	check("Xyz", D65, x, y, z)
	x, y, z = white.Xyy()
	check("Xyy", [3]float64{0.3127, 0.3290, 1}, x, y, z)
	x, y, z = white.XyzD50()
	check("XyzD50", D50, x, y, z)
	x, y, z = white.Lab()
	check("Lab", [3]float64{1, 0, 0}, x, y, z)
	x, y, z = white.Luv()
	check("Luv", [3]float64{1, 0, 0}, x, y, z)
	x, y, z = white.LabWhiteRef(D50)
	check("LabWhiteRef(D50)", [3]float64{1, 0, 0}, x, y, z)
	x, y, z = white.LuvWhiteRef(D50)
	check("LuvWhiteRef(D50)", [3]float64{1, 0, 0}, x, y, z)
	x, y, z = white.OkLab()
	check("OkLab", [3]float64{1, 0, 0}, x, y, z)
}

// Grays have zero chroma or saturation in every space that has one.
func TestGraysHaveNoChroma(t *testing.T) {
	for i := 0; i <= 255; i++ {
		v := float64(i) / 255.0
		gray := Color{v, v, v}
		chromas := map[string]float64{}
		_, chromas["Hsv"], _ = gray.Hsv()
		_, chromas["Hsl"], _ = gray.Hsl()
		_, chromas["Hcl"], _ = gray.Hcl()
		_, chromas["LuvLCh"], _ = gray.LuvLCh()
		_, chromas["HclWhiteRef(D50)"], _ = gray.HclWhiteRef(D50)
		_, chromas["LuvLChWhiteRef(D50)"], _ = gray.LuvLChWhiteRef(D50)
		_, chromas["OkLch"], _ = gray.OkLch()
		_, chromas["Okhsl"], _ = gray.Okhsl()
		_, chromas["Okhsv"], _ = gray.Okhsv()
		_, chromas["HSLuv"], _ = gray.HSLuv()
		_, chromas["HPLuv"], _ = gray.HPLuv()
		for name, c := range chromas {
			if math.Abs(c) > exactDelta {
				t.Errorf("%v in %s has chroma or saturation %v, want 0", gray, name, c)
			}
		}
	}
}
