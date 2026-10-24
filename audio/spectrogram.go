package audio

import (
	"math"
)

const (
	frameSize = 1024
	hopSize   = 512
)

type Spectrogram struct {
	SampleRate int
	FrameSize  int
	HopSize    int
	FrameCount int
	BinCount   int
	Magnitudes [][]float64
}

func hannWindow(size int) []float64 {
	window := make([]float64, size)
	for i := range window {
		window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(size-1))
	}
	return window
}
