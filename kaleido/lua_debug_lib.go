package kaleido

import "reflect"

//
// ** $Id: ldblib.c,v 1.104.1.3 2008/01/21 13:11:21 roberto Exp $
// ** Interface from Lua to its debug API
// ** See Copyright Notice in lua.h
//

func db_getregistry(L *lua_State) int {
	lua_pushvalue(L, LUA_REGISTRYINDEX)
	return 1
}

func db_getmetatable(L *lua_State) int {
	luaL_checkany(L, 1)
	if lua_getmetatable(L, 1) == 0 {
		lua_pushnil(L) // no metatable
	}
	return 1
}

func db_setmetatable(L *lua_State) int {
	t := lua_type(L, 2)
	luaL_argcheck(L, t == LUA_TNIL || t == LUA_TTABLE, 2, "nil or table expected")
	lua_settop(L, 2)
	lua_pushboolean(L, lua_setmetatable(L, 1))
	return 1
}

func db_getfenv(L *lua_State) int {
	lua_getfenv(L, 1)
	return 1
}

func db_setfenv(L *lua_State) int {
	luaL_checktype(L, 2, LUA_TTABLE)
	lua_settop(L, 2)
	if lua_setfenv(L, 1) == 0 {
		luaL_error(L, charptr(LUA_QL("setfenv").toString()+" cannot change environment of given object"))
	}
	return 1
}

func settabss(L *lua_State, i *CharPtr, v *CharPtr) {
	lua_pushstring(L, v)
	lua_setfield(L, -2, i)
}

func settabsi(L *lua_State, i *CharPtr, v int) {
	lua_pushinteger(L, v)
	lua_setfield(L, -2, i)
}

func getthread(L *lua_State, arg []int) *lua_State { //out
	if lua_isthread(L, 1) {
		arg[0] = 1
		return lua_tothread(L, 1)
	}
	arg[0] = 0
	return L
}

func treatstackoption(L *lua_State, L1 *lua_State, fname *CharPtr) {
	if L == L1 {
		lua_pushvalue(L, -2)
		lua_remove(L, -3)
	} else {
		lua_xmove(L1, L, 1)
	}
	lua_setfield(L, -2, fname)
}

func db_getinfo(L *lua_State) int {
	ar := newLuaDebug()
	arg := make([]int, 1)
	L1 := getthread(L, arg) //out
	options := luaL_optstring(L, arg[0]+2, charptr("flnSu"))
	if lua_isnumber(L, arg[0]+1) != 0 {
		if lua_getstack(L1, lua_tointeger(L, arg[0]+1), ar) == 0 {
			lua_pushnil(L) // level out of range
			return 1
		}
	} else if lua_isfunction(L, arg[0]+1) {
		lua_pushfstring(L, charptr(">%s"), options)
		options = lua_tostring(L, -1)
		lua_pushvalue(L, arg[0]+1)
		lua_xmove(L, L1, 1)
	} else {
		return luaL_argerror(L, arg[0]+1, charptr("function or level expected"))
	}
	if lua_getinfo(L1, options, ar) == 0 {
		return luaL_argerror(L, arg[0]+2, charptr("invalid option"))
	}
	lua_createtable(L, 0, 2)
	if charptr_isNotEqual(strchr(options, 'S'), nil) {
		settabss(L, charptr("source"), ar.source)
		settabss(L, charptr("short_src"), ar.short_src)
		settabsi(L, charptr("linedefined"), ar.linedefined)
		settabsi(L, charptr("lastlinedefined"), ar.lastlinedefined)
		settabss(L, charptr("what"), ar.what)
	}
	if charptr_isNotEqual(strchr(options, 'l'), nil) {
		settabsi(L, charptr("currentline"), ar.currentline)
	}
	if charptr_isNotEqual(strchr(options, 'u'), nil) {
		settabsi(L, charptr("nups"), ar.nups)
	}
	if charptr_isNotEqual(strchr(options, 'n'), nil) {
		settabss(L, charptr("name"), ar.name)
		settabss(L, charptr("namewhat"), ar.namewhat)
	}
	if charptr_isNotEqual(strchr(options, 'L'), nil) {
		treatstackoption(L, L1, charptr("activelines"))
	}
	if charptr_isNotEqual(strchr(options, 'f'), nil) {
		treatstackoption(L, L1, charptr("func"))
	}
	return 1 // return table
}

