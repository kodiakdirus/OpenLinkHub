package common

import (
	"bytes"
	"testing"
)

// Exactly one packet, the last, is marked for every picture size, including
// exact multiples of the space in a packet.
func TestLcdPacketsMarkOnlyTheLast(t *testing.T) {
	for _, size := range []int{1, 1015, 1016, 1017, 2032, 2033} {
		picture := make([]byte, size)
		for i := range picture {
			picture[i] = byte(i%251 + 1)
		}

		packets := LcdPackets(picture, 0x40)
		if want := (size + 1015) / 1016; len(packets) != want {
			t.Fatalf("%d bytes: got %d packets, want %d", size, len(packets), want)
		}

		var joined []byte
		for i, packet := range packets {
			if len(packet) != 1024 {
				t.Fatalf("%d bytes: packet %d is %d bytes", size, i, len(packet))
			}
			last := byte(0)
			if i == len(packets)-1 {
				last = 1
			}
			if !bytes.Equal(packet[:6], []byte{0x02, 0x05, 0x40, last, byte(i), 0x00}) {
				t.Fatalf("%d bytes: packet %d has header % x", size, i, packet[:8])
			}
			length := int(packet[6]) | int(packet[7])<<8
			joined = append(joined, packet[8:8+length]...)
		}
		if !bytes.Equal(joined, picture) {
			t.Fatalf("%d bytes: packets do not add up to the picture", size)
		}
	}
}

func TestLcdPacketsWithoutPicture(t *testing.T) {
	if packets := LcdPackets(nil, 0); len(packets) != 0 {
		t.Fatalf("got %d packets for no picture", len(packets))
	}
}
