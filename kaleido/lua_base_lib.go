package kaleido

//
// ** $Id: lbaselib.c,v 1.191.1.6 2008/02/14 16:46:22 roberto Exp $
// ** Basic library
// ** See Copyright Notice in lua.h
//

//using lua_Number = System.Double;

// ** If your system does not support `stdout', you can just remove this function.
// ** If you need, you can define your own `print' function, following this
// ** model but changing `fputs' to put the strings at a proper place
// ** (a console window or a log file, for instance).
func luaB_print(L *lua_State) int {
	n := lua_gettop(L) // number of arguments
	lua_getglobal(L, charptr("tostring"))
	for i := 1; i <= n; i++ {
		var s *CharPtr
		lua_pushvalue(L, -1) // function to be called
		lua_pushvalue(L, i)  // value to print
		lua_call(L, 1, 1)
		s = lua_tostring(L, -1) // get result
		if charptr_isEqual(s, nil) {
			return luaL_error(L, charptr(LUA_QL("tostring").toString()+" must return a string to "+LUA_QL("print").toString()))
		}
		if i > 1 {
			fputs(charptr("\t"), stdout)
		}
		fputs(s, stdout)
		lua_pop(L, 1) // pop result
	}
	StreamProxyWrite("\n")
	return 0
}

func luaB_tonumber(L *lua_State) int {
	base_ := luaL_optint(L, 2, 10)
	if base_ == 10 {
		// standard conversion
		luaL_checkany(L, 1)
		if lua_isnumber(L, 1) != 0 {
			lua_pushnumber(L, lua_tonumber(L, 1))
			return 1
		}
	} else {
		s1 := luaL_checkstring(L, 1)
		s2 := make([]*CharPtr, 1)
		s2[0] = newCharPtr()
		var n int64 //ulong
		luaL_argcheck(L, 2 <= base_ && base_ <= 36, 2, "base out of range")
		n = strtoul(s1, s2, base_) //out
		if charptr_isNotEqual(s1, s2[0]) {
			// at least one valid digit?
			for isspace(int(s2[0].get(0))) {
				s2[0] = s2[0].next() // skip trailing spaces
			}
			if s2[0].get(0) == 0 {
				// no invalid trailing characters?
				lua_pushnumber(L, float64(n)) //lua_Number
				return 1
			}
		}
	}
	lua_pushnil(L) // else not a number
	return 1
}

func luaB_error(L *lua_State) int {
	level := luaL_optint(L, 2, 1)
	lua_settop(L, 1)
	if (lua_isstring(L, 1) != 0) && (level > 0) {
		// add extra information?
		luaL_where(L, level)
		lua_pushvalue(L, 1)
		lua_concat(L, 2)
	}
	return lua_error(L)
}

func luaB_getmetatable(L *lua_State) int {
	luaL_checkany(L, 1)
	if lua_getmetatable(L, 1) == 0 {
		lua_pushnil(L)
		return 1 // no metatable
	}
	luaL_getmetafield(L, 1, charptr("__metatable"))
	return 1 // returns either __metatable field (if present) or metatable
}

func luaB_setmetatable(L *lua_State) int {
	t := lua_type(L, 2)
	luaL_checktype(L, 1, LUA_TTABLE)
	luaL_argcheck(L, t == LUA_TNIL || t == LUA_TTABLE, 2, "nil or table expected")
	if luaL_getmetafield(L, 1, charptr("__metatable")) != 0 {
		luaL_error(L, charptr("cannot change a protected metatable"))
	}
	lua_settop(L, 2)
	lua_setmetatable(L, 1)
	return 1
}

func getfunc(L *lua_State, opt int) {
	if lua_isfunction(L, 1) {
		lua_pushvalue(L, 1)
	} else {
		ar := newLuaDebug()
		var level int
		if opt != 0 {
			level = luaL_optint(L, 1, 1)
		} else {
			level = luaL_checkint(L, 1)
		}
		luaL_argcheck(L, level >= 0, 1, "level must be non-negative")
		if lua_getstack(L, level, ar) == 0 {
			luaL_argerror(L, 1, charptr("invalid level"))
		}
		lua_getinfo(L, charptr("f"), ar)
		if lua_isnil(L, -1) {
			luaL_error(L, charptr("no function environment for tail call at level %d"), level)
		}
	}
}

func luaB_getfenv(L *lua_State) int {
	getfunc(L, 1)
	if lua_iscfunction(L, -1) { // is a C function?
		lua_pushvalue(L, LUA_GLOBALSINDEX) // return the thread's global env.
	} else {
		lua_getfenv(L, -1)
	}
	return 1
}

