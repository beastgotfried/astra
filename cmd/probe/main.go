package main

import (
	"fmt"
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
}
