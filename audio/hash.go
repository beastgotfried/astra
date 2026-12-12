package audio

import "sort"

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

func GenerateHashes(peaks []Peak) []Hash {
	ordered := append([]Peak(nil), peaks...)

	sort.Slice(ordered, func(a, b int) bool {
		if ordered[a].Frame != ordered[b].Frame {
			return ordered[a].Frame < ordered[b].Frame
		}
		return ordered[a].Bin < ordered[b].Bin
	})

	var hashes []Hash

	for i, anchor := range ordered {
		used := 0

		for j := i + 1; j < len(ordered); j++ {
			target := ordered[j]
			delta := target.Frame - anchor.Frame

			if delta > targetDelayMax {
				break
			}
			if delta < targetDelayMin {
				continue
			}

			binDelta := target.Bin - anchor.Bin
			if binDelta < 0 {
				binDelta = -binDelta
			}
			if binDelta > targetBinRange {
				continue
			}

			hashes = append(hashes, Hash{
				Value:      packHash(anchor.Bin, target.Bin, delta),
				AnchorTime: anchor.Frame,
			})

			used++
			if used == fanout {
				break
			}
		}
	}

	return hashes
}
