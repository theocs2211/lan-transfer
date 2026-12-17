package main

import (
	"io"
)

type ProgressWriter struct {
	size    uint64
	b       io.Writer
	written uint64
	display ProgressDisplay
}

func NewProgressWriter(size uint64, b io.Writer, pd ProgressDisplay) *ProgressWriter {
	return &ProgressWriter{
		size:    size,
		b:       b,
		display: pd,
	}
}

func (pw *ProgressWriter) Write(p []byte) (n int, err error) {
	n, err = pw.b.Write(p)

	pw.written += uint64(n)

	if err != nil {
		return n, err
	}

	pw.display.DisplayProgreess(pw.Progress())

	return n, nil
}

func (pw *ProgressWriter) Progress() float64 {
	if pw.size == 0 {
		return 100
	}

	return float64(pw.written) / float64(pw.size) * 100
}
