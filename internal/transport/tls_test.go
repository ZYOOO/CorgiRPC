// Copyright 2024 CorgiRPC Authors. All rights reserved.
// TLS传输安全单元测试
package transport

import (
	"crypto/tls"
	"testing"
)

// TestDefaultTLSConfig 测试默认TLS配置
func TestDefaultTLSConfig(t *testing.T) {
	config := DefaultTLSConfig()
	
	if config.Mode != TLSModeOptional {
		t.Errorf("默认TLS模式应为可选, 但得到%v", config.Mode)
	}
	
	if config.MinVersion != tls.VersionTLS12 {
		t.Errorf("默认最小版本应为TLS1.2, 但得到%x", config.MinVersion)
	}
	
	if config.MaxVersion != tls.VersionTLS13 {
		t.Errorf("默认最大版本应为TLS1.3, 但得到%x", config.MaxVersion)
	}
	
	if config.ClientAuth != tls.NoClientCert {
		t.Errorf("默认客户端认证应为无需证书, 但得到%v", config.ClientAuth)
	}
	
	if config.InsecureSkipVerify {
		t.Error("默认应该验证证书")
	}
	
	if len(config.NextProtos) == 0 {
		t.Error("默认应该支持ALPN协议")
	}
	
	if len(config.CipherSuites) == 0 {
		t.Error("默认应该配置加密套件")
	}
}

// TestNewTLSManager 测试TLS管理器创建
func TestNewTLSManager(t *testing.T) {
	config := DefaultTLSConfig()
	manager := NewTLSManager(config)
	
	if manager == nil {
		t.Error("TLS管理器不应该为nil")
	}
	
	if manager.config != config {
		t.Error("TLS管理器配置不匹配")
	}
}

// TestNewTLSManager_NilConfig 测试空配置
func TestNewTLSManager_NilConfig(t *testing.T) {
	manager := NewTLSManager(nil)
	
	if manager == nil {
		t.Error("TLS管理器不应该为nil")
	}
	
	if manager.config == nil {
		t.Error("应该使用默认配置")
	}
	
	if manager.config.Mode != TLSModeOptional {
		t.Error("应该使用默认TLS模式")
	}
}

// TestTLSMode_Constants 测试TLS模式常量
func TestTLSMode_Constants(t *testing.T) {
	modes := map[TLSMode]string{
		TLSModeDisabled: "disabled",
		TLSModeOptional: "optional",
		TLSModeRequired: "required",
		TLSModeMutual:   "mutual",
	}
	
	for mode, expected := range modes {
		if string(mode) != expected {
			t.Errorf("TLS模式常量不匹配: 期望=%s, 实际=%s", expected, string(mode))
		}
	}
}

// TestTLSManager_GetServerTLSConfig_Disabled 测试禁用模式的服务端配置
func TestTLSManager_GetServerTLSConfig_Disabled(t *testing.T) {
	config := &TLSConfig{Mode: TLSModeDisabled}
	manager := NewTLSManager(config)
	
	tlsConfig, err := manager.GetServerTLSConfig()
	if err != nil {
		t.Errorf("禁用模式不应该报错: %v", err)
	}
	
	if tlsConfig != nil {
		t.Error("禁用模式应该返回nil配置")
	}
}

// TestTLSManager_GetClientTLSConfig_Disabled 测试禁用模式的客户端配置
func TestTLSManager_GetClientTLSConfig_Disabled(t *testing.T) {
	config := &TLSConfig{Mode: TLSModeDisabled}
	manager := NewTLSManager(config)
	
	tlsConfig, err := manager.GetClientTLSConfig()
	if err != nil {
		t.Errorf("禁用模式不应该报错: %v", err)
	}
	
	if tlsConfig != nil {
		t.Error("禁用模式应该返回nil配置")
	}
}

// TestTLSManager_WrapServerConn_Disabled 测试禁用模式的服务端连接包装
func TestTLSManager_WrapServerConn_Disabled(t *testing.T) {
	config := &TLSConfig{Mode: TLSModeDisabled}
	manager := NewTLSManager(config)
	
	conn := &mockConn{}
	wrappedConn, err := manager.WrapServerConn(conn)
	
	if err != nil {
		t.Errorf("禁用模式不应该报错: %v", err)
	}
	
	if wrappedConn != conn {
		t.Error("禁用模式应该返回原始连接")
	}
}

// TestTLSManager_WrapClientConn_Disabled 测试禁用模式的客户端连接包装
func TestTLSManager_WrapClientConn_Disabled(t *testing.T) {
	config := &TLSConfig{Mode: TLSModeDisabled}
	manager := NewTLSManager(config)
	
	conn := &mockConn{}
	wrappedConn, err := manager.WrapClientConn(conn)
	
	if err != nil {
		t.Errorf("禁用模式不应该报错: %v", err)
	}
	
	if wrappedConn != conn {
		t.Error("禁用模式应该返回原始连接")
	}
}

// TestTLSManager_GetServerTLSConfig_Required_NoCert 测试必需模式无证书
func TestTLSManager_GetServerTLSConfig_Required_NoCert(t *testing.T) {
	config := &TLSConfig{
		Mode:     TLSModeRequired,
		CertFile: "nonexistent.crt",
		KeyFile:  "nonexistent.key",
	}
	manager := NewTLSManager(config)
	
	_, err := manager.GetServerTLSConfig()
	if err == nil {
		t.Error("无证书文件时应该报错")
	}
}

