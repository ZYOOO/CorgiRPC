// Copyright 2024 CorgiRPC Authors. All rights reserved.
// CorgiRPC配置选项
// 提供可插拔的序列化器和压缩器配置接口
package corgirpc

import (
	"crypto/tls"
	"fmt"
	"time"
	
	"github.com/ZYOOO/CorgiRPC/internal/transport"
)

// SerializerType 序列化器类型
type SerializerType string

const (
	// SerializerJSON JSON序列化器
	SerializerJSON SerializerType = "json"
	// SerializerGob Gob序列化器
	SerializerGob SerializerType = "gob"
	// SerializerProtobuf Protobuf序列化器
	SerializerProtobuf SerializerType = "protobuf"
	// SerializerMsgpack MessagePack序列化器
	SerializerMsgpack SerializerType = "msgpack"
)

// CompressionAlgorithm 压缩算法类型
type CompressionAlgorithm string

const (
	// CompressionNone 无压缩
	CompressionNone CompressionAlgorithm = "none"
	// CompressionGzip Gzip压缩
	CompressionGzip CompressionAlgorithm = "gzip"
	// CompressionSnappy Snappy压缩
	CompressionSnappy CompressionAlgorithm = "snappy"
)

// Options CorgiRPC配置选项
type Options struct {
	// 网络配置
	Network string `json:"network"`             // 网络类型，如tcp、unix等
	Address string `json:"address"`             // 监听地址
	
	// 序列化配置
	Serializer SerializerType `json:"serializer"`   // 序列化器类型
	
	// 压缩配置
	Compressor             CompressionAlgorithm `json:"compressor"`               // 压缩器类型
	CompressionThreshold   int            `json:"compression_threshold"`    // 压缩阈值，小于此大小不压缩
	EnableCompression      bool           `json:"enable_compression"`       // 是否启用压缩
	
	// 连接配置
	MaxConnections         int           `json:"max_connections"`          // 最大连接数
	ConnectionTimeout      time.Duration `json:"connection_timeout"`       // 连接超时
	ReadTimeout            time.Duration `json:"read_timeout"`             // 读超时
	WriteTimeout           time.Duration `json:"write_timeout"`            // 写超时
	IdleTimeout            time.Duration `json:"idle_timeout"`             // 空闲超时
	
	// 消息配置
	MaxMessageSize         int64         `json:"max_message_size"`         // 最大消息大小
	
	// 性能配置
	EnableMetrics          bool          `json:"enable_metrics"`           // 是否启用指标收集
	MetricsInterval        time.Duration `json:"metrics_interval"`         // 指标收集间隔
	
	// 安全配置
	EnableTLS              bool                   `json:"enable_tls"`               // 是否启用TLS
	TLSCertFile            string                 `json:"tls_cert_file"`            // TLS证书文件
	TLSKeyFile             string                 `json:"tls_key_file"`             // TLS私钥文件
	TLSConfig              *transport.TLSConfig   `json:"tls_config,omitempty"`     // 完整TLS配置
	
	// 负载均衡配置
	LoadBalancer           string        `json:"load_balancer"`            // 负载均衡策略
	
	// 服务注册发现配置
	Registry               string        `json:"registry"`                 // 注册中心类型
	RegistryAddr           string        `json:"registry_addr"`            // 注册中心地址
	ServiceName            string        `json:"service_name"`             // 服务名称
	
	// 其他配置
	Debug                  bool          `json:"debug"`                    // 是否启用调试模式
	LogLevel               string        `json:"log_level"`                // 日志级别
}

// DefaultOptions 返回默认配置
func DefaultOptions() *Options {
	return &Options{
		Network:                "tcp",
		Address:                ":8080",
		Serializer:             SerializerJSON,
		Compressor:             CompressionNone,
		CompressionThreshold:   1024,  // 1KB
		EnableCompression:      true,
		MaxConnections:         1000,
		ConnectionTimeout:      30 * time.Second,
		ReadTimeout:            30 * time.Second,
		WriteTimeout:           30 * time.Second,
		IdleTimeout:            300 * time.Second, // 5分钟
		MaxMessageSize:         64 * 1024 * 1024, // 64MB
		EnableMetrics:          true,
		MetricsInterval:        60 * time.Second,
		EnableTLS:              false,
		LoadBalancer:           "round_robin",
		Debug:                  false,
		LogLevel:               "info",
	}
}

// Option 配置选项函数类型
type Option func(*Options)

// WithNetwork 设置网络类型
func WithNetwork(network string) Option {
	return func(o *Options) {
		o.Network = network
	}
}

// WithAddress 设置监听地址
func WithAddress(address string) Option {
	return func(o *Options) {
		o.Address = address
	}
}

// WithSerializer 设置序列化器
func WithSerializer(serializer SerializerType) Option {
	return func(o *Options) {
		o.Serializer = serializer
	}
}

// WithCompressor 设置压缩器
func WithCompressor(compressor CompressionAlgorithm) Option {
	return func(o *Options) {
		o.Compressor = compressor
	}
}

