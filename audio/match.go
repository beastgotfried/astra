package audio

type Match struct {
	TrackID int
	Score   int
	Offset  int
}

func (db *Database) Match(hashes []Hash) Match {
	counts := make(map[int]map[int]int)
	for _, hash := range hashes {
		for _, record := range db.Lookup(hash.Value) {
			offset := record.AnchorTime - hash.AnchorTime
			if counts[record.TrackID] == nil {
				counts[record.TrackID] = make(map[int]int)
			}
			counts[record.TrackID][offset]++
		}
	}
	best := Match{}
	for trackID, offsets := range counts {
		for offset, score := range offsets {
			if score > best.Score {
				best = Match{
					TrackID: trackID,
					Score:   score,
					Offset:  offset,
				}
			}
		}
	}
	return best
}
