package datafile

type FLAG uint8

const (
	HEADER_SIZE int = 9

	FLAG_NORMAL FLAG = iota
	FLAG_TOMBSTONE
)
