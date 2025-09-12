// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 压缩接口定义与实现 - 支持可插拔的压缩机制
package compress

import (
	"errors"
	"fmt"
	"io"
)

// CompressorType 压缩器类型
type CompressorType byte

const (
	// CompressorNone 无压缩
	CompressorNone CompressorType = iota
	// CompressorGzip Gzip压缩
	CompressorGzip
	// CompressorSnappy Snappy压缩
	CompressorSnappy
	// CompressorLZ4 LZ4压缩
	CompressorLZ4
)

// String 返回压缩器类型的字符串表示
func (c CompressorType) String() string {
	switch c {
	case CompressorNone:
		return "none"
	case CompressorGzip:
		return "gzip"
	case CompressorSnappy:
		return "snappy"
	case CompressorLZ4:
		return "lz4"
	default:
		return "unknown"
	}
}

// ParseCompressorType 从字符串解析压缩器类型
func ParseCompressorType(s string) (CompressorType, error) {
	switch s {
	case "none":
		return CompressorNone, nil
	case "gzip":
		return CompressorGzip, nil
	case "snappy":
		return CompressorSnappy, nil
	case "lz4":
		return CompressorLZ4, nil
	default:
		return 0, fmt.Errorf("未知的压缩器类型: %s", s)
	}
}

// Compressor 压缩器接口（保持与现有代码兼容）
// 所有压缩器都必须实现此接口
type Compressor interface {
	// Compress 压缩数据
	Compress(data []byte) ([]byte, error)
	
	// Decompress 解压数据
	Decompress(data []byte) ([]byte, error)
	
	// CompressWriter 创建压缩写入器
	CompressWriter(w io.Writer) io.WriteCloser
	
	// DecompressReader 创建解压读取器
	DecompressReader(r io.Reader) io.ReadCloser
}

// SPICompressor SPI压缩器接口（新的可插拔接口）
type SPICompressor interface {
	// Compress 压缩数据
	Compress(data []byte) ([]byte, error)
	
	// Decompress 解压数据
	Decompress(data []byte) ([]byte, error)
	
	// Name 返回压缩器名称
	Name() string
	
	// Type 返回压缩器类型
	Type() CompressorType
}

// CompressorFactory 压缩器工厂接口
type CompressorFactory interface {
	// Create 创建压缩器实例
	Create() SPICompressor
	
	// Type 返回压缩器类型
	Type() CompressorType
	
	// Name 返回压缩器名称
	Name() string
}

// 全局压缩器注册表
var (
	compressors     = make(map[CompressorType]CompressorFactory)
	compressorNames = make(map[string]CompressorType)
	defaultCompressor CompressorType = CompressorNone
)

// RegisterCompressor 注册压缩器
// 在各个压缩器的init()函数中调用
func RegisterCompressor(factory CompressorFactory) error {
	if factory == nil {
		return errors.New("压缩器工厂不能为nil")
	}
	
	compressorType := factory.Type()
	name := factory.Name()
	
	if name == "" {
		return errors.New("压缩器名称不能为空")
	}
	
	// 检查是否已注册
	if _, exists := compressors[compressorType]; exists {
		return fmt.Errorf("压缩器类型 %v 已经注册", compressorType)
	}
	
	if _, exists := compressorNames[name]; exists {
		return fmt.Errorf("压缩器名称 %s 已经注册", name)
	}
	
	// 注册
	compressors[compressorType] = factory
	compressorNames[name] = compressorType
	
	return nil
}

// GetCompressor 根据类型获取压缩器
func GetCompressor(compressorType CompressorType) (SPICompressor, error) {
	factory, exists := compressors[compressorType]
	if !exists {
		return nil, fmt.Errorf("压缩器类型 %v 未注册", compressorType)
	}
	
	return factory.Create(), nil
}

// GetCompressorByName 根据名称获取压缩器
func GetCompressorByName(name string) (SPICompressor, error) {
	compressorType, exists := compressorNames[name]
	if !exists {
		return nil, fmt.Errorf("压缩器名称 %s 未注册", name)
	}
	
	return GetCompressor(compressorType)
}

// GetDefaultCompressor 获取默认压缩器
func GetDefaultCompressor() (SPICompressor, error) {
	return GetCompressor(defaultCompressor)
}

// SetDefaultCompressor 设置默认压缩器类型
func SetDefaultCompressor(compressorType CompressorType) error {
	if _, exists := compressors[compressorType]; !exists {
		return fmt.Errorf("压缩器类型 %v 未注册", compressorType)
	}
	
	defaultCompressor = compressorType
	return nil
}

