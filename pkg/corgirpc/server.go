// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package corgirpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"
	
	"github.com/ZYOOO/CorgiRPC/internal/server"
)

// ServerCodec defines the interface for encoding/decoding
type ServerCodec interface {
	Close() error
	ReadHeader(interface{}) error
	ReadBody(interface{}) error
	Write(interface{}, interface{}) error
}

// Header represents the header of an RPC message
type Header struct {
	ServiceMethod string
	Seq           uint64
	Error         string
}

const MagicNumber = 0x3bef5c
const (
	connected        = "200 Connected to CorgiRPC"
	defaultRPCPath   = "/_corgirpc_"
	defaultDebugPath = "/debug/corgirpc"
)

type ServerOption struct {
	MagicNumber    int           // MagicNumber marks this's a corgirpc request
	CodecType      string        // client may choose different Codec to encode body
	ConnectTimeout time.Duration // 0 means no limit
	HandleTimeout  time.Duration
}

var DefaultServerOption = &ServerOption{
	MagicNumber:    MagicNumber,
	CodecType:      "gob",
	ConnectTimeout: time.Second * 10,
}

// Server represents an RPC Server.
// 支持优雅关闭和请求跟踪的RPC服务器
type Server struct {
	serviceMap sync.Map
	
	// 优雅关闭管理器 - 处理服务器的平滑关闭流程
	gracefulManager *server.GracefulShutdownManager
	
	// 服务器配置
	shutdownConfig *server.GracefulShutdownConfig
	
	// 服务器状态
	ctx    context.Context    // 服务器上下文
	cancel context.CancelFunc // 取消函数
}

// NewServer returns a new Server.
// 创建一个新的RPC服务器，支持优雅关闭功能
func NewServer() *Server {
	return NewServerWithGracefulShutdown(nil)
}

// NewServerWithGracefulShutdown 创建支持优雅关闭的服务器
// config: 优雅关闭配置，传nil使用默认配置
func NewServerWithGracefulShutdown(config *server.GracefulShutdownConfig) *Server {
	if config == nil {
		config = server.DefaultGracefulShutdownConfig()
	}
	
	// 创建带有取消功能的上下文
	ctx, cancel := context.WithCancel(context.Background())
	
	s := &Server{
		shutdownConfig:  config,
		gracefulManager: server.NewGracefulShutdownManager(config),
		ctx:             ctx,
		cancel:          cancel,
	}
	
	return s
}

// DefaultServer is the default instance of *Server.
var DefaultServer = NewServer()

// ServeConn runs the server on a single connection.
// ServeConn blocks, serving the connection until the client hangs up.
// 支持优雅关闭：在关闭过程中不接受新连接
func (server *Server) ServeConn(conn io.ReadWriteCloser) {
	// 检查服务器是否正在关闭，如果是则拒绝连接
	if server.gracefulManager != nil && server.gracefulManager.IsShuttingDown() {
		log.Println("rpc server: 服务器正在关闭，拒绝新连接")
		conn.Close()
		return
	}
	
	// 通知优雅关闭管理器有新连接
	if server.gracefulManager != nil {
		if !server.gracefulManager.OnConnectionStart() {
			// 连接被拒绝（服务器正在关闭）
			conn.Close()
			return
		}
		// 连接结束时通知管理器
		defer server.gracefulManager.OnConnectionEnd()
	}
	
	defer func() { _ = conn.Close() }()
	
	var opt ServerOption
	if err := json.NewDecoder(conn).Decode(&opt); err != nil {
		log.Println("rpc server: options error: ", err)
		return
	}
	if opt.MagicNumber != MagicNumber {
		log.Printf("rpc server: invalid magic number %x", opt.MagicNumber)
		return
	}
	// TODO: Implement codec factory based on opt.CodecType
	// For now, skip codec implementation
	log.Printf("rpc server: codec type %s accepted", opt.CodecType)
}

// invalidRequest is a placeholder for response argv when error occurs
var invalidRequest = struct{}{}

func (server *Server) serveCodec(cc ServerCodec, opt *ServerOption) {
	sending := new(sync.Mutex) // make sure to send a complete response
	wg := new(sync.WaitGroup)  // wait until all request are handled
	for {
		req, err := server.readRequest(cc)
		if err != nil {
			if req == nil {
				break // it's not possible to recover, so close the connection
			}
			req.h.Error = err.Error()
			server.sendResponse(cc, req.h, invalidRequest, sending)
			continue
		}
		wg.Add(1)
		go server.handleRequest(cc, req, sending, wg, opt.HandleTimeout)
	}
	wg.Wait()
	_ = cc.Close()
}

// request stores all information of a call
type request struct {
	h            *Header // header of request
	argv, replyv reflect.Value // argv and replyv of request
	mtype        *methodType
	svc          *service
}

func (server *Server) readRequestHeader(cc ServerCodec) (*Header, error) {
	var h Header
	if err := cc.ReadHeader(&h); err != nil {
		if err != io.EOF && err != io.ErrUnexpectedEOF {
			log.Println("rpc server: read header error:", err)
		}
		return nil, err
	}
	return &h, nil
}

