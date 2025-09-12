// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 握手协议实现 - 连接建立时交换版本与特性位
package transport

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

const (
	// HandshakeHandshakeProtocolVersion 握手协议版本
	HandshakeHandshakeProtocolVersion = "1.0"
	
	// HandshakeTimeout 握手超时时间
	HandshakeTimeout = 10 * time.Second
	
	// DefaultMaxFrameSize 默认最大帧长
	DefaultMaxFrameSize = 4 * 1024 * 1024 // 4MB
	
	// DefaultHeartbeatInterval 默认心跳间隔
	DefaultHeartbeatInterval = 30 * time.Second
)

// SupportedCodecs 支持的编码格式
var SupportedCodecs = []string{"json", "gob", "msgpack", "protobuf"}

// SupportedCompression 支持的压缩格式
var SupportedCompression = []string{"gzip", "snappy", "lz4"}

// HandshakeRequest 握手请求
type HandshakeRequest struct {
	// 协议版本
	Version string `json:"version"`
	
	// 支持的编码格式
	SupportedCodecs []string `json:"supported_codecs"`
	
	// 支持的压缩格式
	SupportedCompression []string `json:"supported_compression"`
	
	// 期望的心跳间隔（秒）
	HeartbeatInterval int `json:"heartbeat_interval"`
	
	// 最大帧长
	MaxFrameSize int `json:"max_frame_size"`
	
	// 客户端特性标识
	Features map[string]interface{} `json:"features,omitempty"`
	
	// 认证信息（可选）
	Auth *AuthInfo `json:"auth,omitempty"`
}

