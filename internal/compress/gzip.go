package compress

import (
	"bytes"
	"compress/gzip"
	"io"
)

// GzipCompressor implements gzip compression
type GzipCompressor struct{}

// NewGzipCompressor creates a new gzip compressor
func NewGzipCompressor() Compressor {
	return &GzipCompressor{}
}

// Compress compresses data using gzip
func (g *GzipCompressor) Compress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	
	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return nil, err
	}
	
	if err := writer.Close(); err != nil {
		return nil, err
	}
	
	return buf.Bytes(), nil
}

// Decompress decompresses gzip data
func (g *GzipCompressor) Decompress(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	
	return io.ReadAll(reader)
}

// CompressWriter creates a gzip compress writer
func (g *GzipCompressor) CompressWriter(w io.Writer) io.WriteCloser {
	return gzip.NewWriter(w)
}

// DecompressReader creates a gzip decompress reader
func (g *GzipCompressor) DecompressReader(r io.Reader) io.ReadCloser {
	reader, err := gzip.NewReader(r)
	if err != nil {
		return &errorReadCloser{err}
	}
	return reader
}

type errorReadCloser struct {
	err error
}

func (erc *errorReadCloser) Read(p []byte) (int, error) {
	return 0, erc.err
}

func (erc *errorReadCloser) Close() error {
	return nil
}