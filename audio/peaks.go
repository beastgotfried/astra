package audio

import "sort"

type Peak struct {
	Frame     int
	Bin       int
	Magnitude float64
	Score     float64
}

const peakFloor = 1e-9
const maxPeaksPerFrame = 6
const normWindow = 12

// windowStats returns the mean and maximum magnitude for one bin
// across a centered window of frames.
func windowStats(spec *Spectrogram, frame int, bin int) (float64, float64) {
	half := normWindow / 2

	start := frame - half
	if start < 0 {
		start = 0
	}

	end := frame + half + 1
	if end > spec.FrameCount {
		end = spec.FrameCount
	}

	sum := 0.0
	max := 0.0

	for f := start; f < end; f++ {
		magnitude := spec.Magnitudes[f][bin]
		sum += magnitude

		if magnitude > max {
			max = magnitude
		}
	}

	count := float64(end - start)

	return sum / count, max
}

// FindPeaks keeps time-frequency points that stand out against
// their temporal neighborhood instead of only their direct neighbors.
func FindPeaks(spec *Spectrogram) []Peak {
	var peaks []Peak

	for frame := range spec.Magnitudes {
		var candidates []Peak

		for bin := 1; bin < spec.BinCount-1; bin++ {
			magnitude := spec.Magnitudes[frame][bin]

			if magnitude < peakFloor {
				continue
			}

			// The point must be a local maximum in frequency.
			if magnitude < spec.Magnitudes[frame][bin-1] ||
				magnitude < spec.Magnitudes[frame][bin+1] {
				continue
			}

			mean, max := windowStats(spec, frame, bin)

			// The point must be the strongest point for this bin
			// inside the 12-frame window.
			if magnitude < max {
				continue
			}

			score := 0.0
			if mean > 0 {
				score = magnitude / mean
			}

			candidates = append(candidates, Peak{
				Frame:     frame,
				Bin:       bin,
				Magnitude: magnitude,
				Score:     score,
			})
		}

		sort.Slice(candidates, func(a, b int) bool {
			return candidates[a].Magnitude >
				candidates[b].Magnitude
		})

		if len(candidates) > maxPeaksPerFrame {
			candidates = candidates[:maxPeaksPerFrame]
		}

		peaks = append(peaks, candidates...)
	}

	return peaks
}