func (server *Server) findService(serviceMethod string) (svc *service, mtype *methodType, err error) {
	dot := strings.LastIndex(serviceMethod, ".")
	if dot < 0 {
		err = errors.New("rpc server: service/method request ill-formed: " + serviceMethod)
		return
	}
	serviceName, methodName := serviceMethod[:dot], serviceMethod[dot+1:]
	svci, ok := server.serviceMap.Load(serviceName)
	if !ok {
		err = errors.New("rpc server: can't find service " + serviceName)
		return
	}
	svc = svci.(*service)
	mtype = svc.method[methodName]
	if mtype == nil {
		err = errors.New("rpc server: can't find method " + methodName)
	}
	return
}

func (server *Server) readRequest(cc ServerCodec) (*request, error) {
	h, err := server.readRequestHeader(cc)
	if err != nil {
		return nil, err
	}
	req := &request{h: h}
	req.svc, req.mtype, err = server.findService(h.ServiceMethod)
	if err != nil {
		return req, err
	}
	req.argv = req.mtype.newArgv()
	req.replyv = req.mtype.newReplyv()

	// make sure that argvi is a pointer, ReadBody need a pointer as parameter
	argvi := req.argv.Interface()
	if req.argv.Type().Kind() != reflect.Ptr {
		argvi = req.argv.Addr().Interface()
	}
	if err = cc.ReadBody(argvi); err != nil {
		log.Println("rpc server: read body err:", err)
		return req, err
	}
	return req, nil
}

func (server *Server) sendResponse(cc ServerCodec, h *Header, body interface{}, sending *sync.Mutex) {
	sending.Lock()
	defer sending.Unlock()
	if err := cc.Write(h, body); err != nil {
		log.Println("rpc server: write response error:", err)
	}
}

func (server *Server) handleRequest(cc ServerCodec, req *request, sending *sync.Mutex, wg *sync.WaitGroup, timeout time.Duration) {
	defer wg.Done() // 请求处理完后，减少等待计数
	
	// 通知优雅关闭管理器有新请求开始
	if server.gracefulManager != nil {
		server.gracefulManager.OnRequestStart()
		defer server.gracefulManager.OnRequestEnd()
	}

	called := make(chan struct{})
	sent := make(chan struct{})

	// 启动一个新的 goroutine 处理实际的请求
	go func() {
		defer close(called) // 确保 goroutine 完成时关闭 called 通道
		defer close(sent)   // 确保 goroutine 完成时关闭 sent 通道

		// 执行服务的调用
		err := req.svc.call(req.mtype, req.argv, req.replyv)
		called <- struct{}{} // 标记调用已经完成

		if err != nil {
			req.h.Error = err.Error()
			server.sendResponse(cc, req.h, invalidRequest, sending)
			sent <- struct{}{} // 标记响应已经发送
			return
		}

		// 正常响应
		server.sendResponse(cc, req.h, req.replyv.Interface(), sending)
		sent <- struct{}{} // 标记响应已经发送
	}()

	// 如果超时为零，直接等待调用完成
	if timeout == 0 {
		<-called
		<-sent
		return
	}

	// 使用 select 处理超时或请求完成
	select {
	case <-time.After(timeout): // 超时
		req.h.Error = fmt.Sprintf("rpc server: request handle timeout: expect within %s", timeout)
		server.sendResponse(cc, req.h, invalidRequest, sending)
	case <-called: // 请求成功完成
		<-sent
	}
}

// Accept accepts connections on the listener and serves requests
// for each incoming connection.
// 支持优雅关闭：监听系统信号并在收到关闭信号时停止接收新连接
func (server *Server) Accept(lis net.Listener) {
	// 设置监听器到优雅关闭管理器
	if server.gracefulManager != nil {
		server.gracefulManager.SetListener(lis)
		
		// 启动信号处理器
		server.gracefulManager.StartSignalHandler()
		
		// 启动定期指标快照
		server.gracefulManager.StartMetricsSnapshot()
	}
	
	for {
		conn, err := lis.Accept()
		if err != nil {
			// 检查是否是因为优雅关闭导致的错误
			if server.gracefulManager != nil && server.gracefulManager.IsShuttingDown() {
				log.Println("rpc server: 监听器已关闭，停止接收新连接")
			} else {
				log.Println("rpc server: accept error:", err)
			}
			return
		}
		
		// 检查服务器状态
		if server.gracefulManager != nil && server.gracefulManager.IsShuttingDown() {
			// 服务器正在关闭，拒绝新连接
			conn.Close()
			continue
		}
		
		go server.ServeConn(conn)
	}
}

// Accept accepts connections on the listener and serves requests
// for each incoming connection.
func Accept(lis net.Listener) { DefaultServer.Accept(lis) }

// Register publishes in the server the set of methods of the
// receiver value that satisfy the following conditions:
//   - exported method of exported type
//   - two arguments, both of exported type
//   - the second argument is a pointer
//   - one return value, of type error
func (server *Server) Register(rcvr interface{}) error {
	s := newService(rcvr)
	if _, dup := server.serviceMap.LoadOrStore(s.name, s); dup {
		return errors.New("rpc: service already defined: " + s.name)
	}
	return nil
}

