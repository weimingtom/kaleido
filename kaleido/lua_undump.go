package kaleido

//
// ** $Id: lundump.c,v 2.7.1.4 2008/04/04 19:51:41 roberto Exp $
// ** load precompiled Lua chunks
// ** See Copyright Notice in lua.h
//

// using TValue = Lua.TValue;
// using lua_Number = System.Double;
// using lu_byte = System.Byte;
// using StkId = TValue;
// using Instruction = System.UInt32;

// for header of binary files -- this is Lua 5.1
const LUAC_VERSION = 0x51

// for header of binary files -- this is the official format
const LUAC_FORMAT = 0

// size of header of binary files
const LUAC_HEADERSIZE = 12

type LoadState struct {
	L    *lua_State
	Z    *ZIO
	b    *Mbuffer
	name *CharPtr
}

func newLoadState() *LoadState {
	return &LoadState{}
}

///#ifdef LUAC_TRUST_BINARIES
///#define IF(c,s)
///#define error(S,s)
///#else
///#define IF(c,s)		if (c) error(S,s)

// Java declares two no-op overloads, IF(int, String) and IF(boolean, String).
// Go has no overloading, so the single bool form is kept; the one int call site
// passes the comparison itself.
func IF(c bool, s string) {
}

// Go: renamed from LuaUndump.error(LoadState, CLib.CharPtr) because `error' is a
// predeclared Go identifier that other files may need as a type.
func error_(S *LoadState, why *CharPtr) {
	luaO_pushfstring(S.L, charptr("%s: %s in precompiled chunk"), S.name, why)
	luaD_throw(S.L, LUA_ERRSYNTAX)
}

///#endif

func LoadMem(S *LoadState, t *ClassType) interface{} {
	size := t.GetMarshalSizeOf()
	str := charptrBytes(make([]byte, size))
	LoadBlock(S, str, size)
	// Java converted str.chars to a byte[] and called t.bytesToObj(bytes), an
	// unimplemented stub returning null. The Go port decodes the scalar
	// little-endian (see dump_codec.go), matching LuaDump.DumpMem.
	return decodeScalar(str.chars[:size], t)
}

// Go: renamed from LuaUndump.LoadMem(LoadState, ClassType, int); the two Java
// overloads differ only in parameter types.
func LoadMem_array(S *LoadState, t *ClassType, n int) interface{} {
	// Java returned t.ToArray(array), another unimplemented stub returning
	// null; the Go port builds the concrete slice so the cast at the call site
	// works (LoadCode wants []int64, LoadDebug wants []int).
	switch t.GetTypeID() {
	case TYPE_LONG:
		out := make([]int64, n)
		for i := 0; i < n; i++ {
			out[i] = LoadMem(S, t).(int64)
		}
		return out
	case TYPE_INT, TYPE_INT32:
		out := make([]int, n)
		for i := 0; i < n; i++ {
			out[i] = LoadMem(S, t).(int)
		}
		return out
	case TYPE_DOUBLE:
		out := make([]float64, n)
		for i := 0; i < n; i++ {
			out[i] = LoadMem(S, t).(float64)
		}
		return out
	case TYPE_CHAR:
		out := make([]byte, n)
		for i := 0; i < n; i++ {
			out[i] = LoadMem(S, t).(byte)
		}
		return out
	}
	Assert(false, "LoadMem_array: unsupported type "+t.GetTypeString())
	return nil
}

func LoadByte(S *LoadState) byte { //lu_byte
	return byte(LoadChar(S)) //lu_byte
}

func LoadVar(S *LoadState, t *ClassType) interface{} {
	return LoadMem(S, t)
}

func LoadVector(S *LoadState, t *ClassType, n int) interface{} {
	return LoadMem_array(S, t, n)
}

func LoadBlock(S *LoadState, b *CharPtr, size int) {
	r := luaZ_read(S.Z, b, size) //(uint) - uint
	IF(r != 0, "unexpected end")
}

func LoadChar(S *LoadState) int {
	// LoadVar always yields null here (see LoadMem), so this unboxing panics
	// exactly like the Java build's NullPointerException.
	return int(LoadVar(S, newClassType(TYPE_CHAR)).(byte))
}

func LoadInt(S *LoadState) int {
	// Same as LoadChar: the Java cast/unbox of the null from LoadVar throws.
	x := LoadVar(S, newClassType(TYPE_INT)).(int)
	IF(x < 0, "bad integer")
	return x
}

func LoadNumber(S *LoadState) float64 { //lua_Number
	// Same as LoadChar: the Java cast/unbox of the null from LoadVar throws.
	return LoadVar(S, newClassType(TYPE_DOUBLE)).(float64) //lua_Number - lua_Number
}

func LoadString(S *LoadState) *TString {
	//typeof(int/*uint*/)
	size := LoadVar(S, newClassType(TYPE_INT)).(int) //uint - uint
	if size == 0 {
		return nil
	}
	s := luaZ_openspace(S.L, S.b, size)
	LoadBlock(S, s, size)
	return luaS_newlstr(S.L, s, size-1) // remove trailing '\0'
}

func LoadCode(S *LoadState, f *Proto) {
	n := LoadInt(S)
	//UInt32
	//Instruction
	f.code = luaM_newvector_long(S.L, n, newClassType(TYPE_LONG))
	f.sizecode = n
	f.code = LoadVector(S, newClassType(TYPE_LONG), n).([]int64) //Instruction[] - UInt32[]
}

