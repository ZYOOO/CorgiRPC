// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Protocol Buffers序列化器实现
package codec

import (
	"errors"
	"reflect"
	
	"google.golang.org/protobuf/proto"
)

// ProtobufSerializer Protocol Buffers序列化器
// Protobuf是Google开发的语言无关的序列化协议，性能优秀且跨语言支持好
type ProtobufSerializer struct {
	// Protobuf序列化器配置选项
	// 可以添加压缩选项、扩展支持等
}

// ProtobufSerializerFactory Protobuf序列化器工厂
type ProtobufSerializerFactory struct{}

// Create 创建Protobuf序列化器实例
func (f *ProtobufSerializerFactory) Create() Serializer {
	return &ProtobufSerializer{}
}

// Type 返回序列化器类型
func (f *ProtobufSerializerFactory) Type() SerializerType {
	return SerializerProtobuf
}

// Name 返回序列化器名称
func (f *ProtobufSerializerFactory) Name() string {
	return "protobuf"
}

// Marshal 序列化对象为Protobuf字节数组
func (p *ProtobufSerializer) Marshal(v interface{}) ([]byte, error) {
	if v == nil {
		return nil, ErrNilPointer
	}
	
	// 检查是否为空指针
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil, ErrNilPointer
	}
	
	// 检查是否实现了proto.Message接口
	msg, ok := v.(proto.Message)
	if !ok {
		return nil, errors.New("对象必须实现proto.Message接口")
	}
	
	data, err := proto.Marshal(msg)
	if err != nil {
		return nil, err
	}
	
	return data, nil
}

// Unmarshal 反序列化Protobuf字节数组为对象
func (p *ProtobufSerializer) Unmarshal(data []byte, v interface{}) error {
	if len(data) == 0 {
		return ErrInvalidData
	}
	
	if v == nil {
		return ErrNilPointer
	}
	
	// 检查目标是否为可设置的指针
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return ErrNilPointer
	}
	
	// 检查是否实现了proto.Message接口
	msg, ok := v.(proto.Message)
	if !ok {
		return errors.New("目标对象必须实现proto.Message接口")
	}
	
	err := proto.Unmarshal(data, msg)
	if err != nil {
		return err
	}
	
	return nil
}

// Name 返回序列化器名称
func (p *ProtobufSerializer) Name() string {
	return "protobuf"
}

// Type 返回序列化器类型
func (p *ProtobufSerializer) Type() SerializerType {
	return SerializerProtobuf
}

// init 在包初始化时自动注册Protobuf序列化器
func init() {
	factory := &ProtobufSerializerFactory{}
	RegisterSerializer(factory)
}