// WithCompression 设置压缩配置
func WithCompression(enabled bool, threshold int) Option {
	return func(o *Options) {
		o.EnableCompression = enabled
		o.CompressionThreshold = threshold
	}
}

// WithConnectionLimits 设置连接限制
func WithConnectionLimits(maxConnections int, timeout time.Duration) Option {
	return func(o *Options) {
		o.MaxConnections = maxConnections
		o.ConnectionTimeout = timeout
	}
}

// WithTimeouts 设置超时配置
func WithTimeouts(read, write, idle time.Duration) Option {
	return func(o *Options) {
		o.ReadTimeout = read
		o.WriteTimeout = write
		o.IdleTimeout = idle
	}
}

// WithMaxMessageSize 设置最大消息大小
func WithMaxMessageSize(size int64) Option {
	return func(o *Options) {
		o.MaxMessageSize = size
	}
}

// WithMetrics 设置指标配置
func WithMetrics(enabled bool, interval time.Duration) Option {
	return func(o *Options) {
		o.EnableMetrics = enabled
		o.MetricsInterval = interval
	}
}

// WithTLS 设置基本TLS配置
func WithTLS(certFile, keyFile string) Option {
	return func(o *Options) {
		o.EnableTLS = true
		o.TLSCertFile = certFile
		o.TLSKeyFile = keyFile
	}
}


// WithTLSMode 设置TLS模式
func WithTLSMode(mode transport.TLSMode) Option {
	return func(o *Options) {
		o.EnableTLS = true
		if o.TLSConfig == nil {
			o.TLSConfig = transport.DefaultTLSConfig()
		}
		o.TLSConfig.Mode = mode
	}
}

// WithMutualTLS 设置双向TLS认证
func WithMutualTLS(certFile, keyFile, caFile string) Option {
	return func(o *Options) {
		o.EnableTLS = true
		o.TLSConfig = &transport.TLSConfig{
			Mode:       transport.TLSModeMutual,
			CertFile:   certFile,
			KeyFile:    keyFile,
			CAFile:     caFile,
			MinVersion: tls.VersionTLS12,
			MaxVersion: tls.VersionTLS13,
			ClientAuth: tls.RequireAndVerifyClientCert,
		}
	}
}

// WithTLSInsecure 设置不安全TLS（跳过证书验证，仅用于测试）
func WithTLSInsecure() Option {
	return func(o *Options) {
		o.EnableTLS = true
		if o.TLSConfig == nil {
			o.TLSConfig = transport.DefaultTLSConfig()
		}
		o.TLSConfig.InsecureSkipVerify = true
	}
}

// WithLoadBalancer 设置负载均衡策略
func WithLoadBalancer(strategy string) Option {
	return func(o *Options) {
		o.LoadBalancer = strategy
	}
}

// WithRegistry 设置服务注册发现
func WithRegistry(registry, addr, serviceName string) Option {
	return func(o *Options) {
		o.Registry = registry
		o.RegistryAddr = addr
		o.ServiceName = serviceName
	}
}

// WithDebug 设置调试模式
func WithDebug(debug bool) Option {
	return func(o *Options) {
		o.Debug = debug
	}
}

// WithLogLevel 设置日志级别
func WithLogLevel(level string) Option {
	return func(o *Options) {
		o.LogLevel = level
	}
}

// Apply 应用配置选项
func (o *Options) Apply(options ...Option) {
	for _, option := range options {
		option(o)
	}
}

// Validate 验证配置
func (o *Options) Validate() error {
	if o.Network == "" {
		return fmt.Errorf("network不能为空")
	}
	
	if o.Address == "" {
		return fmt.Errorf("address不能为空")
	}
	
	if o.MaxConnections <= 0 {
		return fmt.Errorf("max_connections必须大于0")
	}
	
	if o.ConnectionTimeout <= 0 {
		return fmt.Errorf("connection_timeout必须大于0")
	}
	
	if o.ReadTimeout <= 0 {
		return fmt.Errorf("read_timeout必须大于0")
	}
	
	if o.WriteTimeout <= 0 {
		return fmt.Errorf("write_timeout必须大于0")
	}
	
	if o.MaxMessageSize <= 0 {
		return fmt.Errorf("max_message_size必须大于0")
	}
	
	if o.CompressionThreshold < 0 {
		return fmt.Errorf("compression_threshold不能为负数")
	}
	
	if o.EnableTLS {
		if o.TLSCertFile == "" {
			return fmt.Errorf("启用TLS时cert_file不能为空")
		}
		if o.TLSKeyFile == "" {
			return fmt.Errorf("启用TLS时key_file不能为空")
		}
	}
	
	return nil
}

// String 返回配置的字符串表示
func (o *Options) String() string {
	return fmt.Sprintf("Options{Network:%s, Address:%s, Serializer:%s, Compressor:%s, MaxConnections:%d}",
		o.Network, o.Address, o.Serializer, o.Compressor, o.MaxConnections)
}

// ServerOptions 服务端专用配置
type ServerOptions struct {
	*Options
	
	// 服务端特有配置
	WorkerPool      int           `json:"worker_pool"`       // 工作池大小
	RequestTimeout  time.Duration `json:"request_timeout"`   // 请求处理超时
}

