package node

type Kind uint8

const (
	Message Kind = iota
	Segment
	Field
	Repetition
	Component
	Subcomponent
)

func Pack(start, end uint32, kind Kind) uint64 {
	return uint64(kind) | (uint64(start) << 3) | (uint64(end) << 34)
}

func Unpack(n uint64) (start, end uint32, kind Kind) {
	return uint32(n>>3) & 0x7FFFFFFF, uint32(n >> 34), Kind(n & 0x7)
}
