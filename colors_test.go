package colorful

import (
	"image/color"
	"math"
	"math/rand"
	"strings"
	"testing"
)

var bench_result float64 // Dummy for benchmarks to avoid optimization

// exactDelta is the tolerance for results that are exact up to float64 rounding.
// Rounding error in this package's conversions is a few times 1e-16, so this
// leaves room for error that accumulates across chained conversions.
const exactDelta = 1e-12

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
	{Color{1.0, 1.0, 1.0}, [3]float64{0.0, 0.0, 1.00}, [3]float64{0.0, 0.0, 1.0}, "#ffffff", [3]float64{0.9504559270516715, 0.9999999999999999, 1.0890577507598784}, [3]float64{0.3127, 0.329, 0.9999999999999999}, [3]float64{1.0, 0.0, 0.0}, [3]float64{1.0, 0.0, 0.0}, [3]float64{1.0, -3.608224830031759e-16, -7.216449660063518e-16}, [3]float64{1.0, 3.608224830031759e-16, 0.0}, [3]float64{0.0, 0.0, 1.0}, [3]float64{0.0, 0.0, 1.0}, [4]uint32{65535, 65535, 65535, 65535}, [3]uint8{255, 255, 255}},
	{Color{0.5, 1.0, 1.0}, [3]float64{180.0, 1.0, 0.75}, [3]float64{180.0, 0.5, 1.0}, "#80ffff", [3]float64{0.6263337247849776, 0.8328744894562358, 1.0738645225286272}, [3]float64{0.2472624317861771, 0.3288000685358575, 0.8328744894562358}, [3]float64{0.9314014067993363, -0.35326105028876065, -0.10892931406157323}, [3]float64{0.928007853393659, -0.3705650778176456, -0.1152427918825547}, [3]float64{0.9314014067993363, -0.5389917557578989, -0.11630818126686206}, [3]float64{0.928007853393659, -0.581032402408253, -0.08615410066608317}, [3]float64{197.137334506424, 0.36967413368133173, 0.9314014067993363}, [3]float64{197.27527828058516, 0.38807135681325866, 0.928007853393659}, [4]uint32{32768, 65535, 65535, 65535}, [3]uint8{128, 255, 255}},
	{Color{1.0, 0.5, 1.0}, [3]float64{300.0, 1.0, 0.75}, [3]float64{300.0, 0.5, 1.0}, "#ff80ff", [3]float64{0.6694093474881047, 0.4379068408728659, 0.9953755575720227}, [3]float64{0.3183582894558225, 0.2082601226355985, 0.4379068408728659}, [3]float64{0.7208836837263844, 0.6516866470142729, -0.422159710522942}, [3]float64{0.719977179018364, 0.6168865766166193, -0.41914318955266777}, [3]float64{0.7208836837263844, 0.6003720291937182, -0.7763701165834515}, [3]float64{0.719977179018364, 0.6614324095483818, -0.6794243820157986}, [3]float64{327.06501320641814, 0.7764755676037204, 0.7208836837263844}, [3]float64{325.8058770783787, 0.7458083277613329, 0.719977179018364}, [4]uint32{65535, 32768, 65535, 65535}, [3]uint8{255, 128, 255}},
	{Color{1.0, 1.0, 0.5}, [3]float64{60.0, 1.0, 0.75}, [3]float64{60.0, 0.5, 1.0}, "#ffff80", [3]float64{0.8086054524344983, 0.9432598101531307, 0.34197858444276624}, [3]float64{0.3861823094311962, 0.45049195597413516, 0.9432598101531307}, [3]float64{0.9776319121513382, -0.16584210343697947, 0.6020383062320507}, [3]float64{0.9812768127066637, -0.12174559296153632, 0.6000515621668505}, [3]float64{0.9776319121513382, 0.05758317361434014, 0.7983093253273169}, [3]float64{0.9812768127066637, 0.06039189030808601, 0.6380479396778234}, [3]float64{105.40116108366533, 0.6244627494439986, 0.9776319121513382}, [3]float64{101.46916355373111, 0.6122776058818694, 0.9812768127066637}, [4]uint32{65535, 65535, 32768, 65535}, [3]uint8{255, 255, 128}},
	{Color{0.5, 0.5, 1.0}, [3]float64{240.0, 1.0, 0.75}, [3]float64{240.0, 0.5, 1.0}, "#8080ff", [3]float64{0.3452871452214106, 0.2707813303291018, 0.9801823293407714}, [3]float64{0.21631133664169216, 0.16963583009597538, 0.2707813303291018}, [3]float64{0.590465782009091, 0.3329157754330486, -0.6370921813542463}, [3]float64{0.5819672182842934, 0.2593742579825481, -0.6476119427987111}, [3]float64{0.590465782009091, -0.07565582664138469, -1.0488611191815715}, [3]float64{0.5819672182842934, -0.08834615942048585, -0.9333883193443223}, [3]float64{297.58954806135205, 0.7188319421637438, 0.590465782009091}, [3]float64{291.82653435368377, 0.6976218418022178, 0.5819672182842934}, [4]uint32{32768, 32768, 65535, 65535}, [3]uint8{128, 128, 255}},
	{Color{1.0, 0.5, 0.5}, [3]float64{0.0, 1.0, 0.75}, [3]float64{0.0, 0.5, 1.0}, "#ff8080", [3]float64{0.5275588728709314, 0.3811666510259966, 0.2482963912549106}, [3]float64{0.4559627315284678, 0.32943771075932926, 0.3811666510259966}, [3]float64{0.6810651175517378, 0.4838471694617158, 0.22830371736162866}, [3]float64{0.6867235335273867, 0.49469437699418584, 0.23928890719141016}, [3]float64{0.6810651175517378, 0.9213820626528565, 0.19882358276217857}, [3]float64{0.6867235335273867, 0.9558841185432546, 0.1417362202740302}, [3]float64{25.260323259850605, 0.5350052997468836, 0.6810651175517378}, [3]float64{25.813545641353166, 0.5495286232167756, 0.6867235335273867}, [4]uint32{65535, 32768, 32768, 65535}, [3]uint8{255, 128, 128}},
	{Color{0.5, 1.0, 0.5}, [3]float64{120.0, 1.0, 0.75}, [3]float64{120.0, 0.5, 1.0}, "#80ff80", [3]float64{0.4844832501678044, 0.7761342996093665, 0.326785356211515}, [3]float64{0.30520496613684384, 0.48893339975711136, 0.7761342996093665}, [3]float64{0.9060320980479645, -0.6008659568124686, 0.49902755341228056}, [3]float64{0.9066500687660626, -0.5564846491759762, 0.4905610196041992}, [3]float64{0.9060320980479645, -0.5886092903074864, 0.7611591498555225}, [3]float64{0.9066500687660626, -0.6091539748014254, 0.62572389394181}, [3]float64{140.2898958727686, 0.7810687531330451, 0.9060320980479645}, [3]float64{138.60267620329589, 0.7418391191650793, 0.9066500687660626}, [4]uint32{32768, 65535, 32768, 65535}, [3]uint8{128, 255, 128}},
	{Color{0.5, 0.5, 0.5}, [3]float64{0.0, 0.0, 0.50}, [3]float64{0.0, 0.0, 0.5}, "#808080", [3]float64{0.20343667060423742, 0.21404114048223252, 0.23310316302365933}, [3]float64{0.3127, 0.329, 0.21404114048223252}, [3]float64{0.5338896474111431, 5.551115123125783e-16, 0.0}, [3]float64{0.5338896474111431, 5.551115123125783e-16, 0.0}, [3]float64{0.5338896474111431, -1.9263938822857872e-16, -7.705575529143149e-16}, [3]float64{0.5338896474111431, 7.705575529143149e-16, 0.0}, [3]float64{0.0, 5.551115123125783e-16, 0.5338896474111431}, [3]float64{0.0, 5.551115123125783e-16, 0.5338896474111431}, [4]uint32{32768, 32768, 32768, 65535}, [3]uint8{128, 128, 128}},
	{Color{0.0, 1.0, 1.0}, [3]float64{180.0, 1.0, 0.50}, [3]float64{180.0, 1.0, 1.0}, "#00ffff", [3]float64{0.5380651277857122, 0.7873609941284896, 1.0697269320442866}, [3]float64{0.2246474925251427, 0.3287309730905137, 0.7873609941284896}, [3]float64{0.9111475231670536, -0.48078888386977325, -0.14128985262449456}, [3]float64{0.9066601217606479, -0.5065650491461399, -0.14961671340663574}, [3]float64{0.9111475231670536, -0.704643799638778, -0.15205397466927034}, [3]float64{0.9066601217606479, -0.7625903295608242, -0.11307507765083503}, [3]float64{196.3765264724403, 0.5011195199824027, 0.9111475231670536}, [3]float64{196.45478915513263, 0.5281981729872175, 0.9066601217606479}, [4]uint32{0, 65535, 65535, 65535}, [3]uint8{0, 255, 255}},
	{Color{1.0, 0.0, 1.0}, [3]float64{300.0, 1.0, 0.50}, [3]float64{300.0, 1.0, 1.0}, "#ff00ff", [3]float64{0.5928715876677937, 0.28483132123224403, 0.9698629709652524}, [3]float64{0.3208933408702163, 0.15416571843869062, 0.28483132123224403}, [3]float64{0.6032273135455138, 0.9823744381318433, -0.6082891023104393}, [3]float64{0.6016894140086483, 0.9353958629561244, -0.6050080295653872}, [3]float64{0.6032273135455138, 0.8405560198975199, -1.0869636549176993}, [3]float64{0.6016894140086483, 0.9487456047046843, -0.9745529352074123}, [3]float64{328.2340882535772, 1.155454529042357, 0.6032273135455138}, [3]float64{327.10547104459664, 1.1140018564948737, 0.6016894140086483}, [4]uint32{65535, 0, 65535, 65535}, [3]uint8{255, 0, 255}},
	{Color{1.0, 1.0, 0.0}, [3]float64{60.0, 1.0, 0.50}, [3]float64{60.0, 1.0, 1.0}, "#ffff00", [3]float64{0.7699751386498372, 0.9278076846392662, 0.13852559851021778}, [3]float64{0.4193059997488717, 0.5052570001994254, 0.9278076846392662}, [3]float64{0.9713855934179699, -0.21559970814535034, 0.9448384001557011}, [3]float64{0.9760700786450093, -0.1574982839782768, 0.933935907059587}, [3]float64{0.9713855934179699, 0.07704219177269903, 1.0680811125089555}, [3]float64{0.9760700786450093, 0.07985897883667596, 0.84372018579942}, [3]float64{102.85405969397789, 0.9691247786333528, 0.9713855934179699}, [3]float64{99.57225496716153, 0.9471230057132577, 0.9760700786450093}, [4]uint32{65535, 65535, 0, 65535}, [3]uint8{255, 255, 0}},
	{Color{0.0, 0.0, 1.0}, [3]float64{240.0, 1.0, 0.50}, [3]float64{240.0, 1.0, 1.0}, "#0000ff", [3]float64{0.1804807884018343, 0.07219231536073371, 0.9505321522496606}, [3]float64{0.15, 0.06, 0.07219231536073371}, [3]float64{0.32300872903980177, 0.7919527030740425, -1.0785546553974266}, [3]float64{0.2956830197909668, 0.6828736460254686, -1.120297095251052}, [3]float64{0.32300872903980177, -0.09402407214824064, -1.3035108850356179}, [3]float64{0.2956830197909668, -0.11544316927336766, -1.2196716467888056}, [3]float64{306.2888032572933, 1.3380841634911251, 0.32300872903980177}, [3]float64{301.3642677330783, 1.312014480889621, 0.2956830197909668}, [4]uint32{0, 0, 65535, 65535}, [3]uint8{0, 0, 255}},
	{Color{0.0, 1.0, 0.0}, [3]float64{120.0, 1.0, 0.50}, [3]float64{120.0, 1.0, 1.0}, "#00ff00", [3]float64{0.35758433938387796, 0.7151686787677559, 0.11919477979462595}, [3]float64{0.3, 0.6, 0.7151686787677559}, [3]float64{0.8773551910966, -0.8618159689039895, 0.8318662027363}, [3]float64{0.878185343650279, -0.792710607755514, 0.8099458148439911}, [3]float64{0.8773551910966, -0.8306711971440057, 1.074181112393423}, [3]float64{0.878185343650279, -0.8492608457108943, 0.8723620387173286}, [3]float64{136.0130686850149, 1.1978013789910384, 0.8773551910966}, [3]float64{134.38385636182159, 1.1333147535576393, 0.878185343650279}, [4]uint32{0, 65535, 0, 65535}, [3]uint8{0, 255, 0}},
	{Color{1.0, 0.0, 0.0}, [3]float64{0.0, 1.0, 0.50}, [3]float64{0.0, 1.0, 1.0}, "#ff0000", [3]float64{0.41239079926595934, 0.2126390058715103, 0.019330818715591825}, [3]float64{0.64, 0.33, 0.2126390058715103}, [3]float64{0.5323711559542936, 0.8009011352310386, 0.6720326351172214}, [3]float64{0.5429054140467191, 0.8080492817043522, 0.6989096476862429}, [3]float64{0.5323711559542936, 1.7500982216288483, 0.3776509362555981}, [3]float64{0.5429054140467191, 1.750358201285119, 0.25953894490253193}, [3]float64{39.99986515439812, 1.0455001152926586, 0.5323711559542936}, [3]float64{40.857656505011626, 1.068371816032147, 0.5429054140467191}, [4]uint32{65535, 0, 0, 65535}, [3]uint8{255, 0, 0}},
	{Color{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.00}, [3]float64{0.0, 0.0, 0.0}, "#000000", [3]float64{0.0, 0.0, 0.0}, [3]float64{0.3127, 0.329, 0.0}, [3]float64{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.0}, [3]float64{0.0, 0.0, 0.0}, [4]uint32{0, 0, 0, 65535}, [3]uint8{0, 0, 0}},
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

