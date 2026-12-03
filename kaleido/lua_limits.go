package kaleido

//
// ** $Id: llimits.h,v 1.69.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Limits, basic types, and some other `installation-dependent' definitions
// ** See Copyright Notice in lua.h
//

// The Java original is 32-bit and derives these from Integer.MAX_VALUE; kept
// identical so the growth limits behave the same on 64-bit Go.
const MAX_SIZET = 2147483645 //uint
const MAX_LUMEM = MAX_SIZET  //lu_mem
const MAX_INT = 2147483645   // maximum value of an int (-2 for safety)

// internal assertions for in-house debugging
//
// The Java build compiles lua_assert away, so the Go port keeps it a no-op
// whose argument is still evaluated (Go has no overloading, so the parameter is
// an interface and both the boolean and int call sites type-check).
func lua_assert(c interface{}) {}

// checkExp is Java's check_exp(c, e): returns e after asserting c.
func check_exp[T any](c bool, e T) T {
	lua_assert(c)
	return e
}

func api_check(o interface{}, e bool) {
	lua_assert(e)
}

func api_checkInt(o interface{}, e int) {
	lua_assert(e != 0)
}

// cast_byte accepts the Java overload set (int, long, boolean, double) through
// an interface parameter, because Go has no overloading.
func cast_byte(i interface{}) byte {
	switch x := i.(type) {
	case int:
		return byte(x)
	case int64:
		return byte(x)
	case byte:
		return x
	case float64:
		return byte(x)
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return 0
}

func cast_int(i interface{}) int {
	switch x := i.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case byte:
		return int(x)
	case float64:
		return int(x)
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return 0
}

func cast_int_instruction(i int64) int {
	return ConvertToInt32_long(i)
}

func cast_num(i interface{}) float64 {
	switch x := i.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case byte:
		return float64(x)
	case float64:
		return x
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return 0
}

// maximum stack for a Lua function
const MAXSTACK = 250

// minimum size for the string table (must be power of 2)
const MINSTRTABSIZE = 32

// minimum size for string buffer
const LUA_MINBUFFER = 32

func lua_lock(L *lua_State) {}

func lua_unlock(L *lua_State) {}

func luai_threadyield(L *lua_State) {
	lua_unlock(L)
	lua_lock(L)
}
