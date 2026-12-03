package kaleido

//
// ** $Id: lauxlib.c,v 1.159.1.3 2008/01/21 13:20:51 roberto Exp $
// ** Auxiliary functions for building Lua libraries
// ** See Copyright Notice in lua.h
//

//
// ** #define lauxlib_c
// ** #define LUA_LIB
//
// using lua_Number = System.Double;
// using lua_Integer = System.Int32;

// /#if LUA_COMPAT_GETN
//
//	public static int luaL_getn(lua_State L, int t);
//	public static void luaL_setn(lua_State L, int t, int n);
//
// /#else
func luaL_getn(L *lua_State, i int) int {
	return lua_objlen(L, i)
}

func luaL_setn(L *lua_State, i int, j int) { // no op!
}

///#endif

///#if LUA_COMPAT_OPENLIB
///#define luaI_openlib	luaL_openlib
///#endif

// extra error code for `luaL_load'
const LUA_ERRFILE = LUA_ERRERR + 1

type luaL_Reg struct {
	name  *CharPtr
	func_ lua_CFunction
}

// `func' is a Go keyword, so Java's field is renamed with a trailing underscore.
func newLuaL_Reg(name *CharPtr, func_ lua_CFunction) *luaL_Reg {
	return &luaL_Reg{name: name, func_: func_}
}

//
// ** ===============================================================
// ** some useful macros
// ** ===============================================================
//

func luaL_argcheck(L *lua_State, cond bool, numarg int, extramsg string) {
	if !cond {
		luaL_argerror(L, numarg, charptr(extramsg))
	}
}

func luaL_checkstring(L *lua_State, n int) *CharPtr {
	return luaL_checklstring_nolen(L, n)
}

func luaL_optstring(L *lua_State, n int, d *CharPtr) *CharPtr {
	return luaL_optlstring_nolen(L, n, d)
}

func luaL_checkint(L *lua_State, n int) int {
	return luaL_checkinteger(L, n) //(int)
}

func luaL_optint(L *lua_State, n int, d int) int { //lua_Integer - Int32
	return luaL_optinteger(L, n, d) //(int)
}

func luaL_checklong(L *lua_State, n int) int64 {
	return int64(luaL_checkinteger(L, n))
}

func luaL_optlong(L *lua_State, n int, d int) int64 { //lua_Integer - Int32
	return int64(luaL_optinteger(L, n, d))
}

func luaL_typename(L *lua_State, i int) *CharPtr {
	return lua_typename(L, lua_type(L, i))
}

///#define luaL_dofile(L, fn) \
//    (luaL_loadfile(L, fn) || lua_pcall(L, 0, LUA_MULTRET, 0))

///#define luaL_dostring(L, s) \
//    (luaL_loadstring(L, s) || lua_pcall(L, 0, LUA_MULTRET, 0))

// luaL_dofile is the C macro above, rendered as a plain function (the Java
// source only keeps it as a comment: no Java code calls it).
func luaL_dofile(L *lua_State, fn *CharPtr) int {
	if status := luaL_loadfile(L, fn); status != 0 {
		return status
	}
	return lua_pcall(L, 0, LUA_MULTRET, 0)
}

// luaL_dostring is the C macro above, rendered as a plain function.
func luaL_dostring(L *lua_State, s *CharPtr) int {
	if status := luaL_loadstring(L, s); status != 0 {
		return status
	}
	return lua_pcall(L, 0, LUA_MULTRET, 0)
}

func luaL_getmetatable(L *lua_State, n *CharPtr) {
	lua_getfield(L, LUA_REGISTRYINDEX, n)
}

// Go: the Java interface luaL_opt_delegate (a single-method interface only ever
// implemented by `luaL_checknumber_delegate') becomes a func type, so the
// delegate class is deleted and `luaL_checknumber' is passed directly.
type luaL_opt_delegate func(L *lua_State, narg int) float64

// NOTE: this is the Java expression verbatim, and it does *not* implement the C
// macro `#define luaL_opt(L,f,n,d) (lua_isnoneornil(L,(n)) ? (d) : f(L,(n)))':
// Java passes `d' (not `n') as the stack index and returns 1/0 instead of the
// chosen value, so luaL_optnumber never returns a useful number. Kept verbatim
// (bug for bug) as the porting contract asks; only luaL_optnumber is affected.
func luaL_opt(L *lua_State, f luaL_opt_delegate, n int, d float64) float64 { //lua_Number - lua_Number - Double
	// The Java source inverts the C macro: it tests lua_isnoneornil on the
	// *default* and returns 1/0 rather than the chosen value, which makes
	// luaL_optnumber -- and therefore os.difftime -- fail. Implemented as
	// the C macro: lua_isnoneornil(L,n) ? d : f(L,n).
	if lua_isnoneornil(L, float64(n)) {
		return d
	}
	return f(L, n)
}

