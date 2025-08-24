package index

import (
	"encoding/binary"
	"io"
	"os"

	"commitlogit/src/config"

	"github.com/tysonmote/gommap"
)

var (
	offWidth uint64 = 4
	posWidth uint64 = 8
	entWidth        = offWidth + posWidth
)

type Index struct {
	file *os.File
	mmap gommap.MMap
	Size uint64
}

func NewIndex(f *os.File, c config.Config) (*Index, error) {
	index := &Index{
		file: f,
	}
	fi, err := os.Stat(f.Name())
	if err != nil {
		return nil, err
	}
	index.Size = uint64(fi.Size())
	if err = os.Truncate(f.Name(), int64(c.Segment.MaxIndexBytes)); err != nil {
		return nil, err
	}
	if index.mmap, err = gommap.Map(
		index.file.Fd(),
		gommap.PROT_READ|gommap.PROT_WRITE,
		gommap.MAP_SHARED,
	); err != nil {
		return nil, err
	}
	return index, err
}

func (idx *Index) Close() error {
	if err := idx.mmap.Sync(gommap.MS_SYNC); err != nil {
		return err
	}
	if err := idx.file.Sync(); err != nil {
		return err
	}
	if err := idx.file.Truncate(int64(idx.Size)); err != nil {
		return err
	}
	return idx.file.Close()
}

func (idx *Index) Read(in int64) (out uint32, position uint64, err error) {
	if idx.Size == 0 {
		return 0, 0, io.EOF
	}
	if in == -1 {
		out = uint32((idx.Size / entWidth) - 1)
	} else {
		out = uint32(in)
	}
	position = uint64(out) * entWidth
	if idx.Size < position+entWidth {
		return 0, 0, io.EOF
	}
	out = binary.BigEndian.Uint32(idx.mmap[position : position+offWidth])
	position = binary.BigEndian.Uint64(idx.mmap[position+offWidth : position+entWidth])
	return out, position, nil
}

func (idx *Index) Write(segmentOffset uint32, storePosition uint64) error {
	if uint64(len(idx.mmap)) < idx.Size+entWidth {
		return io.EOF
	}
	binary.BigEndian.PutUint32(idx.mmap[idx.Size:idx.Size+offWidth], segmentOffset)
	binary.BigEndian.PutUint64(idx.mmap[idx.Size+offWidth:idx.Size+entWidth], storePosition)
	idx.Size += uint64(entWidth)
	return nil
}

func (idx *Index) Name() string {
	return idx.file.Name()
}
