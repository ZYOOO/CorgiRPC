// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Snappy压缩器实现
package compress

import (
	"io"

	"github.com/golang/snappy"
)

// SnappyCompressor 实现snappy压缩（兼容旧接口）
type SnappyCompressor struct{}

// NewSnappyCompressor 创建一个snappy压缩器
func NewSnappyCompressor() Compressor {
	return &SnappyCompressor{}
}

// Compress 使用snappy压缩数据
func (s *SnappyCompressor) Compress(data []byte) ([]byte, error) {
	return snappy.Encode(nil, data), nil
}

// Decompress 使用snappy解压数据
func (s *SnappyCompressor) Decompress(data []byte) ([]byte, error) {
	return snappy.Decode(nil, data)
}

// CompressWriter 创建snappy压缩写入器
func (s *SnappyCompressor) CompressWriter(w io.Writer) io.WriteCloser {
	return snappy.NewBufferedWriter(w)
}

// DecompressReader 创建snappy解压读取器
func (s *SnappyCompressor) DecompressReader(r io.Reader) io.ReadCloser {
	return &snappyReadCloser{snappy.NewReader(r)}
}

// SPISnappyCompressor SPI Snappy压缩器
// Snappy是Google开发的压缩算法，速度快但压缩比相对较低
type SPISnappyCompressor struct {
	// Snappy压缩器配置选项
}

// SPISnappyCompressorFactory Snappy压缩器工厂
type SPISnappyCompressorFactory struct{}

// Create 创建Snappy压缩器实例
func (f *SPISnappyCompressorFactory) Create() SPICompressor {
	return &SPISnappyCompressor{}
}

// Type 返回压缩器类型
func (f *SPISnappyCompressorFactory) Type() CompressorType {
	return CompressorSnappy
}

// Name 返回压缩器名称
func (f *SPISnappyCompressorFactory) Name() string {
	return "snappy"
}

// Compress 使用Snappy压缩数据
func (s *SPISnappyCompressor) Compress(data []byte) ([]byte, error) {
	if data == nil {
		return nil, nil
	}

	// Snappy压缩
	compressed := snappy.Encode(nil, data)
	return compressed, nil
}

// Decompress 使用Snappy解压数据
func (s *SPISnappyCompressor) Decompress(data []byte) ([]byte, error) {
	if data == nil {
		return nil, nil
	}

	// Snappy解压
	decompressed, err := snappy.Decode(nil, data)
	if err != nil {
		return nil, err
	}

	return decompressed, nil
}

// Name 返回压缩器名称
func (s *SPISnappyCompressor) Name() string {
	return "snappy"
}

// Type 返回压缩器类型
func (s *SPISnappyCompressor) Type() CompressorType {
	return CompressorSnappy
}

type snappyReadCloser struct {
	*snappy.Reader
}

func (src *snappyReadCloser) Close() error {
	return nil
}

type errorWriteCloser struct {
	err error
}

func (ewc *errorWriteCloser) Write(p []byte) (int, error) {
	return 0, ewc.err
}

func (ewc *errorWriteCloser) Close() error {
	return nil
}

// init 在包初始化时自动注册Snappy压缩器
func init() {
	factory := &SPISnappyCompressorFactory{}
	RegisterCompressor(factory)
}
