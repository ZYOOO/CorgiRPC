package codec

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
)

// JsonCodec 使用 JSON 进行序列化/反序列化，实现 Codec 接口
type JsonCodec struct {
	conn io.ReadWriteCloser // 底层连接
	buf  *bufio.Writer      // 带缓冲写
	dec  *json.Decoder      // JSON 解码器
	enc  *json.Encoder      // JSON 编码器
}

var _ Codec = (*JsonCodec)(nil)

// NewJsonCodec 构造函数
func NewJsonCodec(conn io.ReadWriteCloser) Codec {
	buf := bufio.NewWriter(conn)
	return &JsonCodec{
		conn: conn,
		buf:  buf,
		dec:  json.NewDecoder(conn),
		enc:  json.NewEncoder(buf),
	}
}

// ReadHeader 解码 header
func (c *JsonCodec) ReadHeader(h *Header) error {
	return c.dec.Decode(h)
}

// ReadBody 解码 body
func (c *JsonCodec) ReadBody(body interface{}) error {
	return c.dec.Decode(body)
}

// Write 编码并写入 header + body
func (c *JsonCodec) Write(h *Header, body interface{}) (err error) {
	defer func() {
		_ = c.buf.Flush()
		if err != nil {
			_ = c.Close()
		}
	}()
	if err = c.enc.Encode(h); err != nil {
		log.Println("json error encoding header:", err)
		return
	}
	if err = c.enc.Encode(body); err != nil {
		log.Println("json error encoding body:", err)
		return
	}
	return
}

// Close 关闭连接
func (c *JsonCodec) Close() error {
	return c.conn.Close()
}
