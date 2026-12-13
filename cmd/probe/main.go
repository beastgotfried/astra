package main

import (
	"fmt"
	"math"
	"os"

	"shazam/audio"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: probe <wav-file>")
		return
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()

	chunks, err := audio.ScanWAVChunks(file)
	if err != nil {
		panic(err)
	}

	pcm, _ := audio.DecodeWAV(file)
	resampled := audio.ResamplePCM(pcm, audio.TargetSampleRate)

	fmt.Println("HEADER\tDATA\tID\tSIZE")
	for _, chunk := range chunks {
		fmt.Printf(
			"%d\t%d\t%q\t%d\n",
			chunk.HeaderOffset,
			chunk.DataOffset,
			chunk.ID,
			chunk.Size,
		)
	}

	fmt.Printf(
		"\nrate=%d Hz channels=%d samples=%d duration=%.2f s\n",
		pcm.SampleRate,
		pcm.SourceChannels,
		len(pcm.Samples),
		pcm.Duration(),
	)

	fmt.Printf(
		"resampled=%d Hz samples=%d duration=%.2f s\n",
		resampled.SampleRate,
		len(resampled.Samples),
		resampled.Duration(),
	)

	fmt.Printf(
		"input RMS=%.6f output RMS=%.6f\n",
		rms(pcm.Samples),
		rms(resampled.Samples),
	)

	spec := audio.BuildSpectrogram(resampled)
	bestBin := maxBin(spec.Magnitudes[0])

	fmt.Printf(
		"spectrogram frames=%d bins=%d peakBin=%d peakFreq=%.1f Hz\n",
		spec.FrameCount,
		spec.BinCount,
		bestBin,
		spec.BinFrequency(bestBin),
	)
	peaks := audio.FindPeaks(spec)

	strongest := peaks[0]
	for _, peak := range peaks[1:] {
		if peak.Magnitude > strongest.Magnitude {
			strongest = peak
		}
	}

	fmt.Printf(
		"peaks=%d strongestFrame=%d strongestFreq=%.1f Hz\n",
		len(peaks),
		strongest.Frame,
		spec.BinFrequency(strongest.Bin),
	)

	hashes := audio.GenerateHashes(peaks)

	fmt.Printf(
		"hashes=%d firstValue=%d firstAnchorFrame=%d\n",
		len(hashes),
		hashes[0].Value,
		hashes[0].AnchorTime,
	)

	db := audio.NewDatabase()
	db.AddTrack(1, hashes)

	result := db.Match(hashes)

	fmt.Printf(
		"match track=%d score=%d offset=%d\n",
		result.TrackID,
		result.Score,
		result.Offset,
	)

	const shiftSamples = 4096 // 8 frames × 512 samples

	shifted := &audio.PCM{
		SampleRate: resampled.SampleRate,
		Samples:    resampled.Samples[shiftSamples:],
	}

	shiftedSpec := audio.BuildSpectrogram(shifted)
	shiftedPeaks := audio.FindPeaks(shiftedSpec)
	shiftedHashes := audio.GenerateHashes(shiftedPeaks)

	shiftedMatch := db.Match(shiftedHashes)

	fmt.Printf(
		"shifted match track=%d score=%d offset=%d\n",
		shiftedMatch.TrackID,
		shiftedMatch.Score,
		shiftedMatch.Offset,
	)
}

func rms(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}

	sum := 0.0
	for _, sample := range samples {
		sum += sample * sample
	}

	return math.Sqrt(sum / float64(len(samples)))
}

func maxBin(magnitudes []float64) int {
	bestBin := 0
	for i := 1; i < len(magnitudes); i++ {
		if magnitudes[i] > magnitudes[bestBin] {
			bestBin = i
		}
	}
	return bestBin
}