// DefaultServerOptions 返回默认服务端配置
func DefaultServerOptions() *ServerOptions {
	return &ServerOptions{
		Options:        DefaultOptions(),
		WorkerPool:     100,
		RequestTimeout: 30 * time.Second,
	}
}

// WithWorkerPool 设置工作池大小
func WithWorkerPool(size int) func(*ServerOptions) {
	return func(o *ServerOptions) {
		o.WorkerPool = size
	}
}

// WithRequestTimeout 设置请求超时
func WithRequestTimeout(timeout time.Duration) func(*ServerOptions) {
	return func(o *ServerOptions) {
		o.RequestTimeout = timeout
	}
}

// ClientOptions 客户端专用配置
type ClientOptions struct {
	*Options
	
	// 客户端特有配置
	RetryCount      int           `json:"retry_count"`       // 重试次数
	RetryInterval   time.Duration `json:"retry_interval"`    // 重试间隔
	PoolSize        int           `json:"pool_size"`         // 连接池大小
	EnableRetry     bool          `json:"enable_retry"`      // 是否启用重试
	ForceRetry      bool          `json:"force_retry"`       // 强制重试
	RetryToken      string        `json:"retry_token"`       // 重试令牌
	ConnectTimeout  time.Duration `json:"connect_timeout"`   // 连接超时
}

// DefaultClientOptions 返回默认客户端配置
func DefaultClientOptions() *ClientOptions {
	return &ClientOptions{
		Options:        DefaultOptions(),
		RetryCount:     3,
		RetryInterval:  1 * time.Second,
		PoolSize:       10,
		EnableRetry:    true,
		ForceRetry:     false,
		RetryToken:     "",
		ConnectTimeout: 30 * time.Second,
	}
}

// WithRetry 设置重试配置
func WithRetry(count int, interval time.Duration) func(*ClientOptions) {
	return func(o *ClientOptions) {
		o.RetryCount = count
		o.RetryInterval = interval
	}
}

// WithPoolSize 设置连接池大小
func WithPoolSize(size int) func(*ClientOptions) {
	return func(o *ClientOptions) {
		o.PoolSize = size
	}
}

// FrameFlag 帧标志位
type FrameFlag byte

const (
	// FlagNone 无标志
	FlagNone FrameFlag = 0x00
	// FlagCompressed 压缩标志
	FlagCompressed FrameFlag = 0x01
	// FlagEncrypted 加密标志
	FlagEncrypted FrameFlag = 0x02
	// FlagHeartbeat 心跳标志
	FlagHeartbeat FrameFlag = 0x04
	// FlagResponse 响应标志
	FlagResponse FrameFlag = 0x08
)

// HasFlag 检查是否包含指定标志
func (f FrameFlag) HasFlag(flag FrameFlag) bool {
	return f&flag != 0
}

// SetFlag 设置标志
func (f FrameFlag) SetFlag(flag FrameFlag) FrameFlag {
	return f | flag
}

// ClearFlag 清除标志
func (f FrameFlag) ClearFlag(flag FrameFlag) FrameFlag {
	return f &^ flag
}

// CapabilityInfo 能力信息
type CapabilityInfo struct {
	// 支持的序列化器
	Serializers []SerializerType `json:"serializers"`
	
	// 支持的压缩器
	Compressors []CompressionAlgorithm `json:"compressors"`
	
	// 最大消息大小
	MaxMessageSize int64 `json:"max_message_size"`
	
	// 协议版本
	ProtocolVersion string `json:"protocol_version"`
	
	// 其他能力特性
	Features []string `json:"features"`
}

// DefaultCapabilityInfo 返回默认能力信息
func DefaultCapabilityInfo() *CapabilityInfo {
	return &CapabilityInfo{
		Serializers: []SerializerType{
			SerializerJSON,
			SerializerGob,
			SerializerProtobuf,
			SerializerMsgpack,
		},
		Compressors: []CompressionAlgorithm{
			CompressionNone,
			CompressionGzip,
			CompressionSnappy,
		},
		MaxMessageSize:  64 * 1024 * 1024, // 64MB
		ProtocolVersion: "1.0",
		Features:        []string{"heartbeat", "metrics", "load_balancing"},
	}
}

// IsSerializerSupported 检查是否支持指定序列化器
func (c *CapabilityInfo) IsSerializerSupported(serializer SerializerType) bool {
	for _, s := range c.Serializers {
		if s == serializer {
			return true
		}
	}
	return false
}

// IsCompressorSupported 检查是否支持指定压缩器
func (c *CapabilityInfo) IsCompressorSupported(compressor CompressionAlgorithm) bool {
	for _, comp := range c.Compressors {
		if comp == compressor {
			return true
		}
	}
	return false
}

// IsFeatureSupported 检查是否支持指定特性
func (c *CapabilityInfo) IsFeatureSupported(feature string) bool {
	for _, f := range c.Features {
		if f == feature {
			return true
		}
	}
	return false
}