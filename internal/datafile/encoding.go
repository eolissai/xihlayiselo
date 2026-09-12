package datafile

import (
	"encoding/binary"
	"io"
)

func encodeRecord(key, value []byte, flag FLAG) []byte {
	buf := make([]byte, HEADER_SIZE+len(key)+len(value))
	binary.BigEndian.PutUint32(buf[0:4], uint32(len(key)))
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(value)))
	buf[HEADER_SIZE-1] = uint8(flag)
	copy(buf[HEADER_SIZE:], key)
	copy(buf[HEADER_SIZE+len(key):], value)
	return buf
}

func decodeRecord(buf []byte) (key, value []byte, flag FLAG, err error) {
	if len(buf) < HEADER_SIZE {
		return nil, nil, FLAG_NORMAL, io.ErrUnexpectedEOF
	}
	keyL := int(binary.BigEndian.Uint32(buf[0:4]))
	valL := int(binary.BigEndian.Uint32(buf[4:8]))
	flag = FLAG(buf[HEADER_SIZE-1])
	need := HEADER_SIZE + keyL + valL

	if len(buf) < need {
		return nil, nil, 0, io.ErrUnexpectedEOF
	}

	key = buf[HEADER_SIZE : HEADER_SIZE+keyL]
	value = buf[HEADER_SIZE+keyL : need]
	return key, value, flag, nil
}
