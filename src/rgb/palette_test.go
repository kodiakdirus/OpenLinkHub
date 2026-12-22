package rgb

import "testing"

func checkStops(t *testing.T, stops []Color, brightness float64) {
	t.Helper()
	if len(stops) < 2 {
		t.Fatalf("want at least two stops, got %d", len(stops))
	}
	if stops[0].Position != 0 || stops[len(stops)-1].Position != 1 {
		t.Fatalf("stops must span 0..1, got %v..%v", stops[0].Position, stops[len(stops)-1].Position)
	}
	for i, s := range stops {
		if s.Brightness != brightness {
			t.Fatalf("stop %d brightness %v, want %v", i, s.Brightness, brightness)
		}
		if i > 0 && s.Position < stops[i-1].Position {
			t.Fatal("stops must be ordered by position")
		}
	}
}

func TestMidnightAuroraPaletteMatchesReference(t *testing.T) {
	stops := EffectPalette("midnight-aurora", Profile{}, 0.8)
	checkStops(t, stops, 0.8)
	if len(stops) != len(midnightAuroraPalette) {
		t.Fatalf("want %d stops, got %d", len(midnightAuroraPalette), len(stops))
	}
	for i, c := range midnightAuroraPalette {
		if stops[i].Red != c.R || stops[i].Green != c.G || stops[i].Blue != c.B {
			t.Fatalf("stop %d = %v,%v,%v, want %v,%v,%v", i, stops[i].Red, stops[i].Green, stops[i].Blue, c.R, c.G, c.B)
		}
	}
}

func TestCustomColourEffectUsesStartMiddleEnd(t *testing.T) {
	profile := Profile{
		StartColor:  Color{Red: 255},
		MiddleColor: Color{Green: 255},
		EndColor:    Color{Blue: 255},
	}
	stops := EffectPalette("colorshift", profile, 1)
	checkStops(t, stops, 1)
	if len(stops) != 3 || stops[0].Red != 255 || stops[1].Green != 255 || stops[2].Blue != 255 {
		t.Fatalf("unexpected stops %+v", stops)
	}
}

func TestRandomColourEffectFallsBackToHueWheel(t *testing.T) {
	stops := EffectPalette("colorshift", Profile{}, 1)
	checkStops(t, stops, 1)
	if len(stops) != 7 {
		t.Fatalf("want a 7-stop hue wheel, got %d", len(stops))
	}
}

func TestGradientUsesStoredPositions(t *testing.T) {
	profile := Profile{Gradients: map[int]Color{
		0: {Red: 10, Position: 0},
		1: {Red: 30, Position: 1},
		2: {Red: 20, Position: 0.4},
	}}
	stops := EffectPalette("gradient", profile, 0.5)
	checkStops(t, stops, 0.5)
	if stops[1].Red != 20 || stops[1].Position != 0.4 {
		t.Fatalf("middle stop should be red 20 at 0.4, got %+v", stops[1])
	}
}

func TestStaticAndOffProduceTwoStops(t *testing.T) {
	static := EffectPalette("static", Profile{StartColor: Color{Red: 200}}, 1)
	checkStops(t, static, 1)
	if static[0].Red != 200 || static[1].Red != 200 {
		t.Fatal("static should hold its start colour")
	}
	off := EffectPalette("off", Profile{}, 1)
	checkStops(t, off, 1)
	if isSet(off[0]) || isSet(off[1]) {
		t.Fatal("off should be black")
	}
}

func TestBrightnessIsClamped(t *testing.T) {
	checkStops(t, EffectPalette("rainbow", Profile{}, 3), 1)
	checkStops(t, EffectPalette("rainbow", Profile{}, -1), 0)
}

func TestLoopPaletteMirrorsOpenPalettes(t *testing.T) {
	open := EffectPalette("midnight-aurora", Profile{}, 1)
	loop := LoopPalette(open)
	if len(loop) != 2*len(open)-1 {
		t.Fatalf("got %d stops, want %d", len(loop), 2*len(open)-1)
	}
	if !sameColor(loop[0], loop[len(loop)-1]) || !sameColor(loop[len(open)-1], open[len(open)-1]) {
		t.Fatal("loop should run first -> last -> first")
	}
	if loop[0].Position != 0 || loop[len(loop)-1].Position != 1 {
		t.Fatal("positions should span [0, 1]")
	}
	if open[len(open)-1].Position != 1 {
		t.Fatal("LoopPalette changed its input")
	}
}

func TestLoopPaletteKeepsClosedPalettes(t *testing.T) {
	closed := EffectPalette("rainbow", Profile{}, 1)
	if got := LoopPalette(closed); len(got) != len(closed) {
		t.Fatalf("closed palette grew from %d to %d stops", len(closed), len(got))
	}
}