// Go: the Java interface luaL_opt_delegate_integer (a single-method interface
// only ever implemented by the `luaL_checkint_delegate' and
// `luaL_checkinteger_delegate' classes) becomes a func type, so those classes
// are deleted and `luaL_checkint'/`luaL_checkinteger' are passed directly.
type luaL_opt_delegate_integer func(L *lua_State, narg int) int

func luaL_opt_integer(L *lua_State, f luaL_opt_delegate_integer, n int, d float64) int { //lua_Number - lua_Integer - Int32
	if lua_isnoneornil(L, float64(n)) {
		return int(d) //lua_Integer - Int32
	}
	return f(L, n)
}

//
// ** {======================================================
// ** Generic Buffer manipulation
// ** =======================================================
//

type luaL_Buffer struct {
	p      int /* current position in buffer */
	lvl    int /* number of strings in the stack (level) */
	L      *lua_State
	buffer *CharPtr
}

func newLuaL_Buffer() *luaL_Buffer {
	return &luaL_Buffer{buffer: charptrBytes(make([]byte, LUAL_BUFFERSIZE))}
}

func luaL_addchar(B *luaL_Buffer, c byte) {
	if B.p >= LUAL_BUFFERSIZE {
		luaL_prepbuffer(B)
	}
	B.buffer.set(B.p, c)
	B.p++
}

// compatibility only
func luaL_putchar(B *luaL_Buffer, c byte) {
	luaL_addchar(B, c)
}

func luaL_addsize(B *luaL_Buffer, n int) {
	B.p += n
}

// }======================================================

// compatibility with ref system

// pre-defined references
const LUA_NOREF = -2
const LUA_REFNIL = -1

///#define lua_ref(L,lock) ((lock) ? luaL_ref(L, LUA_REGISTRYINDEX) : \
//      (lua_pushstring(L, "unlocked references are obsolete"), lua_error(L), 0))

///#define lua_unref(L,ref)        luaL_unref(L, LUA_REGISTRYINDEX, (ref))

///#define lua_getref(L,ref)       lua_rawgeti(L, LUA_REGISTRYINDEX, (ref))

///#define luaL_reg	luaL_Reg

//         This file uses only the official API of Lua.
//		 ** Any function declared here could be written as an application function.

// /#define lauxlib_c
// /#define LUA_LIB
const FREELIST_REF = 0 // free list of references

// convert a stack index to positive
func abs_index(L *lua_State, i int) int {
	if i > 0 || i <= LUA_REGISTRYINDEX {
		return i
	}
	return lua_gettop(L) + i + 1
}

//
// ** {======================================================
// ** Error-report functions
// ** =======================================================
//

func luaL_argerror(L *lua_State, narg int, extramsg *CharPtr) int {
	ar := newLuaDebug()
	if lua_getstack(L, 0, ar) == 0 { // no stack frame?
		return luaL_error(L, charptr("bad argument #%d (%s)"), narg, extramsg)
	}
	lua_getinfo(L, charptr("n"), ar)
	if strcmp(ar.namewhat, charptr("method")) == 0 {
		narg-- // do not count `self'
		if narg == 0 {
			// error is in the self argument itself?
			return luaL_error(L, charptr("calling "+getLUA_QS().toString()+" on bad self ({1})"), ar.name, extramsg) //FIXME:
		}
	}
	if charptr_isEqual(ar.name, nil) {
		ar.name = charptr("?")
	}
	return luaL_error(L, charptr("bad argument #%d to "+getLUA_QS().toString()+" (%s)"), narg, ar.name, extramsg)
}

func luaL_typerror(L *lua_State, narg int, tname *CharPtr) int {
	msg := lua_pushfstring(L, charptr("%s expected, got %s"), tname, luaL_typename(L, narg))
	return luaL_argerror(L, narg, msg)
}

func tag_error(L *lua_State, narg int, tag int) {
	luaL_typerror(L, narg, lua_typename(L, tag))
}

