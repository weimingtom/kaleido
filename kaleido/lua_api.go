package kaleido

//
// ** $Id: lapi.c,v 2.55.1.5 2008/07/04 18:41:18 roberto Exp $
// ** Lua API
// ** See Copyright Notice in lua.h
//

// using lu_mem = System.UInt32;
// using TValue = Lua.TValue;
// using StkId = Lua.TValue;
// using lua_Integer = System.Int32;
// using lua_Number = System.Double;
// using ptrdiff_t = System.Int32;

const lua_ident = "$Lua: " + LUA_RELEASE + " " + LUA_COPYRIGHT + " $\n" + "$Authors: " + LUA_AUTHORS + " $\n" + "$URL: www.lua.org $\n"

func api_checknelems(L *lua_State, n int) {
	api_check(L, n <= tvalue_diff(L.top, L.base_))
}

func api_checkvalidindex(L *lua_State, i *TValue) { //StkId
	api_check(L, i != luaO_nilobject)
}

func api_incr_top(L *lua_State) {
	api_check(L, tvalue_lt(L.top, L.ci.top))
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_inc(top) //ref
	L.top = top[0]
}

func index2adr(L *lua_State, idx int) *TValue {
	if idx > 0 {
		o := tvalue_plus(L.base_, idx-1)
		api_check(L, idx <= tvalue_diff(L.ci.top, L.base_))
		if tvalue_ge(o, L.top) {
			return luaO_nilobject
		}
		return o
	} else if idx > LUA_REGISTRYINDEX {
		api_check(L, idx != 0 && -idx <= tvalue_diff(L.top, L.base_))
		return tvalue_plus(L.top, idx)
	}
	switch idx {
	// pseudo-indices
	case LUA_REGISTRYINDEX:
		return registry(L)
	case LUA_ENVIRONINDEX:
		func_ := curr_func(L)
		sethvalue(L, L.env, func_.c.getEnv())
		return L.env
	case LUA_GLOBALSINDEX:
		return gt(L)
	default:
		func_ := curr_func(L)
		idx = LUA_GLOBALSINDEX - idx
		if idx <= int(func_.c.getNupvalues()) {
			return func_.c.upvalue[idx-1]
		}
		return luaO_nilobject
	}
}

func getcurrenv(L *lua_State) *Table {
	if L.ci == L.base_ci[0] { // no enclosing function?
		return hvalue(gt(L)) // use global table as environment
	}
	func_ := curr_func(L)
	return func_.c.getEnv()
}

func luaA_pushobject(L *lua_State, o *TValue) {
	setobj2s(L, L.top, o)
	api_incr_top(L)
}

func lua_checkstack(L *lua_State, size int) int {
	res := 1
	lua_lock(L)
	if size > LUAI_MAXCSTACK || (tvalue_diff(L.top, L.base_)+size) > LUAI_MAXCSTACK {
		res = 0 // stack overflow
	} else if size > 0 {
		luaD_checkstack(L, size)
		if tvalue_lt(L.ci.top, tvalue_plus(L.top, size)) {
			L.ci.top = tvalue_plus(L.top, size)
		}
	}
	lua_unlock(L)
	return res
}

func lua_xmove(from *lua_State, to *lua_State, n int) {
	if from == to {
		return
	}
	lua_lock(to)
	api_checknelems(from, n)
	api_check(from, G(from) == G(to))
	api_check(from, tvalue_diff(to.ci.top, to.top) >= n)
	from.top = tvalue_minus(from.top, n)
	for i := 0; i < n; i++ {
		top := make([]*TValue, 1)
		top[0] = to.top
		ret := tvalue_inc(top) //ref - StkId
		to.top = top[0]
		setobj2s(to, ret, tvalue_plus(from.top, i))
	}
	lua_unlock(to)
}

func lua_setlevel(from *lua_State, to *lua_State) {
	to.nCcalls = from.nCcalls
}

func lua_atpanic(L *lua_State, panicf lua_CFunction) lua_CFunction {
	lua_lock(L)
	old := G(L).panic
	G(L).panic = panicf
	lua_unlock(L)
	return old
}

