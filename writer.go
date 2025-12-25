package buffer

import (
	"bytes"
	"math"
)

type writer struct {
	*bytes.Buffer
}

func (w *writer) WriteBool(val bool) {
	if val {
		w.WriteUint8(1)
	} else {
		w.WriteUint8(0)
	}
}
func (w *writer) WriteInt8(val int8) {
	w.WriteUint8(uint8(val))
}

func (w *writer) WriteInt16(val int16) {
	w.WriteUint16(uint16(val))
}

func (w *writer) WriteInt32(val int32) {
	w.WriteUint32(uint32(val))
}

func (w *writer) WriteInt64(val int64) {
	w.WriteUint64(uint64(val))
}

func (w *writer) WriteUint8(val uint8) {
	w.WriteByte(val)
}

func (w *writer) WriteUint16(val uint16) {
	w.Write([]byte{uint8(val >> 8), uint8(val)})
}

func (w *writer) WriteUint32(val uint32) {
	w.Write([]byte{uint8(val >> 24), uint8(val >> 16), uint8(val >> 8), uint8(val)})
}

func (w *writer) WriteUint64(val uint64) {
	w.Write([]byte{uint8(val >> 56), uint8(val >> 48), uint8(val >> 40), uint8(val >> 32), uint8(val >> 24), uint8(val >> 16), uint8(val >> 8), uint8(val)})
}

func (w *writer) WriteInt(val int64) {
	uval := uint64(val) << 1
	if val < 0 {
		uval = ^uval
	}
	w.WriteUint(uval)
}

func (w *writer) WriteUint(val uint64) {
	for val >= 0x80 {
		w.WriteByte(byte(val) | 0x80)
		val >>= 7
	}
	w.WriteByte(byte(val))
}

func (w *writer) WriteFloat32(val float32) {
	w.WriteUint32(math.Float32bits(val))
}

func (w *writer) WriteFloat64(val float64) {
	w.WriteUint64(math.Float64bits(val))
}

func (w *writer) WriteString(val string) {
	w.WriteUint(uint64(len(val)))
	w.WriteBytes([]byte(val))
}

func (w *writer) WriteBytes(val []byte) {
	w.Write(val)
}

func NewWriter(buffer *bytes.Buffer) IWriter {
	return &writer{buffer}
}
