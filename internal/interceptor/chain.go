package interceptor

import (
	"context"
	"fmt"
	"reflect"
)

// CallInfo 调用信息
type CallInfo struct {
	Method   string                 // RPC方法名
	Peer     string                 // 对端地址
	Metadata map[string]interface{} // 元数据
}

// Invoker 表示下一个调用者（可以是下一个拦截器或最终的RPC处理器）
type Invoker func(ctx context.Context, req interface{}) (interface{}, error)

// UnaryServerInterceptor 一元服务端拦截器
type UnaryServerInterceptor func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error)

// UnaryClientInterceptor 一元客户端拦截器
type UnaryClientInterceptor func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error)

// InterceptorType 拦截器类型
type InterceptorType int

const (
	TypeLogging InterceptorType = iota
	TypeMetrics
	TypeRateLimit
	TypeCircuitBreaker
	TypeRetry
	TypeAuth
	TypeCustom
)

// String 返回拦截器类型的字符串表示
func (t InterceptorType) String() string {
	switch t {
	case TypeLogging:
		return "logging"
	case TypeMetrics:
		return "metrics"
	case TypeRateLimit:
		return "ratelimit"
	case TypeCircuitBreaker:
		return "circuitbreaker"
	case TypeRetry:
		return "retry"
	case TypeAuth:
		return "auth"
	case TypeCustom:
		return "custom"
	default:
		return "unknown"
	}
}

// InterceptorInfo 拦截器信息
type InterceptorInfo struct {
	Type     InterceptorType
	Name     string
	Priority int // 数值越小，优先级越高（越早执行）
}

// ServerInterceptorWrapper 服务端拦截器包装器
type ServerInterceptorWrapper struct {
	Info        InterceptorInfo
	Interceptor UnaryServerInterceptor
}

// ClientInterceptorWrapper 客户端拦截器包装器
type ClientInterceptorWrapper struct {
	Info        InterceptorInfo
	Interceptor UnaryClientInterceptor
}

// ChainConfig 拦截器链配置
type ChainConfig struct {
	// 是否启用默认拦截器顺序
	UseDefaultOrder bool
	// 自定义拦截器顺序（仅在UseDefaultOrder为false时生效）
	CustomOrder []InterceptorType
	// 禁用的拦截器类型
	DisabledTypes []InterceptorType
	// 是否启用调试模式
	Debug bool
}

// DefaultChainConfig 默认拦截器链配置
func DefaultChainConfig() *ChainConfig {
	return &ChainConfig{
		UseDefaultOrder: true,
		CustomOrder:     nil,
		DisabledTypes:   []InterceptorType{},
		Debug:           false,
	}
}

// ServerChain 服务端拦截器链
type ServerChain struct {
	config       *ChainConfig
	interceptors []ServerInterceptorWrapper
}

// NewServerChain 创建服务端拦截器链
func NewServerChain(config *ChainConfig) *ServerChain {
	if config == nil {
		config = DefaultChainConfig()
	}
	
	return &ServerChain{
		config:       config,
		interceptors: make([]ServerInterceptorWrapper, 0),
	}
}

// Add 添加服务端拦截器
func (sc *ServerChain) Add(info InterceptorInfo, interceptor UnaryServerInterceptor) *ServerChain {
	// 检查是否被禁用
	for _, disabled := range sc.config.DisabledTypes {
		if info.Type == disabled {
			if sc.config.Debug {
				fmt.Printf("拦截器 %s 已被禁用，跳过添加\n", info.Name)
			}
			return sc
		}
	}
	
	wrapper := ServerInterceptorWrapper{
		Info:        info,
		Interceptor: interceptor,
	}
	
	sc.interceptors = append(sc.interceptors, wrapper)
	
	if sc.config.Debug {
		fmt.Printf("添加服务端拦截器: %s (类型: %s, 优先级: %d)\n", 
			info.Name, info.Type.String(), info.Priority)
	}
	
	return sc
}

// Build 构建服务端拦截器链
func (sc *ServerChain) Build() UnaryServerInterceptor {
	if len(sc.interceptors) == 0 {
		// 没有拦截器，直接调用handler
		return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
			return handler(ctx, req)
		}
	}
	
	// 排序拦截器
	sc.sortInterceptors()
	
	if sc.config.Debug {
		fmt.Println("服务端拦截器执行顺序:")
		for i, wrapper := range sc.interceptors {
			fmt.Printf("%d. %s (类型: %s)\n", i+1, wrapper.Info.Name, wrapper.Info.Type.String())
		}
	}
	
	// 构建拦截器链
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		return sc.chainInvoker(0)(ctx, req, info, handler)
	}
}

