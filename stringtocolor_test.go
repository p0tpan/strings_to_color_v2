package stringtocolor

import (
	"testing"
)

func TestStringToColor_Deterministic(t *testing.T) {
	cfg := DefaultConfig()
	inputs := []string{"Hospital", "the", "School", "Restaurant", ""}
	results := make([]Result, len(inputs))
	for i, s := range inputs {
		r, err := StringToColor(s, cfg)
		if err != nil {
			t.Fatalf("StringToColor(%q): %v", s, err)
		}
		results[i] = r
	}
	// Same inputs again must yield identical outputs
	for i, s := range inputs {
		r, err := StringToColor(s, cfg)
		if err != nil {
			t.Fatalf("StringToColor(%q) repeat: %v", s, err)
		}
		if r.Hex != results[i].Hex || r.R != results[i].R || r.G != results[i].G || r.B != results[i].B {
			t.Errorf("non-deterministic: %q first Hex=%s R=%.4f repeat Hex=%s R=%.4f",
				s, results[i].Hex, results[i].R, r.Hex, r.R)
		}
	}
}

func TestStringToColor_Contrast(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BackgroundHex = "#ffffff"
	cfg.MinContrastRatio = 4.5
	// Allow darker lightness so at least one candidate can meet 4.5:1 on white
	cfg.LightnessRange = [2]float64{35, 75}
	for _, s := range []string{"Hospital", "Clinic", "Pharmacy"} {
		r, err := StringToColor(s, cfg)
		if err != nil {
			t.Fatalf("StringToColor(%q): %v", s, err)
		}
		ratio := ContrastRatio(r.R, r.G, r.B, 1, 1, 1)
		if ratio < cfg.MinContrastRatio {
			t.Errorf("contrast %.2f < %.2f for %q color %s", ratio, cfg.MinContrastRatio, s, r.Hex)
		}
	}
}

func TestHashString_Stable(t *testing.T) {
	h1 := HashString("Hospital")
	h2 := HashString("Hospital")
	if h1 != h2 {
		t.Errorf("HashString not stable: %d != %d", h1, h2)
	}
	if HashString("Hospital") == HashString("Clinic") {
		t.Error("different strings should have different hashes")
	}
}

func TestHexToRGB(t *testing.T) {
	r, g, b, err := hexToRGB("#ffffff")
	if err != nil {
		t.Fatal(err)
	}
	if r != 1 || g != 1 || b != 1 {
		t.Errorf("expected 1,1,1 got %.2f,%.2f,%.2f", r, g, b)
	}
	r, g, b, err = hexToRGB("000000")
	if err != nil {
		t.Fatal(err)
	}
	if r != 0 || g != 0 || b != 0 {
		t.Errorf("expected 0,0,0 got %.2f,%.2f,%.2f", r, g, b)
	}
}

func TestConfig_Bounds(t *testing.T) {
	cfg := ColorConfig{
		HueRanges:       [][2]float64{{100, 200}},
		SaturationRange: [2]float64{50, 80},
		LightnessRange:  [2]float64{40, 60},
		BackgroundHex:   "#ffffff",
	}
	r, err := StringToColor("Test", cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Result should be within bounds (we only check that we get a valid color)
	if r.Hex == "" || r.R < 0 || r.G < 0 || r.B < 0 || r.R > 1 || r.G > 1 || r.B > 1 {
		t.Errorf("invalid result: %+v", r)
	}
}