// rgb255Color returns the color that 8-bit components encode exactly.
func rgb255Color(c [3]uint8) Color {
	return Color{float64(c[0]) / 255, float64(c[1]) / 255, float64(c[2]) / 255}
}

/// RGBA ///
////////////

func TestRGBAConversion(t *testing.T) {
	for i, tt := range vals {
		r, g, b, a := tt.c.RGBA()
		if r != tt.rgba[0] || g != tt.rgba[1] || b != tt.rgba[2] || a != tt.rgba[3] {
			t.Errorf("%v. %v.RGBA() => (%v), want %v", i, tt.c, []uint32{r, g, b, a}, tt.rgba)
		}
	}
}

/// RGB255 ///
////////////

func TestRGB255Conversion(t *testing.T) {
	for i, tt := range vals {
		r, g, b := tt.c.RGB255()
		if r != tt.rgb255[0] || g != tt.rgb255[1] || b != tt.rgb255[2] {
			t.Errorf("%v. %v.RGB255() => (%v), want %v", i, tt.c, []uint8{r, g, b}, tt.rgb255)
		}
	}
}

/// HSV ///
///////////

func TestHsvCreation(t *testing.T) {
	for i, tt := range vals {
		c := Hsv(tt.hsv[0], tt.hsv[1], tt.hsv[2])
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Hsv(%v) => (%v), want %v", i, tt.hsv, c, tt.c)
		}
	}
}