func lua_newthread(L *lua_State) *lua_State {
	lua_lock(L)
	luaC_checkGC(L)
	L1 := luaE_newthread(L)
	setthvalue(L, L.top, L1.GCObjectPtr())
	api_incr_top(L)
	lua_unlock(L)
	luai_userstatethread(L, L1)
	return L1
}

//
// ** basic stack manipulation
//

func lua_gettop(L *lua_State) int {
	return cast_int(tvalue_diff(L.top, L.base_))
}

func lua_settop(L *lua_State, idx int) {
	lua_lock(L)
	if idx >= 0 {
		api_check(L, idx <= tvalue_diff(L.stack_last, L.base_))
		for tvalue_lt(L.top, tvalue_plus(L.base_, idx)) {
			top := make([]*TValue, 1)
			top[0] = L.top
			setnilvalue(tvalue_inc(top)) //ref - StkId
			L.top = top[0]
		}
		L.top = tvalue_plus(L.base_, idx)
	} else {
		api_check(L, -(idx+1) <= tvalue_diff(L.top, L.base_))
		L.top = tvalue_plus(L.top, idx+1) // `subtract' index (index is negative)
	}
	lua_unlock(L)
}

func lua_remove(L *lua_State, idx int) {
	lua_lock(L)
	p := index2adr(L, idx) //StkId
	api_checkvalidindex(L, p)
	for p = p.get(1); tvalue_lt(p, L.top); p = p.get(1) {
		setobjs2s(L, tvalue_minus(p, 1), p)
	}
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) //ref
	L.top = top[0]
	lua_unlock(L)
}

func lua_insert(L *lua_State, idx int) {
	lua_lock(L)
	p := index2adr(L, idx) //StkId
	api_checkvalidindex(L, p)
	q := make([]*TValue, 1) //StkId
	q[0] = newTValue()
	for q[0] = L.top; tvalue_gt(q[0], p); tvalue_dec(q) { //ref - StkId
		setobjs2s(L, q[0], tvalue_minus(q[0], 1))
	}
	setobjs2s(L, p, L.top)
	lua_unlock(L)
}

func lua_replace(L *lua_State, idx int) {
	lua_lock(L)
	// explicit test for incompatible code
	if idx == LUA_ENVIRONINDEX && L.ci == L.base_ci[0] {
		luaG_runerror(L, charptr("no calling environment"))
	}
	api_checknelems(L, 1)
	o := index2adr(L, idx) //StkId
	api_checkvalidindex(L, o)
	if idx == LUA_ENVIRONINDEX {
		func_ := curr_func(L)
		api_check(L, ttistable(tvalue_minus(L.top, 1)))
		func_.c.setEnv(hvalue(tvalue_minus(L.top, 1)))
		luaC_barrier(L, func_, tvalue_minus(L.top, 1))
	} else {
		setobj(L, o, tvalue_minus(L.top, 1))
		if idx < LUA_GLOBALSINDEX { // function upvalue?
			luaC_barrier(L, curr_func(L), tvalue_minus(L.top, 1))
		}
	}
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) //ref
	L.top = top[0]
	lua_unlock(L)
}

func lua_pushvalue(L *lua_State, idx int) {
	lua_lock(L)
	setobj2s(L, L.top, index2adr(L, idx))
	api_incr_top(L)
	lua_unlock(L)
}

//
// ** access functions (stack . C)
//

func lua_type(L *lua_State, idx int) int {
	o := index2adr(L, idx) //StkId
	if o == luaO_nilobject {
		return LUA_TNONE
	}
	return ttype(o)
}

func lua_typename(L *lua_State, t int) *CharPtr {
	//UNUSED(L);
	if t == LUA_TNONE {
		return charptr("no value")
	}
	return luaT_typenames[t]
}

func lua_iscfunction(L *lua_State, idx int) bool {
	o := index2adr(L, idx) //StkId
	return iscfunction(o)
}

func lua_isnumber(L *lua_State, idx int) int {
	n := newTValue()
	o := index2adr(L, idx)
	o_ref := make([]*TValue, 1)
	o_ref[0] = o
	ret := tonumber(o_ref, n) //ref
	o = o_ref[0]
	return ret
}

