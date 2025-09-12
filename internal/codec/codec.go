// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 序列化接口定义与实现 - 支持可插拔的序列化机制
package codec

import (
	"errors"
	"fmt"
)

// SerializerType 序列化器类型
type SerializerType byte

const (
	// SerializerJSON JSON序列化器
	SerializerJSON SerializerType = iota
	// SerializerGob Gob序列化器
	SerializerGob
	// SerializerProtobuf Protobuf序列化器
	SerializerProtobuf
	// SerializerMsgpack MessagePack序列化器  
	SerializerMsgpack
)

// String 返回序列化器类型的字符串表示
func (s SerializerType) String() string {
	switch s {
	case SerializerJSON:
		return "json"
	case SerializerGob:
		return "gob"
	case SerializerProtobuf:
		return "protobuf"
	case SerializerMsgpack:
		return "msgpack"
	default:
		return "unknown"
	}
}

// ParseSerializerType 从字符串解析序列化器类型
func ParseSerializerType(s string) (SerializerType, error) {
	switch s {
	case "json":
		return SerializerJSON, nil
	case "gob":
		return SerializerGob, nil
	case "protobuf", "proto":
		return SerializerProtobuf, nil
	case "msgpack", "messagepack":
		return SerializerMsgpack, nil
	default:
		return 0, fmt.Errorf("未知的序列化器类型: %s", s)
	}
}

// Serializer 序列化器接口
// 所有序列化器都必须实现此接口
type Serializer interface {
	// Marshal 序列化对象为字节数组
	Marshal(v interface{}) ([]byte, error)
	
	// Unmarshal 反序列化字节数组为对象
	Unmarshal(data []byte, v interface{}) error
	
	// Name 返回序列化器名称
	Name() string
	
	// Type 返回序列化器类型
	Type() SerializerType
}

// SerializerFactory 序列化器工厂接口
type SerializerFactory interface {
	// Create 创建序列化器实例
	Create() Serializer
	
	// Type 返回序列化器类型
	Type() SerializerType
	
	// Name 返回序列化器名称
	Name() string
}

// 全局序列化器注册表
var (
	serializers     = make(map[SerializerType]SerializerFactory)
	serializerNames = make(map[string]SerializerType)
	defaultSerializer SerializerType = SerializerJSON
)

// RegisterSerializer 注册序列化器
// 在各个序列化器的init()函数中调用
func RegisterSerializer(factory SerializerFactory) error {
	if factory == nil {
		return errors.New("序列化器工厂不能为nil")
	}
	
	serializerType := factory.Type()
	name := factory.Name()
	
	if name == "" {
		return errors.New("序列化器名称不能为空")
	}
	
	// 检查是否已注册
	if _, exists := serializers[serializerType]; exists {
		return fmt.Errorf("序列化器类型 %v 已经注册", serializerType)
	}
	
	if _, exists := serializerNames[name]; exists {
		return fmt.Errorf("序列化器名称 %s 已经注册", name)
	}
	
	// 注册
	serializers[serializerType] = factory
	serializerNames[name] = serializerType
	
	return nil
}

// GetSerializer 根据类型获取序列化器
func GetSerializer(serializerType SerializerType) (Serializer, error) {
	factory, exists := serializers[serializerType]
	if !exists {
		return nil, fmt.Errorf("序列化器类型 %v 未注册", serializerType)
	}
	
	return factory.Create(), nil
}

// GetSerializerByName 根据名称获取序列化器
func GetSerializerByName(name string) (Serializer, error) {
	serializerType, exists := serializerNames[name]
	if !exists {
		return nil, fmt.Errorf("序列化器名称 %s 未注册", name)
	}
	
	return GetSerializer(serializerType)
}

// GetDefaultSerializer 获取默认序列化器
func GetDefaultSerializer() (Serializer, error) {
	return GetSerializer(defaultSerializer)
}

// SetDefaultSerializer 设置默认序列化器类型
func SetDefaultSerializer(serializerType SerializerType) error {
	if _, exists := serializers[serializerType]; !exists {
		return fmt.Errorf("序列化器类型 %v 未注册", serializerType)
	}
	
	defaultSerializer = serializerType
	return nil
}

// GetRegisteredSerializers 获取所有已注册的序列化器信息
func GetRegisteredSerializers() map[SerializerType]string {
	result := make(map[SerializerType]string)
	for serializerType, factory := range serializers {
		result[serializerType] = factory.Name()
	}
	return result
}

// IsRegistered 检查序列化器是否已注册
func IsRegistered(serializerType SerializerType) bool {
	_, exists := serializers[serializerType]
	return exists
}

// IsNameRegistered 检查序列化器名称是否已注册
func IsNameRegistered(name string) bool {
	_, exists := serializerNames[name]
	return exists
}

// 错误定义
var (
	// ErrUnsupportedType 不支持的类型错误
	ErrUnsupportedType = errors.New("不支持的序列化类型")
	
	// ErrInvalidData 无效数据错误
	ErrInvalidData = errors.New("无效的序列化数据")
	
	// ErrNilPointer 空指针错误
	ErrNilPointer = errors.New("反序列化目标不能为空指针")
)

// SerializationMetrics 序列化性能指标
type SerializationMetrics struct {
	SerializerName string `json:"serializer_name"`
	MarshalCount   int64  `json:"marshal_count"`
	UnmarshalCount int64  `json:"unmarshal_count"`
	MarshalTime    int64  `json:"marshal_time_ns"`   // 纳秒
	UnmarshalTime  int64  `json:"unmarshal_time_ns"` // 纳秒
	MarshalBytes   int64  `json:"marshal_bytes"`     // 序列化后的总字节数
	MarshalErrors  int64  `json:"marshal_errors"`    // 序列化错误数
	UnmarshalErrors int64  `json:"unmarshal_errors"`  // 反序列化错误数
}

// CodecConfig 编解码配置
type CodecConfig struct {
	// DefaultSerializer 默认序列化器类型
	DefaultSerializer SerializerType `json:"default_serializer"`
	
	// EnableMetrics 是否启用性能指标收集
	EnableMetrics bool `json:"enable_metrics"`
	
	// MetricsInterval 指标收集间隔
	MetricsInterval int64 `json:"metrics_interval"`
	
	// MaxMessageSize 最大消息大小限制（字节）
	MaxMessageSize int64 `json:"max_message_size"`
}

// DefaultCodecConfig 返回默认编解码配置
func DefaultCodecConfig() *CodecConfig {
	return &CodecConfig{
		DefaultSerializer: SerializerJSON,
		EnableMetrics:     true,
		MetricsInterval:   60, // 60秒
		MaxMessageSize:    64 * 1024 * 1024, // 64MB
	}
}