func luaB_setfenv(L *lua_State) int {
	luaL_checktype(L, 2, LUA_TTABLE)
	getfunc(L, 0)
	lua_pushvalue(L, 2)
	if (lua_isnumber(L, 1) != 0) && (lua_tonumber(L, 1) == 0) {
		// change environment of current thread
		lua_pushthread(L)
		lua_insert(L, -2)
		lua_setfenv(L, -2)
		return 0
	} else if lua_iscfunction(L, -2) || lua_setfenv(L, -2) == 0 {
		luaL_error(L, charptr(LUA_QL("setfenv").toString()+" cannot change environment of given object"))
	}
	return 1
}

func luaB_rawequal(L *lua_State) int {
	luaL_checkany(L, 1)
	luaL_checkany(L, 2)
	lua_pushboolean(L, lua_rawequal(L, 1, 2))
	return 1
}

func luaB_rawget(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	luaL_checkany(L, 2)
	lua_settop(L, 2)
	lua_rawget(L, 1)
	return 1
}

func luaB_rawset(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	luaL_checkany(L, 2)
	luaL_checkany(L, 3)
	lua_settop(L, 3)
	lua_rawset(L, 1)
	return 1
}

func luaB_gcinfo(L *lua_State) int {
	lua_pushinteger(L, lua_getgccount(L))
	return 1
}

var opts = []*CharPtr{
	charptr("stop"),
	charptr("restart"),
	charptr("collect"),
	charptr("count"),
	charptr("step"),
	charptr("setpause"),
	charptr("setstepmul"),
	nil,
}

var optsnum = []int{
	LUA_GCSTOP,
	LUA_GCRESTART,
	LUA_GCCOLLECT,
	LUA_GCCOUNT,
	LUA_GCSTEP,
	LUA_GCSETPAUSE,
	LUA_GCSETSTEPMUL,
}

func luaB_collectgarbage(L *lua_State) int {
	o := luaL_checkoption(L, 1, charptr("collect"), opts)
	ex := luaL_optint(L, 2, 0)
	res := lua_gc(L, optsnum[o], ex)
	switch optsnum[o] {
	case LUA_GCCOUNT:
		b := lua_gc(L, LUA_GCCOUNTB, 0)
		lua_pushnumber(L, float64(res)+(float64(b)/1024)) //lua_Number
		return 1
	case LUA_GCSTEP:
		lua_pushboolean(L, res)
		return 1
	default:
		lua_pushnumber(L, float64(res))
		return 1
	}
}

func luaB_type(L *lua_State) int {
	luaL_checkany(L, 1)
	lua_pushstring(L, luaL_typename(L, 1))
	return 1
}

func luaB_next(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	lua_settop(L, 2) // create a 2nd argument if there isn't one
	if lua_next(L, 1) != 0 {
		return 2
	}
	lua_pushnil(L)
	return 1
}

func luaB_pairs(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	lua_pushvalue(L, lua_upvalueindex(1)) // return generator,
	lua_pushvalue(L, 1)                   // state,
	lua_pushnil(L)                        // and initial value
	return 3
}

func ipairsaux(L *lua_State) int {
	i := luaL_checkint(L, 2)
	luaL_checktype(L, 1, LUA_TTABLE)
	i++ // next value
	lua_pushinteger(L, i)
	lua_rawgeti(L, 1, i)
	if lua_isnil(L, -1) {
		return 0
	}
	return 2
}

func luaB_ipairs(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	lua_pushvalue(L, lua_upvalueindex(1)) // return generator,
	lua_pushvalue(L, 1)                   // state,
	lua_pushinteger(L, 0)                 // and initial value
	return 3
}

func load_aux(L *lua_State, status int) int {
	if status == 0 { // OK?
		return 1
	}
	lua_pushnil(L)
	lua_insert(L, -2) // put before error message
	return 2          // return nil plus error message
}

func luaB_loadstring(L *lua_State) int {
	l := make([]int, 1)             //uint
	s := luaL_checklstring(L, 1, l) //out
	chunkname := luaL_optstring(L, 2, s)
	return load_aux(L, luaL_loadbuffer(L, s, l[0], chunkname))
}

func luaB_loadfile(L *lua_State) int {
	fname := luaL_optstring(L, 1, nil)
	return load_aux(L, luaL_loadfile(L, fname))
}

