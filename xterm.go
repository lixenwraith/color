package color

import _ "embed"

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

// lut256 is RGBTo256's table, 64x64x64 cells of 4 levels a channel: the cube or
// ramp entry nearest each cell's middle in CIELAB. Written out by the test that
// holds it to a search of every entry, so a start builds nothing.
//
//go:generate go test -run ^TestLUT256HoldsEachCellsNearestEntry$ -update
//go:embed xterm256.lut
var lut256 string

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

// xterm's default shades for the ANSI 16 indices, the reference for RGBTo16
var ansi16 = [16]RGB{
	{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0},
	{0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
	{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
	{92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

// RGBTo16 converts 24-bit RGB to the nearest ANSI 16 index (Redmean distance
// to xterm's default shades), for terminals limited to 16 colors.
func RGBTo16(c RGB) uint8 {
	best, minDist := ANSIBlack, 1<<30
	for i, cand := range ansi16 {
		if d := RedmeanDistance(c, cand); d < minDist {
			best, minDist = uint8(i), d
		}
	}
	return best
}

// RGBTo256 converts 24-bit RGB to the nearest xterm-256 palette index, of the
// cube and the gray ramp, in CIELAB. O(1), one load from a table built in.
func RGBTo256(c RGB) uint8 {
	return lut256[int(c.R>>2)<<12|int(c.G>>2)<<6|int(c.B>>2)]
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

// Xterm256To16 converts an xterm-256 palette index to the nearest ANSI 16
// index, for a text console: the first 16 are themselves, the rest go as
// RGBTo16 takes their Xterm256 color. O(1).
func Xterm256To16(index uint8) uint8 {
	return xterm256To16[index]
}

// xterm256To16 is RGBTo16 of each palette index's color, written out
var xterm256To16 = [256]uint8{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	0, 0, 4, 4, 4, 4, 0, 8, 8, 12, 12, 12, 2, 8, 6, 6,
	6, 12, 2, 2, 6, 6, 6, 6, 2, 2, 6, 6, 6, 14, 10, 10,
	6, 6, 14, 14, 0, 0, 5, 4, 4, 4, 8, 8, 8, 8, 12, 12,
	2, 8, 8, 8, 12, 12, 2, 8, 8, 8, 6, 12, 2, 8, 8, 6,
	6, 14, 10, 10, 6, 6, 14, 14, 1, 1, 5, 5, 5, 5, 8, 8,
	8, 8, 12, 12, 3, 8, 8, 8, 12, 12, 3, 8, 8, 8, 8, 12,
	3, 8, 8, 7, 7, 7, 3, 3, 7, 7, 7, 7, 1, 1, 5, 5,
	5, 5, 1, 8, 8, 8, 12, 12, 3, 8, 8, 8, 8, 12, 3, 8,
	8, 8, 7, 7, 3, 3, 7, 7, 7, 7, 3, 3, 7, 7, 7, 7,
	1, 1, 5, 5, 5, 13, 1, 8, 8, 8, 5, 12, 3, 8, 8, 8,
	7, 7, 3, 3, 8, 7, 7, 7, 3, 3, 7, 7, 7, 7, 11, 11,
	7, 7, 7, 15, 9, 9, 5, 5, 13, 13, 9, 8, 8, 5, 13, 13,
	3, 3, 8, 7, 7, 7, 3, 3, 7, 7, 7, 7, 11, 11, 7, 7,
	7, 7, 11, 11, 7, 7, 15, 15, 0, 0, 0, 0, 0, 0, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 7, 7, 7, 7, 7, 7, 7,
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
