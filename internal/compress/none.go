// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 无压缩器实现
package compress

import "io"

// NoCompressor 实现无压缩（兼容旧接口）
type NoCompressor struct{}

// NewNoCompressor 创建一个无压缩器
func NewNoCompressor() Compressor {
	return &NoCompressor{}
}

// Compress 返回原数据（无压缩）
func (n *NoCompressor) Compress(data []byte) ([]byte, error) {
	return data, nil
}

// Decompress 返回原数据（无解压）
func (n *NoCompressor) Decompress(data []byte) ([]byte, error) {
	return data, nil
}

// CompressWriter 返回原写入器
func (n *NoCompressor) CompressWriter(w io.Writer) io.WriteCloser {
	return &nopWriteCloser{w}
}

// DecompressReader 返回原读取器
func (n *NoCompressor) DecompressReader(r io.Reader) io.ReadCloser {
	return &nopReadCloser{r}
}

// NoneCompressor SPI无压缩器
// 不进行任何压缩，直接返回原始数据
type NoneCompressor struct {
	// 无压缩器不需要任何配置
}

// NoneCompressorFactory 无压缩器工厂
type NoneCompressorFactory struct{}

// Create 创建无压缩器实例
func (f *NoneCompressorFactory) Create() SPICompressor {
	return &NoneCompressor{}
}

// Type 返回压缩器类型
func (f *NoneCompressorFactory) Type() CompressorType {
	return CompressorNone
}

// Name 返回压缩器名称
func (f *NoneCompressorFactory) Name() string {
	return "none"
}

// Compress 压缩数据（无压缩直接返回原数据）
func (n *NoneCompressor) Compress(data []byte) ([]byte, error) {
	// 无压缩：直接返回原数据的副本
	if data == nil {
		return nil, nil
	}
	
	// 创建数据副本以避免修改原始数据
	result := make([]byte, len(data))
	copy(result, data)
	return result, nil
}

// Decompress 解压数据（无压缩直接返回原数据）
func (n *NoneCompressor) Decompress(data []byte) ([]byte, error) {
	// 无压缩：直接返回原数据的副本
	if data == nil {
		return nil, nil
	}
	
	// 创建数据副本以避免修改原始数据
	result := make([]byte, len(data))
	copy(result, data)
	return result, nil
}

// Name 返回压缩器名称
func (n *NoneCompressor) Name() string {
	return "none"
}

// Type 返回压缩器类型
func (n *NoneCompressor) Type() CompressorType {
	return CompressorNone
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

// init 在包初始化时自动注册无压缩器
func init() {
	factory := &NoneCompressorFactory{}
	RegisterCompressor(factory)
}