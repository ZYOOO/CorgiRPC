// Copyright 2024 CorgiRPC Authors. All rights reserved.
// SPI（Service Provider Interface）全局注册表
// 维护序列化器和压缩器的全局注册表，支持动态加载和配置
package spi

import (
	"errors"
	"fmt"
	"sync"
	
	"github.com/ZYOOO/CorgiRPC/internal/codec"
	"github.com/ZYOOO/CorgiRPC/internal/compress"
)

// Implementation SPI实现接口
type Implementation interface {
	// Name 返回实现名称
	Name() string
	
	// Type 返回实现类型
	Type() string
}

// Registry SPI全局注册表
type Registry struct {
	// 序列化器注册表
	serializers map[string]codec.SerializerFactory
	
	// 压缩器注册表
	compressors map[string]compress.CompressorFactory
	
	// 读写锁保护并发访问
	mu sync.RWMutex
}

// 全局注册表实例
var globalRegistry = &Registry{
	serializers: make(map[string]codec.SerializerFactory),
	compressors: make(map[string]compress.CompressorFactory),
}

// GetGlobalRegistry 获取全局注册表实例
func GetGlobalRegistry() *Registry {
	return globalRegistry
}

// RegisterSerializer 注册序列化器工厂
func (r *Registry) RegisterSerializer(name string, factory codec.SerializerFactory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if name == "" {
		return errors.New("序列化器名称不能为空")
	}
	
	if factory == nil {
		return errors.New("序列化器工厂不能为nil")
	}
	
	// 检查是否已注册
	if _, exists := r.serializers[name]; exists {
		return fmt.Errorf("序列化器 %s 已经注册", name)
	}
	
	r.serializers[name] = factory
	return nil
}

// RegisterCompressor 注册压缩器工厂
func (r *Registry) RegisterCompressor(name string, factory compress.CompressorFactory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if name == "" {
		return errors.New("压缩器名称不能为空")
	}
	
	if factory == nil {
		return errors.New("压缩器工厂不能为nil")
	}
	
	// 检查是否已注册
	if _, exists := r.compressors[name]; exists {
		return fmt.Errorf("压缩器 %s 已经注册", name)
	}
	
	r.compressors[name] = factory
	return nil
}

// GetSerializer 根据名称获取序列化器
func (r *Registry) GetSerializer(name string) (codec.Serializer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	factory, exists := r.serializers[name]
	if !exists {
		return nil, fmt.Errorf("序列化器 %s 未注册", name)
	}
	
	return factory.Create(), nil
}

// GetCompressor 根据名称获取压缩器
func (r *Registry) GetCompressor(name string) (compress.SPICompressor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	factory, exists := r.compressors[name]
	if !exists {
		return nil, fmt.Errorf("压缩器 %s 未注册", name)
	}
	
	return factory.Create(), nil
}

// GetSerializerFactory 根据名称获取序列化器工厂
func (r *Registry) GetSerializerFactory(name string) (codec.SerializerFactory, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	factory, exists := r.serializers[name]
	if !exists {
		return nil, fmt.Errorf("序列化器工厂 %s 未注册", name)
	}
	
	return factory, nil
}

// GetCompressorFactory 根据名称获取压缩器工厂
func (r *Registry) GetCompressorFactory(name string) (compress.CompressorFactory, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	factory, exists := r.compressors[name]
	if !exists {
		return nil, fmt.Errorf("压缩器工厂 %s 未注册", name)
	}
	
	return factory, nil
}

// ListSerializers 列出所有已注册的序列化器
func (r *Registry) ListSerializers() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	names := make([]string, 0, len(r.serializers))
	for name := range r.serializers {
		names = append(names, name)
	}
	
	return names
}

// ListCompressors 列出所有已注册的压缩器
func (r *Registry) ListCompressors() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	names := make([]string, 0, len(r.compressors))
	for name := range r.compressors {
		names = append(names, name)
	}
	
	return names
}

// IsSerializerRegistered 检查序列化器是否已注册
func (r *Registry) IsSerializerRegistered(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	_, exists := r.serializers[name]
	return exists
}

// IsCompressorRegistered 检查压缩器是否已注册
func (r *Registry) IsCompressorRegistered(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	_, exists := r.compressors[name]
	return exists
}

// UnregisterSerializer 取消注册序列化器
func (r *Registry) UnregisterSerializer(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.serializers[name]; !exists {
		return fmt.Errorf("序列化器 %s 未注册", name)
	}
	
	delete(r.serializers, name)
	return nil
}

// UnregisterCompressor 取消注册压缩器
func (r *Registry) UnregisterCompressor(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.compressors[name]; !exists {
		return fmt.Errorf("压缩器 %s 未注册", name)
	}
	
	delete(r.compressors, name)
	return nil
}

