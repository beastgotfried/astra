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
func DecodeWAV(r io.ReadSeeker) (*PCM, error) {
	chunks, _ := ScanWAVChunks(r)
	fmtChunk, _ := findChunk(chunks, "fmt ")
	format, _ := parseWAVFormat(r, fmtChunk)
	dataChunk, _ := findChunk(chunks, "data")
	_, _ = r.Seek(dataChunk.DataOffset, io.SeekStart)
	data := make([]byte, int(dataChunk.Size)) //filter for only keeping datawaves inside the chunk removed all headers for processing and decoding now
	_, _ = io.ReadFull(r, data)
	samples := decodePCM16(data, format)
	return &PCM{
		SampleRate:     int(format.sampleRate),
		SourceChannels: int(format.channels),
		Samples:        samples,
	}, nil
}

func decodePCM16(data []byte, format wavFmt) []float64 {
	frameCount := len(data) / int(format.blockAlign) //size of frame in bytes,interesting
	samples := make([]float64, frameCount)
	for frame := 0; frame < frameCount; frame++ {
		frameOffset := frame * int(format.blockAlign) //deviation in per byte position
		var sum float64
		for channel := 0; channel < int(format.channels); channel++ {
			offset := frameOffset + channel*2
			raw := int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
			value := float64(raw) / 32768
			sum += value
		}
		samples[frame] = sum / float64(format.channels)
	}
	return samples
}
