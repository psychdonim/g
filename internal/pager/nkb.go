package pager

import "os"

type sizeInBytes int

type NKB struct {
	dbFile   *os.File
	pageSize sizeInBytes
	buffer   []byte
}

// TODO : Desc
//
// Error is [*PathError] from "os" package
func NewFourKB(dbFilePath string, pageSize sizeInBytes) (*NKB, error) {
	file, err := os.OpenFile(dbFilePath, os.O_RDWR, os.ModeAppend)
	if err != nil {
		return nil, err
	}

	return &NKB{
		dbFile:   file,
		pageSize: pageSize,
		buffer:   make([]byte, pageSize),
	}, nil
}

func (pager *NKB) ReadPage(number int) ([]byte, int, error) {
	n, err := pager.dbFile.ReadAt(pager.buffer, pager.getPageOffset(number))
	return pager.buffer, n, err
}

func (pager *NKB) WritePage(number int, data []byte) error {
	_, err := pager.dbFile.WriteAt(data, pager.getPageOffset(number))
	return err
}

func (pager *NKB) getPageOffset(number int) int64 {
	return int64(number * int(pager.pageSize))
}

func (pager *NKB) MakePage() (int, error) {
	_, err := pager.dbFile.Seek(0, 2)
	if err != nil {
		return 0, err
	}

	_, err = pager.dbFile.Write(make([]byte, pager.pageSize))
	if err != nil {
		return 0, err
	}

	info, err := pager.dbFile.Stat()
	if err != nil {
		return 0, nil
	}

	return (int(info.Size()) / int(pager.pageSize)) - 1, nil
}

func (pager *NKB) Close() error {
	return pager.dbFile.Close()
}
