package main

import (
	"encoding/json"
	"io"
)

// MyCodec is an example dynamic codec plugin
type MyCodec struct {
	conn io.ReadWriteCloser
}

// Header represents the RPC header
type Header struct {
	ServiceMethod string
	Seq           uint64
	Error         string
}

// NewMyCodec creates a new instance of MyCodec
func NewMyCodec(conn io.ReadWriteCloser) *MyCodec {
	return &MyCodec{conn: conn}
}

// ReadHeader reads the request header
func (c *MyCodec) ReadHeader(h *Header) error {
	decoder := json.NewDecoder(c.conn)
	return decoder.Decode(h)
}

// ReadBody reads the request body
func (c *MyCodec) ReadBody(body interface{}) error {
	decoder := json.NewDecoder(c.conn)
	return decoder.Decode(body)
}

// Write encodes and writes the response
func (c *MyCodec) Write(h *Header, body interface{}) error {
	encoder := json.NewEncoder(c.conn)
	
	if err := encoder.Encode(h); err != nil {
		return err
	}
	
	return encoder.Encode(body)
}

// Close closes the codec
func (c *MyCodec) Close() error {
	return c.conn.Close()
}

// CreateCodec is the plugin entry point
func CreateCodec(conn io.ReadWriteCloser) interface{} {
	return NewMyCodec(conn)
}

// This is required for Go plugins - there must be a main function
func main() {}

// Export the symbol for plugin loading
var Codec = CreateCodec