func TestHsvConversion(t *testing.T) {
	for i, tt := range vals {
		h, s, v := tt.c.Hsv()
		if !near(h, tt.hsv[0], exactDelta) || !near(s, tt.hsv[1], exactDelta) || !near(v, tt.hsv[2], exactDelta) {
			t.Errorf("%v. %v.Hsv() => (%v), want %v", i, tt.c, []float64{h, s, v}, tt.hsv)
		}
	}
}

/// HSL ///
///////////

func TestHslCreation(t *testing.T) {
	for i, tt := range vals {
		c := Hsl(tt.hsl[0], tt.hsl[1], tt.hsl[2])
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Hsl(%v) => (%v), want %v", i, tt.hsl, c, tt.c)
		}
	}
}

func TestHslConversion(t *testing.T) {
	for i, tt := range vals {
		h, s, l := tt.c.Hsl()
		if !near(h, tt.hsl[0], exactDelta) || !near(s, tt.hsl[1], exactDelta) || !near(l, tt.hsl[2], exactDelta) {
			t.Errorf("%v. %v.Hsl() => (%v), want %v", i, tt.c, []float64{h, s, l}, tt.hsl)
		}
	}
}

/// Hex ///
///////////

func TestHexCreation(t *testing.T) {
	for i, tt := range vals {
		c, err := Hex(tt.hex)
		if err != nil || c != rgb255Color(tt.rgb255) {
			t.Errorf("%v. Hex(%v) => (%v), want %v", i, tt.hex, c, rgb255Color(tt.rgb255))
		}
	}
}

func TestHEXCreation(t *testing.T) {
	for i, tt := range vals {
		c, err := Hex(strings.ToUpper(tt.hex))
		if err != nil || c != rgb255Color(tt.rgb255) {
			t.Errorf("%v. HEX(%v) => (%v), want %v", i, strings.ToUpper(tt.hex), c, rgb255Color(tt.rgb255))
		}
	}
}

func TestShortHexCreation(t *testing.T) {
	for i, tt := range shorthexvals {
		c, err := Hex(tt.hex)
		if err != nil || !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Hex(%v) => (%v), want %v", i, tt.hex, c, tt.c)
		}
	}
}

