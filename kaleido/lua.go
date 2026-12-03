package kaleido

//
// ** $Id: lua.h,v 1.218.1.5 2008/08/06 13:30:12 roberto Exp $
// ** Lua - An Extensible Extension Language
// ** Lua.org, PUC-Rio, Brazil (http://www.lua.org)
// ** See Copyright Notice at the end of this file
//

// using lua_Number = Double;
// using lua_Integer = System.Int32;

const LUA_VERSION = "Lua 5.1"
const LUA_RELEASE = "Lua 5.1.4"
const LUA_VERSION_NUM = 501
const LUA_COPYRIGHT = "Copyright (C) 1994-2008 Lua.org, PUC-Rio"
const LUA_AUTHORS = "R. Ierusalimschy, L. H. de Figueiredo & W. Celes"

// mark for precompiled code (`<esc>Lua')
const LUA_SIGNATURE = "\x1bLua"

// option for multiple returns in `lua_pcall' and `lua_call'
const LUA_MULTRET = -1

// ** pseudo-indices
const LUA_REGISTRYINDEX = -10000
const LUA_ENVIRONINDEX = -10001
const LUA_GLOBALSINDEX = -10002

func lua_upvalueindex(i int) int {
	return LUA_GLOBALSINDEX - i
}

// thread status; 0 is OK
const LUA_YIELD = 1
const LUA_ERRRUN = 2
const LUA_ERRSYNTAX = 3
const LUA_ERRMEM = 4
const LUA_ERRERR = 5

// lua_CFunction is the Go form of Lua.lua_CFunction:
// int exec(LuaState.lua_State L)
type lua_CFunction func(L *lua_State) int

// lua_Reader is /*sz*/ /*out*/ /*uint*/ CLib.CharPtr exec(L, ud, sz)
type lua_Reader func(L *lua_State, ud interface{}, sz []int) *CharPtr

// lua_Writer is int exec(L, p, sz, ud)
type lua_Writer func(L *lua_State, p *CharPtr, sz int, ud interface{}) int

// lua_Alloc is Object exec(ClassType t)
type lua_Alloc func(t *ClassType) interface{}

// ** basic types
const LUA_TNONE = -1

const LUA_TNIL = 0
const LUA_TBOOLEAN = 1
const LUA_TLIGHTUSERDATA = 2
const LUA_TNUMBER = 3
const LUA_TSTRING = 4
const LUA_TTABLE = 5
const LUA_TFUNCTION = 6
const LUA_TUSERDATA = 7
const LUA_TTHREAD = 8

// minimum Lua stack available to a C function
const LUA_MINSTACK = 20

// ** garbage-collection function and options
const LUA_GCSTOP = 0
const LUA_GCRESTART = 1
const LUA_GCCOLLECT = 2
const LUA_GCCOUNT = 3
const LUA_GCCOUNTB = 4
const LUA_GCSTEP = 5
const LUA_GCSETPAUSE = 6
const LUA_GCSETSTEPMUL = 7

// ** ===============================================================
// ** some useful macros
// ** ===============================================================
func lua_pop(L *lua_State, n int) {
	lua_settop(L, -(n)-1)
}

func lua_newtable(L *lua_State) {
	lua_createtable(L, 0, 0)
}

func lua_register(L *lua_State, n *CharPtr, f lua_CFunction) {
	lua_pushcfunction(L, f)
	lua_setglobal(L, n)
}

func lua_pushcfunction(L *lua_State, f lua_CFunction) {
	lua_pushcclosure(L, f, 0)
}

func lua_strlen(L *lua_State, i int) int {
	return lua_objlen(L, i)
}

func lua_isfunction(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TFUNCTION
}

func lua_istable(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TTABLE
}

func lua_islightuserdata(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TLIGHTUSERDATA
}

func lua_isnil(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TNIL
}

func lua_isboolean(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TBOOLEAN
}

func lua_isthread(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TTHREAD
}

