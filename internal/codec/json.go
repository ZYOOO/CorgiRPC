// Copyright 2024 CorgiRPC Authors. All rights reserved.
// JSON序列化器实现
package codec

import (
	"encoding/json"
	"reflect"
)

// JSONSerializer JSON序列化器
type JSONSerializer struct {
	// 可以添加配置选项，如缩进、HTML转义等
}

// JSONSerializerFactory JSON序列化器工厂
type JSONSerializerFactory struct{}

// Create 创建JSON序列化器实例
func (f *JSONSerializerFactory) Create() Serializer {
	return &JSONSerializer{}
}

// Type 返回序列化器类型
func (f *JSONSerializerFactory) Type() SerializerType {
	return SerializerJSON
}

// Name 返回序列化器名称
func (f *JSONSerializerFactory) Name() string {
	return "json"
}

// Marshal 序列化对象为JSON字节数组
func (j *JSONSerializer) Marshal(v interface{}) ([]byte, error) {
	if v == nil {
		return nil, ErrNilPointer
	}
	
	// 检查是否为空指针
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil, ErrNilPointer
	}
	
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	
	return data, nil
}

// Unmarshal 反序列化JSON字节数组为对象
func (j *JSONSerializer) Unmarshal(data []byte, v interface{}) error {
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
	
	err := json.Unmarshal(data, v)
	if err != nil {
		return err
	}
	
	return nil
}

// Name 返回序列化器名称
func (j *JSONSerializer) Name() string {
	return "json"
}

// Type 返回序列化器类型
func (j *JSONSerializer) Type() SerializerType {
	return SerializerJSON
}

// init 在包初始化时自动注册JSON序列化器
func init() {
	factory := &JSONSerializerFactory{}
	RegisterSerializer(factory)
}