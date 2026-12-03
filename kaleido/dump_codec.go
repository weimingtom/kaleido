package kaleido

import (
	"encoding/binary"
	"math"
)

// The Java sources route every scalar through ClassType.ObjToBytes/bytesToObj,
// which are unimplemented stubs returning null; consequently the Java build can
// write a binary chunk (luac -o) but can never load one back. The Go port
// supplies the missing little-endian codec so that dumped chunks round-trip.

// encodeScalar serialises one scalar of the given ClassType.
func encodeScalar(b interface{}, t *ClassType) []byte {
	switch t.GetTypeID() {
	case TYPE_CHAR:
		v, ok := b.(byte)
		Assert(ok, "DumpMem: expected byte")
		return []byte{v}
	case TYPE_INT, TYPE_INT32:
		v, ok := b.(int)
		Assert(ok, "DumpMem: expected int")
		out := make([]byte, 4)
		binary.LittleEndian.PutUint32(out, uint32(v))
		return out
	case TYPE_LONG:
		v, ok := b.(int64)
		Assert(ok, "DumpMem: expected int64")
		out := make([]byte, 8)
		binary.LittleEndian.PutUint64(out, uint64(v))
		return out
	case TYPE_DOUBLE:
		v, ok := b.(float64)
		Assert(ok, "DumpMem: expected float64")
		out := make([]byte, 8)
		binary.LittleEndian.PutUint64(out, math.Float64bits(v))
		return out
	}
	Assert(false, "DumpMem: unsupported type "+t.GetTypeString())
	return nil
}

// decodeScalar is the inverse of encodeScalar.
func decodeScalar(s []byte, t *ClassType) interface{} {
	switch t.GetTypeID() {
	case TYPE_CHAR:
		return s[0]
	case TYPE_INT, TYPE_INT32:
		return int(int32(binary.LittleEndian.Uint32(s)))
	case TYPE_LONG:
		return int64(binary.LittleEndian.Uint64(s))
	case TYPE_DOUBLE:
		return math.Float64frombits(binary.LittleEndian.Uint64(s))
	}
	Assert(false, "LoadMem: unsupported type "+t.GetTypeString())
	return nil
}