func lua_isnone(L *lua_State, n int) bool {
	return lua_type(L, n) == LUA_TNONE
}

func lua_isnoneornil(L *lua_State, n float64) bool {
	return lua_type(L, int(n)) <= 0
}

func lua_pushliteral(L *lua_State, s *CharPtr) {
	//TODO: Implement use using lua_pushlstring instead of lua_pushstring
	//lua_pushlstring(L, "" s, (sizeof(s)/GetUnmanagedSize(typeof(char)))-1)
	lua_pushstring(L, s)
}

func lua_setglobal(L *lua_State, s *CharPtr) {
	lua_setfield(L, LUA_GLOBALSINDEX, s)
}

func lua_getglobal(L *lua_State, s *CharPtr) {
	lua_getfield(L, LUA_GLOBALSINDEX, s)
}

func lua_tostring(L *lua_State, i int) *CharPtr {
	blah := make([]int, 1)
	return lua_tolstring(L, i, blah)
}

// //#define lua_open()	luaL_newstate()
func lua_open() *lua_State {
	return luaL_newstate()
}

// //#define lua_getregistry(L)	lua_pushvalue(L, LUA_REGISTRYINDEX)
func lua_getregistry(L *lua_State) {
	lua_pushvalue(L, LUA_REGISTRYINDEX)
}

// //#define lua_getgccount(L)	lua_gc(L, LUA_GCCOUNT, 0)
func lua_getgccount(L *lua_State) int {
	return lua_gc(L, LUA_GCCOUNT, 0)
}

///#define lua_Chunkreader		lua_Reader
///#define lua_Chunkwriter		lua_Writer

//
// ** {======================================================================
// ** Debug API
// ** =======================================================================
//

// ** Event codes
const LUA_HOOKCALL = 0
const LUA_HOOKRET = 1
const LUA_HOOKLINE = 2
const LUA_HOOKCOUNT = 3
const LUA_HOOKTAILRET = 4

// ** Event masks
const LUA_MASKCALL = 1 << LUA_HOOKCALL
const LUA_MASKRET = 1 << LUA_HOOKRET
const LUA_MASKLINE = 1 << LUA_HOOKLINE
const LUA_MASKCOUNT = 1 << LUA_HOOKCOUNT

// Functions to be called by the debuger in specific events
// void exec(LuaState.lua_State L, Lua.lua_Debug ar)
type lua_Hook func(L *lua_State, ar *lua_Debug)

type lua_Debug struct {
	event_          int
	name            *CharPtr /* (n) */
	namewhat        *CharPtr /* (n) `global', `local', `field', `method' */
	what            *CharPtr /* (S) `Lua', `C', `main', `tail' */
	source          *CharPtr /* (S) */
	currentline     int      /* (l) */
	nups            int      /* (u) number of upvalues */
	linedefined     int      /* (S) */
	lastlinedefined int      /* (S) */
	short_src       *CharPtr /* (S) */
	// private part
	i_ci int /* active function */
}

func newLuaDebug() *lua_Debug {
	return &lua_Debug{
		short_src: charptrBytes(make([]byte, LUA_IDSIZE)),
	}
}

// }======================================================================

//        *****************************************************************************
//		 * Copyright (C) 1994-2008 Lua.org, PUC-Rio.  All rights reserved.
//		 *
//		 * Permission is hereby granted, free of charge, to any person obtaining
//		 * a copy of this software and associated documentation files (the
//		 * "Software"), to deal in the Software without restriction, including
//		 * without limitation the rights to use, copy, modify, merge, publish,
//		 * distribute, sublicense, and/or sell copies of the Software, and to
//		 * permit persons to whom the Software is furnished to do so, subject to
//		 * the following conditions:
//		 *
//		 * The above copyright notice and this permission notice shall be
//		 * included in all copies or substantial portions of the Software.
//		 *
//		 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
//		 * EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
//		 * MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
//		 * IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
//		 * CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
//		 * TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
//		 * SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
//		 *****************************************************************************
