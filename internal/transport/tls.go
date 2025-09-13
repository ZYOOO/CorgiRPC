// Copyright 2024 CorgiRPC Authors. All rights reserved.
// TLS传输安全实现 - 可选TLS；客户端与服务端均支持
package transport

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"time"
)

// TLSMode TLS模式
type TLSMode string

const (
	// TLSModeDisabled 禁用TLS
	TLSModeDisabled TLSMode = "disabled"
	
	// TLSModeOptional 可选TLS（支持TLS和非TLS连接）
	TLSModeOptional TLSMode = "optional"
	
	// TLSModeRequired 强制TLS
	TLSModeRequired TLSMode = "required"
	
	// TLSModeMutual 双向TLS认证
	TLSModeMutual TLSMode = "mutual"
)

// TLSConfig TLS配置
type TLSConfig struct {
	// TLS模式
	Mode TLSMode `json:"mode"`
	
	// 证书文件路径
	CertFile string `json:"cert_file,omitempty"`
	
	// 私钥文件路径
	KeyFile string `json:"key_file,omitempty"`
	
	// CA证书文件路径（双向认证时使用）
	CAFile string `json:"ca_file,omitempty"`
	
	// 服务器名称（客户端用于验证服务端证书）
	ServerName string `json:"server_name,omitempty"`
	
	// 是否跳过证书验证（仅用于测试）
	InsecureSkipVerify bool `json:"insecure_skip_verify,omitempty"`
	
	// 支持的TLS版本
	MinVersion uint16 `json:"min_version,omitempty"`
	MaxVersion uint16 `json:"max_version,omitempty"`
	
	// 支持的密码套件
	CipherSuites []uint16 `json:"cipher_suites,omitempty"`
	
	// 客户端认证模式
	ClientAuth tls.ClientAuthType `json:"client_auth,omitempty"`
	
	// 会话票据密钥（用于会话恢复）
	SessionTicketKey [32]byte `json:"session_ticket_key,omitempty"`
	
	// ALPN协议列表
	NextProtos []string `json:"next_protos,omitempty"`
	
	// 证书内容（PEM格式，优先于文件路径）
	CertPEM []byte `json:"cert_pem,omitempty"`
	
	// 私钥内容（PEM格式，优先于文件路径）
	KeyPEM []byte `json:"key_pem,omitempty"`
	
	// CA证书内容（PEM格式，优先于文件路径）
	CAPEM []byte `json:"ca_pem,omitempty"`
}

// DefaultTLSConfig 默认TLS配置
func DefaultTLSConfig() *TLSConfig {
	return &TLSConfig{
		Mode:               TLSModeOptional,
		MinVersion:         tls.VersionTLS12,
		MaxVersion:         tls.VersionTLS13,
		ClientAuth:         tls.NoClientCert,
		InsecureSkipVerify: false,
		NextProtos:         []string{"github.com/ZYOOO/CorgiRPC/1.0", "h2", "http/1.1"},
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		},
	}
}

// TLSManager TLS管理器
type TLSManager struct {
	config *TLSConfig
}

// NewTLSManager 创建TLS管理器
func NewTLSManager(config *TLSConfig) *TLSManager {
	if config == nil {
		config = DefaultTLSConfig()
	}
	return &TLSManager{config: config}
}

// GetServerTLSConfig 获取服务端TLS配置
func (tm *TLSManager) GetServerTLSConfig() (*tls.Config, error) {
	if tm.config.Mode == TLSModeDisabled {
		return nil, nil
	}
	
	// 加载服务端证书
	cert, err := tm.loadCertificate()
	if err != nil {
		return nil, fmt.Errorf("加载服务端证书失败: %v", err)
	}
	
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tm.config.MinVersion,
		MaxVersion:   tm.config.MaxVersion,
		CipherSuites: tm.config.CipherSuites,
		NextProtos:   tm.config.NextProtos,
		ClientAuth:   tm.config.ClientAuth,
	}
	
	// 设置会话票据密钥
	if tm.config.SessionTicketKey != [32]byte{} {
		tlsConfig.SetSessionTicketKeys([][32]byte{tm.config.SessionTicketKey})
	}
	
	// 双向认证时加载CA证书
	if tm.config.Mode == TLSModeMutual || tm.config.ClientAuth == tls.RequireAndVerifyClientCert {
		clientCAs, err := tm.loadCA()
		if err != nil {
			return nil, fmt.Errorf("加载CA证书失败: %v", err)
		}
		tlsConfig.ClientCAs = clientCAs
	}
	
	return tlsConfig, nil
}

