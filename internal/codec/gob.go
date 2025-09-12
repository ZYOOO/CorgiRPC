// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Gob序列化器实现
package codec

import (
	"bytes"
	"encoding/gob"
	"reflect"
)

// GobSerializer Gob序列化器
// Gob是Go语言特有的序列化格式，性能较好但只能在Go程序间使用
type GobSerializer struct {
	// Gob序列化器通常不需要额外配置
}

// GobSerializerFactory Gob序列化器工厂
type GobSerializerFactory struct{}

// Create 创建Gob序列化器实例
func (f *GobSerializerFactory) Create() Serializer {
	return &GobSerializer{}
}

// Type 返回序列化器类型
func (f *GobSerializerFactory) Type() SerializerType {
	return SerializerGob
}

// Name 返回序列化器名称
func (f *GobSerializerFactory) Name() string {
	return "gob"
}

// Marshal 序列化对象为Gob字节数组
func (g *GobSerializer) Marshal(v interface{}) ([]byte, error) {
	if v == nil {
		return nil, ErrNilPointer
	}
	
	// 检查是否为空指针
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil, ErrNilPointer
	}
	
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	
	err := enc.Encode(v)
	if err != nil {
		return nil, err
	}
	
	return buf.Bytes(), nil
}

// Unmarshal 反序列化Gob字节数组为对象
func (g *GobSerializer) Unmarshal(data []byte, v interface{}) error {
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
	
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)
	
	err := dec.Decode(v)
	if err != nil {
		return err
	}
	
	return nil
}

// Name 返回序列化器名称
func (g *GobSerializer) Name() string {
	return "gob"
}

// Type 返回序列化器类型
func (g *GobSerializer) Type() SerializerType {
	return SerializerGob
}

// init 在包初始化时自动注册Gob序列化器
func init() {
	factory := &GobSerializerFactory{}
	RegisterSerializer(factory)
}