func luaL_where(L *lua_State, level int) {
	ar := newLuaDebug()
	if lua_getstack(L, level, ar) != 0 {
		// check function at level
		lua_getinfo(L, charptr("Sl"), ar) // get info about it
		if ar.currentline > 0 {
			// is there info?
			lua_pushfstring(L, charptr("%s:%d: "), ar.short_src, ar.currentline)
			return
		}
	}
	lua_pushliteral(L, charptr("")) // else, no information available...
}

func luaL_error(L *lua_State, fmt *CharPtr, p ...interface{}) int {
	luaL_where(L, 1)
	lua_pushvfstring(L, fmt, p)
	lua_concat(L, 2)
	return lua_error(L)
}

// }======================================================

func luaL_checkoption(L *lua_State, narg int, def *CharPtr, lst []*CharPtr) int {
	var name *CharPtr
	if charptr_isNotEqual(def, nil) {
		name = luaL_optstring(L, narg, def)
	} else {
		name = luaL_checkstring(L, narg)
	}
	for i := 0; i < len(lst); i++ {
		if strcmp(lst[i], name) == 0 {
			return i
		}
	}
	return luaL_argerror(L, narg, lua_pushfstring(L, charptr("invalid option "+getLUA_QS().toString()), name))
}

func luaL_newmetatable(L *lua_State, tname *CharPtr) int {
	lua_getfield(L, LUA_REGISTRYINDEX, tname) // get registry.name
	if !lua_isnil(L, -1) {                    // name already in use?
		return 0 // leave previous value on top, but return 0
	}
	lua_pop(L, 1)
	lua_newtable(L) // create metatable
	lua_pushvalue(L, -1)
	lua_setfield(L, LUA_REGISTRYINDEX, tname) // registry.name = metatable
	return 1
}

func luaL_checkudata(L *lua_State, ud int, tname *CharPtr) interface{} {
	p := lua_touserdata(L, ud)
	if p != nil {
		// value is a userdata?
		if lua_getmetatable(L, ud) != 0 {
			// does it have a metatable?
			lua_getfield(L, LUA_REGISTRYINDEX, tname) // get correct metatable
			if lua_rawequal(L, -1, -2) != 0 {
				// does it have the correct mt?
				lua_pop(L, 2) // remove both metatables
				return p
			}
		}
	}
	luaL_typerror(L, ud, tname) // else error
	return nil                  // to avoid warnings
}

func luaL_checkstack(L *lua_State, space int, mes *CharPtr) {
	if lua_checkstack(L, space) == 0 {
		luaL_error(L, charptr("stack overflow (%s)"), mes)
	}
}

func luaL_checktype(L *lua_State, narg int, t int) {
	if lua_type(L, narg) != t {
		tag_error(L, narg, t)
	}
}

func luaL_checkany(L *lua_State, narg int) {
	if lua_type(L, narg) == LUA_TNONE {
		luaL_argerror(L, narg, charptr("value expected"))
	}
}

// Go: renamed from LuaAuxLib.luaL_checklstring(lua_State, int): Go has no
// overloading, and the three-argument form below is the one every library uses,
// so it keeps the plain name.
func luaL_checklstring_nolen(L *lua_State, narg int) *CharPtr {
	len := make([]int, 1)                  //uint
	return luaL_checklstring(L, narg, len) //out
}

func luaL_checklstring(L *lua_State, narg int, len []int) *CharPtr { //uint - out
	s := lua_tolstring(L, narg, len) //out
	if charptr_isEqual(s, nil) {
		tag_error(L, narg, LUA_TSTRING)
	}
	return s
}

// Go: renamed from LuaAuxLib.luaL_optlstring(lua_State, int, CharPtr) for the
// same reason as luaL_checklstring_nolen.
func luaL_optlstring_nolen(L *lua_State, narg int, def *CharPtr) *CharPtr {
	len := make([]int, 1)                     //uint
	return luaL_optlstring(L, narg, def, len) //out
}

func luaL_optlstring(L *lua_State, narg int, def *CharPtr, len []int) *CharPtr { //uint - out
	if lua_isnoneornil(L, float64(narg)) {
		if charptr_isNotEqual(def, nil) {
			len[0] = strlen(def) //(uint)
		} else {
			len[0] = 0
		}
		return def
	}
	return luaL_checklstring(L, narg, len) //out
}

