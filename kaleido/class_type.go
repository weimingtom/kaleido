package kaleido

import (
	"math"
	"strconv"
	"strings"
)

// Type tags used by the tagged-allocation machinery (Java's ClassType.TYPE_*).
const (
	TYPE_CHAR        = 1
	TYPE_INT         = 2
	TYPE_DOUBLE      = 3
	TYPE_LONG        = 4
	TYPE_LG          = 5
	TYPE_FILEPTR     = 6
	TYPE_TVALUE      = 7
	TYPE_CCLOSURE    = 8
	TYPE_LCLOSURE    = 9
	TYPE_TABLE       = 10
	TYPE_GCOBJECTREF = 11
	TYPE_TSTRING     = 12
	TYPE_NODE        = 13
	TYPE_UDATA       = 14
	TYPE_LUA_STATE   = 15
	TYPE_CALLINFO    = 16
	TYPE_PROTO       = 17
	TYPE_LOCVAR      = 18
	TYPE_CLOSURE     = 19
	TYPE_UPVAL       = 20
	TYPE_INT32       = 21
	TYPE_GCOBJECT    = 22
	TYPE_CHARPTR     = 23
)

type ClassType struct {
	type_ int
}

func newClassType(t int) *ClassType {
	return &ClassType{type_: t}
}

func (c *ClassType) GetTypeID() int { return c.type_ }

func (c *ClassType) GetTypeString() string {
	switch c.type_ {
	case TYPE_CHAR:
		return "Char"
	case TYPE_INT:
		return "Int"
	case TYPE_DOUBLE:
		return "Double"
	case TYPE_LONG:
		return "Int64"
	case TYPE_LG:
		return "LG"
	case TYPE_FILEPTR:
		return "FilePtr"
	case TYPE_TVALUE:
		return "TValue"
	case TYPE_CCLOSURE:
		return "CClosure"
	case TYPE_LCLOSURE:
		return "LClosure"
	case TYPE_TABLE:
		return "Table"
	case TYPE_GCOBJECTREF:
		return "GCObjectRef"
	case TYPE_TSTRING:
		return "TString"
	case TYPE_NODE:
		return "Node"
	case TYPE_UDATA:
		return "Udata"
	case TYPE_LUA_STATE:
		return "lua_State"
	case TYPE_CALLINFO:
		return "CallInfo"
	case TYPE_PROTO:
		return "Proto"
	case TYPE_LOCVAR:
		return "LocVar"
	case TYPE_CLOSURE:
		return "Closure"
	case TYPE_UPVAL:
		return "UpVal"
	case TYPE_INT32:
		return "Int32"
	case TYPE_GCOBJECT:
		return "GCObject"
	case TYPE_CHARPTR:
		return "CharPtr"
	}
	return "unknown type"
}

func (c *ClassType) Alloc() interface{} {
	switch c.type_ {
	case TYPE_CHAR:
		return byte(0)
	case TYPE_INT:
		return 0
	case TYPE_DOUBLE:
		return 0.0
	case TYPE_LONG:
		return int64(0)
	case TYPE_LG:
		return newLG()
	case TYPE_FILEPTR:
		return newFilePtr()
	case TYPE_TVALUE:
		return newTValue()
	case TYPE_TABLE:
		return newTable()
	case TYPE_TSTRING:
		return &TString{}
	case TYPE_NODE:
		return newNode()
	case TYPE_UDATA:
		return newUdata()
	case TYPE_LUA_STATE:
		return newLuaState()
	case TYPE_CALLINFO:
		return newCallInfo()
	case TYPE_PROTO:
		return &Proto{}
	case TYPE_LOCVAR:
		return &LocVar{}
	case TYPE_CLOSURE:
		return newClosure()
	case TYPE_UPVAL:
		return newUpVal()
	case TYPE_INT32:
		return 0
	case TYPE_GCOBJECT:
		return &GCObject{}
	case TYPE_CHARPTR:
		return newCharPtr()
	case TYPE_GCOBJECTREF:
		panic("alloc GCObjectRef error")
	case TYPE_CCLOSURE:
		panic("alloc CClosure error")
	case TYPE_LCLOSURE:
		panic("alloc LClosure error")
	}
	panic("alloc unknown type error")
}

