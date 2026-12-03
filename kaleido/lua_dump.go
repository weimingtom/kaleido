package kaleido

//
// ** $Id: ldump.c,v 2.8.1.1 2007/12/27 13:02:25 roberto Exp $
// ** save precompiled Lua chunks
// ** See Copyright Notice in lua.h
//

// using lua_Number = System.Double;
// using TValue = Lua.TValue;

type DumpState struct {
	L      *lua_State
	writer lua_Writer
	data   interface{}
	strip  int
	status int
}

func newDumpState() *DumpState {
	return &DumpState{}
}

func DumpMem(b interface{}, D *DumpState, t *ClassType) {
	// Java: byte[] bytes = t.ObjToBytes(b); ClassType.ObjToBytes is an
	// unimplemented stub returning null, so the Java build wrote nothing here
	// and could never read its own chunks back. The Go port encodes the scalar
	// little-endian (see dump_codec.go) so luac output is loadable.
	by := encodeScalar(b, t)
	DumpBlock(charptrBytes(by), len(by), D) //(uint)
}

func DumpMem_int(b []int, n int, D *DumpState, t *ClassType) { //uint
	Assert(len(b) == n)
	for i := 0; i < n; i++ {
		DumpMem(b[i], D, t)
	}
}

func DumpMem_long(b []int64, n int, D *DumpState, t *ClassType) { //uint
	Assert(len(b) == n)
	for i := 0; i < n; i++ {
		DumpMem(b[i], D, t)
	}
}

func DumpVar(x interface{}, D *DumpState, t *ClassType) {
	DumpMem(x, D, t)
}

func DumpBlock(b *CharPtr, size int, D *DumpState) { //uint
	if D.status == 0 {
		lua_unlock(D.L)
		D.status = D.writer(D.L, b, size, D.data)
		lua_lock(D.L)
	}
}

func DumpChar(y int, D *DumpState) {
	x := byte(y)
	DumpVar(x, D, newClassType(TYPE_CHAR))
}

func DumpInt(x int, D *DumpState) {
	DumpVar(x, D, newClassType(TYPE_INT))
}

func DumpNumber(x float64, D *DumpState) { //lua_Number
	DumpVar(x, D, newClassType(TYPE_DOUBLE))
}

func DumpVector_int(b []int, n int, D *DumpState, t *ClassType) {
	DumpInt(n, D)
	DumpMem_int(b, n, D, t)
}

func DumpVector_long(b []int64, n int, D *DumpState, t *ClassType) {
	DumpInt(n, D)
	DumpMem_long(b, n, D, t)
}

func DumpString(s *TString, D *DumpState) {
	if s == nil || charptr_isEqual(getstr(s), nil) {
		size := 0 //uint
		DumpVar(size, D, newClassType(TYPE_INT))
	} else {
		size := s.getTsv().len + 1 // include trailing '\0'  - uint
		DumpVar(size, D, newClassType(TYPE_INT))
		DumpBlock(getstr(s), size, D)
	}
}

func DumpCode(f *Proto, D *DumpState) {
	DumpVector_long(f.code, f.sizecode, D, newClassType(TYPE_LONG))
}

func DumpConstants(f *Proto, D *DumpState) {
	n := f.sizek
	DumpInt(n, D)
	for i := 0; i < n; i++ {
		//const
		o := f.k[i]
		DumpChar(ttype(o), D)
		switch ttype(o) {
		case LUA_TNIL:
			{
				break
			}
		case LUA_TBOOLEAN:
			{
				DumpChar(bvalue(o), D)
				break
			}
		case LUA_TNUMBER:
			{
				DumpNumber(nvalue(o), D)
				break
			}
		case LUA_TSTRING:
			{
				DumpString(rawtsvalue(o), D)
				break
			}
		default:
			{
				lua_assert(0) // cannot happen
				break
			}
		}
	}
	n = f.sizep
	DumpInt(n, D)
	for i := 0; i < n; i++ {
		DumpFunction(f.p[i], f.source, D)
	}
}

func DumpDebug(f *Proto, D *DumpState) {
	var n int
	if D.strip != 0 {
		n = 0
	} else {
		n = f.sizelineinfo
	}
	DumpVector_int(f.lineinfo, n, D, newClassType(TYPE_INT))
	if D.strip != 0 {
		n = 0
	} else {
		n = f.sizelocvars
	}
	DumpInt(n, D)
	for i := 0; i < n; i++ {
		DumpString(f.locvars[i].varname, D)
		DumpInt(f.locvars[i].startpc, D)
		DumpInt(f.locvars[i].endpc, D)
	}
	if D.strip != 0 {
		n = 0
	} else {
		n = f.sizeupvalues
	}
	DumpInt(n, D)
	for i := 0; i < n; i++ {
		DumpString(f.upvalues[i], D)
	}
}

func DumpFunction(f *Proto, p *TString, D *DumpState) {
	source := f.source
	if (f.source == p) || (D.strip != 0) {
		source = nil
	}
	DumpString(source, D)
	DumpInt(f.linedefined, D)
	DumpInt(f.lastlinedefined, D)
	DumpChar(int(f.nups), D)
	DumpChar(int(f.numparams), D)
	DumpChar(int(f.is_vararg), D)
	DumpChar(int(f.maxstacksize), D)
	DumpCode(f, D)
	DumpConstants(f, D)
	DumpDebug(f, D)
}

func DumpHeader(D *DumpState) {
	h := charptrBytes(make([]byte, LUAC_HEADERSIZE))
	luaU_header(h)
	DumpBlock(h, LUAC_HEADERSIZE, D)
}

/*
 ** dump Lua function as precompiled chunk
 */
func luaU_dump(L *lua_State, f *Proto, w lua_Writer, data interface{}, strip int) int {
	D := newDumpState()
	D.L = L
	D.writer = w
	D.data = data
	D.strip = strip
	D.status = 0
	DumpHeader(D)
	DumpFunction(f, nil, D)
	return D.status
}
