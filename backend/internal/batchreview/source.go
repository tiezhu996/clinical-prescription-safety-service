package batchreview

import (
	"fmt"
	"io"
)

type Source interface {
	Open(string) (io.ReadCloser, error)
}

type SourceReader struct{ source Source }

func NewSourceReader(source Source) *SourceReader { return &SourceReader{source: source} }

func (r *SourceReader) ReadAll(ids []string) ([][]byte, error) {
	out := make([][]byte, 0, len(ids))
	for _, id := range ids {
		handle, err := r.source.Open(id)
		if err != nil {
			return nil, err
		}
		defer handle.Close()
		data, err := io.ReadAll(handle)
		if err != nil {
			return nil, err
		}
		out = append(out, data)
	}
	return out, nil
}

func (r *SourceReader) readOne(id string) (data []byte, err error) {
	handle, err := r.source.Open(id)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := handle.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close %s: %w", id, closeErr)
		}
	}()
	return io.ReadAll(handle)
}