func LoadConstants(S *LoadState, f *Proto) {
	n := LoadInt(S)
	f.k = luaM_newvector_TValue(S.L, n, newClassType(TYPE_TVALUE))
	f.sizek = n
	for i := 0; i < n; i++ {
		setnilvalue(f.k[i])
	}
	for i := 0; i < n; i++ {
		o := f.k[i]
		t := LoadChar(S)
		switch t {
		case LUA_TNIL:
			{
				setnilvalue(o)
				break
			}
		case LUA_TBOOLEAN:
			{
				setbvalue(o, LoadChar(S))
				break
			}
		case LUA_TNUMBER:
			{
				setnvalue(o, LoadNumber(S))
				break
			}
		case LUA_TSTRING:
			{
				setsvalue2n(S.L, o, LoadString(S).GCObjectPtr())
				break
			}
		default:
			{
				error_(S, charptr("bad constant"))
				break
			}
		}
	}
	n = LoadInt(S)
	f.p = luaM_newvector_Proto(S.L, n, newClassType(TYPE_PROTO))
	f.sizep = n
	for i := 0; i < n; i++ {
		f.p[i] = nil
	}
	for i := 0; i < n; i++ {
		f.p[i] = LoadFunction(S, f.source)
	}
}

func LoadDebug(S *LoadState, f *Proto) {
	n := LoadInt(S)
	f.lineinfo = luaM_newvector_int(S.L, n, newClassType(TYPE_INT))
	f.sizelineinfo = n
	f.lineinfo = LoadVector(S, newClassType(TYPE_INT), n).([]int) //typeof(int)
	n = LoadInt(S)
	f.locvars = luaM_newvector_LocVar(S.L, n, newClassType(TYPE_LOCVAR))
	f.sizelocvars = n
	for i := 0; i < n; i++ {
		f.locvars[i].varname = nil
	}
	for i := 0; i < n; i++ {
		f.locvars[i].varname = LoadString(S)
		f.locvars[i].startpc = LoadInt(S)
		f.locvars[i].endpc = LoadInt(S)
	}
	n = LoadInt(S)
	f.upvalues = luaM_newvector_TString(S.L, n, newClassType(TYPE_TSTRING))
	f.sizeupvalues = n
	for i := 0; i < n; i++ {
		f.upvalues[i] = nil
	}
	for i := 0; i < n; i++ {
		f.upvalues[i] = LoadString(S)
	}
}

func LoadFunction(S *LoadState, p *TString) *Proto {
	S.L.nCcalls++
	if S.L.nCcalls > LUAI_MAXCCALLS {
		error_(S, charptr("code too deep"))
	}
	f := luaF_newproto(S.L)
	setptvalue2s(S.L, S.L.top, f)
	incr_top(S.L)
	f.source = LoadString(S)
	if f.source == nil {
		f.source = p
	}
	f.linedefined = LoadInt(S)
	f.lastlinedefined = LoadInt(S)
	f.nups = LoadByte(S)
	f.numparams = LoadByte(S)
	f.is_vararg = LoadByte(S)
	f.maxstacksize = LoadByte(S)
	LoadCode(S, f)
	LoadConstants(S, f)
	LoadDebug(S, f)
	IF(luaG_checkcode(f) == 0, "bad code")
	top := make([]*TValue, 1)
	top[0] = S.L.top
	//StkId
	tvalue_dec(top) //ref
	S.L.top = top[0]
	S.L.nCcalls--
	return f
}

func LoadHeader(S *LoadState) {
	h := charptrBytes(make([]byte, LUAC_HEADERSIZE))
	s := charptrBytes(make([]byte, LUAC_HEADERSIZE))
	luaU_header(h)
	LoadBlock(S, s, LUAC_HEADERSIZE)
	IF(memcmp(h, s, LUAC_HEADERSIZE) != 0, "bad header")
}

/*
 ** load precompiled chunk
 */
func luaU_undump(L *lua_State, Z *ZIO, buff *Mbuffer, name *CharPtr) *Proto {
	S := newLoadState()
	if name.get(0) == '@' || name.get(0) == '=' {
		S.name = charptr_plus(name, 1)
	} else if name.get(0) == LUA_SIGNATURE[0] {
		S.name = charptr("binary string")
	} else {
		S.name = name
	}
	S.L = L
	S.Z = Z
	S.b = buff
	LoadHeader(S)
	return LoadFunction(S, luaS_newliteral(L, charptr("=?")))
}

/*
 ** make header
 */
func luaU_header(h *CharPtr) {
	// Java: h = new CLib.CharPtr(h) — the copy shares the same chars array, so
	// the writes below are visible to the caller; Go pointers already alias.
	x := 1
	memcpy(h, charptr(LUA_SIGNATURE), len(LUA_SIGNATURE))
	h = h.add(len(LUA_SIGNATURE))
	h.set(0, byte(LUAC_VERSION))
	h.inc()
	h.set(0, byte(LUAC_FORMAT))
	h.inc()
	//*h++=(char)*(char*)&x;				/* endianness */
	h.set(0, byte(x)) // endianness
	h.inc()
	h.set(0, byte(SizeOfInt()))
	h.inc()
	//FIXME:
	h.set(0, byte(SizeOfLong()))
	//sizeof(long/*uint*/)
	h.inc()
	h.set(0, byte(SizeOfLong()))
	//sizeof(long/*UInt32*//*Instruction*/));
	h.inc()
	h.set(0, byte(SizeOfDouble()))
	//sizeof(Double/*lua_Number*/)
	h.inc()
	//(h++)[0] = ((lua_Number)0.5 == 0) ? 0 : 1;		/* is lua_Number integral? */
	h.set(0, byte(0)) // always 0 on this build
}
