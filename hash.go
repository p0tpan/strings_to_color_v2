package stringtocolor

import "hash/fnv"

// HashString returns a stable 64-bit hash of s (FNV-1a). Same input always gives same output.
func HashString(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

// scale maps value in [0, 1] to [min, max] linearly. Used to map hash ratio to ranges.
func scale(t, min, max float64) float64 {
	if max <= min {
		return min
	}
	return min + t*(max-min)
}