// TestTLSManager_GetClientTLSConfig_Optional 测试可选模式的客户端配置
func TestTLSManager_GetClientTLSConfig_Optional(t *testing.T) {
	config := &TLSConfig{
		Mode:               TLSModeOptional,
		ServerName:         "test.example.com",
		InsecureSkipVerify: true,
	}
	manager := NewTLSManager(config)
	
	tlsConfig, err := manager.GetClientTLSConfig()
	if err != nil {
		t.Errorf("可选模式不应该报错: %v", err)
	}
	
	if tlsConfig == nil {
		t.Error("可选模式应该返回TLS配置")
	}
	
	if tlsConfig.ServerName != "test.example.com" {
		t.Errorf("服务器名称不匹配: 期望=test.example.com, 实际=%s", tlsConfig.ServerName)
	}
	
	if !tlsConfig.InsecureSkipVerify {
		t.Error("应该跳过证书验证")
	}
}

// TestTLSConfig_Fields 测试TLS配置字段
func TestTLSConfig_Fields(t *testing.T) {
	config := &TLSConfig{
		Mode:       TLSModeRequired,
		CertFile:   "cert.pem",
		KeyFile:    "key.pem",
		CAFile:     "ca.pem",
		ServerName: "test.example.com",
		MinVersion: tls.VersionTLS12,
		MaxVersion: tls.VersionTLS13,
		ClientAuth: tls.RequireAndVerifyClientCert,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
		},
		NextProtos: []string{"h2", "http/1.1"},
	}
	
	// 验证所有字段
	if config.Mode != TLSModeRequired {
		t.Error("TLS模式不匹配")
	}
	
	if config.CertFile != "cert.pem" {
		t.Error("证书文件不匹配")
	}
	
	if config.KeyFile != "key.pem" {
		t.Error("密钥文件不匹配")
	}
	
	if config.CAFile != "ca.pem" {
		t.Error("CA文件不匹配")
	}
	
	if config.ServerName != "test.example.com" {
		t.Error("服务器名称不匹配")
	}
	
	if config.MinVersion != tls.VersionTLS12 {
		t.Error("最小TLS版本不匹配")
	}
	
	if config.MaxVersion != tls.VersionTLS13 {
		t.Error("最大TLS版本不匹配")
	}
	
	if config.ClientAuth != tls.RequireAndVerifyClientCert {
		t.Error("客户端认证模式不匹配")
	}
	
	if len(config.CipherSuites) != 2 {
		t.Error("加密套件数量不匹配")
	}
	
	if len(config.NextProtos) != 2 {
		t.Error("ALPN协议数量不匹配")
	}
}

// TestTLSConfig_PEMData 测试PEM数据字段
func TestTLSConfig_PEMData(t *testing.T) {
	config := &TLSConfig{
		Mode:    TLSModeRequired,
		CertPEM: []byte("cert pem data"),
		KeyPEM:  []byte("key pem data"),
		CAPEM:   []byte("ca pem data"),
	}
	
	if len(config.CertPEM) == 0 {
		t.Error("证书PEM数据不应该为空")
	}
	
	if len(config.KeyPEM) == 0 {
		t.Error("密钥PEM数据不应该为空")
	}
	
	if len(config.CAPEM) == 0 {
		t.Error("CA PEM数据不应该为空")
	}
	
	if string(config.CertPEM) != "cert pem data" {
		t.Error("证书PEM数据不匹配")
	}
}

// TestTLSConfig_SessionTicketKey 测试会话票据密钥
func TestTLSConfig_SessionTicketKey(t *testing.T) {
	config := &TLSConfig{
		Mode: TLSModeRequired,
	}
	
	// 设置会话票据密钥
	copy(config.SessionTicketKey[:], []byte("test-session-ticket-key-32bytes"))
	
	if config.SessionTicketKey == [32]byte{} {
		t.Error("会话票据密钥不应该为零值")
	}
	
	// 验证密钥内容
	expectedKey := [32]byte{}
	copy(expectedKey[:], []byte("test-session-ticket-key-32bytes"))
	
	if config.SessionTicketKey != expectedKey {
		t.Error("会话票据密钥不匹配")
	}
}

// TestTLSManager_DialTLS 测试TLS拨号
func TestTLSManager_DialTLS(t *testing.T) {
	config := &TLSConfig{Mode: TLSModeDisabled}
	manager := NewTLSManager(config)
	
	// 对于禁用模式，应该使用普通连接
	// 这里我们不实际建立连接，只测试API
	_, err := manager.DialTLS("tcp", "invalid:99999")
	
	// 期望连接失败（因为地址无效），但不是TLS相关的错误
	if err == nil {
		t.Error("无效地址应该连接失败")
	}
}

// BenchmarkTLSManager_GetClientTLSConfig 性能测试：获取客户端配置
func BenchmarkTLSManager_GetClientTLSConfig(b *testing.B) {
	config := &TLSConfig{
		Mode:               TLSModeOptional,
		ServerName:         "test.example.com",
		InsecureSkipVerify: true,
	}
	manager := NewTLSManager(config)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tlsConfig, err := manager.GetClientTLSConfig()
		if err != nil {
			b.Fatalf("获取客户端配置失败: %v", err)
		}
		_ = tlsConfig.ServerName
	}
}

// BenchmarkNewTLSManager 性能测试：创建TLS管理器
func BenchmarkNewTLSManager(b *testing.B) {
	config := DefaultTLSConfig()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager := NewTLSManager(config)
		_ = manager.config.Mode
	}
}

// BenchmarkDefaultTLSConfig 性能测试：创建默认配置
func BenchmarkDefaultTLSConfig(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		config := DefaultTLSConfig()
		_ = config.Mode
	}
}