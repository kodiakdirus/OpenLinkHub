package rgb

import (
	"math"
	"sort"
)

// EffectPalette describes an effect as ordered colour stops, for devices that
// cannot take per-frame colour data and render a firmware gradient instead.
// Stops carry Position in [0, 1] and the given brightness. The result always
// has at least two stops.
func EffectPalette(name string, profile Profile, brightness float64) []Color {
	brightness = math.Max(0, math.Min(1, brightness))

	var stops []Color
	switch name {
	case "off":
		stops = []Color{{}, {}}
	case "midnight-aurora":
		for _, c := range midnightAuroraPalette {
			stops = append(stops, Color{Red: c.R, Green: c.G, Blue: c.B})
		}
	case "nebula":
		for _, t := range []float64{0, 0.225, 0.45, 0.6, 0.75, 1} {
			h, s, v := interstellarPalette(t)
			r, g, b := hsvToRGB(h, s, v)
			stops = append(stops, Color{Red: float64(r), Green: float64(g), Blue: float64(b)})
		}
	case "rainbow", "spiralrainbow":
		stops = hueStops(1, 1)
	case "pastelrainbow", "pastelspiralrainbow":
		stops = hueStops(0.45, 1)
	case "gradient":
		stops = gradientStops(profile.Gradients)
	case "static":
		stops = []Color{profile.StartColor, profile.StartColor}
	default:
		if isSet(profile.StartColor) && isSet(profile.EndColor) {
			stops = []Color{profile.StartColor}
			if isSet(profile.MiddleColor) {
				stops = append(stops, profile.MiddleColor)
			}
			stops = append(stops, profile.EndColor)
		} else {
			// Effects that pick random colours each cycle.
			stops = hueStops(1, 1)
		}
	}

	if len(stops) == 0 {
		stops = []Color{{}, {}}
	}
	if len(stops) == 1 {
		stops = append(stops, stops[0])
	}

	out := make([]Color, len(stops))
	positioned := name == "gradient" && hasPositions(stops)
	for i, c := range stops {
		position := float64(i) / float64(len(stops)-1)
		if positioned {
			position = c.Position
		}
		out[i] = Color{
			Red:        c.Red,
			Green:      c.Green,
			Blue:       c.Blue,
			Brightness: brightness,
			Position:   position,
		}
	}
	return out
}

func isSet(c Color) bool {
	return c.Red != 0 || c.Green != 0 || c.Blue != 0
}

// hueStops walks the colour wheel once, ending where it started.
func hueStops(saturation, value float64) []Color {
	stops := make([]Color, 0, 7)
	for h := 0.0; h <= 360; h += 60 {
		r, g, b := hsvToRGB(math.Mod(h, 360), saturation, value)
		stops = append(stops, Color{Red: float64(r), Green: float64(g), Blue: float64(b)})
	}
	return stops
}

// gradientStops orders a gradient profile's colours by position, falling back
// to key order when no positions are stored.
func gradientStops(gradients map[int]Color) []Color {
	keys := make([]int, 0, len(gradients))
	for k := range gradients {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	stops := make([]Color, 0, len(keys))
	for _, k := range keys {
		stops = append(stops, gradients[k])
	}
	if hasPositions(stops) {
		sort.SliceStable(stops, func(i, j int) bool { return stops[i].Position < stops[j].Position })
	}
	return stops
}

func hasPositions(stops []Color) bool {
	for _, c := range stops {
		if c.Position != 0 {
			return true
		}
	}
	return false
}

// LoopPalette returns stops that end where they start, for firmware effects
// that restart from the first stop. A palette that already ends on its first
// colour is returned unchanged; any other is mirrored (A B C -> A B C B A) so
// the restart has no jump. Positions are spread evenly over [0, 1].
func LoopPalette(stops []Color) []Color {
	if len(stops) < 2 || sameColor(stops[0], stops[len(stops)-1]) {
		return stops
	}

	loop := make([]Color, 0, 2*len(stops)-1)
	loop = append(loop, stops...)
	for i := len(stops) - 2; i >= 0; i-- {
		loop = append(loop, stops[i])
	}
	for i := range loop {
		loop[i].Position = float64(i) / float64(len(loop)-1)
	}
	return loop
}

func sameColor(a, b Color) bool {
	return a.Red == b.Red && a.Green == b.Green && a.Blue == b.Blue && a.Brightness == b.Brightness
}
