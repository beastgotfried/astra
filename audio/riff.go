package audio

import (
	"encoding/binary"
	"fmt"
	"io"
)

type WAVChunk struct {
	ID           string
	HeaderOffset int64
	DataOffset   int64
	Size         uint32
}

func ScanWAVChunks(r io.ReadSeeker) ([]WAVChunk, error) {
	fileSize, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, fmt.Errorf("wav: find file end: %w", err)
	}
	_, err = r.Seek(0, io.SeekStart)
	if err != nil {
		return nil, fmt.Errorf("wav: seek to start: %w", err)
	}

	var header [12]byte
	_, err = io.ReadFull(r, header[:])
	if err != nil {
		return nil, fmt.Errorf("wav: read RIFF header: %w", err)
	}
	if string(header[0:4]) != "RIFF" {
		return nil, fmt.Errorf("%w: missing RIFF id", ErrFormat)
	}
	if string(header[8:12]) != "WAVE" {
		return nil, fmt.Errorf("%w: missing WAVE id", ErrFormat)
	}

	riffSize := binary.LittleEndian.Uint32(header[4:8])
	if riffSize < 4 {
		return nil, fmt.Errorf("wav: RIFF size is smaller than the WAVE header")
	}
	riffEnd := int64(riffSize) + 8
	if riffEnd > fileSize {
		return nil, fmt.Errorf(
			"wav: RIFF end %d exceeds file size %d",
			riffEnd,
			fileSize,
		)
	}
	chunks := make([]WAVChunk, 0)
	for {
		current, err := r.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, err
		}
		if current == riffEnd {
			break
		}
		var chunkHeader [8]byte
		_, err = io.ReadFull(r, chunkHeader[:])

		if err != nil {
			return nil, err
		}

		id := string(chunkHeader[0:4])
		size := binary.LittleEndian.Uint32(chunkHeader[4:8])
		chunks = append(chunks, WAVChunk{
			ID:           id,
			HeaderOffset: current,
			DataOffset:   current + 8,
			Size:         size,
		})
		skip := int64(size) + int64(size&1)
		_, err = r.Seek(skip, io.SeekCurrent)
		if err != nil {
			return nil, err
		}
	}
	return chunks, nil
}