func TestShortHEXCreation(t *testing.T) {
	for i, tt := range shorthexvals {
		c, err := Hex(strings.ToUpper(tt.hex))
		if err != nil || !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Hex(%v) => (%v), want %v", i, strings.ToUpper(tt.hex), c, tt.c)
		}
	}
}

func TestHexConversion(t *testing.T) {
	for i, tt := range vals {
		hex := tt.c.Hex()
		if hex != tt.hex {
			t.Errorf("%v. %v.Hex() => (%v), want %v", i, tt.c, hex, tt.hex)
		}
	}
}

func BenchmarkColorHex(b *testing.B) {
	b.ReportAllocs()
	c := Color{0.25, 0.5, 0.75}
	for i := 0; i < b.N; i++ {
		if c.Hex() != "#4080bf" {
			b.Fatal("unexpected color")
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
// So what we do here is just test that the FastLinearRgb approximations stay
// within the largest error that doc/fast_linear_fit.py reports for them.
func TestFastLinearRgb(t *testing.T) {
	const linearizeEps = 0.025 / 255
	const delinearizeEps = 0.04 / 255

	for i := 0; i <= 100000; i++ {
		v := float64(i) / 100000
		want, _, _ := Color{v, v, v}.LinearRgb()
		got, _, _ := Color{v, v, v}.FastLinearRgb()
		if !near(got, want, linearizeEps) {
			t.Errorf("Color{%v, %v, %v}.FastLinearRgb() = %v, want %v within %v", v, v, v, got, want, linearizeEps)
		}
		if got, want := FastLinearRgb(v, v, v), LinearRgb(v, v, v); !nearColor(got, want, delinearizeEps) {
			t.Errorf("FastLinearRgb(%v, %v, %v) = %v, want %v within %v", v, v, v, got, want, delinearizeEps)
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
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Xyz(%v) => (%v), want %v", i, tt.xyz, c, tt.c)
		}
	}
}

func TestXyzConversion(t *testing.T) {
	for i, tt := range vals {
		x, y, z := tt.c.Xyz()
		if !near(x, tt.xyz[0], exactDelta) || !near(y, tt.xyz[1], exactDelta) || !near(z, tt.xyz[2], exactDelta) {
			t.Errorf("%v. %v.Xyz() => (%v), want %v", i, tt.c, [3]float64{x, y, z}, tt.xyz)
		}
	}
}

// / xyY ///
// /////////
func TestXyyCreation(t *testing.T) {
	for i, tt := range vals {
		c := Xyy(tt.xyy[0], tt.xyy[1], tt.xyy[2])
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Xyy(%v) => (%v), want %v", i, tt.xyy, c, tt.c)
		}
	}
}

func TestXyyConversion(t *testing.T) {
	for i, tt := range vals {
		x, y, Y := tt.c.Xyy()
		if !near(x, tt.xyy[0], exactDelta) || !near(y, tt.xyy[1], exactDelta) || !near(Y, tt.xyy[2], exactDelta) {
			t.Errorf("%v. %v.Xyy() => (%v), want %v", i, tt.c, [3]float64{x, y, Y}, tt.xyy)
		}
	}
}

// / L*a*b* ///
// ////////////
func TestLabCreation(t *testing.T) {
	for i, tt := range vals {
		c := Lab(tt.lab[0], tt.lab[1], tt.lab[2])
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Lab(%v) => (%v), want %v", i, tt.lab, c, tt.c)
		}
	}
}

func TestLabConversion(t *testing.T) {
	for i, tt := range vals {
		l, a, b := tt.c.Lab()
		if !near(l, tt.lab[0], exactDelta) || !near(a, tt.lab[1], exactDelta) || !near(b, tt.lab[2], exactDelta) {
			t.Errorf("%v. %v.Lab() => (%v), want %v", i, tt.c, [3]float64{l, a, b}, tt.lab)
		}
	}
}

func TestLabWhiteRefCreation(t *testing.T) {
	for i, tt := range vals {
		c := LabWhiteRef(tt.lab50[0], tt.lab50[1], tt.lab50[2], D50)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. LabWhiteRef(%v, D50) => (%v), want %v", i, tt.lab50, c, tt.c)
		}
	}
}

func TestLabWhiteRefConversion(t *testing.T) {
	for i, tt := range vals {
		l, a, b := tt.c.LabWhiteRef(D50)
		if !near(l, tt.lab50[0], exactDelta) || !near(a, tt.lab50[1], exactDelta) || !near(b, tt.lab50[2], exactDelta) {
			t.Errorf("%v. %v.LabWhiteRef(D50) => (%v), want %v", i, tt.c, [3]float64{l, a, b}, tt.lab50)
		}
	}
}

// / L*u*v* ///
// ////////////
func TestLuvCreation(t *testing.T) {
	for i, tt := range vals {
		c := Luv(tt.luv[0], tt.luv[1], tt.luv[2])
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Luv(%v) => (%v), want %v", i, tt.luv, c, tt.c)
		}
	}
}

func TestLuvConversion(t *testing.T) {
	for i, tt := range vals {
		l, u, v := tt.c.Luv()
		if !near(l, tt.luv[0], exactDelta) || !near(u, tt.luv[1], exactDelta) || !near(v, tt.luv[2], exactDelta) {
			t.Errorf("%v. %v.Luv() => (%v), want %v", i, tt.c, [3]float64{l, u, v}, tt.luv)
		}
	}
}

func TestLuvWhiteRefCreation(t *testing.T) {
	for i, tt := range vals {
		c := LuvWhiteRef(tt.luv50[0], tt.luv50[1], tt.luv50[2], D50)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. LuvWhiteRef(%v, D50) => (%v), want %v", i, tt.luv50, c, tt.c)
		}
	}
}

