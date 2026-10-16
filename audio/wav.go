package audio

import (
	"encoding/binary"
	"io"
)

const (
	formatPCM        = 0x0001
	formatIEEEFloat  = 0x0003
	formatExtensible = 0xFFFE
)

type wavFmt struct {
	format        uint16
	channels      uint16
	sampleRate    uint32
	bitsPerSample uint16
	byteRate      uint32
	blockAlign    uint16
}

func findChunk(chunks []WAVChunk, id string) (WAVChunk, bool) {
	for _, chunk := range chunks {
		if chunk.ID == id {
			return chunk, true
		}
	}
	return WAVChunk{}, false //empty value cuz struct
}
func parseWAVFormat(r io.ReadSeeker, chunk WAVChunk) (wavFmt, error) {
	if _, err := r.Seek(chunk.DataOffset, io.SeekStart); err != nil {
		return wavFmt{}, err
	}

	var data [16]byte
	if _, err := io.ReadFull(r, data[:]); err != nil {
		return wavFmt{}, err
	}

	return wavFmt{
		format:        binary.LittleEndian.Uint16(data[0:2]),
		channels:      binary.LittleEndian.Uint16(data[2:4]),
		sampleRate:    binary.LittleEndian.Uint32(data[4:8]),
		byteRate:      binary.LittleEndian.Uint32(data[8:12]),
		blockAlign:    binary.LittleEndian.Uint16(data[12:14]),
		bitsPerSample: binary.LittleEndian.Uint16(data[14:16]),
	}, nil
}