// ** Reader for generic `load' function: `lua_load' uses the
// ** stack for internal stuff, so the reader cannot change the
// ** stack top. Instead, it keeps its resulting string in a
// ** reserved slot inside the stack.
func generic_reader(L *lua_State, ud interface{}, size []int) *CharPtr { //uint - out
	//(void)ud;  /* to avoid warnings */
	luaL_checkstack(L, 2, charptr("too many nested functions"))
	lua_pushvalue(L, 1) // get function
	lua_call(L, 0, 1)   // call it
	if lua_isnil(L, -1) {
		size[0] = 0
		return nil
	} else if lua_isstring(L, -1) != 0 {
		lua_replace(L, 3)                // save string in a reserved stack slot
		return lua_tolstring(L, 3, size) //out
	}
	size[0] = 0
	luaL_error(L, charptr("reader function must return a string"))
	return nil // to avoid warnings
}

func luaB_load(L *lua_State) int {
	cname := luaL_optstring(L, 2, charptr("=(load)"))
	luaL_checktype(L, 1, LUA_TFUNCTION)
	lua_settop(L, 3) // function, eventual name, plus one reserved slot
	status := lua_load(L, lua_Reader(generic_reader), nil, cname)
	return load_aux(L, status)
}

func luaB_dofile(L *lua_State) int {
	fname := luaL_optstring(L, 1, nil)
	n := lua_gettop(L)
	if luaL_loadfile(L, fname) != 0 {
		lua_error(L)
	}
	lua_call(L, 0, LUA_MULTRET)
	return lua_gettop(L) - n
}

func luaB_assert(L *lua_State) int {
	luaL_checkany(L, 1)
	if lua_toboolean(L, 1) == 0 {
		return luaL_error(L, charptr("%s"), luaL_optstring(L, 2, charptr("assertion failed!")))
	}
	return lua_gettop(L)
}

func luaB_unpack(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	i := luaL_optint(L, 2, 1)
	e := luaL_opt_integer(L, luaL_checkint, 3, float64(luaL_getn(L, 1)))
	if i > e {
		return 0 // empty range
	}
	n := e - i + 1                             // number of elements
	if n <= 0 || (lua_checkstack(L, n) == 0) { // n <= 0 means arith. overflow
		return luaL_error(L, charptr("too many results to unpack"))
	}
	lua_rawgeti(L, 1, i) // push arg[i] (avoiding overflow problems)
	for i < e {          // push arg[i + 1...e]
		i++
		lua_rawgeti(L, 1, i)
	}
	return n
}

func luaB_select(L *lua_State) int {
	n := lua_gettop(L)
	if lua_type(L, 1) == LUA_TSTRING && lua_tostring(L, 1).get(0) == '#' {
		lua_pushinteger(L, n-1)
		return 1
	}
	i := luaL_checkint(L, 1)
	if i < 0 {
		i = n + i
	} else if i > n {
		i = n
	}
	luaL_argcheck(L, 1 <= i, 1, "index out of range")
	return n - i
}

func luaB_pcall(L *lua_State) int {
	luaL_checkany(L, 1)
	status := lua_pcall(L, lua_gettop(L)-1, LUA_MULTRET, 0)
	if status == 0 {
		lua_pushboolean(L, 1)
	} else {
		lua_pushboolean(L, 0)
	}
	lua_insert(L, 1)
	return lua_gettop(L) // return status + all results
}

func luaB_xpcall(L *lua_State) int {
	luaL_checkany(L, 2)
	lua_settop(L, 2)
	lua_insert(L, 1) // put error function under function to be called
	status := lua_pcall(L, 0, LUA_MULTRET, 1)
	if status == 0 {
		lua_pushboolean(L, 1)
	} else {
		lua_pushboolean(L, 0)
	}
	lua_replace(L, 1)
	return lua_gettop(L) // return status + all results
}

func luaB_tostring(L *lua_State) int {
	luaL_checkany(L, 1)
	if luaL_callmeta(L, 1, charptr("__tostring")) != 0 { // is there a metafield?
		return 1 // use its value
	}
	switch lua_type(L, 1) {
	case LUA_TNUMBER:
		lua_pushstring(L, lua_tostring(L, 1))
	case LUA_TSTRING:
		lua_pushvalue(L, 1)
	case LUA_TBOOLEAN:
		if lua_toboolean(L, 1) != 0 {
			lua_pushstring(L, charptr("true"))
		} else {
			lua_pushstring(L, charptr("false"))
		}
	case LUA_TNIL:
		lua_pushliteral(L, charptr("nil"))
	default:
		lua_pushfstring(L, charptr("%s: %p"), luaL_typename(L, 1), lua_topointer(L, 1))
	}
	return 1
}

