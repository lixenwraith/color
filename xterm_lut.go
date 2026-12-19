//go:build !js && !color_nolut256

package color

import _ "embed"

// lut256 is RGBTo256's table, 64x64x64 cells of 4 levels a channel: the entry
// nearest256 finds for each cell. Written out by the test that holds the two
// equal, so a start builds nothing.
//
//go:generate go test -run ^TestLUT256HoldsEachCellsNearestEntry$ -update
//go:embed xterm256.lut
var lut256 string

// RGBTo256 converts 24-bit RGB to the nearest xterm-256 palette index, of the
// cube and the gray ramp, in CIELAB. O(1), one load from a table built in.
func RGBTo256(c RGB) uint8 {
	return lut256[int(c.R>>2)<<12|int(c.G>>2)<<6|int(c.B>>2)]
}
