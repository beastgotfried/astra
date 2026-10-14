package audio

type PCM struct {
	SampleRate     int
	SourceChannels int
	Samples        []float64
}

func (p *PCM) Duration() float64 {
	if p.SampleRate == 0 {
		return 0
	}
	return float64(len(p.Samples)) / float64(p.SampleRate)
}
