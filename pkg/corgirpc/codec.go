// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 编解码器和压缩功能的公共API包装器

package corgirpc

import (
	"github.com/ZYOOO/CorgiRPC/internal/codec"
	"github.com/ZYOOO/CorgiRPC/internal/compress"
)

// Serializer 序列化器接口 - 公共API
type Serializer = codec.Serializer

// SerializerFactory 序列化器工厂接口 - 公共API
type SerializerFactory = codec.SerializerFactory

// InternalSerializerType 内部序列化器类型 - 公共API
type InternalSerializerType = codec.SerializerType

// SPICompressor 压缩器接口 - 公共API  
type SPICompressor = compress.SPICompressor

// CompressorType 压缩类型 - 公共API
type CompressorType = compress.CompressorType

// 内部序列化器类型常量
const (
	InternalSerializerJSON     = codec.SerializerJSON
	InternalSerializerGob      = codec.SerializerGob
	InternalSerializerProtobuf = codec.SerializerProtobuf
	InternalSerializerMsgpack  = codec.SerializerMsgpack
)

// 压缩类型常量
const (
	CompressorTypeNone   = compress.CompressorNone
	CompressorTypeGzip   = compress.CompressorGzip
	CompressorTypeSnappy = compress.CompressorSnappy
)

// GetSerializer 获取序列化器 - 公共API
func GetSerializer(serializerType InternalSerializerType) (Serializer, error) {
	return codec.GetSerializer(serializerType)
}

// GetSerializerByName 根据名称获取序列化器 - 公共API
func GetSerializerByName(name string) (Serializer, error) {
	return codec.GetSerializerByName(name)
}

// GetDefaultSerializer 获取默认序列化器 - 公共API
func GetDefaultSerializer() (Serializer, error) {
	return codec.GetDefaultSerializer()
}

// GetCompressor 获取压缩器 - 公共API
func GetCompressor(compressType CompressorType) (SPICompressor, error) {
	return compress.GetCompressor(compressType)
}

// RegisterSerializer 注册序列化器 - 公共API
func RegisterSerializer(factory SerializerFactory) error {
	return codec.RegisterSerializer(factory)
}