func luaL_checknumber(L *lua_State, narg int) float64 { //lua_Number - Double
	d := lua_tonumber(L, narg) //lua_Number - Double
	if d == 0 && lua_isnumber(L, narg) == 0 {
		// avoid extra test when d is not 0
		tag_error(L, narg, LUA_TNUMBER)
	}
	return d
}

func luaL_optnumber(L *lua_State, narg int, def float64) float64 { //lua_Number - lua_Number - Double
	return luaL_opt(L, luaL_checknumber, narg, def)
}

func luaL_checkinteger(L *lua_State, narg int) int { //lua_Integer - Int32
	d := lua_tointeger(L, narg) //lua_Integer - Int32
	if d == 0 && lua_isnumber(L, narg) == 0 {
		// avoid extra test when d is not 0
		tag_error(L, narg, LUA_TNUMBER)
	}
	return d
}

func luaL_optinteger(L *lua_State, narg int, def int) int { //lua_Integer - Int32 - lua_Integer - Int32
	return luaL_opt_integer(L, luaL_checkinteger, narg, float64(def))
}

func luaL_getmetafield(L *lua_State, obj int, event_ *CharPtr) int {
	if lua_getmetatable(L, obj) == 0 { // no metatable?
		return 0
	}
	lua_pushstring(L, event_)
	lua_rawget(L, -2)
	if lua_isnil(L, -1) {
		lua_pop(L, 2) // remove metatable and metafield
		return 0
	}
	lua_remove(L, -2) // remove only metatable
	return 1
}

func luaL_callmeta(L *lua_State, obj int, event_ *CharPtr) int {
	obj = abs_index(L, obj)
	if luaL_getmetafield(L, obj, event_) == 0 { // no metafield?
		return 0
	}
	lua_pushvalue(L, obj)
	lua_call(L, 1, 1)
	return 1
}

func luaL_register(L *lua_State, libname *CharPtr, l []*luaL_Reg) {
	luaI_openlib(L, libname, l, 0)
}

// we could just take the .Length member here, but let's try
// to keep it as close to the C implementation as possible.
func libsize(l []*luaL_Reg) int {
	size := 0
	for ; charptr_isNotEqual(l[size].name, nil); size++ {
	}
	return size
}

func luaI_openlib(L *lua_State, libname *CharPtr, l []*luaL_Reg, nup int) {
	if charptr_isNotEqual(libname, nil) {
		size := libsize(l)
		// check whether lib already exists
		luaL_findtable(L, LUA_REGISTRYINDEX, charptr("_LOADED"), 1)
		lua_getfield(L, -1, libname) // get _LOADED[libname]
		if !lua_istable(L, -1) {
			// not found?
			lua_pop(L, 1) // remove previous result
			// try global variable (and create one if it does not exist)
			if charptr_isNotEqual(luaL_findtable(L, LUA_GLOBALSINDEX, libname, size), nil) {
				luaL_error(L, charptr("name conflict for module "+getLUA_QS().toString()), libname)
			}
			lua_pushvalue(L, -1)
			lua_setfield(L, -3, libname) // _LOADED[libname] = new table
		}
		lua_remove(L, -2)         // remove _LOADED table
		lua_insert(L, -(nup + 1)) // move library table to below upvalues
	}
	reg_num := 0
	for ; charptr_isNotEqual(l[reg_num].name, nil); reg_num++ {
		for i := 0; i < nup; i++ { // copy upvalues to the top
			lua_pushvalue(L, -nup)
		}
		lua_pushcclosure(L, l[reg_num].func_, nup)
		lua_setfield(L, -(nup + 2), l[reg_num].name)
	}
	lua_pop(L, nup) // remove upvalues
}

//
// ** {======================================================
// ** getn-setn: size for arrays
// ** =======================================================
//

///#if LUA_COMPAT_GETN