// HandshakeResponse 握手响应
type HandshakeResponse struct {
	// 协议版本
	Version string `json:"version"`
	
	// 选择的编码格式
	SelectedCodec string `json:"selected_codec"`
	
	// 选择的压缩格式
	SelectedCompression string `json:"selected_compression,omitempty"`
	
	// 协商的心跳间隔（秒）
	HeartbeatInterval int `json:"heartbeat_interval"`
	
	// 协商的最大帧长
	MaxFrameSize int `json:"max_frame_size"`
	
	// 服务端特性标识
	Features map[string]interface{} `json:"features,omitempty"`
	
	// 握手状态
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// AuthInfo 认证信息
type AuthInfo struct {
	Token     string `json:"token,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
	Nonce     string `json:"nonce,omitempty"`
}

// HandshakeConfig 握手配置
type HandshakeConfig struct {
	// 超时时间
	Timeout time.Duration
	
	// 支持的编码格式
	SupportedCodecs []string
	
	// 支持的压缩格式
	SupportedCompression []string
	
	// 心跳间隔
	HeartbeatInterval time.Duration
	
	// 最大帧长
	MaxFrameSize int
	
	// 特性标识
	Features map[string]interface{}
	
	// 认证函数（可选）
	AuthFunc func(*AuthInfo) error
}

// DefaultHandshakeConfig 默认握手配置
func DefaultHandshakeConfig() *HandshakeConfig {
	return &HandshakeConfig{
		Timeout:              HandshakeTimeout,
		SupportedCodecs:      SupportedCodecs,
		SupportedCompression: SupportedCompression,
		HeartbeatInterval:    DefaultHeartbeatInterval,
		MaxFrameSize:         DefaultMaxFrameSize,
		Features:             make(map[string]interface{}),
	}
}

// HandshakeManager 握手管理器
type HandshakeManager struct {
	config *HandshakeConfig
}

// NewHandshakeManager 创建握手管理器
func NewHandshakeManager(config *HandshakeConfig) *HandshakeManager {
	if config == nil {
		config = DefaultHandshakeConfig()
	}
	return &HandshakeManager{config: config}
}

// PerformClientHandshake 执行客户端握手
func (hm *HandshakeManager) PerformClientHandshake(conn net.Conn, auth *AuthInfo) (*HandshakeResponse, error) {
	// 设置握手超时
	if err := conn.SetDeadline(time.Now().Add(hm.config.Timeout)); err != nil {
		return nil, fmt.Errorf("设置握手超时失败: %v", err)
	}
	defer conn.SetDeadline(time.Time{}) // 清除超时
	
	// 构建握手请求
	request := &HandshakeRequest{
		Version:              HandshakeHandshakeProtocolVersion,
		SupportedCodecs:      hm.config.SupportedCodecs,
		SupportedCompression: hm.config.SupportedCompression,
		HeartbeatInterval:    int(hm.config.HeartbeatInterval.Seconds()),
		MaxFrameSize:         hm.config.MaxFrameSize,
		Features:             hm.config.Features,
		Auth:                 auth,
	}
	
	// 发送握手请求
	if err := hm.sendMessage(conn, request); err != nil {
		return nil, fmt.Errorf("发送握手请求失败: %v", err)
	}
	
	// 接收握手响应
	var response HandshakeResponse
	if err := hm.receiveMessage(conn, &response); err != nil {
		return nil, fmt.Errorf("接收握手响应失败: %v", err)
	}
	
	// 验证握手响应
	if !response.Success {
		return &response, fmt.Errorf("握手失败: %s", response.Error)
	}
	
	// 验证协议版本
	if response.Version != HandshakeHandshakeProtocolVersion {
		return &response, fmt.Errorf("协议版本不匹配: 客户端=%s, 服务端=%s", 
			HandshakeHandshakeProtocolVersion, response.Version)
	}
	
	return &response, nil
}

// PerformServerHandshake 执行服务端握手
func (hm *HandshakeManager) PerformServerHandshake(conn net.Conn) (*HandshakeRequest, *HandshakeResponse, error) {
	// 设置握手超时
	if err := conn.SetDeadline(time.Now().Add(hm.config.Timeout)); err != nil {
		return nil, nil, fmt.Errorf("设置握手超时失败: %v", err)
	}
	defer conn.SetDeadline(time.Time{}) // 清除超时
	
	// 接收握手请求
	var request HandshakeRequest
	if err := hm.receiveMessage(conn, &request); err != nil {
		return nil, nil, fmt.Errorf("接收握手请求失败: %v", err)
	}
	
	// 验证协议版本
	if request.Version != HandshakeHandshakeProtocolVersion {
		response := &HandshakeResponse{
			Version: HandshakeHandshakeProtocolVersion,
			Success: false,
			Error:   fmt.Sprintf("协议版本不匹配: 客户端=%s, 服务端=%s", request.Version, HandshakeHandshakeProtocolVersion),
		}
		hm.sendMessage(conn, response)
		return &request, response, fmt.Errorf("协议版本不匹配")
	}
	
	// 验证认证信息（如果配置了认证函数）
	if hm.config.AuthFunc != nil && request.Auth != nil {
		if err := hm.config.AuthFunc(request.Auth); err != nil {
			response := &HandshakeResponse{
				Version: HandshakeHandshakeProtocolVersion,
				Success: false,
				Error:   "认证失败",
			}
			hm.sendMessage(conn, response)
			return &request, response, fmt.Errorf("认证失败: %v", err)
		}
	}
	
	// 协商编码格式
	selectedCodec := hm.negotiateCodec(request.SupportedCodecs)
	if selectedCodec == "" {
		response := &HandshakeResponse{
			Version: HandshakeHandshakeProtocolVersion,
			Success: false,
			Error:   "无法协商编码格式",
		}
		hm.sendMessage(conn, response)
		return &request, response, fmt.Errorf("无法协商编码格式")
	}
	
	// 协商压缩格式
	selectedCompression := hm.negotiateCompression(request.SupportedCompression)
	
	// 协商心跳间隔
	heartbeatInterval := hm.negotiateHeartbeatInterval(request.HeartbeatInterval)
	
	// 协商最大帧长
	maxFrameSize := hm.negotiateMaxFrameSize(request.MaxFrameSize)
	
	// 构建握手响应
	response := &HandshakeResponse{
		Version:             HandshakeHandshakeProtocolVersion,
		SelectedCodec:       selectedCodec,
		SelectedCompression: selectedCompression,
		HeartbeatInterval:   heartbeatInterval,
		MaxFrameSize:        maxFrameSize,
		Features:            hm.config.Features,
		Success:             true,
	}
	
	// 发送握手响应
	if err := hm.sendMessage(conn, response); err != nil {
		return &request, response, fmt.Errorf("发送握手响应失败: %v", err)
	}
	
	return &request, response, nil
}

// negotiateCodec 协商编码格式
func (hm *HandshakeManager) negotiateCodec(clientCodecs []string) string {
	// 按优先级选择编码格式
	for _, serverCodec := range hm.config.SupportedCodecs {
		for _, clientCodec := range clientCodecs {
			if serverCodec == clientCodec {
				return serverCodec
			}
		}
	}
	return ""
}

// negotiateCompression 协商压缩格式
func (hm *HandshakeManager) negotiateCompression(clientCompression []string) string {
	// 按优先级选择压缩格式，没有匹配则不使用压缩
	for _, serverCompression := range hm.config.SupportedCompression {
		for _, clientCompression := range clientCompression {
			if serverCompression == clientCompression {
				return serverCompression
			}
		}
	}
	return ""
}

// negotiateHeartbeatInterval 协商心跳间隔
func (hm *HandshakeManager) negotiateHeartbeatInterval(clientInterval int) int {
	serverInterval := int(hm.config.HeartbeatInterval.Seconds())
	
	// 选择较小的心跳间隔，但不小于5秒
	negotiated := clientInterval
	if serverInterval < negotiated {
		negotiated = serverInterval
	}
	
	if negotiated < 5 {
		negotiated = 5
	}
	
	return negotiated
}

// negotiateMaxFrameSize 协商最大帧长
func (hm *HandshakeManager) negotiateMaxFrameSize(clientMaxFrameSize int) int {
	// 选择较小的最大帧长，但不小于64KB
	negotiated := clientMaxFrameSize
	if hm.config.MaxFrameSize < negotiated {
		negotiated = hm.config.MaxFrameSize
	}
	
	minFrameSize := 64 * 1024 // 64KB
	if negotiated < minFrameSize {
		negotiated = minFrameSize
	}
	
	return negotiated
}

// sendMessage 发送消息
func (hm *HandshakeManager) sendMessage(conn net.Conn, msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %v", err)
	}
	
	writer := bufio.NewWriter(conn)
	
	// 发送消息长度
	lengthData := fmt.Sprintf("%d\n", len(data))
	if _, err := writer.WriteString(lengthData); err != nil {
		return fmt.Errorf("发送消息长度失败: %v", err)
	}
	
	// 发送消息内容
	if _, err := writer.Write(data); err != nil {
		return fmt.Errorf("发送消息内容失败: %v", err)
	}
	
	return writer.Flush()
}

// receiveMessage 接收消息
func (hm *HandshakeManager) receiveMessage(conn net.Conn, msg interface{}) error {
	reader := bufio.NewReader(conn)
	
	// 读取消息长度
	lengthStr, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("读取消息长度失败: %v", err)
	}
	
	var length int
	if _, err := fmt.Sscanf(lengthStr, "%d", &length); err != nil {
		return fmt.Errorf("解析消息长度失败: %v", err)
	}
	
	// 验证消息长度
	if length <= 0 || length > DefaultMaxFrameSize {
		return fmt.Errorf("消息长度无效: %d", length)
	}
	
	// 读取消息内容
	data := make([]byte, length)
	if _, err := io.ReadFull(reader, data); err != nil {
		return fmt.Errorf("读取消息内容失败: %v", err)
	}
	
	// 反序列化消息
	if err := json.Unmarshal(data, msg); err != nil {
		return fmt.Errorf("反序列化消息失败: %v", err)
	}
	
	return nil
}

// ConnectionInfo 连接信息
type ConnectionInfo struct {
	// 协商后的参数
	Codec             string
	Compression       string
	HeartbeatInterval time.Duration
	MaxFrameSize      int
	Features          map[string]interface{}
	
	// 连接状态
	RemoteAddr string
	LocalAddr  string
	
	// 握手时间
	HandshakeTime time.Time
}

// ExtractConnectionInfo 从握手结果中提取连接信息
func ExtractConnectionInfo(conn net.Conn, response *HandshakeResponse) *ConnectionInfo {
	return &ConnectionInfo{
		Codec:             response.SelectedCodec,
		Compression:       response.SelectedCompression,
		HeartbeatInterval: time.Duration(response.HeartbeatInterval) * time.Second,
		MaxFrameSize:      response.MaxFrameSize,
		Features:          response.Features,
		RemoteAddr:        conn.RemoteAddr().String(),
		LocalAddr:         conn.LocalAddr().String(),
		HandshakeTime:     time.Now(),
	}
}