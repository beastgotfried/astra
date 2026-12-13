package main

import (
	"fmt"
	"os"

	"shazam/audio"
)

func fingerprint(path string) []audio.Hash {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	pcm, err := audio.DecodeWAV(file)
	if err != nil {
		panic(err)
	}

	resampled := audio.ResamplePCM(pcm, audio.TargetSampleRate)
	spec := audio.BuildSpectrogram(resampled)
	peaks := audio.FindPeaks(spec)

	return audio.GenerateHashes(peaks)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("usage: identify <track.wav> <sample.wav>")
		return
	}

	trackHashes := fingerprint(os.Args[1])
	sampleHashes := fingerprint(os.Args[2])

	db := audio.NewDatabase()
	db.AddTrack(1, trackHashes)

	result := db.Match(sampleHashes)

	fmt.Printf(
		"trackHashes=%d sampleHashes=%d\n",
		len(trackHashes),
		len(sampleHashes),
	)

	fmt.Printf(
		"match track=%d score=%d offsetFrames=%d offsetSeconds=%.3f\n",
		result.TrackID,
		result.Score,
		result.Offset,
		float64(result.Offset)*512.0/8000.0,
	)
}