func db_getlocal(L *lua_State) int {
	arg := make([]int, 1)
	L1 := getthread(L, arg) //out
	ar := newLuaDebug()
	if lua_getstack(L1, luaL_checkint(L, arg[0]+1), ar) == 0 { // out of range?
		return luaL_argerror(L, arg[0]+1, charptr("level out of range"))
	}
	name := lua_getlocal(L1, ar, luaL_checkint(L, arg[0]+2))
	if charptr_isNotEqual(name, nil) {
		lua_xmove(L1, L, 1)
		lua_pushstring(L, name)
		lua_pushvalue(L, -2)
		return 2
	}
	lua_pushnil(L)
	return 1
}

func db_setlocal(L *lua_State) int {
	arg := make([]int, 1)
	L1 := getthread(L, arg) //out
	ar := newLuaDebug()
	if lua_getstack(L1, luaL_checkint(L, arg[0]+1), ar) == 0 { // out of range?
		return luaL_argerror(L, arg[0]+1, charptr("level out of range"))
	}
	luaL_checkany(L, arg[0]+3)
	lua_settop(L, arg[0]+3)
	lua_xmove(L, L1, 1)
	lua_pushstring(L, lua_setlocal(L1, ar, luaL_checkint(L, arg[0]+2)))
	return 1
}

func auxupvalue(L *lua_State, get int) int {
	var name *CharPtr
	n := luaL_checkint(L, 2)
	luaL_checktype(L, 1, LUA_TFUNCTION)
	if lua_iscfunction(L, 1) { // cannot touch C upvalues from Lua
		return 0
	}
	{
		if get != 0 {
			name = lua_getupvalue(L, 1, n)
		} else {
			name = lua_setupvalue(L, 1, n)
		}
	}
	if charptr_isEqual(name, nil) {
		return 0
	}
	lua_pushstring(L, name)
	lua_insert(L, -(get + 1))
	return get + 1
}

func db_getupvalue(L *lua_State) int {
	return auxupvalue(L, 1)
}

func db_setupvalue(L *lua_State) int {
	luaL_checkany(L, 3)
	return auxupvalue(L, 0)
}

const KEY_HOOK = "h"

var hooknames = []string{"call", "return", "line", "count", "tail return"}

func hookf(L *lua_State, ar *lua_Debug) {
	lua_pushlightuserdata(L, KEY_HOOK)
	lua_rawget(L, LUA_REGISTRYINDEX)
	lua_pushlightuserdata(L, L)
	lua_rawget(L, -2)
	if lua_isfunction(L, -1) {
		lua_pushstring(L, charptr(hooknames[ar.event_]))
		if ar.currentline >= 0 {
			lua_pushinteger(L, ar.currentline)
		} else {
			lua_pushnil(L)
		}
		lua_assert(lua_getinfo(L, charptr("lS"), ar))
		lua_call(L, 2, 0)
	}
}

func makemask(smask *CharPtr, count int) int {
	mask := 0
	if charptr_isNotEqual(strchr(smask, 'c'), nil) {
		mask |= LUA_MASKCALL
	}
	if charptr_isNotEqual(strchr(smask, 'r'), nil) {
		mask |= LUA_MASKRET
	}
	if charptr_isNotEqual(strchr(smask, 'l'), nil) {
		mask |= LUA_MASKLINE
	}
	if count > 0 {
		mask |= LUA_MASKCOUNT
	}
	return mask
}

