package k100airW

import (
	"OpenLinkHub/src/common"
	"OpenLinkHub/src/rgb"
	"bytes"
	"testing"
)

const gradientTableEnd = gradientHeaderSize + gradientEntries*gradientEntrySize

func stopsAt(n int) []rgb.Color {
	stops := make([]rgb.Color, n)
	for i := range stops {
		stops[i] = rgb.Color{Red: float64(40 * i), Green: 100, Blue: 200, Brightness: 1, Position: float64(i) / float64(n-1)}
	}
	return stops
}

func keyList(n int) []byte {
	keys := make([]byte, n)
	for i := range keys {
		keys[i] = byte(i + 1)
	}
	return keys
}

// Every declared entry is set, and the key list follows the last entry.
func TestFirmwareGradientProgramFillsEveryEntry(t *testing.T) {
	keys := keyList(117)
	for n := 2; n <= 12; n++ {
		program := firmwareGradientProgram(stopsAt(n), 1, keys)
		if len(program) != gradientTableEnd+1+len(keys) {
			t.Fatalf("%d stops: program is %d bytes, want %d", n, len(program), gradientTableEnd+1+len(keys))
		}
		if int(program[8]) != gradientEntries {
			t.Fatalf("%d stops: declared %d entries", n, program[8])
		}
		for e := 0; e < gradientEntries; e++ {
			at := gradientHeaderSize + e*gradientEntrySize
			if program[at] != 0xFF || program[at+1] == 0 {
				t.Fatalf("%d stops: entry %d is unset: % x", n, e, program[at:at+4])
			}
		}
		if int(program[gradientTableEnd]) != len(keys) || !bytes.Equal(program[gradientTableEnd+1:], keys) {
			t.Fatalf("%d stops: wrong key list: % x", n, program[gradientTableEnd:])
		}
	}
}

func TestFirmwareGradientProgramNeedsTwoStops(t *testing.T) {
	if firmwareGradientProgram(stopsAt(2)[:1], 1, keyList(117)) != nil {
		t.Fatal("one stop should not build a program")
	}
}

// iCUE 5.52.93 sends a white gradient over 117 keys as two writes of 512 and
// 127 bytes, in 9 and 3 packets. The split falls inside an entry.
func TestFirmwareGradientMatchesRecordedWrites(t *testing.T) {
	white := []rgb.Color{
		{Red: 255, Green: 255, Blue: 255, Brightness: 1, Position: 0},
		{Red: 255, Green: 255, Blue: 255, Brightness: 1, Position: 1},
	}
	keys := keyList(117)
	writes := colorProgramWrites(firmwareGradientProgram(white, 1, keys))

	first := []byte{0x00, 0x02, 0x00, 0x00, 0xf4, 0xeb, 0x01, 0x0a, 0x00, 0x00, 0x00, 0x00, 0x80}
	first = append(first, bytes.Repeat([]byte{0xff}, 503)...)
	second := []byte{0x7f, 0x00, 0x00, 0x00}
	second = append(second, bytes.Repeat([]byte{0xff}, 9)...)
	second = append(second, 0x75)
	second = append(second, keys...)

	if len(writes) != 2 {
		t.Fatalf("got %d writes, want 2", len(writes))
	}
	if !bytes.Equal(writes[0], first) {
		t.Fatalf("first write differs: % x", writes[0])
	}
	if !bytes.Equal(writes[1], second) {
		t.Fatalf("second write differs: % x", writes[1])
	}
	for i, want := range []int{9, 3} {
		if got := len(common.ProcessMultiChunkPacket(writes[i], maxBufferSizePerRequest)); got != want {
			t.Fatalf("write %d takes %d packets, want %d", i, got, want)
		}
	}
}

// No write is ever longer than the keyboard accepts, and nothing is lost.
func TestColorProgramWritesStayWithinLimit(t *testing.T) {
	for _, size := range []int{1, 511, 512, 513, 1024, 1025} {
		program := bytes.Repeat([]byte{0xa5}, size)
		var joined []byte
		for _, write := range colorProgramWrites(program) {
			length := int(write[0]) | int(write[1])<<8
			if length == 0 || length > maxColorProgramSize || length != len(write)-headerWriteSize {
				t.Fatalf("%d bytes: bad write length %d for %d bytes", size, length, len(write))
			}
			joined = append(joined, write[headerWriteSize:]...)
		}
		if !bytes.Equal(joined, program) {
			t.Fatalf("%d bytes: writes do not add up to the program", size)
		}
	}
}

// A looped palette ends close to where it starts, so the restart has no jump.
func TestLoopPaletteRestartsSmoothly(t *testing.T) {
	palette := rgb.EffectPalette("midnight-aurora", rgb.Profile{}, 1)
	program := firmwareGradientProgram(rgb.LoopPalette(palette), 1, nil)
	first := gradientHeaderSize
	last := gradientTableEnd - gradientEntrySize
	for c := 1; c < gradientEntrySize; c++ {
		if diff := int(program[first+c]) - int(program[last+c]); diff > 12 || diff < -12 {
			t.Fatalf("channel %d jumps from %d to %d at the restart", c, program[last+c], program[first+c])
		}
	}
}
