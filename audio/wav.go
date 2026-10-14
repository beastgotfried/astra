package audio

const (
	formatPCM        = 0x0001
	formatIEEEFloat  = 0x0003
	formatExtensible = 0xFFFE
)

type wavFmt struct {
	format        uint16
	channels      int
	sampleRate    int
	bitsPerSample int
}
