package color

import (
	"flag"
	"os"
	"strconv"
	"testing"
)

// Each reference shade maps to its own index, so the constants, the table and
// the search agree; the named primaries land on the bright indices like xterm.
func TestRGBTo16MapsReferenceShadesToTheirIndex(t *testing.T) {
	for i, c := range ansi16 {
		if got := RGBTo16(c); got != uint8(i) {
			t.Errorf("shade %d %s: index %d", i, c.Hex(), got)
		}
	}
	for c, want := range map[RGB]uint8{Red: ANSIBrightRed, Black: ANSIBlack, White: ANSIBrightWhite, {170, 0, 0}: ANSIRed} {
		if got := RGBTo16(c); got != want {
			t.Errorf("%s: index %d, want %d", c.Hex(), got, want)
		}
	}
}

// A color keeps its hue in the sixteen, a soft one too that is nearer to a gray of theirs, and a dark one is black, as a
// ground is
func TestRGBTo16KeepsAColorsHue(t *testing.T) {
	for want, colors := range map[uint8][]string{
		ANSIBlack: {"#262626", "#202030", "#1f2335", "#1a1b26", "#3b1219"}, ANSIBrightBlack: {"#808080", "#626262"}, ANSIWhite: {"#a9b1d6", "#afd7d7", "#bcbcbc"}, ANSIBrightWhite: {"#c0caf5"},
		ANSIBrightRed: {"#ff8787", "#f7768e"}, ANSIYellow: {"#6b5300", "#cdaf00"}, ANSIBrightYellow: {"#e0af68", "#ff9e64"}, ANSIGreen: {"#9ece6a"}, ANSIBrightGreen: {"#87d787"},
		ANSIBrightCyan: {"#87d7d7", "#7dcfff"}, ANSIBlue: {"#444b6a", "#565f89", "#2e3c64"}, ANSIBrightBlue: {"#7aa2f7", "#61a0ff"}, ANSIBrightMagenta: {"#bb9af7", "#ff87ff"},
	} {
		for _, spelled := range colors {
			c, err := strconv.ParseUint(spelled[1:], 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			if got := RGBTo16(RGB{uint8(c >> 16), uint8(c >> 8), uint8(c)}); got != want {
				t.Errorf("%s: index %d, want %d", spelled, got, want)
			}
		}
	}
}

// Legible16 has every text be read on every background of the Linux console's shades, by a contrast of 3 where its bright
// colors show and of 1.5 where they do not, and leaves one that is
func TestLegible16IsReadOnAConsole(t *testing.T) {
	shades := [16]RGB{{0, 0, 0}, {170, 0, 0}, {0, 170, 0}, {170, 85, 0}, {0, 0, 170}, {170, 0, 170}, {0, 170, 170}, {170, 170, 170},
		{85, 85, 85}, {255, 85, 85}, {85, 255, 85}, {255, 255, 85}, {85, 85, 255}, {255, 85, 255}, {85, 255, 255}, {255, 255, 255}}
	contrast := func(a, b uint8) float64 {
		light := func(i uint8) float64 {
			c := shades[i]
			return 0.2126*srgbLinear(c.R) + 0.7152*srgbLinear(c.G) + 0.0722*srgbLinear(c.B) + 0.05
		}
		return max(light(a)/light(b), light(b)/light(a))
	}
	reads := func(fg, bg uint8) bool { return contrast(fg, bg) >= 3 && contrast(fg&7, bg) >= 1.5 }
	for fg := range uint8(16) {
		for bg := range uint8(16) {
			got := Legible16(fg, bg)
			if !reads(got, bg&7) || reads(fg, bg&7) && got != fg || got != fg && reads(fg^8, bg&7) && got != fg^8 {
				t.Errorf("%d on %d is shown as %d, of a contrast of %.1f and %.1f", fg, bg, got, contrast(got, bg&7), contrast(got&7, bg&7))
			}
		}
	}
}

// A gray maps to the nearest of the palette's grays, the ramp's and the cube's:
// each of them maps to itself, and any gray lands no farther than the nearest
// one plus the 4 levels a LUT cell spans
func TestGraysMapToTheNearestPaletteGray(t *testing.T) {
	var grays []uint8
	for i := 16; i < 256; i++ {
		if p := Xterm256(uint8(i)); p.R == p.G && p.G == p.B {
			grays = append(grays, uint8(i))
		}
	}
	for _, i := range grays {
		if got := RGBTo256(Xterm256(i)); got != i {
			t.Errorf("palette gray %d (%s) maps to %d", i, Xterm256(i).Hex(), got)
		}
	}
	for v := range 256 {
		got := Xterm256(RGBTo256(RGB{uint8(v), uint8(v), uint8(v)}))
		near := 255
		for _, i := range grays {
			near = min(near, max(int(Xterm256(i).R)-v, v-int(Xterm256(i).R)))
		}
		if off := max(int(got.R)-v, v-int(got.R)); got.R != got.G || got.G != got.B || off > near+4 {
			t.Errorf("gray %d maps to %s, where one %d levels off exists", v, got.Hex(), near)
		}
	}
}

// Palette indices show xterm's default colors, and each converts to the ANSI
// 16 index of its color
func TestXterm256ColorsAndTheirANSI16(t *testing.T) {
	for i, want := range map[uint8]RGB{1: {205, 0, 0}, 16: {0, 0, 0}, 21: {0, 0, 255}, 67: {95, 135, 175},
		196: {255, 0, 0}, 231: {255, 255, 255}, 232: {8, 8, 8}, 255: {238, 238, 238}} {
		if got := Xterm256(i); got != want {
			t.Errorf("index %d: %s, want %s", i, got.Hex(), want.Hex())
		}
	}
	for i := range 256 {
		if got, want := Xterm256To16(uint8(i)), RGBTo16(Xterm256(uint8(i))); got != want {
			t.Errorf("index %d (%s): ANSI %d, want %d", i, Xterm256(uint8(i)).Hex(), got, want)
		}
	}
}

// RGBTo256 takes the entry nearest in CIELAB, which keeps a dark color's hue
// where a distance in sRGB found a gray: Lab and the picks are as computed apart
// from this package
func TestRGBTo256PicksTheEntryNearestInCIELAB(t *testing.T) {
	for _, c := range []struct {
		c    RGB
		lab  [3]float64
		want uint8
	}{
		{RGB{42, 102, 42}, [3]float64{38.132, -32.877, 27.805}, 22},
		{RGB{102, 42, 42}, [3]float64{25.707, 27.034, 13.349}, 52},
		{RGB{42, 42, 102}, [3]float64{20.469, 19.308, -35.477}, 61},
		{RGB{66, 110, 66}, [3]float64{42.313, -25.101, 19.881}, 65},
		{RGB{162, 102, 42}, [3]float64{48.7, 18.862, 42.496}, 94},
		{RGB{90, 50, 130}, [3]float64{29.58, 34.647, -38.408}, 53},
	} {
		if got := lab(c.c); labDistance(got, c.lab) > 1e-5 {
			t.Errorf("%s: Lab %.3f, want %.3f", c.c.Hex(), got, c.lab)
		}
		if got := RGBTo256(c.c); got != c.want {
			t.Errorf("%s: index %d, want %d", c.c.Hex(), got, c.want)
		}
	}
}

var update = flag.Bool("update", false, "write xterm256.lut from the search")

// Every cell of xterm256.lut holds the entry the search finds given the cell's
// lowest corner, and RGBTo256 answers it: from the table built in, or in a
// browser from the search. -update writes the file from the search.
func TestLUT256HoldsEachCellsNearestEntry(t *testing.T) {
	cell := func(i int) RGB { return RGB{uint8(i >> 12 << 2), uint8(i >> 6 & 63 << 2), uint8(i & 63 << 2)} }
	if *update {
		lut := make([]byte, 64*64*64)
		for i := range lut {
			lut[i] = nearest256(cell(i))
		}
		if err := os.WriteFile("xterm256.lut", lut, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	lut, err := os.ReadFile("xterm256.lut")
	if err != nil || len(lut) != 64*64*64 {
		t.Fatalf("xterm256.lut: %d bytes, %v", len(lut), err)
	}
	for i, want := range lut {
		if c := cell(i); RGBTo256(c) != want || nearest256(c) != want {
			t.Fatalf("cell %s holds %d: RGBTo256 %d, search %d", c.Hex(), want, RGBTo256(c), nearest256(c))
		}
	}
}
