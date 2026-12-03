package kaleido

import (
	"math"
	"math/rand"
	"time"
)

//
// ** $Id: lmathlib.c,v 1.67.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Standard mathematical library
// ** See Copyright Notice in lua.h
//

//using lua_Number = System.Double;

const PI = 3.14159265358979323846
const RADIANS_PER_DEGREE = PI / 180.0

func math_abs(L *lua_State) int {
	lua_pushnumber(L, math.Abs(luaL_checknumber(L, 1)))
	return 1
}

func math_sin(L *lua_State) int {
	lua_pushnumber(L, math.Sin(luaL_checknumber(L, 1)))
	return 1
}

func math_sinh(L *lua_State) int {
	lua_pushnumber(L, math.Sinh(luaL_checknumber(L, 1)))
	return 1
}

func math_cos(L *lua_State) int {
	lua_pushnumber(L, math.Cos(luaL_checknumber(L, 1)))
	return 1
}

func math_cosh(L *lua_State) int {
	lua_pushnumber(L, math.Cosh(luaL_checknumber(L, 1)))
	return 1
}

func math_tan(L *lua_State) int {
	lua_pushnumber(L, math.Tan(luaL_checknumber(L, 1)))
	return 1
}

func math_tanh(L *lua_State) int {
	lua_pushnumber(L, math.Tanh(luaL_checknumber(L, 1)))
	return 1
}

func math_asin(L *lua_State) int {
	lua_pushnumber(L, math.Asin(luaL_checknumber(L, 1)))
	return 1
}

func math_acos(L *lua_State) int {
	lua_pushnumber(L, math.Acos(luaL_checknumber(L, 1)))
	return 1
}

func math_atan(L *lua_State) int {
	lua_pushnumber(L, math.Atan(luaL_checknumber(L, 1)))
	return 1
}

func math_atan2(L *lua_State) int {
	lua_pushnumber(L, math.Atan2(luaL_checknumber(L, 1), luaL_checknumber(L, 2)))
	return 1
}

func math_ceil(L *lua_State) int {
	lua_pushnumber(L, math.Ceil(luaL_checknumber(L, 1)))
	return 1
}

func math_floor(L *lua_State) int {
	lua_pushnumber(L, math.Floor(luaL_checknumber(L, 1)))
	return 1
}

func math_fmod(L *lua_State) int {
	lua_pushnumber(L, fmod(luaL_checknumber(L, 1), luaL_checknumber(L, 2)))
	return 1
}

func math_modf(L *lua_State) int {
	ip := make([]float64, 1)
	fp := modf(luaL_checknumber(L, 1), ip) //out
	lua_pushnumber(L, ip[0])
	lua_pushnumber(L, fp)
	return 2
}

func math_sqrt(L *lua_State) int {
	lua_pushnumber(L, math.Sqrt(luaL_checknumber(L, 1)))
	return 1
}

func math_pow(L *lua_State) int {
	lua_pushnumber(L, math.Pow(luaL_checknumber(L, 1), luaL_checknumber(L, 2)))
	return 1
}

func math_log(L *lua_State) int {
	lua_pushnumber(L, math.Log(luaL_checknumber(L, 1)))
	return 1
}

func math_log10(L *lua_State) int {
	lua_pushnumber(L, math.Log10(luaL_checknumber(L, 1)))
	return 1
}

func math_exp(L *lua_State) int {
	lua_pushnumber(L, math.Exp(luaL_checknumber(L, 1)))
	return 1
}

func math_deg(L *lua_State) int {
	lua_pushnumber(L, luaL_checknumber(L, 1)/RADIANS_PER_DEGREE)
	return 1
}

func math_rad(L *lua_State) int {
	lua_pushnumber(L, luaL_checknumber(L, 1)*RADIANS_PER_DEGREE)
	return 1
}

func math_frexp(L *lua_State) int {
	e := make([]int, 1)
	lua_pushnumber(L, frexp(luaL_checknumber(L, 1), e)) //out
	lua_pushinteger(L, e[0])
	return 2
}

func math_ldexp(L *lua_State) int {
	lua_pushnumber(L, ldexp(luaL_checknumber(L, 1), luaL_checkint(L, 2)))
	return 1
}

func math_min(L *lua_State) int {
	n := lua_gettop(L)             // number of arguments
	dmin := luaL_checknumber(L, 1) //lua_Number
	for i := 2; i <= n; i++ {
		d := luaL_checknumber(L, i) //lua_Number
		if d < dmin {
			dmin = d
		}
	}
	lua_pushnumber(L, dmin)
	return 1
}

func math_max(L *lua_State) int {
	n := lua_gettop(L)             // number of arguments
	dmax := luaL_checknumber(L, 1) //lua_Number
	for i := 2; i <= n; i++ {
		d := luaL_checknumber(L, i) //lua_Number
		if d > dmax {
			dmax = d
		}
	}
	lua_pushnumber(L, dmax)
	return 1
}

