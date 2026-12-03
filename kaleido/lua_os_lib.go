package kaleido

import (
	"os"
	"time"
)

//
// ** $Id: loslib.c,v 1.19.1.3 2008/01/18 16:38:18 roberto Exp $
// ** Standard Operating System library
// ** See Copyright Notice in lua.h
//

//using TValue = Lua.TValue;
//using StkId = TValue;
//using lua_Integer = System.Int32;
//using lua_Number = System.Double;

func os_pushresult(L *lua_State, i int, filename *CharPtr) int {
	en := errno() // calls to Lua API may change this value
	if i != 0 {
		lua_pushboolean(L, 1)
		return 1
	}
	lua_pushnil(L)
	lua_pushfstring(L, charptr("%s: %s"), filename, strerror(en))
	lua_pushinteger(L, en)
	return 3
}

func os_execute(L *lua_State) int {
	// Java: CLib.CharPtr.toCharPtr("" + luaL_optstring(L, 1, null)), i.e. the
	// string "null" when the argument is absent.
	strCmdLine := charptr("null")
	if opt := luaL_optstring(L, 1, nil); opt != nil {
		strCmdLine = charptr("" + opt.toString())
	}
	lua_pushinteger(L, processExec(strCmdLine.toString()))
	return 1
}

func os_remove(L *lua_State) int {
	filename := luaL_checkstring(L, 1)
	result := 1
	// Java wraps this call in try/catch, but StreamProxy.Delete (File.delete)
	// never throws.
	StreamProxyDelete(filename.toString())
	return os_pushresult(L, result, filename)
}

func os_rename(L *lua_State) int {
	fromname := luaL_checkstring(L, 1)
	toname := luaL_checkstring(L, 2)
	// Java wraps this call in try/catch, but StreamProxy.Move (File.renameTo)
	// never throws; Java therefore also always takes the success path here.
	result := 0 // todo: this should be a proper error code
	StreamProxyMove(fromname.toString(), toname.toString())
	return os_pushresult(L, result, fromname)
}

func os_tmpname(L *lua_State) int {
	lua_pushstring(L, charptr(StreamProxyGetTempFileName()))
	return 1
}

func os_getenv(L *lua_State) int {
	lua_pushstring(L, getenv(luaL_checkstring(L, 1))) // if null push nil
	return 1
}

func os_clock(L *lua_State) int {
	lua_pushnumber(L, getClock())
	return 1
}

//
//		 ** {======================================================
//		 ** Time/Date operations
//		 ** { year=%Y, month=%m, day=%d, hour=%H, min=%M, sec=%S,
//		 **   wday=%w+1, yday=%j, isdst=? }
//		 ** =======================================================
//

func setfield(L *lua_State, key *CharPtr, value int) {
	lua_pushinteger(L, value)
	lua_setfield(L, -2, key)
}

func setboolfield(L *lua_State, key *CharPtr, value int) {
	if value < 0 { // undefined?
		return // does not set field
	}
	lua_pushboolean(L, value)
	lua_setfield(L, -2, key)
}

func getboolfield(L *lua_State, key *CharPtr) int {
	lua_getfield(L, -1, key)
	res := -1
	if !lua_isnil(L, -1) {
		res = lua_toboolean(L, -1)
	}
	lua_pop(L, 1)
	return res
}

func getfield(L *lua_State, key *CharPtr, d int) int {
	lua_getfield(L, -1, key)
	var res int
	if lua_isnumber(L, -1) != 0 {
		res = lua_tointeger(L, -1)
	} else {
		if d < 0 {
			return luaL_error(L, charptr("field "+getLUA_QS().toString()+" missing in date table"), key)
		}
		res = d
	}
	lua_pop(L, 1)
	return res
}

func os_date(L *lua_State) int {
	s := luaL_optstring(L, 1, charptr("%c"))
	stm := newDateTimeProxy()
	utc := false
	if s.get(0) == '!' {
		// UTC?
		utc = true
		s.inc() // skip `!'
	}
	// The Java source ignored the optional time argument entirely and always
	// formatted "now"; Lua's os.date(fmt [, time]) formats the given time.
	if lua_isnoneornil(L, 2) {
		switch {
		case utc:
			stm.setUTCNow()
		default:
			stm.setNow()
		}
	} else {
		secs := int64(luaL_checknumber(L, 2))
		if utc {
			stm.setTime(time.Unix(secs, 0).UTC())
		} else {
			stm.setTime(time.Unix(secs, 0))
		}
	}
	if strcmp(s, charptr("*t")) == 0 {
		lua_createtable(L, 0, 9) // 9 = number of fields
		setfield(L, charptr("sec"), stm.getSecond())
		setfield(L, charptr("min"), stm.getMinute())
		setfield(L, charptr("hour"), stm.getHour())
		setfield(L, charptr("day"), stm.getDay())
		setfield(L, charptr("month"), stm.getMonth())
		setfield(L, charptr("year"), stm.getYear())
		setfield(L, charptr("wday"), int(stm.getDayOfWeek()))
		setfield(L, charptr("yday"), stm.getDayOfYear())
		isdst := 0
		if stm.IsDaylightSavingTime() {
			isdst = 1
		}
		setboolfield(L, charptr("isdst"), isdst)
	} else {
		// The Java source leaves this unimplemented ("strftime not implemented
		// yet") and keeps the C loop below inside `#if false`. The port
		// implements it in strftime.go so os.date works.
		lua_pushstring(L, charptr(strftime(s.toString(), stm.getTime())))
		return 1
		///#if false
		//				CharPtr cc = new char[3];
		//				luaL_Buffer b;
		//				cc[0] = '%';
		//				cc[2] = '\0';
		//				luaL_buffinit(L, b);
		//				for (; s[0] != 0; s.inc())
		//				{
		//					if (s[0] != '%' || s[1] == '\0')  /* no conversion specifier? */
		//					{
		//						luaL_addchar(b, s[0]);
		//					}
		//					else
		//					{
		//						uint reslen;
		//						CharPtr buff = new char[200];  /* should be big enough for any conversion result */
		//						s.inc();
		//						cc[1] = s[0];
		//						reslen = strftime(buff, buff.Length, cc, stm);
		//						luaL_addlstring(b, buff, reslen);
		//					}
		//				}
		//				luaL_pushresult(b);
		///#endif // #if 0
	}
	return 1
}

