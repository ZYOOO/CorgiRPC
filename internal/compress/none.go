package compress

import "io"

// NoCompressor implements no compression
type NoCompressor struct{}

// NewNoCompressor creates a new no-op compressor
func NewNoCompressor() Compressor {
	return &NoCompressor{}
}

// Compress returns data as-is (no compression)
func (n *NoCompressor) Compress(data []byte) ([]byte, error) {
	return data, nil
}

// Decompress returns data as-is (no decompression)
func (n *NoCompressor) Decompress(data []byte) ([]byte, error) {
	return data, nil
}

// CompressWriter returns the writer as-is
func (n *NoCompressor) CompressWriter(w io.Writer) io.WriteCloser {
	return &nopWriteCloser{w}
}

// DecompressReader returns the reader as-is
func (n *NoCompressor) DecompressReader(r io.Reader) io.ReadCloser {
	return &nopReadCloser{r}
}

// Compressor interface
type Compressor interface {
	Compress([]byte) ([]byte, error)
	Decompress([]byte) ([]byte, error)
	CompressWriter(io.Writer) io.WriteCloser
	DecompressReader(io.Reader) io.ReadCloser
}

type nopWriteCloser struct {
	io.Writer
}

func (nwc *nopWriteCloser) Close() error {
	return nil
}

type nopReadCloser struct {
	io.Reader
}

func (nrc *nopReadCloser) Close() error {
	return nil
}