func TestLuvWhiteRefConversion(t *testing.T) {
	for i, tt := range vals {
		l, u, v := tt.c.LuvWhiteRef(D50)
		if !near(l, tt.luv50[0], exactDelta) || !near(u, tt.luv50[1], exactDelta) || !near(v, tt.luv50[2], exactDelta) {
			t.Errorf("%v. %v.LuvWhiteRef(D50) => (%v), want %v", i, tt.c, [3]float64{l, u, v}, tt.luv50)
		}
	}
}

// / HCL ///
// /////////
// CIE-L*a*b* in polar coordinates.
func TestHclCreation(t *testing.T) {
	for i, tt := range vals {
		c := Hcl(tt.hcl[0], tt.hcl[1], tt.hcl[2])
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. Hcl(%v) => (%v), want %v", i, tt.hcl, c, tt.c)
		}
	}
}

func TestHclConversion(t *testing.T) {
	for i, tt := range vals {
		h, c, l := tt.c.Hcl()
		if !near(h, tt.hcl[0], exactDelta) || !near(c, tt.hcl[1], exactDelta) || !near(l, tt.hcl[2], exactDelta) {
			t.Errorf("%v. %v.Hcl() => (%v), want %v", i, tt.c, [3]float64{h, c, l}, tt.hcl)
		}
	}
}

func TestHclWhiteRefCreation(t *testing.T) {
	for i, tt := range vals {
		c := HclWhiteRef(tt.hcl50[0], tt.hcl50[1], tt.hcl50[2], D50)
		if !nearColor(c, tt.c, exactDelta) {
			t.Errorf("%v. HclWhiteRef(%v, D50) => (%v), want %v", i, tt.hcl50, c, tt.c)
		}
	}
}

func TestHclWhiteRefConversion(t *testing.T) {
	for i, tt := range vals {
		h, c, l := tt.c.HclWhiteRef(D50)
		if !near(h, tt.hcl50[0], exactDelta) || !near(c, tt.hcl50[1], exactDelta) || !near(l, tt.hcl50[2], exactDelta) {
			t.Errorf("%v. %v.HclWhiteRef(D50) => (%v), want %v", i, tt.c, [3]float64{h, c, l}, tt.hcl50)
		}
	}
}

// / Oklab ///
// ///////////

// Computed with ColorAide 8.17.4 (https://facelessuser.github.io/coloraide/).
func TestRgbToOkLab(t *testing.T) {
	for i, tCase := range []struct {
		R, G, B float64
		l, a, b float64
	}{
		{1, 1, 1, 1, 0, 0}, // white
		{1, 0, 0, 0.6279553639214311, 0.22486306842627418, 0.125846277330585},      // red
		{0, 1, 0, 0.8664396175234368, -0.23388758093655793, 0.1794984451609376},    // lime
		{0, 0, 1, 0.4520137181744236, -0.032456975170797375, -0.3115281656775778},  // blue
		{0, 1, 1, 0.9053992360133607, -0.14944394350822837, -0.039398192151822164}, // cyan
		{1, 0, 1, 0.701673859101741, 0.274566305727563, -0.16915608446137864},      // magenta
		{1, 1, 0, 0.9679827267927988, -0.0713690829182364, 0.19856971763168108},    // yellow
		{0, 0, 0, 0, 0, 0}, // black
	} {
		l, a, b := XyzToOkLab(LinearRgb(tCase.R, tCase.G, tCase.B).Xyz())
		if !near(l, tCase.l, exactDelta) {
			t.Errorf("%v. RgbToOklab => (%v), want %v (l)", i, l, tCase.l)
		}
		if !near(a, tCase.a, exactDelta) {
			t.Errorf("%v. RgbToOklab => (%v), want %v (a)", i, a, tCase.a)
		}
		if !near(b, tCase.b, exactDelta) {
			t.Errorf("%v. RgbToOklab => (%v), want %v (b)", i, b, tCase.b)
		}
	}
}

// The example pairs at https://bottosson.github.io/posts/oklab/#table-of-example-xyz-and-oklab-pairs
// give OkLab to 3 decimals. The full precision values are from ColorAide 8.17.4.
var xyzOklabPairs = []struct {
	x, y, z  float64
	ottosson [3]float64
	l, a, b  float64
}{
	{0.950, 1.000, 1.089, [3]float64{1.000, 0.000, 0.000}, 0.9999698724958751, -0.00023625776981961444, 8.154893048950562e-06},
	{1.000, 0.000, 0.000, [3]float64{0.450, 1.236, -0.019}, 0.44993670717466966, 1.2357583799754632, -0.018981916810331845},
	{0.000, 1.000, 0.000, [3]float64{0.922, -0.671, 0.263}, 0.9218156890775832, -0.671211275181705, 0.26340027916664455},
	{0.000, 0.000, 1.000, [3]float64{0.153, -1.415, -0.449}, 0.15259691129845737, -1.4150876020499517, -0.4488189838639358},
}

