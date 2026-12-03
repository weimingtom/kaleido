package kaleido

//
// ** $Id: linit.c,v 1.14.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Initialization of libraries for lua.c
// ** See Copyright Notice in lua.h
//

// Go: Java's LuaInit.lualibs held one LuaInit_delegate per library, dispatching
// on the name of the opener as a string. PORTING.md §6 deletes such delegate
// classes, so the table holds the opener functions themselves.
var lualibs = []*luaL_Reg{
	newLuaL_Reg(charptr(""), lua_CFunction(luaopen_base)),
	newLuaL_Reg(charptr(LUA_LOADLIBNAME), lua_CFunction(luaopen_package)),
	newLuaL_Reg(charptr(LUA_TABLIBNAME), lua_CFunction(luaopen_table)),
	newLuaL_Reg(charptr(LUA_IOLIBNAME), lua_CFunction(luaopen_io)),
	newLuaL_Reg(charptr(LUA_OSLIBNAME), lua_CFunction(luaopen_os)),
	newLuaL_Reg(charptr(LUA_STRLIBNAME), lua_CFunction(luaopen_string)),
	newLuaL_Reg(charptr(LUA_MATHLIBNAME), lua_CFunction(luaopen_math)),
	newLuaL_Reg(charptr(LUA_DBLIBNAME), lua_CFunction(luaopen_debug)),
	newLuaL_Reg(nil, nil),
}

func luaL_openlibs(L *lua_State) {
	for i := 0; i < len(lualibs)-1; i++ {
		lib := lualibs[i]
		lua_pushcfunction(L, lib.func_)
		lua_pushstring(L, lib.name)
		lua_call(L, 1, 0)
	}
}
