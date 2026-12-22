package k100airW

import (
	"OpenLinkHub/src/rgb"
	"testing"
)

func stopsAt(n int) []rgb.Color {
	stops := make([]rgb.Color, n)
	for i := range stops {
		stops[i] = rgb.Color{Red: float64(40 * i), Green: 100, Blue: 200, Brightness: 1, Position: float64(i) / float64(n-1)}
	}
	return stops
}

// The table keeps the size and entry count the firmware accepts, and every
// entry that fits is set.
func TestFirmwareGradientTableFillsEveryEntry(t *testing.T) {
	fits := (gradientTableSize - gradientHeaderSize) / gradientEntrySize
	for n := 2; n <= 12; n++ {
		colors := firmwareGradientTable(stopsAt(n), 1)
		if len(colors) != gradientTableSize {
			t.Fatalf("%d stops: table is %d bytes, want %d", n, len(colors), gradientTableSize)
		}
		if int(colors[10]) != gradientEntries {
			t.Fatalf("%d stops: declared %d entries", n, colors[10])
		}
		for e := 0; e < fits; e++ {
			at := gradientHeaderSize + e*gradientEntrySize
			if colors[at] != 0xFF || colors[at+1] == 0 {
				t.Fatalf("%d stops: entry %d is unset: % x", n, e, colors[at:at+4])
			}
		}
	}
}

func TestFirmwareGradientTableNeedsTwoStops(t *testing.T) {
	if firmwareGradientTable(stopsAt(2)[:1], 1) != nil {
		t.Fatal("one stop should not build a table")
	}
}

// A looped palette ends close to where it starts, so the restart has no jump.
func TestLoopPaletteRestartsSmoothly(t *testing.T) {
	palette := rgb.EffectPalette("midnight-aurora", rgb.Profile{}, 1)
	colors := firmwareGradientTable(rgb.LoopPalette(palette), 1)
	first := gradientHeaderSize
	last := gradientHeaderSize + ((gradientTableSize-gradientHeaderSize)/gradientEntrySize-1)*gradientEntrySize
	for c := 1; c < gradientEntrySize; c++ {
		if diff := int(colors[first+c]) - int(colors[last+c]); diff > 12 || diff < -12 {
			t.Fatalf("channel %d jumps from %d to %d at the restart", c, colors[last+c], colors[first+c])
		}
	}
}