func luaB_newproxy(L *lua_State) int {
	lua_settop(L, 1)
	lua_newuserdata(L, 0) // create proxy
	if lua_toboolean(L, 1) == 0 {
		return 1 // no metatable
	} else if lua_isboolean(L, 1) {
		lua_newtable(L)      // create a new metatable `m'...
		lua_pushvalue(L, -1) //... and mark `m' as a valid metatable
		lua_pushboolean(L, 1)
		lua_rawset(L, lua_upvalueindex(1)) // weaktable[m] = true
	} else {
		validproxy := 0 // to check if weaktable[metatable(u)] == true
		if lua_getmetatable(L, 1) != 0 {
			lua_rawget(L, lua_upvalueindex(1))
			validproxy = lua_toboolean(L, -1)
			lua_pop(L, 1) // remove value
		}
		luaL_argcheck(L, validproxy != 0, 1, "boolean or proxy expected")
		lua_getmetatable(L, 1) // metatable is valid; get it
	}
	lua_setmetatable(L, 2)
	return 1
}

var base_funcs = []*luaL_Reg{
	newLuaL_Reg(charptr("assert"), lua_CFunction(luaB_assert)),
	newLuaL_Reg(charptr("collectgarbage"), lua_CFunction(luaB_collectgarbage)),
	newLuaL_Reg(charptr("dofile"), lua_CFunction(luaB_dofile)),
	newLuaL_Reg(charptr("error"), lua_CFunction(luaB_error)),
	newLuaL_Reg(charptr("gcinfo"), lua_CFunction(luaB_gcinfo)),
	newLuaL_Reg(charptr("getfenv"), lua_CFunction(luaB_getfenv)),
	newLuaL_Reg(charptr("getmetatable"), lua_CFunction(luaB_getmetatable)),
	newLuaL_Reg(charptr("loadfile"), lua_CFunction(luaB_loadfile)),
	newLuaL_Reg(charptr("load"), lua_CFunction(luaB_load)),
	newLuaL_Reg(charptr("loadstring"), lua_CFunction(luaB_loadstring)),
	newLuaL_Reg(charptr("next"), lua_CFunction(luaB_next)),
	newLuaL_Reg(charptr("pcall"), lua_CFunction(luaB_pcall)),
	newLuaL_Reg(charptr("print"), lua_CFunction(luaB_print)),
	newLuaL_Reg(charptr("rawequal"), lua_CFunction(luaB_rawequal)),
	newLuaL_Reg(charptr("rawget"), lua_CFunction(luaB_rawget)),
	newLuaL_Reg(charptr("rawset"), lua_CFunction(luaB_rawset)),
	newLuaL_Reg(charptr("select"), lua_CFunction(luaB_select)),
	newLuaL_Reg(charptr("setfenv"), lua_CFunction(luaB_setfenv)),
	newLuaL_Reg(charptr("setmetatable"), lua_CFunction(luaB_setmetatable)),
	newLuaL_Reg(charptr("tonumber"), lua_CFunction(luaB_tonumber)),
	newLuaL_Reg(charptr("tostring"), lua_CFunction(luaB_tostring)),
	newLuaL_Reg(charptr("type"), lua_CFunction(luaB_type)),
	newLuaL_Reg(charptr("unpack"), lua_CFunction(luaB_unpack)),
	newLuaL_Reg(charptr("xpcall"), lua_CFunction(luaB_xpcall)),
	newLuaL_Reg(nil, nil),
}

//
//		 ** {======================================================
//		 ** Coroutine library
//		 ** =======================================================
//

const CO_RUN = 0 // running
const CO_SUS = 1 // suspended
const CO_NOR = 2 // 'normal' (it resumed another coroutine)
const CO_DEAD = 3

var statnames = []string{"running", "suspended", "normal", "dead"}

func costatus(L *lua_State, co *lua_State) int {
	if L == co {
		return CO_RUN
	}
	switch lua_status(co) {
	case LUA_YIELD:
		return CO_SUS
	case 0:
		ar := newLuaDebug()
		if lua_getstack(co, 0, ar) > 0 { // does it have frames?
			return CO_NOR // it is running
		} else if lua_gettop(co) == 0 {
			return CO_DEAD
		}
		return CO_SUS // initial state
	default: // some error occured
		return CO_DEAD
	}
}

func luaB_costatus(L *lua_State) int {
	co := lua_tothread(L, 1)
	luaL_argcheck(L, co != nil, 1, "coroutine expected")
	lua_pushstring(L, charptr(statnames[costatus(L, co)]))
	return 1
}