func lua_isstring(L *lua_State, idx int) int {
	t := lua_type(L, idx)
	if t == LUA_TSTRING || t == LUA_TNUMBER {
		return 1
	}
	return 0
}

func lua_isuserdata(L *lua_State, idx int) int {
	o := index2adr(L, idx)
	if ttisuserdata(o) || ttislightuserdata(o) {
		return 1
	}
	return 0
}

func lua_rawequal(L *lua_State, index1 int, index2 int) int {
	o1 := index2adr(L, index1) //StkId
	o2 := index2adr(L, index2) //StkId
	if o1 == luaO_nilobject || o2 == luaO_nilobject {
		return 0
	}
	return luaO_rawequalObj(o1, o2)
}

func lua_equal(L *lua_State, index1 int, index2 int) int {
	lua_lock(L)                // may call tag method
	o1 := index2adr(L, index1) //StkId
	o2 := index2adr(L, index2) //StkId
	var i int
	if o1 == luaO_nilobject || o2 == luaO_nilobject {
		i = 0
	} else {
		i = equalobj(L, o1, o2)
	}
	lua_unlock(L)
	return i
}

func lua_lessthan(L *lua_State, index1 int, index2 int) int {
	lua_lock(L)                // may call tag method
	o1 := index2adr(L, index1) //StkId
	o2 := index2adr(L, index2) //StkId
	var i int
	if o1 == luaO_nilobject || o2 == luaO_nilobject {
		i = 0
	} else {
		i = luaV_lessthan(L, o1, o2)
	}
	lua_unlock(L)
	return i
}

func lua_tonumber(L *lua_State, idx int) float64 { //lua_Number
	n := newTValue()
	o := index2adr(L, idx)
	o_ref := make([]*TValue, 1)
	o_ref[0] = o
	ret := tonumber(o_ref, n) //ref
	o = o_ref[0]
	if ret != 0 {
		return nvalue(o)
	}
	return 0
}

func lua_tointeger(L *lua_State, idx int) int { //lua_Integer - Int32
	n := newTValue()
	o := index2adr(L, idx)
	o_ref := make([]*TValue, 1)
	o_ref[0] = o
	ret := tonumber(o_ref, n) //ref
	o = o_ref[0]
	if ret != 0 {
		res := make([]int, 1)        //lua_Integer - Int32
		num := nvalue(o)             //lua_Number - Double
		lua_number2integer(res, num) //out
		return res[0]
	}
	return 0
}

func lua_toboolean(L *lua_State, idx int) int {
	o := index2adr(L, idx)
	if l_isfalse(o) == 0 {
		return 1
	}
	return 0
}

func lua_tolstring(L *lua_State, idx int, len []int) *CharPtr { //uint - out
	o := index2adr(L, idx) //StkId
	if !ttisstring(o) {
		lua_lock(L) // `luaV_tostring' may create a new string
		if luaV_tostring(L, o) == 0 {
			// conversion failed?
			len[0] = 0
			lua_unlock(L)
			return nil
		}
		luaC_checkGC(L)
		o = index2adr(L, idx) // previous call may reallocate the stack
		lua_unlock(L)
	}
	len[0] = tsvalue(o).len
	return svalue(o)
}

func lua_objlen(L *lua_State, idx int) int { //uint
	o := index2adr(L, idx) //StkId
	switch ttype(o) {
	case LUA_TSTRING:
		return tsvalue(o).len

	case LUA_TUSERDATA:
		return uvalue(o).len

	case LUA_TTABLE:
		return luaH_getn(hvalue(o)) //(uint)

	case LUA_TNUMBER:
		var l int   //uint
		lua_lock(L) // `luaV_tostring' may create a new string
		if luaV_tostring(L, o) != 0 {
			l = tsvalue(o).len
		} else {
			l = 0
		}
		lua_unlock(L)
		return l

	default:
		return 0
	}
}