func (server *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != "CONNECT" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = io.WriteString(w, "405 must CONNECT\n")
		return
	}
	// hijack the connection
	conn, _, err := w.(http.Hijacker).Hijack()
	if err != nil {
		log.Print("rpc hijacking ", req.RemoteAddr, ": ", err.Error())
		return
	}
	_, _ = io.WriteString(conn, "HTTP/1.0 "+connected+"\n\n")
	server.ServeConn(conn)
}

// HandleHTTP registers an HTTP handler for RPC messages on rpcPath.
// It is still necessary to invoke http.Serve(), typically in a go statement.
func (server *Server) HandleHTTP() {
	http.Handle(defaultRPCPath, server)
	// debug handler
	http.Handle(defaultDebugPath, debugHTTP{server})
	log.Printf("rpc server debug path: %s", defaultDebugPath)
}

func HandleHTTP() { DefaultServer.HandleHTTP() }

// Register publishes the receiver's methods in the DefaultServer.
func Register(rcvr interface{}) error { return DefaultServer.Register(rcvr) }

// 优雅关闭相关方法

// Shutdown 开始优雅关闭流程
// 停止接收新连接，等待现有连接和请求完成，然后关闭服务器
func (server *Server) Shutdown() {
	if server.gracefulManager != nil {
		server.gracefulManager.Shutdown()
	}
	if server.cancel != nil {
		server.cancel()
	}
}

// ShutdownWithContext 使用指定上下文进行优雅关闭
// ctx: 用于控制关闭超时的上下文
func (server *Server) ShutdownWithContext(ctx context.Context) error {
	if server.gracefulManager != nil {
		return server.gracefulManager.ShutdownWithContext(ctx)
	}
	if server.cancel != nil {
		server.cancel()
	}
	return nil
}

// Wait 等待优雅关闭完成
// 阻塞直到关闭流程完全完成
func (server *Server) Wait() {
	if server.gracefulManager != nil {
		server.gracefulManager.Wait()
	}
}

// IsShuttingDown 检查服务器是否正在关闭
func (server *Server) IsShuttingDown() bool {
	if server.gracefulManager != nil {
		return server.gracefulManager.IsShuttingDown()
	}
	return false
}

// GetGracefulStats 获取优雅关闭统计信息
// 返回包含连接数、请求数等统计信息的快照
func (server *Server) GetGracefulStats() *server.GracefulShutdownStats {
	if server.gracefulManager != nil {
		stats := server.gracefulManager.GetStats()
		return &stats
	}
	return nil
}

// GetInflightRequests 获取当前进行中的请求数量
func (server *Server) GetInflightRequests() int64 {
	if server.gracefulManager != nil {
		return server.gracefulManager.GetInflightRequests()
	}
	return 0
}

// SetGracefulShutdownConfig 更新优雅关闭配置
// config: 新的配置，会创建新的管理器实例
func (s *Server) SetGracefulShutdownConfig(config *server.GracefulShutdownConfig) {
	if config != nil {
		s.shutdownConfig = config
		s.gracefulManager = server.NewGracefulShutdownManager(config)
	}
}

// GetGracefulShutdownConfig 获取当前的优雅关闭配置
func (server *Server) GetGracefulShutdownConfig() *server.GracefulShutdownConfig {
	return server.shutdownConfig
}

// AcceptAndServe 启动服务器并处理优雅关闭
// lis: 网络监听器
// 这个方法会阻塞直到收到关闭信号或发生错误
func (server *Server) AcceptAndServe(lis net.Listener) error {
	// 在新的goroutine中启动Accept
	errChan := make(chan error, 1)
	go func() {
		server.Accept(lis)
		errChan <- nil
	}()
	
	// 等待关闭信号或Accept错误
	select {
	case err := <-errChan:
		return err
	case <-server.ctx.Done():
		// 上下文被取消，开始关闭
		if server.gracefulManager != nil {
			server.gracefulManager.Shutdown()
			server.gracefulManager.Wait()
		}
		return server.ctx.Err()
	}
}

// 全局函数的优雅关闭支持

// Shutdown 关闭默认服务器
func Shutdown() {
	DefaultServer.Shutdown()
}

// ShutdownWithContext 使用上下文关闭默认服务器  
func ShutdownWithContext(ctx context.Context) error {
	return DefaultServer.ShutdownWithContext(ctx)
}

// Wait 等待默认服务器关闭完成
func Wait() {
	DefaultServer.Wait()
}

// IsShuttingDown 检查默认服务器是否正在关闭
func IsShuttingDown() bool {
	return DefaultServer.IsShuttingDown()
}

// GetGracefulStats 获取默认服务器的优雅关闭统计信息
func GetGracefulStats() *server.GracefulShutdownStats {
	return DefaultServer.GetGracefulStats()
}

// AcceptAndServe 使用默认服务器启动并处理优雅关闭
func AcceptAndServe(lis net.Listener) error {
	return DefaultServer.AcceptAndServe(lis)
}
