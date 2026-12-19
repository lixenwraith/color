//go:build js || color_nolut256

package color

// RGBTo256 converts 24-bit RGB to the nearest xterm-256 palette index, of the
// cube and the gray ramp, in CIELAB. A browser build, or one tagged
// color_nolut256, carries no table and searches the entries for the one the
// table holds, microseconds a call.
func RGBTo256(c RGB) uint8 { return nearest256(c) }
