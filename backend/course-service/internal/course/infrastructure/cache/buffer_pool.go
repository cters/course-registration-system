package cache

import (
	"bytes"
	"sync"
)

const MaxPooledBufferSize = 64 * 1024

var byteBufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

func AcquireBuffer() *bytes.Buffer {
	buf := byteBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

func ReleaseBuffer(buf *bytes.Buffer) {
	if buf.Cap() > MaxPooledBufferSize {
		return
	}
	byteBufferPool.Put(buf)
}
