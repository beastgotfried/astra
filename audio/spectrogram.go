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

func countFrames(sampleCount int) int {
	if sampleCount < frameSize {
		return 0
	}
	return 1 + (sampleCount-frameSize)/hopSize
}

func BuildSpectrogram(pcm *PCM) *Spectrogram {
	frameCount := countFrames(len(pcm.Samples))
	window := hannWindow(frameSize)
	frame := make([]float64, frameSize)
	magnitudes := make([][]float64, frameCount)
	for i := range magnitudes {
		start := i * hopSize
		for j := range frame {
			frame[j] = pcm.Samples[start+j] * window[j]
		}
		magnitudes[i] = fftMagnitudes(frame)
	}
	return &Spectrogram{
		SampleRate: pcm.SampleRate,
		FrameSize:  frameSize,
		HopSize:    hopSize,
		FrameCount: frameCount,
		BinCount:   frameSize/2 + 1,
		Magnitudes: magnitudes,
	}
}
func (s *Spectrogram) BinFrequency(bin int) float64 {
	return float64(bin) * float64(s.SampleRate) / float64(s.FrameSize)
}
