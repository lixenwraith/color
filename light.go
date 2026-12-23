package color

import "math"

// faint is the light under which none shows: left to fade on, it turns subnormal
// and slows every sum it is added to.
const faint = 1e-4

// Light is light in display units, a part each of red, green and blue, with no
// upper bound: lights add up where colors clip, and Tone makes a channel of the
// sum that never does. One unit takes a channel three quarters of the way to full.
type Light struct{ R, G, B float32 }

func (l Light) Scale(k float64) Light { f := float32(k); return Light{l.R * f, l.G * f, l.B * f} }
func (l Light) Add(m Light) Light     { return Light{l.R + m.R, l.G + m.G, l.B + m.B} }

// Mul is a surface's color under a light.
func (l Light) Mul(m Light) Light { return Light{l.R * m.R, l.G * m.G, l.B * m.B} }

// Lerp is l at t = 0 and, up to rounding, m at t = 1.
func (l Light) Lerp(m Light, t float64) Light {
	f := float32(t)
	return Light{l.R + (m.R-l.R)*f, l.G + (m.G-l.G)*f, l.B + (m.B-l.B)*f}
}

// White is the light with as much more of every channel.
func (l Light) White(k float64) Light { f := float32(k); return Light{l.R + f, l.G + f, l.B + f} }

// Deep is a light with its lesser parts lessened: purer, and no brighter.
func (l Light) Deep() Light { return Light{l.R * l.R, l.G * l.G, l.B * l.B} }

func (l Light) Peak() float32 { return max(l.R, l.G, l.B) }

// Wane is a light dt seconds on, falling to 1/e each 1/rate of a second, and
// none once it is too faint to show.
func (l Light) Wane(rate, dt float64) Light {
	if l = l.Scale(math.Exp(-rate * dt)); l.Peak() < faint {
		return Light{}
	}
	return l
}

// Toned is the color of a light k times as bright, its rounding down: at most a
// step under what Tone with a dither makes of it.
func (l Light) Toned(k float64) RGB {
	l = l.Scale(k)
	return RGB{R: Tone(l.R, 0), G: Tone(l.G, 0), B: Tone(l.B, 0)}
}

// Untone is the light that tones to a part of a channel's brightest, from none
// to all of it: Tone undone. No light tones to all: that stops a thousandth short.
func Untone(part float32) float32 { return float32(-math.Log1p(-float64(min(part, 0.999))) / 1.5) }

// Lit is the light that tones to a color.
func Lit(c RGB) Light {
	return Light{Untone(float32(c.R) / 255), Untone(float32(c.G) / 255), Untone(float32(c.B) / 255)}
}

// toneLUT is 255·(1 − e^(−1.5x)) at x = i/256: light to a channel, never clipping.
var toneLUT [8*256 + 2]float32

func init() {
	for i := range toneLUT {
		toneLUT[i] = float32(255 * (1 - math.Exp(-1.5*float64(i)/256)))
	}
}

// Tone is a channel's byte for its light, its rounding raised by a dither from
// none to one: 0 rounds down, a half to the nearest, Dither's by the pixel.
func Tone(light, dither float32) uint8 {
	if !(light > 0) { // NaN too, which min and max would pass on
		light = 0
	}
	x := min(light, 8) * 256
	i := int(x)
	return uint8(toneLUT[i] + (toneLUT[i+1]-toneLUT[i])*(x-float32(i)) + dither)
}

// bayer orders the sixteen pixels of a tile four by four, so that any share of
// them is spread evenly over it.
var bayer = [16]float32{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}

// Dither is a pixel's share of the rounding, for Tone: it spreads each channel's
// step over a tile of four pixels by four, so that a dark gradient does not band.
func Dither(x, y int) float32 { return (bayer[y&3<<2|x&3] + 0.5) / 16 }
