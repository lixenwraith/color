package color

import (
	"math"
	"testing"
)

// The light Lit gives for a color tones a hair under the color's byte, and any
// rounding but down brings it back: the nearest, or a pixel's dither. A channel
// at its brightest is left out: no light tones to it, and Lit stops short.
func TestLitIsTonesInverse(t *testing.T) {
	dithers := []float32{0.5}
	for i := range 16 {
		dithers = append(dithers, Dither(i&3, i>>2))
	}
	for v := range 255 {
		c := RGB{uint8(v), uint8(254 - v), uint8((v + 100) % 255)}
		l := Lit(c)
		for _, d := range dithers {
			if got := (RGB{Tone(l.R, d), Tone(l.G, d), Tone(l.B, d)}); got != c {
				t.Fatalf("%s tones to %s under a dither of %v", c.Hex(), got.Hex(), d)
			}
		}
	}
}

// More light is never a darker channel, none of it and what is no number are
// black, and no light is so bright that the channel wraps.
func TestToneRisesAndNeverClips(t *testing.T) {
	last := uint8(0)
	for i := range 20000 {
		got := Tone(float32(i)/1000, 0.5)
		if got < last {
			t.Fatalf("light %v tones to %d, under %d for less light", float32(i)/1000, got, last)
		}
		last = got
	}
	nan := float32(math.NaN())
	for _, v := range []float32{0, -1, nan, float32(math.Inf(-1))} {
		if got := Tone(v, 0.999); got != 0 {
			t.Errorf("light %v tones to %d, want 0", v, got)
		}
	}
	if got := Tone(float32(math.Inf(1)), 0.999); got != 255 {
		t.Errorf("endless light tones to %d, want 255", got)
	}
}

// Over any tile of four pixels by four the dither takes each sixteenth once, so
// a channel a part of the way between two steps is the higher one in that part
// of the pixels.
func TestDitherSpreadsAStepOverSixteenPixels(t *testing.T) {
	for _, at := range [][2]int{{0, 0}, {5, 2}, {-3, 7}} {
		var seen [16]bool
		for y := range 4 {
			for x := range 4 {
				d := Dither(at[0]+x, at[1]+y)
				k := int(d*16 - 0.5)
				if d <= 0 || d >= 1 || float32(k)+0.5 != d*16 || seen[k] {
					t.Fatalf("tile at %v: dither %v at %d,%d", at, d, x, y)
				}
				seen[k] = true
			}
		}
	}
}
