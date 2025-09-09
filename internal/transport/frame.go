package transport

import (
	"encoding/binary"
	"io"
)

// Frame represents a transport frame
type Frame struct {
	Header []byte
	Body   []byte
}

// WriteFrame writes a frame to the writer
func WriteFrame(w io.Writer, frame *Frame) error {
	// Write frame length
	length := uint32(len(frame.Header) + len(frame.Body))
	if err := binary.Write(w, binary.BigEndian, length); err != nil {
		return err
	}
	
	// Write header
	if _, err := w.Write(frame.Header); err != nil {
		return err
	}
	
	// Write body
	if _, err := w.Write(frame.Body); err != nil {
		return err
	}
	
	return nil
}

// ReadFrame reads a frame from the reader
func ReadFrame(r io.Reader) (*Frame, error) {
	// Read frame length
	var length uint32
	if err := binary.Read(r, binary.BigEndian, &length); err != nil {
		return nil, err
	}
	
	// Read frame data
	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}
	
	return &Frame{Body: data}, nil
}