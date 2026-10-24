package audio

import "math"

const TargetSampleRate = 8000
const filterTaps = 63

func lowPassKernel(sourceRate int, targetRate int) []float64 {
	cutoff := 0.45 * float64(targetRate)
	normalizedCutoff := cutoff / float64(sourceRate)

	kernel := make([]float64, filterTaps)
	center := float64(filterTaps-1) / 2
	sum := 0.0

	for i := range kernel {
		x := float64(i) - center

		if x == 0 {
			kernel[i] = 2 * normalizedCutoff
		} else {
			kernel[i] = math.Sin(
				2*math.Pi*normalizedCutoff*x,
			) / (math.Pi * x)
		}

		window := 0.5 - 0.5*math.Cos(
			2*math.Pi*float64(i)/
				float64(filterTaps-1),
		)

		kernel[i] *= window
		sum += kernel[i]
	}

	for i := range kernel {
		kernel[i] /= sum
	}

	return kernel
}

func ResamplePCM(input *PCM, targetRate int) *PCM {
	samples := input.Samples

	if input.SampleRate > targetRate {
		kernel := lowPassKernel(
			input.SampleRate,
			targetRate,
		)
		samples = applyFIR(samples, kernel)
	}

	return &PCM{
		SampleRate:     targetRate,
		SourceChannels: input.SourceChannels,
		Samples: resampleLinear(
			samples,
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

	if sourceRate == targetRate {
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
func applyFIR(samples []float64, kernel []float64) []float64 {
	output := make([]float64, len(samples))
	half := len(kernel) / 2
	for i := range output {
		sum := 0.0
		for j := range kernel {
			sourceIndex := i + j - half
			if sourceIndex < 0 || sourceIndex >= len(samples) {
				continue
			}
			sum += samples[sourceIndex] * kernel[j]
		}
		output[i] = sum
	}
	return output
}
