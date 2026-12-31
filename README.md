# color

24-bit RGB values, perceptual metrics and blend operations, and light with no upper bound with the tone that makes colors of it. No output device, no dependencies.

Extracted from [lixenwraith/terminal](https://github.com/lixenwraith/terminal) so renderers — terminal, GUI, image, framebuffer — share one color type and one set of operations without linking terminal I/O, `x/sys`, or termios.

## Install

```
go get github.com/lixenwraith/color
```

Go 1.27+. Standard library only.

## Type

```go
type RGB struct {
    R uint8 `toml:"r"`
    G uint8 `toml:"g"`
    B uint8 `toml:"b"`
}
```

Three bytes, comparable, pointer-free: safe to embed in dense cell or pixel buffers and to bind directly from config.

`RGB` implements `image/color.Color`, so values pass into `image`, `draw`, and GUI toolkit pipelines unchanged. `From` converts back, un-premultiplying alpha and discarding it.

```go
img.Set(x, y, color.Amber)          // RGB satisfies image/color.Color
c := color.From(img.At(x, y))       // back to RGB
```

Where both packages are needed at one site, alias the standard library: `import stdcolor "image/color"`.

## Operations

- `Blend(dst, src, alpha)`: linear alpha compositing.
- `SoftLight(dst, src, intensity)`: Perez soft light, gentler than linear alpha.
- `Overlay(dst, src, alpha)`: multiply on darks, screen on lights.
- `Screen(dst, src, alpha)`: always lightens; glow accumulation without `Add`'s
  clipping.
- `Add(dst, src, alpha)`: saturating additive.
- `Max(dst, src, alpha)`: per-channel maximum.
- `Scale(c, factor)`: channel multiply, saturating.
- `Grayscale(c)`, `Luma(c)`: Rec. 601 luma.
- `c.Lerp(other, t)`: linear interpolation.
- `RedmeanDistance(a, b)`: squared perceptual distance, for nearest-color search.

All operations are pure. `alpha` and `t` clamp to `[0,1]`; channels saturate. Integer paths avoid division; soft light is table-driven, no `sqrt` per channel.

```go
bg   := color.Obsidian
glow := color.Screen(bg, color.Amber, 0.4)
edge := bg.Lerp(color.Amber, 0.75)
warm := color.SoftLight(edge, color.Terracotta, 0.3)
```

## Light

```go
type Light struct{ R, G, B float32 }
```

Light in display units with no upper bound, for a picture that is summed before
it is shown: lamps, glows and sparks add up where colors would clip, and the
tone makes a color of the sum that never does. A hot core burns to white while
its edge keeps its hue.

- `l.Scale(k)`, `l.Add(m)`, `l.Mul(m)` (a surface's color under a light),
  `l.Lerp(m, t)`, `l.White(k)` (as much more of every channel), `l.Deep()` (purer,
  no brighter), `l.Peak()`.
- `l.Wane(rate, dt)`: the light `dt` seconds on, and none once it is too faint to
  show: a light left to fade for ever turns subnormal and slows every sum.
- `Tone(light, dither)`: a channel's byte, `255·(1 − e^(−1.5·light))` read from a
  table: one unit is three quarters of full, and no light clips. `dither` raises
  the rounding: 0 rounds down, a half to the nearest.
- `Dither(x, y)`: a pixel's share of the rounding, an ordered four by four, which
  keeps a dark gradient from banding.
- `Lit(c)`: the light that tones to a color, for one given in bytes; `Untone`
  is the same for one channel, given as a part of full.
- `l.Toned(k)`: the color of a light `k` times as bright, rounded down.

```go
lamp := color.Lit(color.Amber).Scale(2)     // twice amber's light
sum := wall.Mul(air).Add(lamp)              // light adds up, unbounded
d := color.Dither(x, y)
px := color.RGB{R: color.Tone(sum.R, d), G: color.Tone(sum.G, d), B: color.Tone(sum.B, d)}
```

## Palette

~120 named colors, grouped by hue and ordered dark-to-light: `Obsidian`, `Amber`, `EmeraldGreen`, `LightSkyBlue`, `Vermilion`, … Standard names (CSS, X11) where the RGB matches; descriptive compounds otherwise.

Package-level `var`s. **Read-only by contract** — the language permits assignment, the package does not. Alias them into domain parameter files rather than mutating them.

## Hex

```go
c, err := color.ParseHex("#4a90d9")     // also "4a90d9", "#abc", "abc"
s := c.Hex()                            // "#4a90d9"
var Accent = color.MustParseHex("#ff8800")
```

`RGB` deliberately does **not** implement `encoding.TextUnmarshaler`. TOML and JSON decoders prefer it over struct-field unification, which would silently break table-form config:

```toml
accent = { r = 255, g = 136, b = 0 }
```

## Terminal palettes

Quantization for terminals that cannot take 24-bit color:

```go
idx := color.RGBTo256(color.EmeraldGreen)   // xterm-256 index, nearest in CIELAB
ansi := color.RGBTo16(color.EmeraldGreen)   // ANSI 16 index, for text consoles
rgb := color.Xterm256(idx)                  // the index's default xterm color
ansi = color.Xterm256To16(idx)              // a 256 index for a text console, O(1)
```

`ANSIBlack` .. `ANSIBrightWhite` name the 16 indices (SGR `30-37`/`90-97`).
The terminal's theme picks their shade, so they suit semantic colors such as
log levels. `RGBTo16` keeps a color's hue: what is too dark to have one is black,
and what has little of one a gray. xterm's default shades, which `Xterm256`
returns for those indices, are themselves.

`Legible16(fg, bg)` is the index to show for a text so that it is read on that
background: a console shows no bright background, and in VGA's text mode with a
font of 512 glyphs no bright text either, which leaves a dark gray on black
unseen. A framebuffer keeps bright text whatever the font.

`terminal.Cell` carries `color.RGB` directly. When `Cell.Attrs` sets
`AttrFg256` / `AttrBg256`, `Cell.Fg.R` / `Cell.Bg.R` hold a palette index, not
a channel. Such a value is an index, not a color: `Xterm256` and `Xterm256To16`
take it, and no other operation does.

## Concurrency

Values are immutable and operations are pure. The 256-color table is built into the binary, so a start builds nothing; a browser build carries none, nor one built with `-tags color_nolut256`, and their `RGBTo256` searches the palette, microseconds a call. Safe for concurrent use.

## License

See `LICENSE`.
