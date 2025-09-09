package corgirpc

import (
	"go/ast"      // 用于处理 Go 源代码的抽象语法树（AST）
	"log"         // 用于日志输出
	"reflect"     // 用于反射操作
	"sync/atomic" // 用于原子操作，保证并发环境下的操作安全
)

// methodType 表示一个 RPC 方法的类型信息
type methodType struct {
	method    reflect.Method // 反射获取的实际方法
	ArgType   reflect.Type   // 方法第一个参数的类型（通常是 args）
	ReplyType reflect.Type   // 方法第二个参数的类型（通常是 reply）
	numCalls  uint64         // 该方法被调用的次数
}

// NumCalls 返回该方法被调用的次数
func (m *methodType) NumCalls() uint64 {
	return atomic.LoadUint64(&m.numCalls) // 使用原子操作获取调用次数
}

// newArgv 创建一个新的请求参数的反射值
func (m *methodType) newArgv() reflect.Value {
	var argv reflect.Value
	// 如果方法的第一个参数是指针类型
	if m.ArgType.Kind() == reflect.Ptr {
		argv = reflect.New(m.ArgType.Elem()) // 创建指向该类型的指针
	} else {
		argv = reflect.New(m.ArgType).Elem() // 创建该类型的值（不是指针）
	}
	// 打印参数的类型，用于调试
	log.Printf("newArgv for method: %s, ArgType: %s\n", m.method.Name, m.ArgType)
	return argv
}

// newReplyv 创建一个新的返回值的反射值
func (m *methodType) newReplyv() reflect.Value {
	// 返回值必须是指针类型
	replyv := reflect.New(m.ReplyType.Elem())
	// 如果是 map 或 slice，需要初始化，否则调用方法时会报错
	switch m.ReplyType.Elem().Kind() {
	case reflect.Map:
		replyv.Elem().Set(reflect.MakeMap(m.ReplyType.Elem())) // 初始化 map 类型
	case reflect.Slice:
		replyv.Elem().Set(reflect.MakeSlice(m.ReplyType.Elem(), 0, 0)) // 初始化 slice 类型
	}
	// 打印返回值类型，用于调试
	log.Printf("newReplyv for method: %s, ReplyType: %s\n", m.method.Name, m.ReplyType)
	return replyv
}

// service 表示一个 RPC 服务，包含该服务的方法和相关信息
type service struct {
	name   string                 // 服务名
	typ    reflect.Type           // 服务类型（结构体的类型）
	rcvr   reflect.Value          // 服务实例（结构体实例）
	method map[string]*methodType // 方法名到方法类型的映射
}

// newService 创建一个新的 RPC 服务实例
func newService(rcvr interface{}) *service {
	// 创建一个新的 service 实例
	s := new(service)
	s.rcvr = reflect.ValueOf(rcvr)                  // 获取服务实例的反射值
	s.name = reflect.Indirect(s.rcvr).Type().Name() // 获取服务的名称
	s.typ = reflect.TypeOf(rcvr)                    // 获取服务的类型
	// 如果服务名不可导出（首字母小写），则打印错误并退出
	if !ast.IsExported(s.name) {
		log.Fatalf("rpc server: %s is not a valid service name", s.name)
	}
	// 注册服务中的方法
	s.registerMethods()
	return s
}

// registerMethods 注册服务中的方法
func (s *service) registerMethods() {
	s.method = make(map[string]*methodType) // 初始化方法映射表
	// 遍历服务类型中的所有方法
	for i := 0; i < s.typ.NumMethod(); i++ {
		method := s.typ.Method(i) // 获取方法的反射信息
		mType := method.Type      // 获取方法的类型（包括参数和返回类型）

		// 检查方法的入参和出参数量是否符合标准（有接收者、args 和 reply）
		// 1. 方法的入参应该是 3 个（接收者、args、reply）
		// 2. 方法的出参应该是 1 个（error）
		if mType.NumIn() != 3 || mType.NumOut() != 1 {
			continue
		}
		// 检查方法的返回值是否为 error 类型
		if mType.Out(0) != reflect.TypeOf((*error)(nil)).Elem() {
			continue
		}
		// 获取参数类型和返回值类型
		argType, replyType := mType.In(1), mType.In(2)
		// 检查参数类型和返回值类型是否为可导出类型（或者是内置类型）
		if !isExportedOrBuiltinType(argType) || !isExportedOrBuiltinType(replyType) {
			continue
		}
		// 将方法注册到 service 的 method 映射中
		s.method[method.Name] = &methodType{
			method:    method,    // 方法的反射信息
			ArgType:   argType,   // 参数类型
			ReplyType: replyType, // 返回类型
		}
		// 打印注册的信息
		log.Printf("rpc server: register %s.%s, ArgType: %s, ReplyType: %s\n", s.name, method.Name, argType, replyType)
	}
}

// isExportedOrBuiltinType 判断类型是否为可导出类型或内置类型
func isExportedOrBuiltinType(t reflect.Type) bool {
	// 如果是导出类型（首字母大写）或者是内置类型（没有包路径）
	return ast.IsExported(t.Name()) || t.PkgPath() == ""
}

// call 调用方法
func (s *service) call(m *methodType, argv, replyv reflect.Value) error {
	// 增加该方法的调用次数
	atomic.AddUint64(&m.numCalls, 1)
	// 获取方法的反射函数
	f := m.method.Func
	// 打印调用信息
	log.Printf("Calling method: %s with Arg: %v and Reply: %v\n", m.method.Name, argv.Interface(), replyv.Interface())
	// 执行方法，传入接收者、参数和返回值
	returnValues := f.Call([]reflect.Value{s.rcvr, argv, replyv})
	// 如果返回值中有 error，则返回该错误
	if errInter := returnValues[0].Interface(); errInter != nil {
		return errInter.(error)
	}
	// 返回 nil 表示成功
	return nil
}