func auxresume(L *lua_State, co *lua_State, narg int) int {
	status := costatus(L, co)
	if lua_checkstack(co, narg) == 0 {
		luaL_error(L, charptr("too many arguments to resume"))
	}
	if status != CO_SUS {
		lua_pushfstring(L, charptr("cannot resume %s coroutine"), statnames[status])
		return -1 // error flag
	}
	lua_xmove(L, co, narg)
	lua_setlevel(L, co)
	status = lua_resume(co, narg)
	if status == 0 || status == LUA_YIELD {
		nres := lua_gettop(co)
		if lua_checkstack(L, nres+1) == 0 {
			luaL_error(L, charptr("too many results to resume"))
		}
		lua_xmove(co, L, nres) // move yielded values
		return nres
	}
	lua_xmove(co, L, 1) // move error message
	return -1           // error flag
}

func luaB_coresume(L *lua_State) int {
	co := lua_tothread(L, 1)
	luaL_argcheck(L, co != nil, 1, "coroutine expected")
	r := auxresume(L, co, lua_gettop(L)-1)
	if r < 0 {
		lua_pushboolean(L, 0)
		lua_insert(L, -2)
		return 2 // return false + error message
	}
	lua_pushboolean(L, 1)
	lua_insert(L, -(r + 1))
	return r + 1 // return true + `resume' returns
}

func luaB_auxwrap(L *lua_State) int {
	co := lua_tothread(L, lua_upvalueindex(1))
	r := auxresume(L, co, lua_gettop(L))
	if r < 0 {
		if lua_isstring(L, -1) != 0 {
			// error object is a string?
			luaL_where(L, 1) // add extra info
			lua_insert(L, -2)
			lua_concat(L, 2)
		}
		lua_error(L) // propagate error
	}
	return r
}

func luaB_cocreate(L *lua_State) int {
	NL := lua_newthread(L)
	luaL_argcheck(L, lua_isfunction(L, 1) && !lua_iscfunction(L, 1), 1, "Lua function expected")
	lua_pushvalue(L, 1) // move function to top
	lua_xmove(L, NL, 1) // move function from L to NL
	return 1
}

func luaB_cowrap(L *lua_State) int {
	luaB_cocreate(L)
	lua_pushcclosure(L, lua_CFunction(luaB_auxwrap), 1)
	return 1
}

func luaB_yield(L *lua_State) int {
	return lua_yield(L, lua_gettop(L))
}

func luaB_corunning(L *lua_State) int {
	if lua_pushthread(L) != 0 {
		lua_pushnil(L) // main thread is not a coroutine
	}
	return 1
}

var co_funcs = []*luaL_Reg{
	newLuaL_Reg(charptr("create"), lua_CFunction(luaB_cocreate)),
	newLuaL_Reg(charptr("resume"), lua_CFunction(luaB_coresume)),
	newLuaL_Reg(charptr("running"), lua_CFunction(luaB_corunning)),
	newLuaL_Reg(charptr("status"), lua_CFunction(luaB_costatus)),
	newLuaL_Reg(charptr("wrap"), lua_CFunction(luaB_cowrap)),
	newLuaL_Reg(charptr("yield"), lua_CFunction(luaB_yield)),
	newLuaL_Reg(nil, nil),
}

// }======================================================

func auxopen(L *lua_State, name *CharPtr, f lua_CFunction, u lua_CFunction) {
	lua_pushcfunction(L, u)
	lua_pushcclosure(L, f, 1)
	lua_setfield(L, -2, name)
}

func base_open(L *lua_State) {
	// set global _G
	lua_pushvalue(L, LUA_GLOBALSINDEX)
	lua_setglobal(L, charptr("_G"))
	// open lib into global table
	luaL_register(L, charptr("_G"), base_funcs)
	lua_pushliteral(L, charptr(LUA_VERSION))
	lua_setglobal(L, charptr("_VERSION")) // set global _VERSION
	// `ipairs' and `pairs' need auxliliary functions as upvalues
	auxopen(L, charptr("ipairs"), lua_CFunction(luaB_ipairs), lua_CFunction(ipairsaux))
	auxopen(L, charptr("pairs"), lua_CFunction(luaB_pairs), lua_CFunction(luaB_next))
	// `newproxy' needs a weaktable as upvalue
	lua_createtable(L, 0, 1) // new table `w'
	lua_pushvalue(L, -1)     // `w' will be its own metatable
	lua_setmetatable(L, -2)
	lua_pushliteral(L, charptr("kv"))
	lua_setfield(L, -2, charptr("__mode")) // metatable(w).__mode = "kv"
	lua_pushcclosure(L, lua_CFunction(luaB_newproxy), 1)
	lua_setglobal(L, charptr("newproxy")) // set global `newproxy'
}

func luaopen_base(L *lua_State) int {
	base_open(L)
	luaL_register(L, charptr(LUA_COLIBNAME), co_funcs)
	return 2
}
