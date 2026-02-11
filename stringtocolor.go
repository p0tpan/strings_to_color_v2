package stringtocolor

import (
	"fmt"

	"github.com/hsluv/hsluv-go"
)

// Result holds the input string and its deterministic color (hex and 0–1 RGB).
type Result struct {
	String string  // original input
	Hex    string  // e.g. "#7f3c4a"
	R      float64 // sRGB [0, 1]
	G      float64
	B      float64
}

// StringToColor returns a deterministic color for s using cfg. Same string always
// yields the same color. If MinContrastRatio > 0, lightness/saturation are
// adjusted within bounds until contrast against the background passes.
func StringToColor(s string, cfg ColorConfig) (Result, error) {
	// Normalize config: ensure at least one hue range and valid ranges
	if len(cfg.HueRanges) == 0 {
		cfg.HueRanges = [][2]float64{{0, 360}}
	}
	satMin, satMax := cfg.SaturationRange[0], cfg.SaturationRange[1]
	lightMin, lightMax := cfg.LightnessRange[0], cfg.LightnessRange[1]
	if satMax < satMin {
		satMin, satMax = satMax, satMin
	}
	if lightMax < lightMin {
		lightMin, lightMax = lightMax, lightMin
	}

	hash := HashString(s)
	// Map hash to [0, 1) for scaling (avoid 1 to keep within ranges)
	const maxU64 = float64(^uint64(0))
	t := float64(hash) / (maxU64 + 1)

	// Pick hue: choose range by hash, then scale within range
	nRanges := uint64(len(cfg.HueRanges))
	rangeIdx := hash % nRanges
	hMin, hMax := cfg.HueRanges[rangeIdx][0], cfg.HueRanges[rangeIdx][1]
	// Use a second "stream" from hash for within-range distribution
	t2 := float64(hash>>32) / (maxU64 + 1)
	h := clampRange(scale(t2, hMin, hMax), 0, 360)
	sat := clampRange(scale(t, satMin, satMax), 0, 100)
	light := clampRange(scale(t*0.5+t2*0.5, lightMin, lightMax), 0, 100)

	// Build candidate list for contrast correction: same hash => same order
	candidates := buildCandidates(h, sat, light, lightMin, lightMax, satMin, satMax)
	var bestH, bestS, bestL float64
	passed := false

	bgR, bgG, bgB, err := hexToRGB(cfg.BackgroundHex)
	if err != nil && cfg.MinContrastRatio > 0 {
		return Result{}, fmt.Errorf("invalid BackgroundHex %q: %w", cfg.BackgroundHex, err)
	}

	for _, c := range candidates {
		r, g, b := hsluv.HsluvToRGB(c.h, c.s, c.l)
		if cfg.MinContrastRatio <= 0 {
			bestH, bestS, bestL = c.h, c.s, c.l
			passed = true
			break
		}
		ratio := ContrastRatio(r, g, b, bgR, bgG, bgB)
		if ratio >= cfg.MinContrastRatio {
			bestH, bestS, bestL = c.h, c.s, c.l
			passed = true
			break
		}
	}

	if !passed && cfg.MinContrastRatio > 0 {
		// Use last candidate (best effort) so we still return deterministic output
		bestH, bestS, bestL = candidates[len(candidates)-1].h, candidates[len(candidates)-1].s, candidates[len(candidates)-1].l
	}

	r, g, b := hsluv.HsluvToRGB(bestH, bestS, bestL)
	hex := hsluv.HsluvToHex(bestH, bestS, bestL)
	return Result{
		String: s,
		Hex:    hex,
		R:      clamp01(r),
		G:      clamp01(g),
		B:      clamp01(b),
	}, nil
}

type hsluvPoint struct{ h, s, l float64 }

// buildCandidates returns a deterministic sequence of (H,S,L) candidates for
// contrast correction. Original (h,s,l) is first; then we try bounds and
// fixed steps so the same (h,s,l) always produces the same list.
func buildCandidates(h, s, l, lightMin, lightMax, satMin, satMax float64) []hsluvPoint {
	out := []hsluvPoint{{h, s, l}}
	// Try explicit bounds: darkest first (best for light backgrounds), then lightest
	out = append(out, hsluvPoint{h, s, lightMin})
	out = append(out, hsluvPoint{h, s, lightMax})
	// Fixed steps for L then S
	lightSteps := []float64{-20, -15, -25, -10, -30, 15, 20, 10, -35, 25, 30, 35}
	for _, dL := range lightSteps {
		newL := clampRange(l+dL, lightMin, lightMax)
		out = append(out, hsluvPoint{h, s, newL})
	}
	satSteps := []float64{-20, -30, -10, 15, 10, 25}
	for _, dS := range satSteps {
		newS := clampRange(s+dS, satMin, satMax)
		out = append(out, hsluvPoint{h, newS, l})
	}
	// Combined L+S (deterministic order)
	for _, dL := range lightSteps[:6] {
		for _, dS := range satSteps[:4] {
			newL := clampRange(l+dL, lightMin, lightMax)
			newS := clampRange(s+dS, satMin, satMax)
			out = append(out, hsluvPoint{h, newS, newL})
		}
	}
	return out
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