func TestXyzToOkLab(t *testing.T) {
	for i, tCase := range xyzOklabPairs {
		l, a, b := XyzToOkLab(tCase.x, tCase.y, tCase.z)
		if !near(l, tCase.l, exactDelta) || !near(a, tCase.a, exactDelta) || !near(b, tCase.b, exactDelta) {
			t.Errorf("%v. XyzToOkLab => (%v, %v, %v), want (%v, %v, %v)", i, l, a, b, tCase.l, tCase.a, tCase.b)
		}
		// Half a unit in the last of the 3 decimals.
		if o := tCase.ottosson; !near(l, o[0], 5e-4) || !near(a, o[1], 5e-4) || !near(b, o[2], 5e-4) {
			t.Errorf("%v. XyzToOkLab => (%v, %v, %v), want %v to 3 decimals", i, l, a, b, o)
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
		if !near(x, tCase.x, exactDelta) {
			t.Errorf("%v. OklabToXyz => (%v), want %v (x)", i, x, tCase.x)
		}
		if !near(y, tCase.y, exactDelta) {
			t.Errorf("%v. OklabToXyz => (%v), want %v (y)", i, y, tCase.y)
		}
		if !near(z, tCase.z, exactDelta) {
			t.Errorf("%v. OklabToXyz => (%v), want %v (z)", i, z, tCase.z)
		}
	}
}

// The OkLch values are the exact polar form of the OkLab values: c = hypot(a, b)
// and h = atan2(b, a) in degrees, computed with Python's math module.
var OkPairs = []struct {
	lab [3]float64
	lch [3]float64
}{
	{
		[3]float64{55.0, 0.17, -0.14},                            // oklab
		[3]float64{55.0, 0.22022715545545243, 320.5275401516562}, // oklch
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
		if !near(l, tc.lch[0], exactDelta) {
			t.Errorf("%d. l returned %v, expected %v", i, l, tc.lch[0])
		}

		if !near(c, tc.lch[1], exactDelta) {
			t.Errorf("%d. c returned %v, expected %v", i, c, tc.lch[1])
		}

		if !near(h, tc.lch[2], exactDelta) {
			t.Errorf("%d. h returned %v, expected %v", i, h, tc.lch[2])
		}
	}
}

func TestOkLchToOkLab(t *testing.T) {
	for i, tc := range OkPairs {
		l, a, b := OkLchToOkLab(tc.lch[0], tc.lch[1], tc.lch[2])
		if !near(l, tc.lab[0], exactDelta) {
			t.Errorf("%d. l returned %v, expected %v", i, l, tc.lab[0])
		}

		if !near(a, tc.lab[1], exactDelta) {
			t.Errorf("%d. a returned %v, expected %v", i, a, tc.lab[1])
		}

		if !near(b, tc.lab[2], exactDelta) {
			t.Errorf("%d. b returned %v, expected %v", i, b, tc.lab[2])
		}
	}
}

/// Test distances ///
//////////////////////

// Computed with colour-science 0.4.7. These match the calculator at
// http://www.brucelindbloom.com/index.html?ColorDifferenceCalcHelp.html to the
// 8 decimals it shows, except the last pair, where its CIE76 and CIE94 values
// are off by about 1e-6.
var dists = []struct {
	c1  Color
	c2  Color
	d76 float64 // That's also dLab
	d94 float64
	d00 float64
}{
	{Color{1.0, 1.0, 1.0}, Color{1.0, 1.0, 1.0}, 0.0, 0.0, 0.0},
	{Color{0.0, 0.0, 0.0}, Color{0.0, 0.0, 0.0}, 0.0, 0.0, 0.0},

	// Arbitrary Lab values, some of them outside the sRGB gamut.
	{Lab(1.000000, 0.000000, 0.000000), Lab(0.931390, -0.353319, -0.108946), 0.3760463784920684, 0.3760463784920684, 0.23528129011008392},
	{Lab(0.720892, 0.651673, -0.422133), Lab(0.977637, -0.165795, 0.602017), 1.3353108808622056, 0.6546637749850668, 0.7517589635652258},
	{Lab(0.590453, 0.332846, -0.637099), Lab(0.681085, 0.483884, 0.228328), 0.8831707248301428, 0.42541074998716033, 0.3768815349185327},
	{Lab(0.906026, -0.600870, 0.498993), Lab(0.533890, 0.000000, 0.000000), 0.8651727997602561, 0.4103832309397247, 0.39960503087414856},
	{Lab(0.911132, -0.480875, -0.141312), Lab(0.603242, 0.982343, -0.608249), 1.5664716178702378, 0.8743145667396172, 0.5798348213184311},
	{Lab(0.971393, -0.215537, 0.944780), Lab(0.322970, 0.791875, -1.078602), 2.351468911679889, 1.1185819154389847, 1.0342697740917557},
	{Lab(0.877347, -0.861827, 0.831793), Lab(0.532408, 0.800925, 0.672032), 1.7056525743380448, 0.6880006949046669, 0.8660824482458845},
}

func TestLabDistance(t *testing.T) {
	for i, tt := range dists {
		d := tt.c1.DistanceCIE76(tt.c2)
		if !near(d, tt.d76, exactDelta) {
			t.Errorf("%v. %v.DistanceCIE76(%v) => (%v), want %v", i, tt.c1, tt.c2, d, tt.d76)
		}
	}
}

func TestCIE94Distance(t *testing.T) {
	for i, tt := range dists {
		d := tt.c1.DistanceCIE94(tt.c2)
		if !near(d, tt.d94, exactDelta) {
			t.Errorf("%v. %v.DistanceCIE94(%v) => (%v), want %v", i, tt.c1, tt.c2, d, tt.d94)
		}
	}
}

func TestCIEDE2000Distance(t *testing.T) {
	for i, tt := range dists {
		d := tt.c1.DistanceCIEDE2000(tt.c2)
		if !near(d, tt.d00, exactDelta) {
			t.Errorf("%v. %v.DistanceCIEDE2000(%v) => (%v), want %v", i, tt.c1, tt.c2, d, tt.d00)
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
		if !near(res, tt.at, exactDelta) {
			t.Errorf("%v. interp_angle(%v, %v, %v) => (%v), want %v", i, tt.a0, tt.a1, tt.t, res, tt.at)
		}
	}
	// Backward
	for i, tt := range anglevals {
		res := interp_angle(tt.a1, tt.a0, 1.0-tt.t)
		if !near(res, tt.at, exactDelta) {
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

// BlendHsv must treat a gray with rounding error like the exact gray.
func TestBlendHsvWithInexactGray(t *testing.T) {
	accent, _ := Hex("#0066ff")
	for i := 0; i <= 255; i++ {
		v := float64(i) / 255.0
		gray := Color{v, v, v}
		for _, inexact := range []Color{
			Lab(gray.Lab()),
			OkLab(gray.OkLab()),
			{v + 1e-16, v, v},
			{v, v + 1e-15, v},
		} {
			if got, want := inexact.BlendHsv(accent, 0.5), gray.BlendHsv(accent, 0.5); !nearColor(got, want, exactDelta) {
				t.Errorf("%v.BlendHsv(%v, 0.5) == %v, want %v", inexact, accent, got, want)
			}
			if got, want := accent.BlendHsv(inexact, 0.5), accent.BlendHsv(gray, 0.5); !nearColor(got, want, exactDelta) {
				t.Errorf("%v.BlendHsv(%v, 0.5) == %v, want %v", accent, inexact, got, want)
			}
		}
	}
}

// A red whose green is a rounding error below its blue has a hue just below
// 360, which must neither round to 360 nor lose the color.
func TestHueJustBelow360(t *testing.T) {
	colors := []Color{{1, 0, 1e-17}, {0.4, 0, 1e-17}}
	for i := 1; i <= 255; i++ {
		red := Color{float64(i) / 255.0, 0, 0}
		colors = append(colors, Lab(red.Lab()), OkLab(red.OkLab()))
	}
	for _, c := range colors {
		if h, s, v := c.Hsv(); h < 0 || h >= 360 {
			t.Errorf("%v.Hsv() has hue %v, want it in [0..360)", c, h)
		} else if got := Hsv(h, s, v); !nearColor(got, c, exactDelta) {
			t.Errorf("Hsv(%v.Hsv()) == %v", c, got)
		}
		if h, s, l := c.Hsl(); h < 0 || h >= 360 {
			t.Errorf("%v.Hsl() has hue %v, want it in [0..360)", c, h)
		} else if got := Hsl(h, s, l); !nearColor(got, c, exactDelta) {
			t.Errorf("Hsl(%v.Hsl()) == %v", c, got)
		}
	}
}

// Hues a full turn apart are the same color.
func TestHueWrapsAround(t *testing.T) {
	for h := 0.0; h < 360; h += 15 {
		for _, turn := range []float64{-720, -360, 360, 720} {
			if got, want := Hsv(h+turn, 0.8, 0.6), Hsv(h, 0.8, 0.6); !nearColor(got, want, exactDelta) {
				t.Errorf("Hsv(%v, 0.8, 0.6) == %v, want %v", h+turn, got, want)
			}
			if got, want := Hsl(h+turn, 0.8, 0.6), Hsl(h, 0.8, 0.6); !nearColor(got, want, exactDelta) {
				t.Errorf("Hsl(%v, 0.8, 0.6) == %v, want %v", h+turn, got, want)
			}
		}
	}
}

// The expected values are the ΔEOKr2 formula of CSS Color 4 (17 December 2026
// draft), https://drafts.csswg.org/css-color-4/#color-difference-OK2r, with its
// sRGB and OkLab matrices, evaluated with 50 digits.
func TestDistanceOkLab(t *testing.T) {
	for _, tt := range []struct {
		hex1, hex2 string
		want       float64
	}{
		{"#000000", "#ffffff", 1.0000000000000002},
		{"#ff0000", "#00ff00", 0.96423249945583511},
		{"#0000ff", "#ffff00", 1.1841612203346528},
		{"#808080", "#7f8080", 0.0026001504794305455},
		{"#960a96", "#350a96", 0.3500363185778293},
		{"#0a9632", "#64960a", 0.10606048465416185},
	} {
		c1, _ := Hex(tt.hex1)
		c2, _ := Hex(tt.hex2)
		for _, got := range []float64{c1.DistanceOkLab(c2), c2.DistanceOkLab(c1)} {
			if !near(got, tt.want, exactDelta) {
				t.Errorf("Distance between %v and %v == %v, want %v", tt.hex1, tt.hex2, got, tt.want)
			}
		}
	}
}

// Colors that only differ by rounding error must have a distance near zero,
// not NaN.
func TestDistanceOfNearlyIdenticalColors(t *testing.T) {
	distances := []struct {
		name string
		f    func(Color, Color) float64
	}{
		{"DistanceLab", Color.DistanceLab},
		{"DistanceCIE94", Color.DistanceCIE94},
		{"DistanceCIEDE2000", Color.DistanceCIEDE2000},
		{"DistanceOkLab", Color.DistanceOkLab},
	}
	for _, c := range roundTripColors() {
		for _, c2 := range []Color{Lab(c.Lab()), Hcl(c.Hcl())} {
			for _, dist := range distances {
				// Written so that NaN fails.
				if d := dist.f(c, c2); !(d <= exactDelta) {
					t.Errorf("%v.%s(%v) == %v, want about 0", c, dist.name, c2, d)
				}
			}
		}
	}
}

// Each channel must be within the tolerance on its own.
func TestAlmostEqualRgb(t *testing.T) {
	c := Color{0.5, 0.5, 0.5}
	for _, tt := range []struct {
		dr, dg, db float64
		want       bool
	}{
		{0, 0, 0, true},
		{0.9, -0.9, 0.9, true},
		{1, -1, 1, true},
		{1.1, 0, 0, false},
		{0, -1.1, 0, false},
		{0, 0, 1.1, false},
	} {
		c2 := Color{c.R + tt.dr*Delta, c.G + tt.dg*Delta, c.B + tt.db*Delta}
		if got := c.AlmostEqualRgb(c2); got != tt.want {
			t.Errorf("%v.AlmostEqualRgb(%v) == %v, want %v", c, c2, got, tt.want)
		}
	}
}

// Neighboring 8-bit colors must be almost equal, and ones two steps apart not.
func TestAlmostEqualRgb8Bit(t *testing.T) {
	gray := func(v int) Color { return Color{float64(v) / 255, float64(v) / 255, float64(v) / 255} }
	for v := 0; v < 255; v++ {
		if !gray(v).AlmostEqualRgb(gray(v + 1)) {
			t.Errorf("8-bit grays %v and %v are not almost equal", v, v+1)
		}
		if v < 254 && gray(v).AlmostEqualRgb(gray(v+2)) {
			t.Errorf("8-bit grays %v and %v are almost equal", v, v+2)
		}
	}
}

// Conversions of valid colors must stay valid despite rounding error, but colors
// that are really out of gamut must not be valid.
func TestIsValidAllowsRoundingError(t *testing.T) {
	for _, c := range roundTripColors() {
		for _, got := range []Color{Hcl(c.Hcl()), LuvLCh(c.LuvLCh()), OkLch(c.OkLch())} {
			if !got.IsValid() {
				t.Errorf("%v from %v is not valid", got, c)
			}
		}
	}
	for _, c := range []Color{{-1e-9, 0, 0}, {0, 1 + 1e-9, 0}, {0, 0, math.NaN()}, {math.Inf(1), 0, 0}} {
		if c.IsValid() {
			t.Errorf("%v is valid", c)
		}
	}
}

// Swapping the colors must not change the midpoint, also for opposite hues.
func TestBlendOppositeHues(t *testing.T) {
	for h := 0.0; h < 180; h += 15 {
		c1, c2 := Hsv(h, 1, 1), Hsv(h+180, 1, 1)
		want := Hsv(h+90, 1, 1)
		for _, got := range []Color{c1.BlendHsv(c2, 0.5), c2.BlendHsv(c1, 0.5)} {
			if !nearColor(got, want, exactDelta) {
				t.Errorf("Blend of hues %v and %v == %v, want %v", h, h+180, got, want)
			}
		}
	}
}

// Black, white and grays with rounding error must have no saturation.
func TestInexactGraysHaveNoSaturation(t *testing.T) {
	for i := 0; i <= 20; i++ {
		l := float64(i) / 20
		for _, c := range []Color{Lab(l, 0, 0), OkLab(l, 0, 0), DisplayP3(l, l, l)} {
			if h, s, _ := c.Hsl(); h != 0 || s != 0 {
				t.Errorf("%v.Hsl() has hue %v and saturation %v, want 0", c, h, s)
			}
			if h, s, _ := c.Hsv(); h != 0 || s != 0 {
				t.Errorf("%v.Hsv() has hue %v and saturation %v, want 0", c, h, s)
			}
		}
	}
}

// Grays that were stored with 32-bit floats or 6 decimals must blend like the
// exact gray, and not through the meaningless hue of the error. The largest
// measured difference is 4.4e-6, for BlendOkLch.
func TestBlendImpreciseGrays(t *testing.T) {
	f32 := func(v float64) float64 { return float64(float32(v)) }
	round6 := func(v float64) float64 { return math.Round(v*1e6) / 1e6 }
	accent, _ := Hex("#0066ff")
	for i := 0; i <= 255; i++ {
		v := float64(i) / 255
		gray := Color{v, v, v}
		x, y, z := gray.Xyz()
		l, a, b := gray.Lab()
		for _, imprecise := range []Color{
			Xyz(f32(x), f32(y), f32(z)),
			Lab(round6(l), round6(a)-1e-6, round6(b)+1e-6),
		} {
			for _, bl := range []struct {
				name string
				f    func(Color, Color, float64) Color
			}{
				{"BlendHsv", Color.BlendHsv},
				{"BlendHcl", Color.BlendHcl},
				{"BlendLuvLCh", Color.BlendLuvLCh},
				{"BlendOkLch", Color.BlendOkLch},
			} {
				// OkLab's cube root turns tiny errors in black into real colors.
				if i == 0 && bl.name == "BlendOkLch" {
					continue
				}
				if got, want := bl.f(imprecise, accent, 0.5), bl.f(gray, accent, 0.5); !nearColor(got, want, 5e-6) {
					t.Errorf("%v.%s(%v, 0.5) == %v, want %v", imprecise, bl.name, accent, got, want)
				}
				if got, want := bl.f(accent, imprecise, 0.5), bl.f(accent, gray, 0.5); !nearColor(got, want, 5e-6) {
					t.Errorf("%v.%s(%v, 0.5) == %v, want %v", accent, bl.name, imprecise, got, want)
				}
			}
		}
	}
}

// White with a little error must have no saturation, but the least colorful
// 16-bit colors must keep theirs in HSL and HSV.
func TestSaturationNearWhite(t *testing.T) {
	white := Color{1, 1 - 6e-8, 1 - 3e-8}
	for _, sp := range []struct {
		name string
		f    func(Color) (h, s, v float64)
	}{
		{"Hsl", Color.Hsl},
		{"Hsv", Color.Hsv},
		{"HSLuv", Color.HSLuv},
		{"HPLuv", Color.HPLuv},
		{"Okhsl", Color.Okhsl},
		{"Okhsv", Color.Okhsv},
	} {
		if h, s, _ := sp.f(white); h != 0 || s != 0 {
			t.Errorf("%v.%s() has hue %v and saturation %v, want 0", white, sp.name, h, s)
		}
	}
	for _, c := range []Color{{1, 1, 65534.0 / 65535.0}, {1.0 / 65535.0, 0, 0}} {
		if got := Hsl(c.Hsl()); !nearColor(got, c, exactDelta) {
			t.Errorf("Hsl(%v.Hsl()) == %v", c, got)
		}
		if got := Hsv(c.Hsv()); !nearColor(got, c, exactDelta) {
			t.Errorf("Hsv(%v.Hsv()) == %v", c, got)
		}
	}
}

// Undoing the alpha premultiplication must round to the nearest 8-bit value,
// with halves rounding up.
func TestMakeColorTranslucent(t *testing.T) {
	for a := 1; a <= 255; a++ {
		for v := 0; v <= a; v++ {
			c, _ := MakeColor(color.RGBA{uint8(v), uint8(v), uint8(v), uint8(a)})
			want := uint8((2*255*v + a) / (2 * a))
			if r, g, b := c.RGB255(); r != want || g != want || b != want {
				t.Errorf("Premultiplied %v with alpha %v == %v, want %v", v, a, r, want)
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