func unmakemask(mask int, smask *CharPtr) *CharPtr {
	i := 0
	if (mask & LUA_MASKCALL) != 0 {
		smask.set(i, 'c')
		i++
	}
	if (mask & LUA_MASKRET) != 0 {
		smask.set(i, 'r')
		i++
	}
	if (mask & LUA_MASKLINE) != 0 {
		smask.set(i, 'l')
		i++
	}
	smask.set(i, '\x00')
	return smask
}

func gethooktable(L *lua_State) {
	lua_pushlightuserdata(L, KEY_HOOK)
	lua_rawget(L, LUA_REGISTRYINDEX)
	if !lua_istable(L, -1) {
		lua_pop(L, 1)
		lua_createtable(L, 0, 1)
		lua_pushlightuserdata(L, KEY_HOOK)
		lua_pushvalue(L, -2)
		lua_rawset(L, LUA_REGISTRYINDEX)
	}
}

func db_sethook(L *lua_State) int {
	arg := make([]int, 1)
	var mask, count int
	var func_ lua_Hook
	L1 := getthread(L, arg) //out
	if lua_isnoneornil(L, float64(arg[0]+1)) {
		lua_settop(L, arg[0]+1)
		func_ = nil
		mask = 0
		count = 0 // turn off hooks
	} else {
		smask := luaL_checkstring(L, arg[0]+2)
		luaL_checktype(L, arg[0]+1, LUA_TFUNCTION)
		count = luaL_optint(L, arg[0]+3, 0)
		// Java: func = new hookf_delegate(); the delegate class is dropped and
		// the plain hookf function is installed directly (PORTING.md section 6).
		func_ = lua_Hook(hookf)
		mask = makemask(smask, count)
	}
	gethooktable(L)
	lua_pushlightuserdata(L, L1)
	lua_pushvalue(L, arg[0]+1)
	lua_rawset(L, -3)                   // set new hook
	lua_pop(L, 1)                       // remove hook table
	lua_sethook(L1, func_, mask, count) // set hooks
	return 0
}

// isHookf reports whether hook is the debug library's own hookf, mirroring the
// Java `hook instanceof hookf_delegate' test (C compares the function pointer
// against hookf). Go func values are not comparable, so the code pointer is
// compared instead.
func isHookf(hook lua_Hook) bool {
	if hook == nil {
		return false
	}
	return reflect.ValueOf(hook).Pointer() == reflect.ValueOf(hookf).Pointer()
}

func db_gethook(L *lua_State) int {
	arg := make([]int, 1)
	L1 := getthread(L, arg) //out
	buff := charptrBytes(make([]byte, 5))
	mask := lua_gethookmask(L1)
	hook := lua_gethook(L1)
	if isHookf(hook) { // external hook?
		lua_pushliteral(L, charptr("external hook"))
	} else {
		gethooktable(L)
		lua_pushlightuserdata(L, L1)
		lua_rawget(L, -2) // get hook
		lua_remove(L, -2) // remove hook table
	}
	lua_pushstring(L, unmakemask(mask, buff))
	lua_pushinteger(L, lua_gethookcount(L1))
	return 3
}

func db_debug(L *lua_State) int {
	for {
		buffer := charptrBytes(make([]byte, 250))
		fputs(charptr("lua_debug> "), stderr)
		if charptr_isEqual(fgets(buffer, stdin), nil) || strcmp(buffer, charptr("cont\n")) == 0 {
			return 0
		}
		//(uint)
		if luaL_loadbuffer(L, buffer, strlen(buffer), charptr("=(debug command)")) != 0 || lua_pcall(L, 0, 0, 0) != 0 {
			fputs(lua_tostring(L, -1), stderr)
			fputs(charptr("\n"), stderr)
		}
		lua_settop(L, 0) // remove eventual returns
	}
}

const LEVELS1 = 12 // size of the first part of the stack
const LEVELS2 = 10 // size of the second part of the stack

