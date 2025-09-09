package codec

import (
	"errors"
	"io"
)

// MsgPackCodec implements MessagePack encoding/decoding
type MsgPackCodec struct {
	conn io.ReadWriteCloser
}

// NewMsgPackCodec creates a new MessagePack codec
func NewMsgPackCodec(conn io.ReadWriteCloser) Codec {
	return &MsgPackCodec{conn: conn}
}

// ReadHeader reads the request header
func (c *MsgPackCodec) ReadHeader(h *Header) error {
	// TODO: Implement msgpack header reading
	return errors.New("msgpack codec not implemented")
}

// ReadBody reads the request body
func (c *MsgPackCodec) ReadBody(body interface{}) error {
	// TODO: Implement msgpack body reading
	return errors.New("msgpack codec not implemented")
}

// Write encodes and writes the response
func (c *MsgPackCodec) Write(h *Header, body interface{}) error {
	// TODO: Implement msgpack writing
	return errors.New("msgpack codec not implemented")
}

// Close closes the codec
func (c *MsgPackCodec) Close() error {
	return c.conn.Close()
}