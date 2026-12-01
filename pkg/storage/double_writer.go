package storage

import (
	"io"

	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4/seekablebuffer"
)

type doubleWriter struct {
	disk   io.WriteSeeker
	memory *seekablebuffer.Buffer
}

func (w *doubleWriter) Write(p []byte) (int, error) {
	n, err := w.disk.Write(p)
	if n > 0 {
		w.memory.Write(p[:n]) //nolint:errcheck
	}
	return n, err
}

func (w *doubleWriter) Seek(offset int64, whence int) (int64, error) {
	_, err := w.disk.Seek(offset, whence)
	if err != nil {
		return 0, err
	}

	return w.memory.Seek(offset, whence)
}