//		static int checkint(lua_State L, int topop)
//		{
//			int n = (lua_type(L, -1) == LUA_TNUMBER) ? lua_tointeger(L, -1) : -1;
//			lua_pop(L, topop);
//			return n;
//		}
//
//		static void getsizes(lua_State L)
//		{
//			lua_getfield(L, LUA_REGISTRYINDEX, "LUA_SIZES");
//			if (lua_isnil(L, -1))
//			{
//				/* no `size' table? */
//				lua_pop(L, 1);  /* remove nil */
//				lua_newtable(L);  /* create it */
//				lua_pushvalue(L, -1);  /* `size' will be its own metatable */
//				lua_setmetatable(L, -2);
//				lua_pushliteral(L, "kv");
//				lua_setfield(L, -2, "__mode");  /* metatable(N).__mode = "kv" */
//				lua_pushvalue(L, -1);
//				lua_setfield(L, LUA_REGISTRYINDEX, "LUA_SIZES");  /* store in register */
//			}
//		}
//
//		public static void luaL_setn(lua_State L, int t, int n)
//		{
//			t = abs_index(L, t);
//			lua_pushliteral(L, "n");
//			lua_rawget(L, t);
//			if (checkint(L, 1) >= 0)
//			{
//				/* is there a numeric field `n'? */
//				lua_pushliteral(L, "n");  /* use it */
//				lua_pushinteger(L, n);
//				lua_rawset(L, t);
//			}
//			else
//			{
//				/* use `sizes' */
//				getsizes(L);
//				lua_pushvalue(L, t);
//				lua_pushinteger(L, n);
//				lua_rawset(L, -3);  /* sizes[t] = n */
//				lua_pop(L, 1);  /* remove `sizes' */
//			}
//		}
//
//		public static int luaL_getn(lua_State L, int t)
//		{
//			int n;
//			t = abs_index(L, t);
//			lua_pushliteral(L, "n");  /* try t.n */
//			lua_rawget(L, t);
//			if ((n = checkint(L, 1)) >= 0)
//			{
//				return n;
//			}
//			getsizes(L);  /* else try sizes[t] */
//			lua_pushvalue(L, t);
//			lua_rawget(L, -2);
//			if ((n = checkint(L, 2)) >= 0)
//			{
//				return n;
//			}
//			return (int)lua_objlen(L, t);
//		}

///#endif

// }======================================================

func luaL_gsub(L *lua_State, s *CharPtr, p *CharPtr, r *CharPtr) *CharPtr {
	l := strlen(p) //(uint) - uint
	b := newLuaL_Buffer()
	luaL_buffinit(L, b)
	for {
		wild := strstr(s, p)
		if charptr_isEqual(wild, nil) {
			break
		}
		luaL_addlstring(b, s, charptr_minus_ptr(wild, s)) // push prefix  - (uint)
		luaL_addstring(b, r)                              // push replacement in place of pattern
		s = charptr_plus(wild, l)                         // continue after `p'
	}
	luaL_addstring(b, s) // push last suffix
	luaL_pushresult(b)
	return lua_tostring(L, -1)
}

func luaL_findtable(L *lua_State, idx int, fname *CharPtr, szhint int) *CharPtr {
	lua_pushvalue(L, idx)
	for {
		e := strchr(fname, '.')
		if charptr_isEqual(e, nil) {
			e = charptr_plus(fname, strlen(fname))
		}
		lua_pushlstring(L, fname, charptr_minus_ptr(e, fname)) //(uint)
		lua_rawget(L, -2)
		if lua_isnil(L, -1) {
			// no such field?
			lua_pop(L, 1) // remove this nil
			if charptr_isEqualChar(e, '.') {
				lua_createtable(L, 0, 1) // new table for field
			} else {
				lua_createtable(L, 0, szhint) // new table for field
			}
			lua_pushlstring(L, fname, charptr_minus_ptr(e, fname)) //(uint)
			lua_pushvalue(L, -2)
			lua_settable(L, -4) // set new table into field
		} else if !lua_istable(L, -1) {
			// field has a non-table value?
			lua_pop(L, 2) // remove table and value
			return fname  // return problematic part of the name
		}
		lua_remove(L, -2) // remove previous table
		fname = charptr_plus(e, 1)
		if !charptr_isEqualChar(e, '.') {
			break
		}
	}
	return nil
}

//
// ** {======================================================
// ** Generic Buffer manipulation
// ** =======================================================
//

func bufflen(B *luaL_Buffer) int {
	return B.p
}

func bufffree(B *luaL_Buffer) int {
	return LUAL_BUFFERSIZE - bufflen(B)
}

const LIMIT = LUA_MINSTACK / 2

func emptybuffer(B *luaL_Buffer) int {
	l := bufflen(B) //(uint) - uint
	if l == 0 {
		return 0 // put nothing on stack
	}
	lua_pushlstring(B.L, B.buffer, l)
	B.p = 0
	B.lvl++
	return 1
}

