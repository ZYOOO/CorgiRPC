package transport

import (
	"encoding/binary"
	"fmt"
	"io"
)

// 帧协议常量
const (
	// MagicNumber 协议魔数，用于识别CorgiRPC协议
	MagicNumber = uint32(0x434F5247) // "CORG" in ASCII
	
	// 当前协议版本
	ProtocolVersion = uint8(1)
	
	// 帧头大小：magic(4) + version(1) + flags(1) + reqID(4) + length(4) = 14字节
	FrameHeaderSize = 14
	
	// 最大帧大小（16MB）
	MaxFrameSize = 16 * 1024 * 1024
)

// 序列化类型标志位
const (
	SerializationGob     = uint8(0x00) // Gob序列化
	SerializationJSON    = uint8(0x01) // JSON序列化
	SerializationMsgPack = uint8(0x02) // MessagePack序列化
	SerializationProtobuf = uint8(0x03) // Protobuf序列化
	SerializationMask    = uint8(0x0F) // 序列化类型掩码（低4位）
)

// 压缩类型标志位
const (
	CompressionNone   = uint8(0x00) // 无压缩
	CompressionGzip   = uint8(0x10) // Gzip压缩
	CompressionSnappy = uint8(0x20) // Snappy压缩
	CompressionMask   = uint8(0xF0) // 压缩类型掩码（高4位）
)

// 特性标志位（预留用于握手和特性协商）
const (
	FeatureHeartbeat  = uint8(0x01) // 支持心跳
	FeaturePipelining = uint8(0x02) // 支持流水线
	FeatureStreaming  = uint8(0x04) // 支持流式传输
)

// FrameType 帧类型
type FrameType uint8

const (
	FrameTypeRequest   FrameType = 0x01 // 请求帧
	FrameTypeResponse  FrameType = 0x02 // 响应帧
	FrameTypeHeartbeat FrameType = 0x03 // 心跳帧
	FrameTypeError     FrameType = 0x04 // 错误帧
)

// FrameHeader 帧头结构
type FrameHeader struct {
	Magic     uint32    // 协议魔数
	Version   uint8     // 协议版本
	Flags     uint8     // 标志位：高4位压缩类型，低4位序列化类型
	RequestID uint32    // 请求ID，用于多路复用
	Length    uint32    // 帧体长度
}

// Frame 完整的帧结构
type Frame struct {
	Header FrameHeader // 帧头
	Body   []byte      // 帧体数据
}

// NewFrameHeader 创建新的帧头
func NewFrameHeader(requestID uint32, bodyLength uint32) *FrameHeader {
	return &FrameHeader{
		Magic:     MagicNumber,
		Version:   ProtocolVersion,
		Flags:     SerializationGob | CompressionNone, // 默认使用Gob序列化，无压缩
		RequestID: requestID,
		Length:    bodyLength,
	}
}

// NewFrame 创建新帧
func NewFrame(requestID uint32, body []byte) *Frame {
	return &Frame{
		Header: *NewFrameHeader(requestID, uint32(len(body))),
		Body:   body,
	}
}

// SetSerialization 设置序列化类型
func (h *FrameHeader) SetSerialization(serType uint8) {
	h.Flags = (h.Flags & CompressionMask) | (serType & SerializationMask)
}

// GetSerialization 获取序列化类型
func (h *FrameHeader) GetSerialization() uint8 {
	return h.Flags & SerializationMask
}

// SetCompression 设置压缩类型
func (h *FrameHeader) SetCompression(compType uint8) {
	h.Flags = (h.Flags & SerializationMask) | (compType & CompressionMask)
}

// GetCompression 获取压缩类型
func (h *FrameHeader) GetCompression() uint8 {
	return h.Flags & CompressionMask
}

// IsValid 验证帧头是否有效
func (h *FrameHeader) IsValid() error {
	if h.Magic != MagicNumber {
		return fmt.Errorf("无效的魔数: 0x%08X, 期望: 0x%08X", h.Magic, MagicNumber)
	}
	
	if h.Version != ProtocolVersion {
		return fmt.Errorf("不支持的协议版本: %d, 期望: %d", h.Version, ProtocolVersion)
	}
	
	if h.Length > MaxFrameSize {
		return fmt.Errorf("帧大小过大: %d bytes, 最大允许: %d bytes", h.Length, MaxFrameSize)
	}
	
	return nil
}

// WriteTo 将帧头写入Writer
func (h *FrameHeader) WriteTo(w io.Writer) error {
	buf := make([]byte, FrameHeaderSize)
	
	binary.BigEndian.PutUint32(buf[0:4], h.Magic)
	buf[4] = h.Version
	buf[5] = h.Flags
	binary.BigEndian.PutUint32(buf[6:10], h.RequestID)
	binary.BigEndian.PutUint32(buf[10:14], h.Length)
	
	_, err := w.Write(buf)
	return err
}

