package myInterface

import "io"

// Simple type with content field
type StringRW struct {
	content string
}

// `Read` method for `io.Reader` interface
func (srw *StringRW) Read(p []byte) (int, error) {
	n := copy(p, srw.content)
	return n, io.EOF
}

// `Write` method for `io.Writer` interface
func (srw *StringRW) Write(p []byte) (int, error) {
	srw.content += string(p)
	return len(p), nil
}
