package main

import (
	"encoding/json"
	"os"

	"astra/audio"
)

type Dump struct {
	SampleRate int
	FrameSize  int
	HopSize    int
	Samples    []float64
	PeakFrame  int
	Magnitudes [][]float64
	Peaks      []audio.Peak
}

func main() {
	input := os.Args[1]
	output := os.Args[2]

	file, err := os.Open(input)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	pcm, _ := audio.DecodeWAV(file)
	resampled := audio.ResamplePCM(pcm, audio.TargetSampleRate)
	spec := audio.BuildSpectrogram(resampled)
	peaks := audio.FindPeaks(spec)

	peakFrame := 0
	bestEnergy := 0.0

	for frame, mags := range spec.Magnitudes {
		energy := 0.0
		for _, mag := range mags {
			energy += mag
		}
		if energy > bestEnergy {
			bestEnergy = energy
			peakFrame = frame
		}
	}

	dump := Dump{
		SampleRate: resampled.SampleRate,
		FrameSize:  spec.FrameSize,
		HopSize:    spec.HopSize,
		Samples:    resampled.Samples,
		PeakFrame:  peakFrame,
		Magnitudes: spec.Magnitudes,
		Peaks:      peaks,
	}

	data, err := json.Marshal(dump)
	if err != nil {
		panic(err)
	}

	if err := os.WriteFile(output, data, 0o644); err != nil {
		panic(err)
	}
}