// chainInvoker 创建链式调用器
func (sc *ServerChain) chainInvoker(index int) func(context.Context, interface{}, *CallInfo, Invoker) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		if index >= len(sc.interceptors) {
			// 到达链末尾，调用最终的handler
			return handler(ctx, req)
		}
		
		// 创建下一个调用器
		nextInvoker := func(ctx context.Context, req interface{}) (interface{}, error) {
			return sc.chainInvoker(index + 1)(ctx, req, info, handler)
		}
		
		// 调用当前拦截器
		return sc.interceptors[index].Interceptor(ctx, req, info, nextInvoker)
	}
}

// ClientChain 客户端拦截器链
type ClientChain struct {
	config       *ChainConfig
	interceptors []ClientInterceptorWrapper
}

// NewClientChain 创建客户端拦截器链
func NewClientChain(config *ChainConfig) *ClientChain {
	if config == nil {
		config = DefaultChainConfig()
	}
	
	return &ClientChain{
		config:       config,
		interceptors: make([]ClientInterceptorWrapper, 0),
	}
}

// Add 添加客户端拦截器
func (cc *ClientChain) Add(info InterceptorInfo, interceptor UnaryClientInterceptor) *ClientChain {
	// 检查是否被禁用
	for _, disabled := range cc.config.DisabledTypes {
		if info.Type == disabled {
			if cc.config.Debug {
				fmt.Printf("拦截器 %s 已被禁用，跳过添加\n", info.Name)
			}
			return cc
		}
	}
	
	wrapper := ClientInterceptorWrapper{
		Info:        info,
		Interceptor: interceptor,
	}
	
	cc.interceptors = append(cc.interceptors, wrapper)
	
	if cc.config.Debug {
		fmt.Printf("添加客户端拦截器: %s (类型: %s, 优先级: %d)\n", 
			info.Name, info.Type.String(), info.Priority)
	}
	
	return cc
}

// Build 构建客户端拦截器链
func (cc *ClientChain) Build() UnaryClientInterceptor {
	if len(cc.interceptors) == 0 {
		// 没有拦截器，直接调用invoker
		return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
			return invoker(ctx, req)
		}
	}
	
	// 排序拦截器
	cc.sortInterceptors()
	
	if cc.config.Debug {
		fmt.Println("客户端拦截器执行顺序:")
		for i, wrapper := range cc.interceptors {
			fmt.Printf("%d. %s (类型: %s)\n", i+1, wrapper.Info.Name, wrapper.Info.Type.String())
		}
	}
	
	// 构建拦截器链
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		return cc.chainInvoker(0)(ctx, req, info, invoker)
	}
}

// chainInvoker 创建链式调用器
func (cc *ClientChain) chainInvoker(index int) func(context.Context, interface{}, *CallInfo, Invoker) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		if index >= len(cc.interceptors) {
			// 到达链末尾，调用最终的invoker
			return invoker(ctx, req)
		}
		
		// 创建下一个调用器
		nextInvoker := func(ctx context.Context, req interface{}) (interface{}, error) {
			return cc.chainInvoker(index + 1)(ctx, req, info, invoker)
		}
		
		// 调用当前拦截器
		return cc.interceptors[index].Interceptor(ctx, req, info, nextInvoker)
	}
}

// sortInterceptors 对服务端拦截器进行排序
func (sc *ServerChain) sortInterceptors() {
	if sc.config.UseDefaultOrder {
		sc.sortByDefaultOrder()
	} else if len(sc.config.CustomOrder) > 0 {
		sc.sortByCustomOrder()
	} else {
		sc.sortByPriority()
	}
}

// sortInterceptors 对客户端拦截器进行排序
func (cc *ClientChain) sortInterceptors() {
	if cc.config.UseDefaultOrder {
		cc.sortByDefaultOrder()
	} else if len(cc.config.CustomOrder) > 0 {
		cc.sortByCustomOrder()
	} else {
		cc.sortByPriority()
	}
}

// getDefaultOrder 获取默认顺序：logging -> metrics -> rate_limit -> circuit_breaker -> retry -> auth
func getDefaultOrder() []InterceptorType {
	return []InterceptorType{
		TypeLogging,
		TypeMetrics,
		TypeRateLimit,
		TypeCircuitBreaker,
		TypeRetry,
		TypeAuth,
	}
}