func adjuststack(B *luaL_Buffer) {
	if B.lvl > 1 {
		L := B.L
		toget := 1                  // number of levels to concat
		toplen := lua_strlen(L, -1) //uint
		for {
			l := lua_strlen(L, -(toget + 1)) //uint
			if B.lvl-toget+1 >= LIMIT || toplen > l {
				toplen += l
				toget++
			} else {
				break
			}
			if toget >= B.lvl {
				break
			}
		}
		lua_concat(L, toget)
		B.lvl = B.lvl - toget + 1
	}
}

func luaL_prepbuffer(B *luaL_Buffer) *CharPtr {
	if emptybuffer(B) != 0 {
		adjuststack(B)
	}
	return charptrOf(B.buffer.chars, B.p)
}

func luaL_addlstring(B *luaL_Buffer, s *CharPtr, l int) { //uint
	for l != 0 { // while (l-- != 0)
		l--
		c := s.get(0)
		s = s.next()
		luaL_addchar(B, c)
	}
}

func luaL_addstring(B *luaL_Buffer, s *CharPtr) {
	luaL_addlstring(B, s, strlen(s)) //(uint)
}

func luaL_pushresult(B *luaL_Buffer) {
	emptybuffer(B)
	lua_concat(B.L, B.lvl)
	B.lvl = 1
}

func luaL_addvalue(B *luaL_Buffer) {
	L := B.L
	vl := make([]int, 1)          //uint
	s := lua_tolstring(L, -1, vl) //out
	if vl[0] <= bufffree(B) {
		// fit into buffer?
		memcpy_char_offset(B.buffer.chars, B.buffer.index+B.p, s.chars[s.index:], vl[0])
		B.p += vl[0]  //(int)
		lua_pop(L, 1) // remove from stack
	} else {
		if emptybuffer(B) != 0 {
			lua_insert(L, -2) // put buffer before new value
		}
		B.lvl++ // add new value into B stack
		adjuststack(B)
	}
}

func luaL_buffinit(L *lua_State, B *luaL_Buffer) {
	B.L = L
	B.p = 0 //B.buffer
	B.lvl = 0
}

// }======================================================

func luaL_ref(L *lua_State, t int) int {
	t = abs_index(L, t)
	if lua_isnil(L, -1) {
		lua_pop(L, 1)     // remove from stack
		return LUA_REFNIL // `nil' has a unique fixed reference
	}
	lua_rawgeti(L, t, FREELIST_REF) // get first free element
	ref_ := lua_tointeger(L, -1)    // ref = t[FREELIST_REF]  - (int)
	lua_pop(L, 1)                   // remove it from stack
	if ref_ != 0 {
		// any free element?
		lua_rawgeti(L, t, ref_)         // remove it from list
		lua_rawseti(L, t, FREELIST_REF) // (t[FREELIST_REF] = t[ref])
	} else {
		// no free elements
		ref_ = lua_objlen(L, t) //(int)
		ref_++                  // create new reference
	}
	lua_rawseti(L, t, ref_)
	return ref_
}

func luaL_unref(L *lua_State, t int, ref_ int) {
	if ref_ >= 0 {
		t = abs_index(L, t)
		lua_rawgeti(L, t, FREELIST_REF)
		lua_rawseti(L, t, ref_) // t[ref] = t[FREELIST_REF]
		lua_pushinteger(L, ref_)
		lua_rawseti(L, t, FREELIST_REF) // t[FREELIST_REF] = ref
	}
}

//
// ** {======================================================
// ** Load functions
// ** =======================================================
//

type LoadF struct {
	extraline int
	f         *StreamProxy
	buff      *CharPtr
}

func newLoadF() *LoadF {
	return &LoadF{buff: charptrBytes(make([]byte, LUAL_BUFFERSIZE))}
}

func getF(L *lua_State, ud interface{}, size []int) *CharPtr { //uint - out
	size[0] = 0
	lf := ud.(*LoadF)
	//(void)L;
	if lf.extraline != 0 {
		lf.extraline = 0
		size[0] = 1
		return charptr("\n")
	}
	if feof(lf.f) != 0 {
		return nil
	}
	size[0] = fread(lf.buff, 1, len(lf.buff.chars), lf.f) //(uint)
	if size[0] > 0 {
		return charptrOf(lf.buff.chars, lf.buff.index)
	}
	return nil
}

