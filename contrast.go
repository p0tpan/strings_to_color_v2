package stringtocolor

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// relativeLuminance returns WCAG relative luminance for sRGB (0–1). R, G, B in [0, 1].
func relativeLuminance(r, g, b float64) float64 {
	linear := func(c float64) float64 {
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}

// ContrastRatio returns (L_light + 0.05) / (L_dark + 0.05). Both colors as sRGB 0–1.
func ContrastRatio(r1, g1, b1, r2, g2, b2 float64) float64 {
	L1 := relativeLuminance(r1, g1, b1)
	L2 := relativeLuminance(r2, g2, b2)
	if L1 < L2 {
		L1, L2 = L2, L1
	}
	return (L1 + 0.05) / (L2 + 0.05)
}

// hexToRGB parses "#RRGGBB" into r, g, b in [0, 1]. Returns error on invalid input.
func hexToRGB(hex string) (r, g, b float64, err error) {
	hex = strings.TrimPrefix(strings.ToLower(hex), "#")
	if len(hex) != 6 {
		return 0, 0, 0, fmt.Errorf("hex must be 6 digits")
	}
	for _, c := range hex {
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			continue
		}
		return 0, 0, 0, fmt.Errorf("invalid hex character")
	}
	parse := func(s string) float64 {
		n, _ := strconv.ParseUint(s, 16, 8)
		return float64(n) / 255
	}
	r = parse(hex[0:2])
	g = parse(hex[2:4])
	b = parse(hex[4:6])
	return r, g, b, nil
}