// Clear 清空注册表
func (r *Registry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.serializers = make(map[string]codec.SerializerFactory)
	r.compressors = make(map[string]compress.CompressorFactory)
}

// GetRegistryInfo 获取注册表信息
func (r *Registry) GetRegistryInfo() *RegistryInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	info := &RegistryInfo{
		SerializerCount: len(r.serializers),
		CompressorCount: len(r.compressors),
		Serializers:     make([]string, 0, len(r.serializers)),
		Compressors:     make([]string, 0, len(r.compressors)),
	}
	
	for name := range r.serializers {
		info.Serializers = append(info.Serializers, name)
	}
	
	for name := range r.compressors {
		info.Compressors = append(info.Compressors, name)
	}
	
	return info
}

// RegistryInfo 注册表信息
type RegistryInfo struct {
	SerializerCount int      `json:"serializer_count"` // 序列化器数量
	CompressorCount int      `json:"compressor_count"` // 压缩器数量
	Serializers     []string `json:"serializers"`      // 序列化器列表
	Compressors     []string `json:"compressors"`      // 压缩器列表
}

// String 返回注册表信息的字符串表示
func (r *RegistryInfo) String() string {
	return fmt.Sprintf("Registry Info: %d serializers, %d compressors",
		r.SerializerCount, r.CompressorCount)
}

// 全局便利函数

// RegisterSerializer 注册序列化器（全局函数）
func RegisterSerializer(name string, factory codec.SerializerFactory) error {
	return globalRegistry.RegisterSerializer(name, factory)
}

// RegisterCompressor 注册压缩器（全局函数）
func RegisterCompressor(name string, factory compress.CompressorFactory) error {
	return globalRegistry.RegisterCompressor(name, factory)
}

// GetSerializer 获取序列化器（全局函数）
func GetSerializer(name string) (codec.Serializer, error) {
	return globalRegistry.GetSerializer(name)
}

// GetCompressor 获取压缩器（全局函数）
func GetCompressor(name string) (compress.SPICompressor, error) {
	return globalRegistry.GetCompressor(name)
}

// GetRegistryInfo 获取注册表信息（全局函数）
func GetRegistryInfo() *RegistryInfo {
	return globalRegistry.GetRegistryInfo()
}

// 初始化函数，自动将codec和compress包的注册器连接到SPI注册表
func init() {
	// 注册序列化器到SPI注册表
	// 这些将在各个包的init()函数中自动调用
	
	// 提供便利函数来同步codec包的注册器到SPI
	syncCodecRegistryToSPI()
	syncCompressRegistryToSPI()
}

// syncCodecRegistryToSPI 同步codec包的注册器到SPI注册表
func syncCodecRegistryToSPI() {
	// 获取codec包已注册的序列化器
	registered := codec.GetRegisteredSerializers()
	for serializerType, name := range registered {
		if factory, err := getCodecFactory(serializerType); err == nil {
			globalRegistry.RegisterSerializer(name, factory)
		}
	}
}

// syncCompressRegistryToSPI 同步compress包的注册器到SPI注册表
func syncCompressRegistryToSPI() {
	// 获取compress包已注册的压缩器
	registered := compress.GetRegisteredCompressors()
	for compressorType, name := range registered {
		if factory, err := getCompressFactory(compressorType); err == nil {
			globalRegistry.RegisterCompressor(name, factory)
		}
	}
}

// 辅助函数：根据类型获取codec工厂
func getCodecFactory(serializerType codec.SerializerType) (codec.SerializerFactory, error) {
	switch serializerType {
	case codec.SerializerJSON:
		return &codec.JSONSerializerFactory{}, nil
	case codec.SerializerGob:
		return &codec.GobSerializerFactory{}, nil
	case codec.SerializerProtobuf:
		return &codec.ProtobufSerializerFactory{}, nil
	case codec.SerializerMsgpack:
		return &codec.MsgpackSerializerFactory{}, nil
	default:
		return nil, fmt.Errorf("未知的序列化器类型: %v", serializerType)
	}
}

// 辅助函数：根据类型获取compress工厂
func getCompressFactory(compressorType compress.CompressorType) (compress.CompressorFactory, error) {
	switch compressorType {
	case compress.CompressorNone:
		return &compress.NoneCompressorFactory{}, nil
	case compress.CompressorGzip:
		return &compress.SPIGzipCompressorFactory{}, nil
	case compress.CompressorSnappy:
		return &compress.SPISnappyCompressorFactory{}, nil
	default:
		return nil, fmt.Errorf("未知的压缩器类型: %v", compressorType)
	}
}