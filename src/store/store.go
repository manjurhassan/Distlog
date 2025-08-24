package store

import (
	"bufio"
	"encoding/binary"
	"os"
	"sync"
)

var enc = binary.BigEndian

const LenWidth = 8

type Store struct {
	*os.File
	mu   sync.Mutex
	Buf  *bufio.Writer
	Size uint64
}

func NewStore(f *os.File) (*Store, error) {
	fi, err := os.Stat(f.Name())
	if err != nil {
		return nil, err
	}
	size := uint64(fi.Size())
	return &Store{
		File: f,
		Size: size,
		Buf:  bufio.NewWriter(f),
	}, nil
}

func (s *Store) Append(data []byte) (n, pos uint64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	position := s.Size

	if err := binary.Write(s.Buf, enc, uint64(len(data))); err != nil {
		return 0, 0, err
	}

	w, err := s.Buf.Write(data)

	w += LenWidth
	s.Size += uint64(w)
	return uint64(w), position, nil
}

func (s *Store) Read(position uint64) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.Buf.Flush(); err != nil {
		return nil, err
	}
	size := make([]byte, LenWidth)
	if _, err := s.File.ReadAt(size, int64(position)); err != nil {
		return nil, err
	}
	b := make([]byte, enc.Uint64(size))
	if _, err := s.File.ReadAt(b, int64(position+LenWidth)); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *Store) ReadAt(data []byte, offset int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.Buf.Flush(); err != nil {
		return 0, err
	}
	return s.File.ReadAt(data, offset)
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.Buf.Flush()
	if err != nil {
		return err
	}
	return s.File.Close()
}