// sortByDefaultOrder 按默认顺序排序服务端拦截器
func (sc *ServerChain) sortByDefaultOrder() {
	defaultOrder := getDefaultOrder()
	
	// 创建类型到优先级的映射
	typeToOrder := make(map[InterceptorType]int)
	for i, t := range defaultOrder {
		typeToOrder[t] = i
	}
	
	// 排序
	for i := 0; i < len(sc.interceptors); i++ {
		for j := i + 1; j < len(sc.interceptors); j++ {
			orderI := typeToOrder[sc.interceptors[i].Info.Type]
			orderJ := typeToOrder[sc.interceptors[j].Info.Type]
			
			// 如果类型不在默认顺序中，放到最后
			if _, exists := typeToOrder[sc.interceptors[i].Info.Type]; !exists {
				orderI = 1000
			}
			if _, exists := typeToOrder[sc.interceptors[j].Info.Type]; !exists {
				orderJ = 1000
			}
			
			if orderI > orderJ {
				sc.interceptors[i], sc.interceptors[j] = sc.interceptors[j], sc.interceptors[i]
			}
		}
	}
}

// sortByDefaultOrder 按默认顺序排序客户端拦截器
func (cc *ClientChain) sortByDefaultOrder() {
	defaultOrder := getDefaultOrder()
	
	// 创建类型到优先级的映射
	typeToOrder := make(map[InterceptorType]int)
	for i, t := range defaultOrder {
		typeToOrder[t] = i
	}
	
	// 排序
	for i := 0; i < len(cc.interceptors); i++ {
		for j := i + 1; j < len(cc.interceptors); j++ {
			orderI := typeToOrder[cc.interceptors[i].Info.Type]
			orderJ := typeToOrder[cc.interceptors[j].Info.Type]
			
			// 如果类型不在默认顺序中，放到最后
			if _, exists := typeToOrder[cc.interceptors[i].Info.Type]; !exists {
				orderI = 1000
			}
			if _, exists := typeToOrder[cc.interceptors[j].Info.Type]; !exists {
				orderJ = 1000
			}
			
			if orderI > orderJ {
				cc.interceptors[i], cc.interceptors[j] = cc.interceptors[j], cc.interceptors[i]
			}
		}
	}
}

// sortByCustomOrder 按自定义顺序排序服务端拦截器
func (sc *ServerChain) sortByCustomOrder() {
	// 创建类型到优先级的映射
	typeToOrder := make(map[InterceptorType]int)
	for i, t := range sc.config.CustomOrder {
		typeToOrder[t] = i
	}
	
	// 排序
	for i := 0; i < len(sc.interceptors); i++ {
		for j := i + 1; j < len(sc.interceptors); j++ {
			orderI := typeToOrder[sc.interceptors[i].Info.Type]
			orderJ := typeToOrder[sc.interceptors[j].Info.Type]
			
			// 如果类型不在自定义顺序中，按优先级排序
			if _, exists := typeToOrder[sc.interceptors[i].Info.Type]; !exists {
				orderI = sc.interceptors[i].Info.Priority + 1000
			}
			if _, exists := typeToOrder[sc.interceptors[j].Info.Type]; !exists {
				orderJ = sc.interceptors[j].Info.Priority + 1000
			}
			
			if orderI > orderJ {
				sc.interceptors[i], sc.interceptors[j] = sc.interceptors[j], sc.interceptors[i]
			}
		}
	}
}

// sortByCustomOrder 按自定义顺序排序客户端拦截器
func (cc *ClientChain) sortByCustomOrder() {
	// 创建类型到优先级的映射
	typeToOrder := make(map[InterceptorType]int)
	for i, t := range cc.config.CustomOrder {
		typeToOrder[t] = i
	}
	
	// 排序
	for i := 0; i < len(cc.interceptors); i++ {
		for j := i + 1; j < len(cc.interceptors); j++ {
			orderI := typeToOrder[cc.interceptors[i].Info.Type]
			orderJ := typeToOrder[cc.interceptors[j].Info.Type]
			
			// 如果类型不在自定义顺序中，按优先级排序
			if _, exists := typeToOrder[cc.interceptors[i].Info.Type]; !exists {
				orderI = cc.interceptors[i].Info.Priority + 1000
			}
			if _, exists := typeToOrder[cc.interceptors[j].Info.Type]; !exists {
				orderJ = cc.interceptors[j].Info.Priority + 1000
			}
			
			if orderI > orderJ {
				cc.interceptors[i], cc.interceptors[j] = cc.interceptors[j], cc.interceptors[i]
			}
		}
	}
}

