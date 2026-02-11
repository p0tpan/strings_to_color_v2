# String-to-Color (deterministic)

Deterministic string-to-color mapping for data visualization and mapping (e.g. KML placemarks). The same input string always produces the same color across runs and environments.

## Features

- **Stable hashing**: FNV-1a 64-bit hash so identical strings always map to the same value.
- **HSLuv**: Uses the [HSLuv](https://www.hsluv.org/) color space for perceptual uniformity.
- **Configurable bounds**: Hue range(s), saturation range, lightness range.
- **Accessibility**: Optional minimum WCAG contrast ratio against a configurable background; lightness/saturation are adjusted within bounds until contrast passes (deterministically).

## Usage

```go
import "github.com/strings-to-colors"

cfg := stringtocolor.DefaultConfig()
cfg.BackgroundHex = "#ffffff"
cfg.MinContrastRatio = 4.5

r, err := stringtocolor.StringToColor("Hospital", cfg)
// r.String == "Hospital", r.Hex == "#bc2b58", r.R, r.G, r.B in [0,1]
```

### ColorConfig

- **HueRanges**: One or more `[min, max]` hue ranges in degrees (0–360). The hash selects a range and a value within it.
- **SaturationRange**, **LightnessRange**: `[min, max]` in 0–100.
- **BackgroundHex**: Background color for contrast checks (e.g. `"#ffffff"`).
- **MinContrastRatio**: Minimum contrast ratio (e.g. 4.5 for WCAG AA). Set to 0 to skip contrast correction.

## Tests and harness

```bash
go test -v ./...
go run ./cmd/harness
```

The harness prints two passes over the same inputs to show identical output, plus an example with a custom (narrow hue, dark background) config.

## Design

- Hash the string to a stable 64-bit integer (FNV-1a).
- Map the hash into the configured HSLuv ranges via scaling (no modulo for range selection beyond choosing which hue range).
- Convert HSLuv → RGB for contrast checking (WCAG relative luminance).
- If contrast is below the minimum, try a fixed sequence of (H,S,L) candidates (original, then bounds, then steps); the first candidate that meets the ratio is used. The sequence is deterministic for the same initial (h,s,l), so corrections are deterministic.

No global state or lookup tables; the core is a pure function `StringToColor(string, ColorConfig) (Result, error)`.