func errfile(L *lua_State, what *CharPtr, fnameindex int) int {
	serr := strerror(errno())
	filename := charptr_plus(lua_tostring(L, fnameindex), 1)
	lua_pushfstring(L, charptr("cannot %s %s: %s"), what, filename, serr)
	lua_remove(L, fnameindex)
	return LUA_ERRFILE
}

func luaL_loadfile(L *lua_State, filename *CharPtr) int {
	lf := newLoadF()
	fnameindex := lua_gettop(L) + 1 // index of filename on the stack
	lf.extraline = 0
	if charptr_isEqual(filename, nil) {
		lua_pushliteral(L, charptr("=stdin"))
		lf.f = stdin
	} else {
		lua_pushfstring(L, charptr("@%s"), filename)
		lf.f = fopen(filename, charptr("r"))
		if lf.f == nil {
			return errfile(L, charptr("open"), fnameindex)
		}
	}
	c := getc(lf.f)
	if c == '#' {
		// Unix exec. file?
		lf.extraline = 1
		for {
			c = getc(lf.f)
			if !(c != EOF && c != '\n') {
				break
			}
			// skip first line
		}
		if c == '\n' {
			c = getc(lf.f)
		}
	}
	if c == int(LUA_SIGNATURE[0]) && charptr_isNotEqual(filename, nil) {
		// binary file?
		lf.f = freopen(filename, charptr("rb"), lf.f) // reopen in binary mode
		if lf.f == nil {
			return errfile(L, charptr("reopen"), fnameindex)
		}
		// skip eventual `#!...'
		for {
			c = getc(lf.f)
			if !(c != EOF && c != int(LUA_SIGNATURE[0])) {
				break
			}
		}
		lf.extraline = 0
	}
	ungetc(c, lf.f)
	status := lua_load(L, getF, lf, lua_tostring(L, -1))
	readstatus := ferror(lf.f)
	if charptr_isNotEqual(filename, nil) {
		fclose(lf.f) // close file (even in case of errors)
	}
	if readstatus != 0 {
		lua_settop(L, fnameindex) // ignore results from `lua_load'
		return errfile(L, charptr("read"), fnameindex)
	}
	lua_remove(L, fnameindex)
	return status
}

type LoadS struct {
	s    *CharPtr
	size int //uint
}

func newLoadS() *LoadS {
	return &LoadS{}
}

func getS(L *lua_State, ud interface{}, size []int) *CharPtr { //uint - out
	ls := ud.(*LoadS)
	//(void)L;
	//if (ls.size == 0) return null;
	size[0] = ls.size
	ls.size = 0
	return ls.s
}

func luaL_loadbuffer(L *lua_State, buff *CharPtr, size int, name *CharPtr) int { //uint
	ls := newLoadS()
	ls.s = charptrOf(buff.chars, buff.index) // new CLib.CharPtr(buff)
	ls.size = size
	return lua_load(L, getS, ls, name)
}

func luaL_loadstring(L *lua_State, s *CharPtr) int {
	return luaL_loadbuffer(L, s, strlen(s), s) //(uint)
}

// }======================================================

func l_alloc(t *ClassType) interface{} {
	return t.Alloc()
}

// Go: renamed from LuaAuxLib.panic: `panic' is a Go predeclared identifier
// used as the error mechanism of this package (PORTING.md section 7), so it is
// shadowed with a trailing underscore like the other keyword collisions.
func panic_(L *lua_State) int {
	//(void)L;  /* to avoid warnings */
	fprintf(stderr, charptr("PANIC: unprotected error in call to Lua API (%s)\n"), lua_tostring(L, -1))
	return 0
}

func luaL_newstate() *lua_State {
	L := lua_newstate(l_alloc, nil)
	if L != nil {
		lua_atpanic(L, panic_)
	}
	return L
}

//public delegate double/*Double*//*lua_Number*/ luaL_opt_delegate(lua_State L, int narg);
//public delegate int/*Int32*//*lua_Integer*/ luaL_opt_delegate_integer(lua_State L, int narg);

//public interface luaL_opt_delegate
//{
//	double/*Double*//*lua_Number*/ exec(lua_State L, int narg);
//}

//public interface luaL_opt_delegate_integer
//{
//	int/*Int32*//*lua_Integer*/ exec(lua_State L, int narg);
//}
