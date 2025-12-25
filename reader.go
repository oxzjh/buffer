package buffer

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
)

type reader struct {
	*bytes.Reader
}

func (r *reader) ReadBool() (bool, error) {
	val, err := r.ReadUint8()
	if err != nil {
		return false, err
	}
	return val != 0, nil
}

func (r *reader) ReadInt8() (int8, error) {
	val, err := r.ReadUint8()
	if err != nil {
		return 0, err
	}
	return int8(val), nil
}

func (r *reader) ReadInt16() (int16, error) {
	val, err := r.ReadUint16()
	if err != nil {
		return 0, err
	}
	return int16(val), nil
}

func (r *reader) ReadInt32() (int32, error) {
	val, err := r.ReadUint32()
	if err != nil {
		return 0, err
	}
	return int32(val), nil
}

func (r *reader) ReadInt64() (int64, error) {
	val, err := r.ReadUint64()
	if err != nil {
		return 0, err
	}
	return int64(val), nil
}

func (r *reader) ReadUint8() (uint8, error) {
	return r.ReadByte()
}

func (r *reader) ReadUint16() (uint16, error) {
	b := make([]byte, 2)
	if _, err := io.ReadFull(r, b); err != nil {
		return 0, err
	}
	return uint16(b[0])<<8 | uint16(b[1]), nil
}

func (r *reader) ReadUint32() (uint32, error) {
	b := make([]byte, 4)
	if _, err := io.ReadFull(r, b); err != nil {
		return 0, err
	}
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]), nil
}

func (r *reader) ReadUint64() (uint64, error) {
	b := make([]byte, 8)
	if _, err := io.ReadFull(r, b); err != nil {
		return 0, err
	}
	return uint64(b[0])<<56 | uint64(b[1])<<48 | uint64(b[2])<<40 | uint64(b[3])<<32 | uint64(b[4])<<24 | uint64(b[5])<<16 | uint64(b[6])<<8 | uint64(b[7]), nil
}

func (r *reader) ReadInt() (int64, error) {
	val, err := binary.ReadVarint(r)
	if err != nil {
		return 0, err
	}
	return val, nil
}

func (r *reader) ReadUint() (uint64, error) {
	val, err := binary.ReadUvarint(r)
	if err != nil {
		return 0, err
	}
	return val, nil
}

func (r *reader) ReadFloat32() (float32, error) {
	val, err := r.ReadUint32()
	if err != nil {
		return 0, nil
	}
	return math.Float32frombits(val), nil
}

func (r *reader) ReadFloat64() (float64, error) {
	val, err := r.ReadUint64()
	if err != nil {
		return 0, nil
	}
	return math.Float64frombits(val), nil
}

func (r *reader) ReadString() (string, error) {
	size, err := r.ReadUint()
	if err != nil {
		return "", err
	}
	b, err := r.ReadBytes(size)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (r *reader) ReadBytes(size uint64) ([]byte, error) {
	b := make([]byte, size)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, err
	}
	return b, nil
}

func NewReader(b []byte) IReader {
	return &reader{bytes.NewReader(b)}
}
