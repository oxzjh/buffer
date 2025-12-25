package buffer

import "io"

type IReader interface {
	io.Reader
	Len() int
	ReadBool() (bool, error)
	ReadInt() (int64, error)
	ReadInt8() (int8, error)
	ReadInt16() (int16, error)
	ReadInt32() (int32, error)
	ReadInt64() (int64, error)
	ReadUint() (uint64, error)
	ReadUint8() (uint8, error)
	ReadUint16() (uint16, error)
	ReadUint32() (uint32, error)
	ReadUint64() (uint64, error)
	ReadFloat32() (float32, error)
	ReadFloat64() (float64, error)
	ReadString() (string, error)
	ReadBytes(uint64) ([]byte, error)
}

type IWriter interface {
	io.Writer
	WriteBool(bool)
	WriteInt(int64)
	WriteInt8(int8)
	WriteInt16(int16)
	WriteInt32(int32)
	WriteInt64(int64)
	WriteUint(uint64)
	WriteUint8(uint8)
	WriteUint16(uint16)
	WriteUint32(uint32)
	WriteUint64(uint64)
	WriteFloat32(float32)
	WriteFloat64(float64)
	WriteString(string)
	WriteBytes([]byte)
	Bytes() []byte
	Reset()
}
