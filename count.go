package jolde

import (
	"io"
	"net/http"
)

// countReader wraps an io.Reader and counts the number of bytes read.
type countReader struct {
	r io.Reader
	n int
}

func (cr *countReader) Read(p []byte) (int, error) {
	n, err := cr.r.Read(p)
	cr.n += n
	return n, err
}

// countWriter wraps an io.Writer and counts the number of bytes written.
type countWriter struct {
	w io.Writer
	n int
}

func (cw *countWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	cw.n += n
	return n, err
}

// countResponseWriter wraps an http.ResponseWriter and counts the number of bytes written.
type countResponseWriter struct {
	http.ResponseWriter
	n int
}

func (cw *countResponseWriter) Write(p []byte) (int, error) {
	n, err := cw.ResponseWriter.Write(p)
	cw.n += n
	return n, err
}