func (c *ClassType) CanIndex() bool {
	switch c.type_ {
	case TYPE_CHAR, TYPE_INT, TYPE_LOCVAR, TYPE_LONG:
		return false
	}
	return true
}

func (c *ClassType) GetUnmanagedSize() int {
	switch c.type_ {
	case TYPE_LG:
		return 376
	case TYPE_CALLINFO:
		return 24
	case TYPE_TVALUE:
		return 16
	case TYPE_TABLE:
		return 32
	case TYPE_NODE:
		return 32
	case TYPE_GCOBJECT:
		return 120
	case TYPE_GCOBJECTREF:
		return 4
	case TYPE_CLOSURE:
		// handled manually in the code
		return 0
	case TYPE_PROTO:
		return 76
	case TYPE_LUA_STATE:
		return 120
	case TYPE_TSTRING:
		return 16
	case TYPE_LOCVAR:
		return 12
	case TYPE_UPVAL:
		return 32
	case TYPE_CCLOSURE:
		return 40
	case TYPE_LCLOSURE:
		return 24
	case TYPE_FILEPTR:
		return 4
	case TYPE_UDATA:
		return 24
	case TYPE_CHAR:
		return 1
	case TYPE_INT32:
		return 4
	case TYPE_INT:
		return 4
	case TYPE_LONG:
		return 8
	case TYPE_DOUBLE:
		return 8
	}
	panic("Trying to get unknown sized of unmanaged type " + c.GetTypeString())
}

func (c *ClassType) GetMarshalSizeOf() int {
	return c.GetUnmanagedSize()
}

// number of ints inside a lua_Number
func GetNumInts() int {
	return 8 / 4
}

func SizeOfInt() int {
	return 4
}

func SizeOfLong() int {
	return 8
}

func SizeOfDouble() int {
	return 8
}

func ConvertToSingle(o interface{}) float64 {
	f, _ := strconv.ParseFloat(javaToString(o), 32)
	return f
}

func ConvertToChar(str string) byte {
	if len(str) > 0 {
		return str[0]
	}
	return 0
}

func ConvertToInt32(str string) int {
	i, _ := strconv.Atoi(str)
	return i
}

func ConvertToInt32_long(i int64) int {
	return int(i)
}

func ConvertToInt32_object(i interface{}) int {
	return ConvertToInt32(javaToString(i))
}

func ConvertToDouble(str string, isSuccess []bool) float64 {
	if isSuccess != nil {
		isSuccess[0] = true
	}
	d, err := strconv.ParseFloat(str, 64)
	if err != nil {
		if isSuccess != nil {
			isSuccess[0] = false
		}
		return 0
	}
	return d
}

func isNaN(d float64) bool {
	return math.IsNaN(d)
}

func log2(x float64) int {
	return int(math.Log(x) / math.Log(2))
}

func IsPunctuation(c int) bool {
	switch c {
	case ',', '.', ';', ':', '!', '?', '/', '\\', '\'', '"':
		return true
	}
	return false
}

// IndexOfAny mirrors the Java helper: the smallest index of any byte of anyOf.
func IndexOfAny(str string, anyOf []byte) int {
	index := -1
	for i := 0; i < len(anyOf); i++ {
		index2 := strings.IndexByte(str, anyOf[i])
		if index2 >= 0 {
			if index == -1 || index2 < index {
				index = index2
			}
		}
	}
	return index
}

// Assert is Java's ClassType.Assert: it panics, which the Lua error machinery
// recovers like any other Java RuntimeException.
func Assert(condition bool, message ...string) {
	if !condition {
		if len(message) > 0 {
			panic(message[0])
		}
		panic("Assert")
	}
}

func processExec(strCmdLine string) int {
	return 0
}

func GetBytes(d float64) []int {
	value := math.Float64bits(d)
	byteRet := make([]int, 8)
	for i := 0; i < 8; i++ {
		byteRet[i] = int((value >> (8 * i)) & 0xff)
	}
	return byteRet
}
