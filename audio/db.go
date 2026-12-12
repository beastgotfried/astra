package audio

type Record struct {
	TrackID    int
	AnchorTime int
}

type Database struct {
	index map[uint32][]Record
}

func NewDatabase() *Database {
	return &Database{
		index: make(map[uint32][]Record),
	}
}

func (db *Database) AddTrack(trackID int, hashes []Hash) {
	for _, hash := range hashes {
		db.index[hash.Value] = append(
			db.index[hash.Value],
			Record{
				TrackID:    trackID,
				AnchorTime: hash.AnchorTime,
			},
		)
	}
}

func (db *Database) Lookup(value uint32) []Record {
	return db.index[value]
}
