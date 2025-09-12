// Copyright 2024 CorgiRPC Authors. All rights reserved.
// MessagePack序列化器实现
package codec

import (
	"reflect"
	
	"github.com/vmihailenco/msgpack/v5"
)

// MsgpackSerializer MessagePack序列化器
// MessagePack是一种高效的二进制序列化格式，比JSON更紧凑，比Protobuf更简单
type MsgpackSerializer struct {
	// MessagePack序列化器配置选项
	// 可以添加压缩、时间格式等配置
}

// MsgpackSerializerFactory MessagePack序列化器工厂
type MsgpackSerializerFactory struct{}

// Create 创建MessagePack序列化器实例
func (f *MsgpackSerializerFactory) Create() Serializer {
	return &MsgpackSerializer{}
}

// Type 返回序列化器类型
func (f *MsgpackSerializerFactory) Type() SerializerType {
	return SerializerMsgpack
}

// Name 返回序列化器名称
func (f *MsgpackSerializerFactory) Name() string {
	return "msgpack"
}

// Marshal 序列化对象为MessagePack字节数组
func (m *MsgpackSerializer) Marshal(v interface{}) ([]byte, error) {
	if v == nil {
		return nil, ErrNilPointer
	}
	
	// 检查是否为空指针
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil, ErrNilPointer
	}
	
	data, err := msgpack.Marshal(v)
	if err != nil {
		return nil, err
	}
	
	return data, nil
}

// Unmarshal 反序列化MessagePack字节数组为对象
func (m *MsgpackSerializer) Unmarshal(data []byte, v interface{}) error {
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
	
	err := msgpack.Unmarshal(data, v)
	if err != nil {
		return err
	}
	
	return nil
}

// Name 返回序列化器名称
func (m *MsgpackSerializer) Name() string {
	return "msgpack"
}

// Type 返回序列化器类型
func (m *MsgpackSerializer) Type() SerializerType {
	return SerializerMsgpack
}

// init 在包初始化时自动注册MessagePack序列化器
func init() {
	factory := &MsgpackSerializerFactory{}
	RegisterSerializer(factory)
}