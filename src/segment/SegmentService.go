package segment

import (
	"fmt"
	"os"
	"path"

	log_v1 "commitlogit/src/api/v1"
	"commitlogit/src/config"
	"commitlogit/src/index"
	"commitlogit/src/store"

	"google.golang.org/protobuf/proto"
)

type Segment struct {
	Store                  *store.Store
	index                  *index.Index
	BaseOffset, NextOffset uint64
	config                 config.Config
}

func NewSegment(dir string, baseOffset uint64, config config.Config) (*Segment, error) {
	s := &Segment{
		BaseOffset: baseOffset,
		config:     config,
	}
	var err error
	storeFile, err := os.OpenFile(
		path.Join(dir, fmt.Sprintf("%d%s", baseOffset, ".store")),
		os.O_RDWR|os.O_CREATE|os.O_APPEND,
		0o644,
	)
	if err != nil {
		return nil, err
	}
	if s.Store, err = store.NewStore(storeFile); err != nil {
		return nil, err
	}
	indexFile, err := os.OpenFile(
		path.Join(dir, fmt.Sprintf("%d%s", baseOffset, ".index")),
		os.O_RDWR|os.O_CREATE,
		0o644,
	)
	if err != nil {
		return nil, err
	}
	if s.index, err = index.NewIndex(indexFile, config); err != nil {
		return nil, err
	}
	if off, _, err := s.index.Read(-1); err != nil {
		s.NextOffset = baseOffset
	} else {
		s.NextOffset = baseOffset + uint64(off) + 1
	}
	return s, nil
}

func (s *Segment) Append(record *log_v1.Record) (offset uint64, err error) {
	curr := s.NextOffset
	record.Offset = curr
	p, err := proto.Marshal(record)
	if err != nil {
		return 0, err
	}
	_, pos, err := s.Store.Append(p)
	if err != nil {
		return 0, err
	}
	if err = s.index.Write(
		uint32(s.NextOffset-uint64(s.BaseOffset)),
		pos,
	); err != nil {
		return 0, err
	}
	s.NextOffset++
	return curr, nil
}

func (s *Segment) Read(offset uint64) (*log_v1.Record, error) {
	_, pos, err := s.index.Read(int64(offset - s.BaseOffset))
	if err != nil {
		return nil, err
	}
	data, err := s.Store.Read(pos)
	if err != nil {
		return nil, err
	}
	record := &log_v1.Record{}
	err = proto.Unmarshal(data, record)
	return record, err
}

func (s *Segment) IsMaxed() bool {
	return s.Store.Size >= s.config.Segment.MaxStoreBytes ||
		s.index.Size >= s.config.Segment.MaxIndexBytes
}

func (s *Segment) Close() error {
	if err := s.index.Close(); err != nil {
		return err
	}
	if err := s.Store.Close(); err != nil {
		return err
	}
	return nil
}

func (s *Segment) Remove() error {
	if err := s.Close(); err != nil {
		return err
	}
	if err := os.Remove(s.index.Name()); err != nil {
		return err
	}
	if err := os.Remove(s.Store.Name()); err != nil {
		return err
	}
	return nil
}

func NearestMultiple(j, k uint64) uint64 {
	if j >= 0 {
		return (j / k) * k
	}
	return ((j - k + 1) / k) * k
}
