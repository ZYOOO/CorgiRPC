package codec

import (
	"bufio"        // 提供带缓冲的 I/O，减少系统调用次数
	"encoding/gob" // Go 标准库的 gob 序列化编码器/解码器
	"io"           // 提供 ReadWriteCloser 接口
	"log"
)

// GobCodec 实现了 Codec 接口，负责使用 gob 进行序列化与反序列化
type GobCodec struct {
	conn io.ReadWriteCloser // 底层网络连接（既可读也可写）
	buf  *bufio.Writer      // 带缓冲的写入器，减少频繁写系统调用
	dec  *gob.Decoder       // gob 解码器，用于反序列化数据
	enc  *gob.Encoder       // gob 编码器，用于序列化数据
}

// 编译期断言：确保 GobCodec 实现了 Codec 接口
var _ Codec = (*GobCodec)(nil)

// NewGobCodec 构造函数：基于连接创建 GobCodec 实例
func NewGobCodec(conn io.ReadWriteCloser) Codec {
	buf := bufio.NewWriter(conn)
	return &GobCodec{
		conn: conn,
		buf:  buf,
		dec:  gob.NewDecoder(conn),
		enc:  gob.NewEncoder(buf),
	}
}

// ReadHeader 解码请求/响应头部
func (c *GobCodec) ReadHeader(h *Header) error {
	return c.dec.Decode(h)
}

// ReadBody 解码请求/响应体
func (c *GobCodec) ReadBody(body interface{}) error {
	return c.dec.Decode(body)
}

// Write 编码并写入请求/响应（包括 header 和 body）
func (c *GobCodec) Write(h *Header, body interface{}) (err error) {
	defer func() {
		// 无论成功与否，最后都要 flush 缓冲
		_ = c.buf.Flush()
		// 如果出错，关闭连接，避免脏数据继续传输
		if err != nil {
			_ = c.Close()
		}
	}()
	// 先写 header
	if err = c.enc.Encode(h); err != nil {
		log.Println("gob error encoding header:", err)
		return
	}
	// 再写 body
	if err = c.enc.Encode(body); err != nil {
		log.Println("gob error encoding body:", err)
		return
	}
	return
}

// Close 关闭底层连接
func (c *GobCodec) Close() error {
	return c.conn.Close()
}
