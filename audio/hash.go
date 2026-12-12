package audio

type Hash struct {
	Value      uint32
	AnchorTime int
}

const (
	fanout         = 5
	targetDelayMin = 1
	targetDelayMax = 12
	targetBinRange = 32
)

func packHash(anchorBin int, targetBin int, delta int) uint32 {
	return uint32(anchorBin)<<22 | uint32(targetBin)<<12 | uint32(delta)&0xFFF
}