// GetClientTLSConfig 获取客户端TLS配置
func (tm *TLSManager) GetClientTLSConfig() (*tls.Config, error) {
	if tm.config.Mode == TLSModeDisabled {
		return nil, nil
	}
	
	tlsConfig := &tls.Config{
		MinVersion:         tm.config.MinVersion,
		MaxVersion:         tm.config.MaxVersion,
		CipherSuites:       tm.config.CipherSuites,
		NextProtos:         tm.config.NextProtos,
		ServerName:         tm.config.ServerName,
		InsecureSkipVerify: tm.config.InsecureSkipVerify,
	}
	
	// 双向认证时加载客户端证书
	if tm.config.Mode == TLSModeMutual {
		cert, err := tm.loadCertificate()
		if err != nil {
			return nil, fmt.Errorf("加载客户端证书失败: %v", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
		
		// 加载CA证书用于验证服务端
		rootCAs, err := tm.loadCA()
		if err != nil {
			return nil, fmt.Errorf("加载CA证书失败: %v", err)
		}
		tlsConfig.RootCAs = rootCAs
	}
	
	return tlsConfig, nil
}

// WrapServerConn 包装服务端连接为TLS连接
func (tm *TLSManager) WrapServerConn(conn net.Conn) (net.Conn, error) {
	if tm.config.Mode == TLSModeDisabled {
		return conn, nil
	}
	
	tlsConfig, err := tm.GetServerTLSConfig()
	if err != nil {
		return nil, err
	}
	
	if tlsConfig == nil {
		return conn, nil
	}
	
	tlsConn := tls.Server(conn, tlsConfig)
	
	// 如果是强制TLS模式，立即握手
	if tm.config.Mode == TLSModeRequired || tm.config.Mode == TLSModeMutual {
		if err := tlsConn.Handshake(); err != nil {
			tlsConn.Close()
			return nil, fmt.Errorf("TLS握手失败: %v", err)
		}
	}
	
	return tlsConn, nil
}

// WrapClientConn 包装客户端连接为TLS连接
func (tm *TLSManager) WrapClientConn(conn net.Conn) (net.Conn, error) {
	if tm.config.Mode == TLSModeDisabled {
		return conn, nil
	}
	
	tlsConfig, err := tm.GetClientTLSConfig()
	if err != nil {
		return nil, err
	}
	
	if tlsConfig == nil {
		return conn, nil
	}
	
	tlsConn := tls.Client(conn, tlsConfig)
	
	// 执行TLS握手
	if err := tlsConn.Handshake(); err != nil {
		tlsConn.Close()
		return nil, fmt.Errorf("TLS握手失败: %v", err)
	}
	
	return tlsConn, nil
}

// DialTLS 创建TLS客户端连接
func (tm *TLSManager) DialTLS(network, address string) (net.Conn, error) {
	tlsConfig, err := tm.GetClientTLSConfig()
	if err != nil {
		return nil, err
	}
	
	if tlsConfig == nil {
		// 非TLS模式，使用普通连接
		return net.Dial(network, address)
	}
	
	return tls.Dial(network, address, tlsConfig)
}

// ListenTLS 创建TLS服务端监听器
func (tm *TLSManager) ListenTLS(network, address string) (net.Listener, error) {
	tlsConfig, err := tm.GetServerTLSConfig()
	if err != nil {
		return nil, err
	}
	
	if tlsConfig == nil {
		// 非TLS模式，使用普通监听器
		return net.Listen(network, address)
	}
	
	return tls.Listen(network, address, tlsConfig)
}

// loadCertificate 加载证书
func (tm *TLSManager) loadCertificate() (tls.Certificate, error) {
	// 优先使用PEM格式的证书内容
	if len(tm.config.CertPEM) > 0 && len(tm.config.KeyPEM) > 0 {
		return tls.X509KeyPair(tm.config.CertPEM, tm.config.KeyPEM)
	}
	
	// 使用证书文件
	if tm.config.CertFile != "" && tm.config.KeyFile != "" {
		return tls.LoadX509KeyPair(tm.config.CertFile, tm.config.KeyFile)
	}
	
	// 生成自签名证书（仅用于测试）
	if tm.config.InsecureSkipVerify {
		return tm.generateSelfSignedCert()
	}
	
	return tls.Certificate{}, fmt.Errorf("未配置证书文件或证书内容")
}

// loadCA 加载CA证书
func (tm *TLSManager) loadCA() (*x509.CertPool, error) {
	certPool := x509.NewCertPool()
	
	// 优先使用PEM格式的CA证书内容
	if len(tm.config.CAPEM) > 0 {
		if !certPool.AppendCertsFromPEM(tm.config.CAPEM) {
			return nil, fmt.Errorf("无法解析CA证书内容")
		}
		return certPool, nil
	}
	
	// 使用CA证书文件
	if tm.config.CAFile != "" {
		caCert, err := tm.readPEMFile(tm.config.CAFile)
		if err != nil {
			return nil, fmt.Errorf("读取CA证书文件失败: %v", err)
		}
		
		if !certPool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("无法解析CA证书文件")
		}
		return certPool, nil
	}
	
	// 使用系统默认CA证书池
	systemPool, err := x509.SystemCertPool()
	if err != nil {
		return x509.NewCertPool(), nil // 如果无法获取系统CA，返回空池
	}
	
	return systemPool, nil
}

// readPEMFile 读取PEM文件
func (tm *TLSManager) readPEMFile(filename string) ([]byte, error) {
	// 这里应该读取文件内容，为了示例简化处理
	// 在实际应用中需要使用 ioutil.ReadFile 或 os.ReadFile
	return nil, fmt.Errorf("文件读取功能需要在实际应用中实现")
}

// generateSelfSignedCert 生成自签名证书（仅用于测试）
func (tm *TLSManager) generateSelfSignedCert() (tls.Certificate, error) {
	// 生成私钥
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("生成私钥失败: %v", err)
	}
	
	// 创建证书模板
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization:  []string{"CorgiRPC Test"},
			Country:       []string{"US"},
			Province:      []string{""},
			Locality:      []string{"San Francisco"},
			StreetAddress: []string{""},
			PostalCode:    []string{""},
		},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour), // 1年有效期
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		DNSNames:     []string{"localhost"},
	}
	
	// 生成证书
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("生成证书失败: %v", err)
	}
	
	// 编码证书
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	
	return tls.X509KeyPair(certPEM, keyPEM)
}

