// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Gzip压缩器实现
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

// SPIGzipCompressor SPI Gzip压缩器
// 使用Gzip算法进行数据压缩，压缩比好但速度较慢
type SPIGzipCompressor struct {
	// Gzip压缩器配置选项
	// 可以添加压缩级别等配置
}

// SPIGzipCompressorFactory Gzip压缩器工厂
type SPIGzipCompressorFactory struct{}

// Create 创建Gzip压缩器实例
func (f *SPIGzipCompressorFactory) Create() SPICompressor {
	return &SPIGzipCompressor{}
}

// Type 返回压缩器类型
func (f *SPIGzipCompressorFactory) Type() CompressorType {
	return CompressorGzip
}

// Name 返回压缩器名称
func (f *SPIGzipCompressorFactory) Name() string {
	return "gzip"
}

// Compress 使用Gzip压缩数据
func (g *SPIGzipCompressor) Compress(data []byte) ([]byte, error) {
	if data == nil {
		return nil, nil
	}
	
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

// Decompress 使用Gzip解压数据
func (g *SPIGzipCompressor) Decompress(data []byte) ([]byte, error) {
	if data == nil {
		return nil, nil
	}
	
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	
	return io.ReadAll(reader)
}

// Name 返回压缩器名称
func (g *SPIGzipCompressor) Name() string {
	return "gzip"
}

// Type 返回压缩器类型
func (g *SPIGzipCompressor) Type() CompressorType {
	return CompressorGzip
}

// init 在包初始化时自动注册Gzip压缩器
func init() {
	factory := &SPIGzipCompressorFactory{}
	RegisterCompressor(factory)
}