// GetRegisteredCompressors 获取所有已注册的压缩器信息
func GetRegisteredCompressors() map[CompressorType]string {
	result := make(map[CompressorType]string)
	for compressorType, factory := range compressors {
		result[compressorType] = factory.Name()
	}
	return result
}

// IsRegistered 检查压缩器是否已注册
func IsRegistered(compressorType CompressorType) bool {
	_, exists := compressors[compressorType]
	return exists
}

// IsNameRegistered 检查压缩器名称是否已注册
func IsNameRegistered(name string) bool {
	_, exists := compressorNames[name]
	return exists
}

// 压缩配置
const (
	// SmallPacketThreshold 小报文阈值，小于此大小不进行压缩
	SmallPacketThreshold = 1024 // 1KB
)

// ShouldCompress 判断是否应该压缩数据
func ShouldCompress(dataSize int, compressorType CompressorType) bool {
	// 无压缩类型直接返回false
	if compressorType == CompressorNone {
		return false
	}
	
	// 小报文不压缩
	if dataSize < SmallPacketThreshold {
		return false
	}
	
	return true
}

// CompressIfNeeded 根据需要压缩数据
func CompressIfNeeded(data []byte, compressorType CompressorType) ([]byte, bool, error) {
	if !ShouldCompress(len(data), compressorType) {
		return data, false, nil
	}
	
	compressor, err := GetCompressor(compressorType)
	if err != nil {
		return nil, false, err
	}
	
	compressed, err := compressor.Compress(data)
	if err != nil {
		return nil, false, err
	}
	
	// 如果压缩后反而变大，则不使用压缩
	if len(compressed) >= len(data) {
		return data, false, nil
	}
	
	return compressed, true, nil
}

// DecompressIfNeeded 根据需要解压数据
func DecompressIfNeeded(data []byte, compressed bool, compressorType CompressorType) ([]byte, error) {
	if !compressed {
		return data, nil
	}
	
	compressor, err := GetCompressor(compressorType)
	if err != nil {
		return nil, err
	}
	
	return compressor.Decompress(data)
}

// 错误定义
var (
	// ErrUnsupportedCompressor 不支持的压缩器错误
	ErrUnsupportedCompressor = errors.New("不支持的压缩器类型")
	
	// ErrInvalidCompressedData 无效的压缩数据错误
	ErrInvalidCompressedData = errors.New("无效的压缩数据")
	
	// ErrCompressFailed 压缩失败错误
	ErrCompressFailed = errors.New("数据压缩失败")
	
	// ErrDecompressFailed 解压失败错误
	ErrDecompressFailed = errors.New("数据解压失败")
)

// CompressionMetrics 压缩性能指标
type CompressionMetrics struct {
	CompressorName    string  `json:"compressor_name"`
	CompressCount     int64   `json:"compress_count"`
	DecompressCount   int64   `json:"decompress_count"`
	CompressTime      int64   `json:"compress_time_ns"`       // 纳秒
	DecompressTime    int64   `json:"decompress_time_ns"`     // 纳秒
	OriginalBytes     int64   `json:"original_bytes"`         // 原始字节数
	CompressedBytes   int64   `json:"compressed_bytes"`       // 压缩后字节数
	CompressionRatio  float64 `json:"compression_ratio"`      // 压缩比
	CompressErrors    int64   `json:"compress_errors"`        // 压缩错误数
	DecompressErrors  int64   `json:"decompress_errors"`      // 解压错误数
}

// CompressionConfig 压缩配置
type CompressionConfig struct {
	// DefaultCompressor 默认压缩器类型
	DefaultCompressor CompressorType `json:"default_compressor"`
	
	// EnableCompression 是否启用压缩
	EnableCompression bool `json:"enable_compression"`
	
	// SmallPacketThreshold 小报文阈值
	SmallPacketThreshold int `json:"small_packet_threshold"`
	
	// EnableMetrics 是否启用性能指标收集
	EnableMetrics bool `json:"enable_metrics"`
	
	// MetricsInterval 指标收集间隔
	MetricsInterval int64 `json:"metrics_interval"`
}

// DefaultCompressionConfig 返回默认压缩配置
func DefaultCompressionConfig() *CompressionConfig {
	return &CompressionConfig{
		DefaultCompressor:    CompressorNone,
		EnableCompression:    true,
		SmallPacketThreshold: SmallPacketThreshold,
		EnableMetrics:        true,
		MetricsInterval:      60, // 60秒
	}
}