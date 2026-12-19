package color

import (
	"flag"
	"math"
	"os"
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

// Every LUT cell holds the entry a scan of the cube and ramp finds nearest its
// middle in CIELAB, the lowest index among equals. -update writes xterm256.lut
// from the scan.
func TestLUT256HoldsEachCellsNearestEntry(t *testing.T) {
	want := make([]byte, 64*64*64)
	for i := range want {
		c := RGB{uint8(i>>12<<2 | 2), uint8(i>>6&63<<2 | 2), uint8(i&63<<2 | 2)}
		want[i] = computeLab256(c)
	}
	if *update {
		if err := os.WriteFile("xterm256.lut", want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if len(lut256) != len(want) {
		t.Fatalf("the table holds %d cells, want %d", len(lut256), len(want))
	}
	for i := range want {
		if lut256[i] != want[i] {
			c := RGB{uint8(i>>12<<2 | 2), uint8(i>>6&63<<2 | 2), uint8(i&63<<2 | 2)}
			t.Fatalf("cell %s holds %d, nearest is %d", c.Hex(), lut256[i], want[i])
		}
	}
}

// computeLab256 is the cube or ramp entry nearest c in CIELAB, the lowest index
// among equals
func computeLab256(c RGB) uint8 {
	l, best, bestD := lab(c), uint8(16), math.Inf(1)
	for i, e := range entryLab {
		if d := labDistance(l, e); d < bestD {
			best, bestD = uint8(16+i), d
		}
	}
	return best
}

// entryLab is Lab of the cube and ramp entries, 16 to 255
var entryLab = func() (t [240][3]float64) {
	for i := range t {
		t[i] = lab(Xterm256(uint8(16 + i)))
	}
	return t
}()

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
