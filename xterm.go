package color

import (
	"math"
	"sync"
)

// Generic xterm 256-color palette indices
// Color cube: index = 16 + 36*r + 6*g + b where r,g,b ∈ [0,5]
// Grayscale ramp: indices 232-255, level = 8 + 10*(index-232)
// Ordered dark-to-light within each hue group

const (
	P256DeepNavy  uint8 = 17 // (0,0,1)
	P256DarkBlue  uint8 = 18 // (0,0,2)
	P256SteelBlue uint8 = 75 // (1,3,5)
	P256LightBlue uint8 = 81 // (1,4,5)

	P256DeepTeal  uint8 = 23 // (0,1,1)
	P256Teal      uint8 = 44 // (0,4,4)
	P256Green     uint8 = 46 // (0,5,0)
	P256Cyan      uint8 = 51 // (0,5,5)
	P256LightCyan uint8 = 87 // (1,5,5)

	P256CobaltBlue     uint8 = 33  // (0,2,5)
	P256DarkPurpleBlue uint8 = 54  // (1,0,2)
	P256Indigo         uint8 = 63  // (1,1,5)
	P256Purple         uint8 = 129 // (3,0,5)
	P256Violet         uint8 = 134 // (3,1,4)
	P256MediumPurple   uint8 = 135 // (3,1,5)
	P256Orchid         uint8 = 176 // (4,2,4)

	P256YellowGreen uint8 = 154 // (3,5,0)

	P256Maroon      uint8 = 52  // (1,0,0)
	P256DarkCrimson uint8 = 88  // (2,0,0)
	P256Crimson     uint8 = 160 // (4,0,0)

	P256Red       uint8 = 196 // (5,0,0)
	P256Rose      uint8 = 198 // (5,0,2)
	P256RedOrange uint8 = 202 // (5,1,0)
	P256Orange    uint8 = 208 // (5,2,0)
	P256Amber     uint8 = 214 // (5,3,0)
	P256Gold      uint8 = 220 // (5,4,0)
	P256Yellow    uint8 = 226 // (5,5,0)

	P256DarkAmber uint8 = 94 // (2,1,0)

	P256Gray uint8 = 240 // Grayscale step 8, level ~88
)

var cubeValues = [6]uint8{0, 95, 135, 175, 215, 255}

// ANSI 16 color indices, sent as SGR 30-37/90-97 (40-47/100-107 background).
// The terminal's theme picks the shade; a text console renders them too.
const (
	ANSIBlack uint8 = iota
	ANSIRed
	ANSIGreen
	ANSIYellow
	ANSIBlue
	ANSIMagenta
	ANSICyan
	ANSIWhite
	ANSIBrightBlack
	ANSIBrightRed
	ANSIBrightGreen
	ANSIBrightYellow
	ANSIBrightBlue
	ANSIBrightMagenta
	ANSIBrightCyan
	ANSIBrightWhite
)