func lua_tocfunction(L *lua_State, idx int) lua_CFunction {
	o := index2adr(L, idx) //StkId
	if !iscfunction(o) {
		return nil
	}
	return clvalue(o).c.f
}

func lua_touserdata(L *lua_State, idx int) interface{} {
	o := index2adr(L, idx) //StkId
	switch ttype(o) {
	case LUA_TUSERDATA:
		return rawuvalue(o).user_data
	case LUA_TLIGHTUSERDATA:
		return pvalue(o)
	default:
		return nil
	}
}

func lua_tothread(L *lua_State, idx int) *lua_State {
	o := index2adr(L, idx) //StkId
	if !ttisthread(o) {
		return nil
	}
	return thvalue(o)
}

func lua_topointer(L *lua_State, idx int) interface{} {
	o := index2adr(L, idx) //StkId
	switch ttype(o) {
	case LUA_TTABLE:
		return hvalue(o)
	case LUA_TFUNCTION:
		return clvalue(o)
	case LUA_TTHREAD:
		return thvalue(o)
	case LUA_TUSERDATA, LUA_TLIGHTUSERDATA:
		return lua_touserdata(L, idx)
	default:
		return nil
	}
}

//
// ** push functions (C . stack)
//

func lua_pushnil(L *lua_State) {
	lua_lock(L)
	setnilvalue(L.top)
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushnumber(L *lua_State, n float64) { //lua_Number - Double
	lua_lock(L)
	setnvalue(L.top, n)
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushinteger(L *lua_State, n int) { //lua_Integer - Int32
	lua_lock(L)
	setnvalue(L.top, cast_num(n))
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushlstring(L *lua_State, s *CharPtr, len int) { //uint
	lua_lock(L)
	luaC_checkGC(L)
	setsvalue2s(L, L.top, luaS_newlstr(L, s, len).GCObjectPtr())
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushstring(L *lua_State, s *CharPtr) {
	if charptr_isEqual(s, nil) {
		lua_pushnil(L)
	} else {
		lua_pushlstring(L, s, strlen(s)) //(uint)
	}
}

func lua_pushvfstring(L *lua_State, fmt *CharPtr, argp []interface{}) *CharPtr {
	lua_lock(L)
	luaC_checkGC(L)
	ret := luaO_pushvfstring(L, fmt, argp...)
	lua_unlock(L)
	return ret
}

// Go: renamed from LuaAPI.lua_pushfstring(lua_State, CharPtr): Go has no
// overloading, and Java's two forms (`fmt' and `fmt' plus `Object... p') are
// collapsed into this one variadic function. Calling it with just `fmt' is the
// Java two-argument form (which passed a null argument array).
func lua_pushfstring(L *lua_State, fmt *CharPtr, p ...interface{}) *CharPtr {
	lua_lock(L)
	luaC_checkGC(L)
	ret := luaO_pushvfstring(L, fmt, p...)
	lua_unlock(L)
	return ret
}

func lua_pushcclosure(L *lua_State, fn lua_CFunction, n int) {
	lua_lock(L)
	luaC_checkGC(L)
	api_checknelems(L, n)
	cl := luaF_newCclosure(L, n, getcurrenv(L))
	cl.c.f = fn
	L.top = tvalue_minus(L.top, n)
	for n != 0 { // while (n-- != 0)
		n--
		setobj2n(L, cl.c.upvalue[n], tvalue_plus(L.top, n))
	}
	setclvalue(L, L.top, cl)
	lua_assert(iswhite(obj2gco(cl)))
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushboolean(L *lua_State, b int) {
	lua_lock(L)
	if b != 0 { // ensure that true is 1
		setbvalue(L.top, 1)
	} else {
		setbvalue(L.top, 0)
	}
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushlightuserdata(L *lua_State, p interface{}) {
	lua_lock(L)
	setpvalue(L.top, p)
	api_incr_top(L)
	lua_unlock(L)
}

func lua_pushthread(L *lua_State) int {
	lua_lock(L)
	setthvalue(L, L.top, L.GCObjectPtr())
	api_incr_top(L)
	lua_unlock(L)
	if G(L).mainthread == L {
		return 1
	}
	return 0
}

//
// ** get functions (Lua . stack)
//

func lua_gettable(L *lua_State, idx int) {
	lua_lock(L)
	t := index2adr(L, idx) //StkId
	api_checkvalidindex(L, t)
	luaV_gettable(L, t, tvalue_minus(L.top, 1), tvalue_minus(L.top, 1))
	lua_unlock(L)
}

func lua_getfield(L *lua_State, idx int, k *CharPtr) {
	lua_lock(L)
	t := index2adr(L, idx) //StkId
	api_checkvalidindex(L, t)
	key := newTValue()
	setsvalue(L, key, luaS_new(L, k).GCObjectPtr())
	luaV_gettable(L, t, key, L.top)
	api_incr_top(L)
	lua_unlock(L)
}

func lua_rawget(L *lua_State, idx int) {
	lua_lock(L)
	t := index2adr(L, idx) //StkId
	api_check(L, ttistable(t))
	setobj2s(L, tvalue_minus(L.top, 1), luaH_get(hvalue(t), tvalue_minus(L.top, 1)))
	lua_unlock(L)
}

func lua_rawgeti(L *lua_State, idx int, n int) {
	lua_lock(L)
	o := index2adr(L, idx) //StkId
	api_check(L, ttistable(o))
	setobj2s(L, L.top, luaH_getnum(hvalue(o), n))
	api_incr_top(L)
	lua_unlock(L)
}

func lua_createtable(L *lua_State, narray int, nrec int) {
	lua_lock(L)
	luaC_checkGC(L)
	sethvalue(L, L.top, luaH_new(L, narray, nrec))
	api_incr_top(L)
	lua_unlock(L)
}

func lua_getmetatable(L *lua_State, objindex int) int {
	lua_lock(L)
	obj := index2adr(L, objindex)
	var mt *Table
	var res int
	switch ttype(obj) {
	case LUA_TTABLE:
		mt = hvalue(obj).metatable
	case LUA_TUSERDATA:
		mt = uvalue(obj).metatable
	default:
		mt = G(L).mt[ttype(obj)]
	}
	if mt == nil {
		res = 0
	} else {
		sethvalue(L, L.top, mt)
		api_incr_top(L)
		res = 1
	}
	lua_unlock(L)
	return res
}

func lua_getfenv(L *lua_State, idx int) {
	lua_lock(L)
	o := index2adr(L, idx) //StkId
	api_checkvalidindex(L, o)
	switch ttype(o) {
	case LUA_TFUNCTION:
		sethvalue(L, L.top, clvalue(o).c.getEnv())
	case LUA_TUSERDATA:
		sethvalue(L, L.top, uvalue(o).env)
	case LUA_TTHREAD:
		setobj2s(L, L.top, gt(thvalue(o)))
	default:
		setnilvalue(L.top)
	}
	api_incr_top(L)
	lua_unlock(L)
}

//
// ** set functions (stack . Lua)
//

func lua_settable(L *lua_State, idx int) {
	lua_lock(L)
	api_checknelems(L, 2)
	t := index2adr(L, idx) //StkId
	api_checkvalidindex(L, t)
	luaV_settable(L, t, tvalue_minus(L.top, 2), tvalue_minus(L.top, 1))
	L.top = tvalue_minus(L.top, 2) // pop index and value
	lua_unlock(L)
}

func lua_setfield(L *lua_State, idx int, k *CharPtr) {
	lua_lock(L)
	api_checknelems(L, 1)
	t := index2adr(L, idx) //StkId
	api_checkvalidindex(L, t)
	key := newTValue()
	setsvalue(L, key, luaS_new(L, k).GCObjectPtr())
	luaV_settable(L, t, key, tvalue_minus(L.top, 1))
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) // pop value  - ref
	L.top = top[0]
	lua_unlock(L)
}

func lua_rawset(L *lua_State, idx int) {
	lua_lock(L)
	api_checknelems(L, 2)
	t := index2adr(L, idx) //StkId
	api_check(L, ttistable(t))
	setobj2t(L, luaH_set(L, hvalue(t), tvalue_minus(L.top, 2)), tvalue_minus(L.top, 1))
	luaC_barriert(L, hvalue(t), tvalue_minus(L.top, 1))
	L.top = tvalue_minus(L.top, 2)
	lua_unlock(L)
}

func lua_rawseti(L *lua_State, idx int, n int) {
	lua_lock(L)
	api_checknelems(L, 1)
	o := index2adr(L, idx) //StkId
	api_check(L, ttistable(o))
	setobj2t(L, luaH_setnum(L, hvalue(o), n), tvalue_minus(L.top, 1))
	luaC_barriert(L, hvalue(o), tvalue_minus(L.top, 1))
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) //ref
	L.top = top[0]
	lua_unlock(L)
}

func lua_setmetatable(L *lua_State, objindex int) int {
	lua_lock(L)
	api_checknelems(L, 1)
	obj := index2adr(L, objindex)
	api_checkvalidindex(L, obj)
	var mt *Table
	if ttisnil(tvalue_minus(L.top, 1)) {
		mt = nil
	} else {
		api_check(L, ttistable(tvalue_minus(L.top, 1)))
		mt = hvalue(tvalue_minus(L.top, 1))
	}
	switch ttype(obj) {
	case LUA_TTABLE:
		hvalue(obj).metatable = mt
		if mt != nil {
			luaC_objbarriert(L, hvalue(obj), mt)
		}
	case LUA_TUSERDATA:
		uvalue(obj).metatable = mt
		if mt != nil {
			luaC_objbarrier(L, rawuvalue(obj), mt)
		}
	default:
		G(L).mt[ttype(obj)] = mt
	}
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) //ref
	L.top = top[0]
	lua_unlock(L)
	return 1
}

func lua_setfenv(L *lua_State, idx int) int {
	lua_lock(L)
	res := 1
	api_checknelems(L, 1)
	o := index2adr(L, idx) //StkId
	api_checkvalidindex(L, o)
	api_check(L, ttistable(tvalue_minus(L.top, 1)))
	switch ttype(o) {
	case LUA_TFUNCTION:
		clvalue(o).c.setEnv(hvalue(tvalue_minus(L.top, 1)))
	case LUA_TUSERDATA:
		uvalue(o).env = hvalue(tvalue_minus(L.top, 1))
	case LUA_TTHREAD:
		sethvalue(L, gt(thvalue(o)), hvalue(tvalue_minus(L.top, 1)))
	default:
		res = 0
	}
	if res != 0 {
		luaC_objbarrier(L, gcvalue(o), hvalue(tvalue_minus(L.top, 1)))
	}
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) //ref
	L.top = top[0]
	lua_unlock(L)
	return res
}

//
// ** `load' and `call' functions (run Lua code)
//

func adjustresults(L *lua_State, nres int) {
	if nres == LUA_MULTRET && tvalue_ge(L.top, L.ci.top) {
		L.ci.top = L.top
	}
}

func checkresults(L *lua_State, na int, nr int) {
	api_check(L, nr == LUA_MULTRET || (tvalue_diff(L.ci.top, L.top) >= nr-na))
}

func lua_call(L *lua_State, nargs int, nresults int) {
	lua_lock(L)
	api_checknelems(L, nargs+1)
	checkresults(L, nargs, nresults)
	func_ := tvalue_minus(L.top, nargs+1) //StkId
	luaD_call(L, func_, nresults)
	adjustresults(L, nresults)
	lua_unlock(L)
}

// ** Execute a protected call.
type CallS struct {
	// data to `f_call'
	func_    *TValue //StkId
	nresults int
}

func f_call(L *lua_State, ud interface{}) {
	c, _ := ud.(*CallS)
	luaD_call(L, c.func_, c.nresults)
}

func lua_pcall(L *lua_State, nargs int, nresults int, errfunc int) int {
	c := &CallS{}
	lua_lock(L)
	api_checknelems(L, nargs+1)
	checkresults(L, nargs, nresults)
	var func_ int //ptrdiff_t - Int32
	if errfunc == 0 {
		func_ = 0
	} else {
		o := index2adr(L, errfunc) //StkId
		api_checkvalidindex(L, o)
		func_ = savestack(L, o)
	}
	c.func_ = tvalue_minus(L.top, nargs+1) // function to be called
	c.nresults = nresults
	status := luaD_pcall(L, f_call, c, savestack(L, c.func_), func_)
	adjustresults(L, nresults)
	lua_unlock(L)
	return status
}

// ** Execute a protected C call.
type CCallS struct {
	// data to `f_Ccall'
	func_ lua_CFunction
	ud    interface{}
}

func f_Ccall(L *lua_State, ud interface{}) {
	c, _ := ud.(*CCallS)
	cl := luaF_newCclosure(L, 0, getcurrenv(L))
	cl.c.f = c.func_
	setclvalue(L, L.top, cl) // push function
	api_incr_top(L)
	setpvalue(L.top, c.ud) // push only argument
	api_incr_top(L)
	luaD_call(L, tvalue_minus(L.top, 2), 0)
}

func lua_cpcall(L *lua_State, func_ lua_CFunction, ud interface{}) int {
	c := &CCallS{}
	lua_lock(L)
	c.func_ = func_
	c.ud = ud
	status := luaD_pcall(L, f_Ccall, c, savestack(L, L.top), 0)
	lua_unlock(L)
	return status
}

func lua_load(L *lua_State, reader lua_Reader, data interface{}, chunkname *CharPtr) int {
	z := newZIO() // new LuaZIO.ZIO()
	lua_lock(L)
	if charptr_isEqual(chunkname, nil) {
		chunkname = charptr("?")
	}
	luaZ_init(L, z, reader, data)
	status := luaD_protectedparser(L, z, chunkname)
	lua_unlock(L)
	return status
}

func lua_dump(L *lua_State, writer lua_Writer, data interface{}) int {
	lua_lock(L)
	var status int
	api_checknelems(L, 1)
	o := tvalue_minus(L.top, 1)
	if isLfunction(o) {
		status = luaU_dump(L, clvalue(o).l.p, writer, data, 0)
	} else {
		status = 1
	}
	lua_unlock(L)
	return status
}

func lua_status(L *lua_State) int {
	return int(L.status)
}

//
// ** Garbage-collection function
//

func lua_gc(L *lua_State, what int, data int) int {
	res := 0
	lua_lock(L)
	g := G(L)
	switch what {
	case LUA_GCSTOP:
		g.GCthreshold = MAX_LUMEM
	case LUA_GCRESTART:
		g.GCthreshold = g.totalbytes
	case LUA_GCCOLLECT:
		luaC_fullgc(L)
	case LUA_GCCOUNT:
		// GC values are expressed in Kbytes: #bytes/2^10
		res = cast_int(g.totalbytes >> 10)
	case LUA_GCCOUNTB:
		res = cast_int(g.totalbytes & 0x3ff)
	case LUA_GCSTEP:
		a := int64(data) << 10 //lu_mem - UInt32 - lu_mem - UInt32
		if a <= g.totalbytes {
			g.GCthreshold = g.totalbytes - a //(uint)
		} else {
			g.GCthreshold = 0
		}
		for g.GCthreshold <= g.totalbytes {
			luaC_step(L)
			if g.gcstate == GCSpause {
				// end of cycle?
				res = 1 // signal it
				break
			}
		}
	case LUA_GCSETPAUSE:
		res = g.gcpause
		g.gcpause = data
	case LUA_GCSETSTEPMUL:
		res = g.gcstepmul
		g.gcstepmul = data
	default:
		res = -1 // invalid option
	}
	lua_unlock(L)
	return res
}

//
// ** miscellaneous functions
//

func lua_error(L *lua_State) int {
	lua_lock(L)
	api_checknelems(L, 1)
	luaG_errormsg(L)
	lua_unlock(L)
	return 0 // to avoid warnings
}

func lua_next(L *lua_State, idx int) int {
	lua_lock(L)
	t := index2adr(L, idx) //StkId
	api_check(L, ttistable(t))
	more := luaH_next(L, hvalue(t), tvalue_minus(L.top, 1))
	if more != 0 {
		api_incr_top(L)
	} else { // no more elements
		top := make([]*TValue, 1)
		top[0] = L.top
		//StkId
		tvalue_dec(top) // remove key  - ref
		L.top = top[0]
	}
	lua_unlock(L)
	return more
}

func lua_concat(L *lua_State, n int) {
	lua_lock(L)
	api_checknelems(L, n)
	if n >= 2 {
		luaC_checkGC(L)
		luaV_concat(L, n, cast_int(tvalue_diff(L.top, L.base_))-1) //FIXME:
		L.top = tvalue_minus(L.top, n-1)
	} else if n == 0 {
		// push empty string
		setsvalue2s(L, L.top, luaS_newlstr(L, charptr(""), 0).GCObjectPtr())
		api_incr_top(L)
	}
	// else n == 1; nothing to do
	lua_unlock(L)
}

func lua_getallocf(L *lua_State, ud []interface{}) lua_Alloc { //ref
	lua_lock(L)
	if ud[0] != nil {
		ud[0] = G(L).ud
	}
	f := G(L).frealloc
	lua_unlock(L)
	return f
}

func lua_setallocf(L *lua_State, f lua_Alloc, ud interface{}) {
	lua_lock(L)
	G(L).ud = ud
	G(L).frealloc = f
	lua_unlock(L)
}

func lua_newuserdata(L *lua_State, size int) interface{} { //uint
	lua_lock(L)
	luaC_checkGC(L)
	u := luaS_newudata(L, size, getcurrenv(L))
	setuvalue(L, L.top, u.GCObjectPtr())
	api_incr_top(L)
	lua_unlock(L)
	return u.user_data
}

// Go: renamed from LuaAPI.lua_newuserdata(lua_State, ClassType): Go has no
// overloading; the int-taking form above keeps the plain name. LuaString's
// single luaS_newudata covers both Java overloads through its `interface{}'
// size/type parameter.
func lua_newuserdata_type(L *lua_State, t *ClassType) interface{} {
	lua_lock(L)
	luaC_checkGC(L)
	u := luaS_newudata(L, t, getcurrenv(L))
	setuvalue(L, L.top, u.GCObjectPtr())
	api_incr_top(L)
	lua_unlock(L)
	return u.user_data
}

func aux_upvalue(fi *TValue, n int, val []*TValue) *CharPtr { //ref - StkId
	if !ttisfunction(fi) {
		return nil
	}
	f := clvalue(fi)
	if f.c.getIsC() != 0 {
		if !(1 <= n && n <= int(f.c.getNupvalues())) {
			return nil
		}
		val[0] = f.c.upvalue[n-1]
		return charptr("")
	}
	p := f.l.p
	if !(1 <= n && n <= p.sizeupvalues) {
		return nil
	}
	val[0] = f.l.upvals[n-1].v
	return getstr(p.upvalues[n-1])
}

func lua_getupvalue(L *lua_State, funcindex int, n int) *CharPtr {
	lua_lock(L)
	val := newTValue()
	val_ref := make([]*TValue, 1)
	val_ref[0] = val
	name := aux_upvalue(index2adr(L, funcindex), n, val_ref) //ref
	val = val_ref[0]
	if charptr_isNotEqual(name, nil) {
		setobj2s(L, L.top, val)
		api_incr_top(L)
	}
	lua_unlock(L)
	return name
}

func lua_setupvalue(L *lua_State, funcindex int, n int) *CharPtr {
	lua_lock(L)
	val := newTValue()
	fi := index2adr(L, funcindex) //StkId
	api_checknelems(L, 1)
	val_ref := make([]*TValue, 1)
	val_ref[0] = val
	name := aux_upvalue(fi, n, val_ref) //ref
	val = val_ref[0]
	if charptr_isNotEqual(name, nil) {
		top := make([]*TValue, 1)
		top[0] = L.top
		//StkId
		tvalue_dec(top) //ref
		L.top = top[0]
		setobj(L, val, L.top)
		luaC_barrier(L, clvalue(fi), L.top)
	}
	lua_unlock(L)
	return name
}
