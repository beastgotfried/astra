package audio

import "math"

const TargetSampleRate = 8000

func ResamplePCM(input *PCM, targetRate int) *PCM {
	return &PCM{
		SampleRate:     targetRate,
		SourceChannels: input.SourceChannels,
		Samples: resampleLinear(
			input.Samples,
			input.SampleRate,
			targetRate,
		),
	}
}

func resampleLinear(
	samples []float64,
	sourceRate int,
	targetRate int,
) []float64 {
	if len(samples) == 0 {
		return nil
	}

	if sourceRate == targetRate {ex
		return append([]float64(nil), samples...)
	}

	outputCount := int(math.Round(
		float64(len(samples)) *
			float64(targetRate) /
			float64(sourceRate),
	))

	output := make([]float64, outputCount)
	ratio := float64(sourceRate) / float64(targetRate)

	for i := range output {
		sourcePosition := float64(i) * ratio
		left := int(sourcePosition)

		if left >= len(samples)-1 {
			output[i] = samples[len(samples)-1]
			continue
		}

		fraction := sourcePosition - float64(left)
		output[i] = samples[left]*(1-fraction) +
			samples[left+1]*fraction
	}

	return output
}