// xterm's default shades for the ANSI 16 indices
var ansi16 = [16]RGB{
	{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0},
	{0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
	{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
	{92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

// RGBTo16 converts 24-bit RGB to the ANSI 16 index a text console shows it by: a color keeps its hue, which the nearest of
// the sixteen's shades often has not, as most soft colors are nearer to a gray. What is too dark to have one is black, and
// what has little of one a gray by its brightness. xterm's default shades are themselves.
func RGBTo16(c RGB) uint8 {
	r, g, b := int(c.R), int(c.G), int(c.B)
	most, least := max(r, g, b), min(r, g, b)
	span := most - least
	switch {
	case most < 64:
		return ANSIBlack
	case span*100 < most*23:
		switch {
		case most < 150:
			return ANSIBrightBlack
		case most < 243:
			return ANSIWhite
		}
		return ANSIBrightWhite
	}
	hue := 0 // in degrees
	switch most {
	case r:
		hue = 60 * (g - b) / span
	case g:
		hue = 120 + 60*(b-r)/span
	default:
		hue = 240 + 60*(r-g)/span
	}
	index := ANSIRed
	switch {
	case hue < -20: // back from red through magenta
		index = ANSIMagenta
	case hue < 20:
	case hue < 70:
		index = ANSIYellow
	case hue < 155:
		index = ANSIGreen
	case hue < 205:
		index = ANSICyan
	case hue < 255:
		index = ANSIBlue
	default:
		index = ANSIMagenta
	}
	if most >= 208 && (index != ANSIBlue || least >= 64) { // a blue of no other color is dark however strong
		index += 8
	}
	return index
}

// Legible16 is ANSI 16 index fg, or the one to show in its place for a text on index bg to be read on a text console: the
// same hue brighter or darker where that is enough, else white or black. A console shows no bright background, and in VGA's
// text mode with a font of 512 glyphs no bright text either, which a framebuffer keeps.
func Legible16(fg, bg uint8) uint8 { return legible16[fg&15][bg&7] }

// legible16 is, by the text's index and the background's, the first of the text's own, that with the other brightness, and
// white or black that has a contrast of 3 on it, and of 1.5 with its brightness lost
var legible16 = [16][8]uint8{
	{7, 15, 0, 0, 15, 0, 0, 0},
	{9, 15, 0, 15, 9, 15, 0, 1},
	{2, 10, 0, 10, 2, 10, 0, 0},
	{3, 15, 0, 15, 11, 15, 0, 0},
	{12, 15, 4, 15, 15, 15, 4, 4},
	{5, 15, 0, 15, 13, 15, 0, 0},
	{6, 14, 0, 14, 6, 14, 0, 0},
	{7, 7, 0, 15, 7, 15, 0, 0},
	{7, 15, 0, 0, 15, 0, 0, 8},
	{9, 15, 0, 15, 9, 15, 0, 1},
	{10, 10, 0, 10, 10, 10, 0, 0},
	{11, 15, 0, 15, 11, 15, 0, 0},
	{12, 15, 4, 15, 15, 15, 4, 4},
	{13, 15, 0, 15, 13, 15, 0, 0},
	{14, 14, 0, 14, 14, 14, 0, 0},
	{15, 15, 0, 15, 15, 15, 0, 0},
}

// nearest256 is the cube or ramp entry nearest in CIELAB to the middle of c's
// cell of 4 levels a channel, the lowest index among equals: the entry
// RGBTo256's table holds for c, found by a search of all 240
func nearest256(c RGB) uint8 {
	entryLabOnce.Do(func() {
		for i := range entryLab {
			entryLab[i] = lab(Xterm256(uint8(16 + i)))
		}
	})
	l, best, bestD := lab(RGB{c.R&^3 | 2, c.G&^3 | 2, c.B&^3 | 2}), uint8(16), math.Inf(1)
	for i, e := range entryLab {
		if d := labDistance(l, e); d < bestD {
			best, bestD = uint8(16+i), d
		}
	}
	return best
}

// entryLab is Lab of the cube and ramp entries, 16 to 255, built by the first
// search, so a build that reads the table links none of it
var (
	entryLabOnce sync.Once
	entryLab     [240][3]float64
)

// lab is c in CIELAB under D65, from sRGB decoded to linear light
func lab(c RGB) [3]float64 {
	r, g, b := srgbLinear(c.R), srgbLinear(c.G), srgbLinear(c.B)
	x := (0.4124*r + 0.3576*g + 0.1805*b) / 0.95047
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := (0.0193*r + 0.1192*g + 0.9505*b) / 1.08883
	fx, fy, fz := labF(x), labF(y), labF(z)
	return [3]float64{116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)}
}

func labF(t float64) float64 {
	if t > 216.0/24389 {
		return math.Cbrt(t)
	}
	return (24389.0/27*t + 16) / 116
}

func srgbLinear(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// labDistance is CIE76's distance squared, which orders as the distance does
func labDistance(a, b [3]float64) float64 {
	dl, da, db := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return dl*dl + da*da + db*db
}

// Xterm256 returns the color xterm shows by default for a palette index: the
// ANSI 16 shades RGBTo16 measures against, the 6x6x6 cube, then the gray ramp.
func Xterm256(index uint8) RGB {
	switch {
	case index < 16:
		return ansi16[index]
	case index >= 232:
		v := 8 + 10*(index-232)
		return RGB{v, v, v}
	}
	n := index - 16
	return RGB{cubeValues[n/36], cubeValues[n/6%6], cubeValues[n%6]}
}

// Xterm256To16 converts an xterm-256 palette index to the ANSI 16
// index of a text console: the first 16 are themselves, the rest go as
// RGBTo16 takes their Xterm256 color. O(1).
func Xterm256To16(index uint8) uint8 {
	return xterm256To16[index]
}

// xterm256To16 is RGBTo16 of each palette index's color, written out
var xterm256To16 = [256]uint8{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	0, 4, 4, 4, 4, 4, 2, 6, 6, 4, 4, 4, 2, 6, 6, 6,
	14, 4, 2, 2, 6, 6, 14, 14, 10, 10, 14, 14, 14, 14, 10, 10,
	10, 14, 14, 14, 1, 5, 5, 5, 13, 13, 3, 8, 4, 4, 12, 12,
	2, 2, 6, 4, 12, 12, 2, 2, 2, 6, 14, 12, 10, 10, 10, 14,
	14, 14, 10, 10, 10, 10, 14, 14, 1, 5, 5, 5, 13, 13, 3, 1,
	5, 5, 13, 13, 3, 3, 8, 7, 12, 12, 2, 2, 7, 7, 12, 12,
	10, 10, 10, 10, 14, 14, 10, 10, 10, 10, 14, 14, 1, 5, 5, 5,
	13, 13, 3, 1, 5, 5, 13, 13, 3, 3, 7, 7, 13, 13, 3, 3,
	7, 7, 7, 12, 10, 10, 10, 7, 7, 12, 10, 10, 10, 10, 10, 14,
	9, 13, 13, 13, 13, 13, 11, 9, 9, 13, 13, 13, 11, 11, 9, 13,
	13, 13, 11, 11, 11, 7, 7, 13, 11, 11, 11, 7, 7, 15, 10, 10,
	10, 10, 15, 15, 9, 13, 13, 13, 13, 13, 11, 9, 9, 13, 13, 13,
	11, 9, 9, 9, 13, 13, 11, 11, 11, 9, 13, 13, 11, 11, 11, 11,
	15, 15, 11, 11, 11, 11, 15, 15, 0, 0, 0, 0, 0, 0, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 7, 7, 7, 7, 7, 7, 7, 7, 7,
}

// Cube256 returns the xterm 256-palette index for an RGB cube coordinate.
func Cube256(r, g, b uint8) uint8 {
	if r > 5 {
		r = 5
	}
	if g > 5 {
		g = 5
	}
	if b > 5 {
		b = 5
	}
	return 16 + 36*r + 6*g + b
}

// CubeRGB256 returns the (r, g, b) cube coordinates for a 256-palette color cube index.
func CubeRGB256(index uint8) (r, g, b uint8) {
	if index < 16 || index > 231 {
		return 0, 0, 0
	}
	n := index - 16
	r = n / 36
	g = (n % 36) / 6
	b = n % 6
	return r, g, b
}

// Gray256 returns the xterm 256-palette index for a grayscale step.
func Gray256(step uint8) uint8 {
	if step > 23 {
		step = 23
	}
	return 232 + step
}