// Go: Java's `private static java.util.Random rng' becomes a package variable
// seeded like `new java.util.Random()' (that is, from the clock).
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func math_random(L *lua_State) int {
	//             the `%' avoids the (rare) case of r==1, and is needed also because on
	//			 some systems (SunOS!) `rand()' may return a value larger than RAND_MAX
	//lua_Number r = (lua_Number)(rng.Next()%RAND_MAX) / (lua_Number)RAND_MAX;
	r := rng.Float64() //lua_Number - rng.nextDouble()
	switch lua_gettop(L) {
	// check number of arguments
	case 0:
		{
			// no arguments
			lua_pushnumber(L, r) // Number between 0 and 1
		}
	case 1:
		{
			// only upper limit
			u := luaL_checkint(L, 1)
			luaL_argcheck(L, 1 <= u, 1, "interval is empty")
			lua_pushnumber(L, math.Floor(r*float64(u))+1) // int between 1 and `u'
		}
	case 2:
		{
			// lower and upper limits
			l := luaL_checkint(L, 1)
			u := luaL_checkint(L, 2)
			luaL_argcheck(L, l <= u, 2, "interval is empty")
			lua_pushnumber(L, math.Floor(r*float64(u-l+1))+float64(l)) // int between `l' and `u'
		}
	default:
		{
			return luaL_error(L, charptr("wrong number of arguments"))
		}
	}
	return 1
}

func math_randomseed(L *lua_State) int {
	//srand(luaL_checkint(L, 1));
	rng = rand.New(rand.NewSource(int64(luaL_checkint(L, 1))))
	return 0
}

// Go: renamed from LuaMathLib.mathlib for consistency with `tab_funcs',
// `base_funcs' and `co_funcs'.
var math_funcs = []*luaL_Reg{
	newLuaL_Reg(charptr("abs"), lua_CFunction(math_abs)),
	newLuaL_Reg(charptr("acos"), lua_CFunction(math_acos)),
	newLuaL_Reg(charptr("asin"), lua_CFunction(math_asin)),
	newLuaL_Reg(charptr("atan2"), lua_CFunction(math_atan2)),
	newLuaL_Reg(charptr("atan"), lua_CFunction(math_atan)),
	newLuaL_Reg(charptr("ceil"), lua_CFunction(math_ceil)),
	newLuaL_Reg(charptr("cosh"), lua_CFunction(math_cosh)),
	newLuaL_Reg(charptr("cos"), lua_CFunction(math_cos)),
	newLuaL_Reg(charptr("deg"), lua_CFunction(math_deg)),
	newLuaL_Reg(charptr("exp"), lua_CFunction(math_exp)),
	newLuaL_Reg(charptr("floor"), lua_CFunction(math_floor)),
	newLuaL_Reg(charptr("fmod"), lua_CFunction(math_fmod)),
	newLuaL_Reg(charptr("frexp"), lua_CFunction(math_frexp)),
	newLuaL_Reg(charptr("ldexp"), lua_CFunction(math_ldexp)),
	newLuaL_Reg(charptr("log10"), lua_CFunction(math_log10)),
	newLuaL_Reg(charptr("log"), lua_CFunction(math_log)),
	newLuaL_Reg(charptr("max"), lua_CFunction(math_max)),
	newLuaL_Reg(charptr("min"), lua_CFunction(math_min)),
	newLuaL_Reg(charptr("modf"), lua_CFunction(math_modf)),
	newLuaL_Reg(charptr("pow"), lua_CFunction(math_pow)),
	newLuaL_Reg(charptr("rad"), lua_CFunction(math_rad)),
	newLuaL_Reg(charptr("random"), lua_CFunction(math_random)),
	newLuaL_Reg(charptr("randomseed"), lua_CFunction(math_randomseed)),
	newLuaL_Reg(charptr("sinh"), lua_CFunction(math_sinh)),
	newLuaL_Reg(charptr("sin"), lua_CFunction(math_sin)),
	newLuaL_Reg(charptr("sqrt"), lua_CFunction(math_sqrt)),
	newLuaL_Reg(charptr("tanh"), lua_CFunction(math_tanh)),
	newLuaL_Reg(charptr("tan"), lua_CFunction(math_tan)),
	newLuaL_Reg(nil, nil),
}

// ** Open math library
func luaopen_math(L *lua_State) int {
	luaL_register(L, charptr(LUA_MATHLIBNAME), math_funcs)
	lua_pushnumber(L, PI)
	lua_setfield(L, -2, charptr("pi"))
	lua_pushnumber(L, HUGE_VAL)
	lua_setfield(L, -2, charptr("huge"))
	///#if LUA_COMPAT_MOD
	lua_getfield(L, -1, charptr("fmod"))
	lua_setfield(L, -2, charptr("mod"))
	///#endif
	return 1
}