func os_time(L *lua_State) int {
	// The Java source builds a DateTimeProxy and pushes getTicks() (a .NET
	// 100ns tick count, see os_difftime's `/10000000'), which is not what Lua's
	// os.time returns. Implemented here with Lua's semantics: epoch seconds,
	// with the date table's fields normalised as mktime(3) does.
	var tm time.Time
	if lua_isnoneornil(L, 1) { // called without args?
		tm = time.Now() // get current time
	} else {
		luaL_checktype(L, 1, LUA_TTABLE)
		lua_settop(L, 1) // make sure table is at the top
		sec := getfield(L, charptr("sec"), 0)
		min := getfield(L, charptr("min"), 0)
		hour := getfield(L, charptr("hour"), 12)
		day := getfield(L, charptr("day"), -1)
		month := getfield(L, charptr("month"), -1)
		year := getfield(L, charptr("year"), -1)
		if year == -1 || month == -1 || day == -1 {
			return luaL_error(L, charptr("field missing in date table"))
		}
		getboolfield(L, charptr("isdst")) // ignored: Go has no explicit DST flag
		tm = time.Date(year, time.Month(month), day, hour, min, sec, 0, time.Local)
	}
	lua_pushnumber(L, float64(tm.Unix()))
	return 1
}

func os_difftime(L *lua_State) int {
	// Java subtracts .NET ticks and divides by TicksPerSecond; os.time now
	// returns seconds, so the difference is already in seconds.
	t1 := luaL_checknumber(L, 1)
	t2 := luaL_optnumber(L, 2, 0)
	lua_pushnumber(L, t1-t2)
	return 1
}

// }======================================================

// locale not supported yet
func os_setlocale(L *lua_State) int {
	//
	//		  static string[] cat = {LC_ALL, LC_COLLATE, LC_CTYPE, LC_MONETARY,
	//							  LC_NUMERIC, LC_TIME};
	//		  static string[] catnames[] = {"all", "collate", "ctype", "monetary",
	//			 "numeric", "time", null};
	//		  CharPtr l = luaL_optstring(L, 1, null);
	//		  int op = luaL_checkoption(L, 2, "all", catnames);
	//		  lua_pushstring(L, setlocale(cat[op], l));
	//
	l := luaL_optstring(L, 1, nil)
	lua_pushstring(L, charptr("C"))
	// Java: return (l.toString() == "C") ? 1 : 0; -- a null `l' (no argument)
	// would throw a NullPointerException there, so it counts as "not C" here.
	if l != nil && l.toString() == "C" {
		return 1
	}
	return 0
}

func os_exit(L *lua_State) int {
	os.Exit(0) // System.exit(CLib.EXIT_SUCCESS), and EXIT_SUCCESS == 0
	return 0
}

var syslib = []*luaL_Reg{
	newLuaL_Reg(charptr("clock"), lua_CFunction(os_clock)),
	newLuaL_Reg(charptr("date"), lua_CFunction(os_date)),
	newLuaL_Reg(charptr("difftime"), lua_CFunction(os_difftime)),
	newLuaL_Reg(charptr("execute"), lua_CFunction(os_execute)),
	newLuaL_Reg(charptr("exit"), lua_CFunction(os_exit)),
	newLuaL_Reg(charptr("getenv"), lua_CFunction(os_getenv)),
	newLuaL_Reg(charptr("remove"), lua_CFunction(os_remove)),
	newLuaL_Reg(charptr("rename"), lua_CFunction(os_rename)),
	newLuaL_Reg(charptr("setlocale"), lua_CFunction(os_setlocale)),
	newLuaL_Reg(charptr("time"), lua_CFunction(os_time)),
	newLuaL_Reg(charptr("tmpname"), lua_CFunction(os_tmpname)),
	newLuaL_Reg(nil, nil),
}

// }======================================================

func luaopen_os(L *lua_State) int {
	luaL_register(L, charptr(LUA_OSLIBNAME), syslib)
	return 1
}
