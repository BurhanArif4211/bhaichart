package bhaichart

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Braille bit positions (x, y) -> bit index (standard pattern).
var brailleBits = [2][4]int{
	{0, 1, 2, 6}, // left column  (subX=0)
	{3, 4, 5, 7}, // right column (subX=1)
}

func renderPie(slices []Slice, w, h int) string {
	if w <= 0 || h <= 0 || len(slices) == 0 {
		return ""
	}

	// Total value
	total := 0.0
	for _, s := range slices {
		total += s.Value
	}
	if total == 0 {
		return ""
	}

	// Dot grid dimensions (every terminal cell = 2×4 dots)
	dotW := w * 2
	dotH := h * 4
	cx := dotW / 2
	cy := dotH / 2
	radius := int(math.Min(float64(cx), float64(cy))) - 2

	// Build slice angle ranges: clockwise from the top (0 = 12 o'clock)
	type sector struct {
		start, end float64 // in radians, range may cross 2π
	}
	sectors := make([]sector, len(slices))
	curr := 0.0
	for i, s := range slices {
		sweep := 2 * math.Pi * (s.Value / total)
		sectors[i] = sector{curr, curr + sweep}
		curr += sweep
	}

	// Dot grid: -1 = empty, else slice index
	grid := make([]int, dotW*dotH)
	for i := range grid {
		grid[i] = -1
	}

	// Fill each dot
	for dy := 0; dy < dotH; dy++ {
		for dx := 0; dx < dotW; dx++ {
			rx := float64(dx - cx)
			ry := float64(dy - cy) // positive ry = below center
			if math.Hypot(rx, ry) > float64(radius) {
				continue
			}

			// Angle measured clockwise from the top.
			// atan2(ry, rx) gives angle from positive x-axis (right),
			// with positive values going clockwise when y increases downward.
			// Add π/2 to shift reference to the top, then normalise to [0, 2π).
			a := math.Atan2(ry, rx) + math.Pi/2
			a = math.Mod(a, 2*math.Pi)
			if a < 0 {
				a += 2 * math.Pi
			}

			// Find the sector that owns this angle
			for idx, sec := range sectors {
				if sectorContains(sec.start, sec.end, a) {
					grid[dy*dotW+dx] = idx
					break
				}
			}
		}
	}

	// Render terminal cells from the grid
	var out strings.Builder
	for row := 0; row < h; row++ {
		for col := 0; col < w; col++ {
			var bits byte
			sliceCount := make(map[int]int)

			for subY := 0; subY < 4; subY++ {
				for subX := 0; subX < 2; subX++ {
					dx := col*2 + subX
					dy := row*4 + subY
					idx := grid[dy*dotW+dx]
					if idx >= 0 {
						sliceCount[idx]++
						bits |= 1 << brailleBits[subX][subY]
					}
				}
			}

			if bits == 0 {
				out.WriteRune(' ')
				continue
			}

			// Pick colour of the slice that has most dots in this cell
			maxCount := 0
			chosen := 0
			for idx, cnt := range sliceCount {
				if cnt > maxCount {
					maxCount = cnt
					chosen = idx
				}
			}
			char := string(rune(0x2800 + int(bits)))
			styled := lipgloss.NewStyle().
				Foreground(slices[chosen].Color).
				Render(char)
			out.WriteString(styled)
		}
		out.WriteRune('\n')
	}
	return out.String()
}

// sectorContains returns true if angle a lies in [start, end),
// taking wrap‑around into account.
func sectorContains(start, end, a float64) bool {
	// Normalise start/end to [0, 2π) for comparison
	start = math.Mod(start, 2*math.Pi)
	end = math.Mod(end, 2*math.Pi)

	if start < end {
		return a >= start && a < end
	}
	// Wraps around 2π
	return a >= start || a < end
}
