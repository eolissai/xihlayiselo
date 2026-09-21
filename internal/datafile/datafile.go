package datafile

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
)

type DataFile struct {
	file  *os.File
	index map[string]int64
}

func Open(path string) (*DataFile, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}

	datafile := &DataFile{file: f, index: make(map[string]int64)}
	if err := datafile.rebuildIndex(); err != nil {
		datafile.file.Close()
		return nil, err
	}

	return datafile, nil
}

func (datafile *DataFile) Close() error {
	return datafile.file.Close()
}

func (datafile *DataFile) rebuildIndex() error {
	pos := int64(0)

	for {
		header := make([]byte, HEADER_SIZE)
		if _, err := io.ReadFull(datafile.file, header); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			return err
		}

		keyL := binary.BigEndian.Uint32(header[0:4])
		valL := binary.BigEndian.Uint32(header[4:8])
		flag := FLAG(header[HEADER_SIZE-1])

		payload := make([]byte, keyL+valL)

		if _, err := io.ReadFull(datafile.file, payload); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			return err
		}

		key := payload[0:keyL]

		if flag == FLAG_NORMAL {
			datafile.index[string(key)] = pos
		} else {
			delete(datafile.index, string(key))
		}

		pos += int64(HEADER_SIZE) + int64(keyL) + int64(valL)
	}
}

func (datafile *DataFile) Compact(path string) (*DataFile, error) {
	newIndex := make(map[string]int64)
	tempFile, err := os.CreateTemp(".", "compact-*.tmp")
	if err != nil {
		return nil, err
	}

	for key, offset := range datafile.index {
		if _, err := datafile.file.Seek(offset, io.SeekStart); err != nil {
			return nil, err
		}

		header := make([]byte, HEADER_SIZE)
		if _, err := io.ReadFull(datafile.file, header); err != nil {
			return nil, err
		}

		keyL := int(binary.BigEndian.Uint32(header[0:4]))
		valL := int(binary.BigEndian.Uint32(header[4:8]))

		payload := make([]byte, keyL+valL)
		if _, err := io.ReadFull(datafile.file, payload); err != nil {
			return nil, err
		}

		pos, err := tempFile.Seek(0, io.SeekEnd)
		if err != nil {
			return nil, err
		}

		if _, err := tempFile.Write(header); err != nil {
			return nil, err
		}

		if _, err := tempFile.Write(payload); err != nil {
			return nil, err
		}

		newIndex[string(key)] = pos
	}

	if err := tempFile.Close(); err != nil {
		return nil, err
	}

	if err := datafile.file.Close(); err != nil {
		return nil, err
	}

	if err := os.Rename(tempFile.Name(), path); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}

	return &DataFile{file: f, index: newIndex}, nil
}
