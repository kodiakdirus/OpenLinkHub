package common

import "encoding/binary"

const (
	lcdPacketSize   = 1024
	lcdHeaderSize   = 8
	lcdMaxChunkSize = lcdPacketSize - lcdHeaderSize
)

// LcdPackets splits a JPEG picture into packets for a Corsair LCD screen. The
// type byte differs per device. The last packet is marked, which tells the
// screen that the picture is complete.
func LcdPackets(picture []byte, packetType byte) [][]byte {
	chunks := ProcessMultiChunkPacket(picture, lcdMaxChunkSize)
	packets := make([][]byte, 0, len(chunks))
	for i, chunk := range chunks {
		packet := make([]byte, lcdPacketSize)
		packet[0] = 0x02
		packet[1] = 0x05
		packet[2] = packetType
		if i == len(chunks)-1 {
			packet[3] = 0x01
		}
		packet[4] = byte(i)
		binary.LittleEndian.PutUint16(packet[6:8], uint16(len(chunk)))
		copy(packet[lcdHeaderSize:], chunk)
		packets = append(packets, packet)
	}
	return packets
}