func db_errorfb(L *lua_State) int {
	var level int
	firstpart := true // still before eventual `...'
	arg := make([]int, 1)
	L1 := getthread(L, arg) //out
	ar := newLuaDebug()
	if lua_isnumber(L, arg[0]+2) != 0 {
		level = lua_tointeger(L, arg[0]+2)
		lua_pop(L, 1)
	} else {
		if L == L1 {
			level = 1 // level 0 may be this own function
		} else {
			level = 0
		}
	}
	if lua_gettop(L) == arg[0] {
		lua_pushliteral(L, charptr(""))
	} else if lua_isstring(L, arg[0]+1) == 0 {
		return 1 // message is not a string
	} else {
		lua_pushliteral(L, charptr("\n"))
	}
	lua_pushliteral(L, charptr("stack traceback:"))
	for lua_getstack(L1, level, ar) != 0 {
		level++
		if level > LEVELS1 && firstpart {
			// no more than `LEVELS2' more levels?
			if lua_getstack(L1, level+LEVELS2, ar) == 0 {
				level-- // keep going
			} else {
				lua_pushliteral(L, charptr("\n\t..."))         // too many levels
				for lua_getstack(L1, level+LEVELS2, ar) != 0 { // find last levels
					level++
				}
			}
			firstpart = false
			continue
		}
		lua_pushliteral(L, charptr("\n\t"))
		lua_getinfo(L1, charptr("Snl"), ar)
		lua_pushfstring(L, charptr("%s:"), ar.short_src)
		if ar.currentline > 0 {
			lua_pushfstring(L, charptr("%d:"), ar.currentline)
		}
		if charptr_isNotEqualChar(ar.namewhat, '\x00') { // is there a name?
			lua_pushfstring(L, charptr(" in function "+getLUA_QS().toString()), ar.name)
		} else {
			if charptr_isEqualChar(ar.what, 'm') { // main?
				lua_pushfstring(L, charptr(" in main chunk"))
			} else if charptr_isEqualChar(ar.what, 'C') || charptr_isEqualChar(ar.what, 't') {
				lua_pushliteral(L, charptr(" ?")) // C function or tail call
			} else {
				lua_pushfstring(L, charptr(" in function <%s:%d>"), ar.short_src, ar.linedefined)
			}
		}
		lua_concat(L, lua_gettop(L)-arg[0])
	}
	lua_concat(L, lua_gettop(L)-arg[0])
	return 1
}

var dblib = []*luaL_Reg{
	newLuaL_Reg(charptr("debug"), lua_CFunction(db_debug)),
	newLuaL_Reg(charptr("getfenv"), lua_CFunction(db_getfenv)),
	newLuaL_Reg(charptr("gethook"), lua_CFunction(db_gethook)),
	newLuaL_Reg(charptr("getinfo"), lua_CFunction(db_getinfo)),
	newLuaL_Reg(charptr("getlocal"), lua_CFunction(db_getlocal)),
	newLuaL_Reg(charptr("getregistry"), lua_CFunction(db_getregistry)),
	newLuaL_Reg(charptr("getmetatable"), lua_CFunction(db_getmetatable)),
	newLuaL_Reg(charptr("getupvalue"), lua_CFunction(db_getupvalue)),
	newLuaL_Reg(charptr("setfenv"), lua_CFunction(db_setfenv)),
	newLuaL_Reg(charptr("sethook"), lua_CFunction(db_sethook)),
	newLuaL_Reg(charptr("setlocal"), lua_CFunction(db_setlocal)),
	newLuaL_Reg(charptr("setmetatable"), lua_CFunction(db_setmetatable)),
	newLuaL_Reg(charptr("setupvalue"), lua_CFunction(db_setupvalue)),
	newLuaL_Reg(charptr("traceback"), lua_CFunction(db_errorfb)),
	newLuaL_Reg(nil, nil),
}

func luaopen_debug(L *lua_State) int {
	luaL_register(L, charptr(LUA_DBLIBNAME), dblib)
	return 1
}
