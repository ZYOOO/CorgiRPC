package codec

import (
	"errors"
	"io"
)

// ProtobufCodec implements protobuf encoding/decoding
type ProtobufCodec struct {
	conn io.ReadWriteCloser
}

// NewProtobufCodec creates a new protobuf codec
func NewProtobufCodec(conn io.ReadWriteCloser) Codec {
	return &ProtobufCodec{conn: conn}
}

// ReadHeader reads the request header
func (c *ProtobufCodec) ReadHeader(h *Header) error {
	// TODO: Implement protobuf header reading
	return errors.New("protobuf codec not implemented")
}

// ReadBody reads the request body
func (c *ProtobufCodec) ReadBody(body interface{}) error {
	// TODO: Implement protobuf body reading
	return errors.New("protobuf codec not implemented")
}

// Write encodes and writes the response
func (c *ProtobufCodec) Write(h *Header, body interface{}) error {
	// TODO: Implement protobuf writing
	return errors.New("protobuf codec not implemented")
}

// Close closes the codec
func (c *ProtobufCodec) Close() error {
	return c.conn.Close()
}