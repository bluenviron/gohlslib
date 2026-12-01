package storage

import (
	"bytes"
	"io"

	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4/seekablebuffer"
)

type partDisk struct {
	s      *fileDisk
	buffer *seekablebuffer.Buffer
	offset uint64
	size   uint64
}

func newPartDisk(s *fileDisk, offset uint64) *partDisk {
	return &partDisk{
		s:      s,
		buffer: &seekablebuffer.Buffer{},
		offset: offset,
	}
}

// Writer implements Part.
func (p *partDisk) Writer() io.WriteSeeker {
	// write on both disk and RAM
	return &doubleWriter{
		disk:   io.NewOffsetWriter(p.s.f, int64(p.offset)),
		memory: p.buffer,
	}
}

// Reader implements Part.
func (p *partDisk) Reader() (io.ReadCloser, error) {
	// read from RAM if possible
	if p.buffer != nil {
		return io.NopCloser(bytes.NewReader(p.buffer.Bytes())), nil
	}

	// read from disk
	return newDiskPartReader(p.s.fpath, p.offset, p.size)
}
