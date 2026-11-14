package audio

import (
	"gonum.org/v1/gonum/dsp/fourier"
	"math"
)

const (
	frameSize = 1024
	hopSize   = 512
)

type Spectrogram struct { //create a spectogram struct to highlight the window of a sound map
	SampleRate int
	FrameSize  int
	HopSize    int
	FrameCount int
	BinCount   int
	Magnitudes [][]float64
}

func hannWindow(size int) []float64 { //creates a hann window between each of 2 frames
	window := make([]float64, size)
	for i := range window {
		window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(size-1))
	}
	return window
}

func fftMagnitudes(frame []float64) []float64 { //normalizes the samples to create a frequency bin for like 1024/2 
	fft := fourier.NewFFT(len(frame))
	coefficients := fft.Coefficients(nil, frame)
	magnitudes := make([]float64, len(coefficients))

	for i, coefficient := range coefficients {
		magnitudes[i] = math.Hypot(real(coefficient), imag(coefficient))
	}
	return magnitudes
}
