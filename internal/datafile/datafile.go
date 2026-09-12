package datafile

import "os"

type DataFile struct {
	file  *os.File
	index map[string]int64
}

func Open(path string) (*DataFile, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}

	return &DataFile{file: f, index: make(map[string]int64)}, nil
}

func (datafile *DataFile) Close() error {
	return datafile.file.Close()
}