// ReadFrom 从Reader读取帧头
func (h *FrameHeader) ReadFrom(r io.Reader) error {
	buf := make([]byte, FrameHeaderSize)
	
	_, err := io.ReadFull(r, buf)
	if err != nil {
		return fmt.Errorf("读取帧头失败: %w", err)
	}
	
	h.Magic = binary.BigEndian.Uint32(buf[0:4])
	h.Version = buf[4]
	h.Flags = buf[5]
	h.RequestID = binary.BigEndian.Uint32(buf[6:10])
	h.Length = binary.BigEndian.Uint32(buf[10:14])
	
	return h.IsValid()
}

// WriteTo 将完整帧写入Writer
func (f *Frame) WriteTo(w io.Writer) error {
	// 更新帧体长度
	f.Header.Length = uint32(len(f.Body))
	
	// 写入帧头
	if err := f.Header.WriteTo(w); err != nil {
		return fmt.Errorf("写入帧头失败: %w", err)
	}
	
	// 写入帧体
	if len(f.Body) > 0 {
		_, err := w.Write(f.Body)
		if err != nil {
			return fmt.Errorf("写入帧体失败: %w", err)
		}
	}
	
	return nil
}

// ReadFrom 从Reader读取完整帧
func (f *Frame) ReadFrom(r io.Reader) error {
	// 读取帧头
	if err := f.Header.ReadFrom(r); err != nil {
		return err
	}
	
	// 读取帧体
	if f.Header.Length > 0 {
		f.Body = make([]byte, f.Header.Length)
		_, err := io.ReadFull(r, f.Body)
		if err != nil {
			return fmt.Errorf("读取帧体失败: %w", err)
		}
	} else {
		f.Body = nil
	}
	
	return nil
}

// String 返回帧头的字符串表示
func (h *FrameHeader) String() string {
	return fmt.Sprintf("FrameHeader{Magic:0x%08X, Version:%d, Flags:0x%02X, RequestID:%d, Length:%d}",
		h.Magic, h.Version, h.Flags, h.RequestID, h.Length)
}

// String 返回帧的字符串表示
func (f *Frame) String() string {
	return fmt.Sprintf("Frame{Header:%s, BodyLen:%d}",
		f.Header.String(), len(f.Body))
}

// FrameCodec 帧编解码器接口
type FrameCodec interface {
	// WriteFrame 写入帧
	WriteFrame(frame *Frame) error
	
	// ReadFrame 读取帧
	ReadFrame() (*Frame, error)
	
	// Close 关闭编解码器
	Close() error
}

// StreamFrameCodec 基于流的帧编解码器
type StreamFrameCodec struct {
	reader io.Reader
	writer io.Writer
	closer io.Closer
}

// NewStreamFrameCodec 创建基于流的帧编解码器
func NewStreamFrameCodec(rwc io.ReadWriteCloser) *StreamFrameCodec {
	return &StreamFrameCodec{
		reader: rwc,
		writer: rwc,
		closer: rwc,
	}
}

// WriteFrame 实现FrameCodec接口
func (c *StreamFrameCodec) WriteFrame(frame *Frame) error {
	return frame.WriteTo(c.writer)
}

// ReadFrame 实现FrameCodec接口
func (c *StreamFrameCodec) ReadFrame() (*Frame, error) {
	frame := &Frame{}
	err := frame.ReadFrom(c.reader)
	if err != nil {
		return nil, err
	}
	return frame, nil
}

// Close 实现FrameCodec接口
func (c *StreamFrameCodec) Close() error {
	if c.closer != nil {
		return c.closer.Close()
	}
	return nil
}

// HeartbeatFrame 创建心跳帧
func HeartbeatFrame(requestID uint32) *Frame {
	header := NewFrameHeader(requestID, 0)
	return &Frame{
		Header: *header,
		Body:   nil,
	}
}

// ErrorFrame 创建错误帧
func ErrorFrame(requestID uint32, errMsg string) *Frame {
	body := []byte(errMsg)
	header := NewFrameHeader(requestID, uint32(len(body)))
	return &Frame{
		Header: *header,
		Body:   body,
	}
}

// 兼容旧的API - WriteFrame 函数
func WriteFrame(w io.Writer, frame *Frame) error {
	return frame.WriteTo(w)
}

// 兼容旧的API - ReadFrame 函数
func ReadFrame(r io.Reader) (*Frame, error) {
	frame := &Frame{}
	err := frame.ReadFrom(r)
	if err != nil {
		return nil, err
	}
	return frame, nil
}