// sortByPriority 按优先级排序服务端拦截器
func (sc *ServerChain) sortByPriority() {
	for i := 0; i < len(sc.interceptors); i++ {
		for j := i + 1; j < len(sc.interceptors); j++ {
			if sc.interceptors[i].Info.Priority > sc.interceptors[j].Info.Priority {
				sc.interceptors[i], sc.interceptors[j] = sc.interceptors[j], sc.interceptors[i]
			}
		}
	}
}

// sortByPriority 按优先级排序客户端拦截器
func (cc *ClientChain) sortByPriority() {
	for i := 0; i < len(cc.interceptors); i++ {
		for j := i + 1; j < len(cc.interceptors); j++ {
			if cc.interceptors[i].Info.Priority > cc.interceptors[j].Info.Priority {
				cc.interceptors[i], cc.interceptors[j] = cc.interceptors[j], cc.interceptors[i]
			}
		}
	}
}

// GetInterceptorInfos 获取服务端拦截器信息列表
func (sc *ServerChain) GetInterceptorInfos() []InterceptorInfo {
	infos := make([]InterceptorInfo, len(sc.interceptors))
	for i, wrapper := range sc.interceptors {
		infos[i] = wrapper.Info
	}
	return infos
}

// GetInterceptorInfos 获取客户端拦截器信息列表
func (cc *ClientChain) GetInterceptorInfos() []InterceptorInfo {
	infos := make([]InterceptorInfo, len(cc.interceptors))
	for i, wrapper := range cc.interceptors {
		infos[i] = wrapper.Info
	}
	return infos
}

// Builder 拦截器链构建器
type Builder struct {
	serverChain *ServerChain
	clientChain *ClientChain
}

// NewBuilder 创建拦截器链构建器
func NewBuilder(config *ChainConfig) *Builder {
	return &Builder{
		serverChain: NewServerChain(config),
		clientChain: NewClientChain(config),
	}
}

// AddServerInterceptor 添加服务端拦截器
func (b *Builder) AddServerInterceptor(info InterceptorInfo, interceptor UnaryServerInterceptor) *Builder {
	b.serverChain.Add(info, interceptor)
	return b
}

// AddClientInterceptor 添加客户端拦截器
func (b *Builder) AddClientInterceptor(info InterceptorInfo, interceptor UnaryClientInterceptor) *Builder {
	b.clientChain.Add(info, interceptor)
	return b
}

// BuildServer 构建服务端拦截器链
func (b *Builder) BuildServer() UnaryServerInterceptor {
	return b.serverChain.Build()
}

// BuildClient 构建客户端拦截器链
func (b *Builder) BuildClient() UnaryClientInterceptor {
	return b.clientChain.Build()
}

// GetServerChain 获取服务端拦截器链
func (b *Builder) GetServerChain() *ServerChain {
	return b.serverChain
}

// GetClientChain 获取客户端拦截器链
func (b *Builder) GetClientChain() *ClientChain {
	return b.clientChain
}

// 工具函数

// GetRequestType 获取请求类型名称
func GetRequestType(req interface{}) string {
	if req == nil {
		return "nil"
	}
	
	t := reflect.TypeOf(req)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	
	if t.PkgPath() == "" {
		return t.Name()
	}
	
	return t.PkgPath() + "." + t.Name()
}

// GetResponseType 获取响应类型名称
func GetResponseType(resp interface{}) string {
	return GetRequestType(resp) // 复用相同逻辑
}

// 向后兼容的旧接口（保持原有接口不变）

// Interceptor defines the interface for interceptors
type Interceptor interface {
	Intercept() error
}

// Chain manages the interceptor chain (向后兼容)
type Chain struct {
	interceptors []Interceptor
}

// NewChain creates a new interceptor chain (向后兼容)
func NewChain(interceptors ...Interceptor) *Chain {
	return &Chain{
		interceptors: interceptors,
	}
}

// Execute runs all interceptors in the chain (向后兼容)
func (c *Chain) Execute() error {
	for _, interceptor := range c.interceptors {
		if err := interceptor.Intercept(); err != nil {
			return err
		}
	}
	return nil
}