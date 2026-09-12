package datafile

import (
	"encoding/binary"
	"io"
)

func (datafile *DataFile) Put(key, value []byte) error {
	pos, err := datafile.file.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}

	if _, err = datafile.file.Write(encodeRecord(key, value, FLAG_NORMAL)); err != nil {
		return err
	}

	datafile.index[string(key)] = pos
	return nil
}

func (datafile *DataFile) Get(key []byte) ([]byte, bool) {
	pos, ok := datafile.index[string(key)]
	if !ok {
		return nil, false
	}

	if _, err := datafile.file.Seek(pos, io.SeekStart); err != nil {
		return nil, false
	}

	header := make([]byte, HEADER_SIZE)
	if _, err := io.ReadFull(datafile.file, header); err != nil {
		return nil, false
	}

	keyL := int(binary.BigEndian.Uint32(header[0:4]))
	valL := int(binary.BigEndian.Uint32(header[4:8]))

	payload := make([]byte, keyL+valL)
	if _, err := io.ReadFull(datafile.file, payload); err != nil {
		return nil, false
	}

	return payload[keyL:], true
}

func (datafile *DataFile) Delete(key []byte) ([]byte, error) {
	value, success := datafile.Get(key)
	if !success {
		return nil, nil
	}

	if _, err := datafile.file.Seek(0, io.SeekEnd); err != nil {
		return nil, err
	}

	if _, err := datafile.file.Write(encodeRecord(key, nil, FLAG_TOMBSTONE)); err != nil {
		return nil, err
	}

	delete(datafile.index, string(key))

	return value, nil
}
