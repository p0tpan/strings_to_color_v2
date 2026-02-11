package stringtocolor

// ColorConfig holds palette and accessibility constraints for string-to-color mapping.
// All ranges are in HSLuv: H in [0, 360), S and L in [0, 100].
type ColorConfig struct {
	// HueRanges defines one or more [min, max] hue ranges (degrees). The hash
	// selects a range and a value within it for deterministic hue.
	HueRanges [][2]float64

	// SaturationRange is [min, max] for saturation (0–100).
	SaturationRange [2]float64

	// LightnessRange is [min, max] for lightness (0–100).
	LightnessRange [2]float64

	// BackgroundHex is the background color for contrast checks (e.g. "#ffffff").
	BackgroundHex string

	// MinContrastRatio is the minimum WCAG contrast ratio (e.g. 4.5 for AA text).
	// If 0, contrast correction is skipped.
	MinContrastRatio float64
}

// DefaultConfig returns a config with full hue, high saturation/lightness and white background.
func DefaultConfig() ColorConfig {
	return ColorConfig{
		HueRanges:       [][2]float64{{0, 360}},
		SaturationRange: [2]float64{70, 100},
		LightnessRange:  [2]float64{50, 75},
		BackgroundHex:   "#ffffff",
		MinContrastRatio: 4.5,
	}
}

// clampRange returns value clamped to [min, max] and ensures min <= max.
func clampRange(value, min, max float64) float64 {
	if max < min {
		max = min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