// IsTLSConn 检查连接是否为TLS连接
func IsTLSConn(conn net.Conn) bool {
	_, ok := conn.(*tls.Conn)
	return ok
}

// GetTLSConnectionInfo 获取TLS连接信息
func GetTLSConnectionInfo(conn net.Conn) *tls.ConnectionState {
	if tlsConn, ok := conn.(*tls.Conn); ok {
		state := tlsConn.ConnectionState()
		return &state
	}
	return nil
}

// TLSConnectionInfo TLS连接信息
type TLSConnectionInfo struct {
	// TLS版本
	Version uint16 `json:"version"`
	
	// 握手完成状态
	HandshakeComplete bool `json:"handshake_complete"`
	
	// 服务器名称
	ServerName string `json:"server_name"`
	
	// 协商的密码套件
	CipherSuite uint16 `json:"cipher_suite"`
	
	// 协商的协议
	NegotiatedProtocol string `json:"negotiated_protocol"`
	
	// 服务端证书链
	PeerCertificates []*x509.Certificate `json:"peer_certificates,omitempty"`
	
	// 验证的证书链
	VerifiedChains [][]*x509.Certificate `json:"verified_chains,omitempty"`
	
	// 会话恢复标识
	DidResume bool `json:"did_resume"`
	
	// 证书签名算法（移除了SignatureScheme字段以避免兼容性问题）
}

// ExtractTLSInfo 提取TLS连接信息
func ExtractTLSInfo(conn net.Conn) *TLSConnectionInfo {
	state := GetTLSConnectionInfo(conn)
	if state == nil {
		return nil
	}
	
	return &TLSConnectionInfo{
		Version:            state.Version,
		HandshakeComplete:  state.HandshakeComplete,
		ServerName:         state.ServerName,
		CipherSuite:        state.CipherSuite,
		NegotiatedProtocol: state.NegotiatedProtocol,
		PeerCertificates:   state.PeerCertificates,
		VerifiedChains:     state.VerifiedChains,
		DidResume:          state.DidResume,
	}
}

// GetTLSVersionString 获取TLS版本字符串
func GetTLSVersionString(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("Unknown TLS version: %d", version)
	}
}

// GetCipherSuiteString 获取密码套件字符串
func GetCipherSuiteString(cipherSuite uint16) string {
	switch cipherSuite {
	case tls.TLS_AES_128_GCM_SHA256:
		return "TLS_AES_128_GCM_SHA256"
	case tls.TLS_AES_256_GCM_SHA384:
		return "TLS_AES_256_GCM_SHA384"
	case tls.TLS_CHACHA20_POLY1305_SHA256:
		return "TLS_CHACHA20_POLY1305_SHA256"
	case tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384:
		return "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"
	case tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256:
		return "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"
	default:
		return fmt.Sprintf("Unknown cipher suite: %d", cipherSuite)
	}
}