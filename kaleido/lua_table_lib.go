package kaleido

//
// ** $Id: ltablib.c,v 1.38.1.3 2008/02/14 16:46:58 roberto Exp $
// ** Library for Table Manipulation
// ** See Copyright Notice in lua.h
//

//using lua_Number = System.Double;

func aux_getn(L *lua_State, n int) int {
	luaL_checktype(L, n, LUA_TTABLE)
	return luaL_getn(L, n)
}

func foreachi(L *lua_State) int {
	var i int
	n := aux_getn(L, 1)
	luaL_checktype(L, 2, LUA_TFUNCTION)
	for i = 1; i <= n; i++ {
		lua_pushvalue(L, 2)   // function
		lua_pushinteger(L, i) // 1st argument
		lua_rawgeti(L, 1, i)  // 2nd argument
		lua_call(L, 2, 1)
		if !lua_isnil(L, -1) {
			return 1
		}
		lua_pop(L, 1) // remove nil result
	}
	return 0
}

func _foreach(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	luaL_checktype(L, 2, LUA_TFUNCTION)
	lua_pushnil(L) // first key
	for lua_next(L, 1) != 0 {
		lua_pushvalue(L, 2)  // function
		lua_pushvalue(L, -3) // key
		lua_pushvalue(L, -3) // value
		lua_call(L, 2, 1)
		if !lua_isnil(L, -1) {
			return 1
		}
		lua_pop(L, 2) // remove value and result
	}
	return 0
}

func maxn(L *lua_State) int {
	var max float64 = 0 //lua_Number
	luaL_checktype(L, 1, LUA_TTABLE)
	lua_pushnil(L) // first key
	for lua_next(L, 1) != 0 {
		lua_pop(L, 1) // remove value
		if lua_type(L, -1) == LUA_TNUMBER {
			v := lua_tonumber(L, -1) //lua_Number
			if v > max {
				max = v
			}
		}
	}
	lua_pushnumber(L, max)
	return 1
}

func getn(L *lua_State) int {
	lua_pushinteger(L, aux_getn(L, 1))
	return 1
}

func setn(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	///#ifndef luaL_setn
	//luaL_setn(L, 1, luaL_checkint(L, 2));
	///#else
	luaL_error(L, charptr(LUA_QL("setn").toString()+" is obsolete"))
	///#endif
	lua_pushvalue(L, 1)
	return 1
}

func tinsert(L *lua_State) int {
	e := aux_getn(L, 1) + 1 // first empty element
	var pos int             // where to insert new element
	switch lua_gettop(L) {
	case 2:
		{
			// called with only 2 arguments
			pos = e // insert new element at the end
		}
	case 3:
		{
			var i int
			pos = luaL_checkint(L, 2) // 2nd argument is the position
			if pos > e {
				e = pos // `grow' array if necessary
			}
			for i = e; i > pos; i-- {
				// move up elements
				lua_rawgeti(L, 1, i-1)
				lua_rawseti(L, 1, i) // t[i] = t[i-1]
			}
		}
	default:
		{
			return luaL_error(L, charptr("wrong number of arguments to "+LUA_QL("insert").toString()))
		}
	}
	luaL_setn(L, 1, e)     // new size
	lua_rawseti(L, 1, pos) // t[pos] = v
	return 0
}

func tremove(L *lua_State) int {
	e := aux_getn(L, 1)
	pos := luaL_optint(L, 2, e)
	if !(1 <= pos && pos <= e) { // position is outside bounds?
		return 0 // nothing to remove
	}
	luaL_setn(L, 1, e-1)   // t.n = n-1
	lua_rawgeti(L, 1, pos) // result = t[pos]
	for ; pos < e; pos++ {
		lua_rawgeti(L, 1, pos+1)
		lua_rawseti(L, 1, pos) // t[pos] = t[pos+1]
	}
	lua_pushnil(L)
	lua_rawseti(L, 1, e) // t[e] = nil
	return 1
}

func addfield(L *lua_State, b *luaL_Buffer, i int) {
	lua_rawgeti(L, 1, i)
	if lua_isstring(L, -1) == 0 {
		luaL_error(L, charptr("invalid value (%s) at index %d in table for "+LUA_QL("concat").toString()), luaL_typename(L, -1), i)
	}
	luaL_addvalue(b)
}

func tconcat(L *lua_State) int {
	b := newLuaL_Buffer()
	lsep := make([]int, 1) //uint
	var i, last int
	sep := luaL_optlstring(L, 2, charptr(""), lsep) //out
	luaL_checktype(L, 1, LUA_TTABLE)
	i = luaL_optint(L, 3, 1)
	last = luaL_opt_integer(L, luaL_checkint, 4, float64(luaL_getn(L, 1)))
	luaL_buffinit(L, b)
	for ; i < last; i++ {
		addfield(L, b, i)
		luaL_addlstring(b, sep, lsep[0])
	}
	if i == last { // add last value (if interval was not empty)
		addfield(L, b, i)
	}
	luaL_pushresult(b)
	return 1
}

//
//		 ** {======================================================
//		 ** Quicksort
//		 ** (based on `Algorithms in MODULA-3', Robert Sedgewick;
//		 **  Addison-Wesley, 1993.)
//

func set2(L *lua_State, i int, j int) {
	lua_rawseti(L, 1, i)
	lua_rawseti(L, 1, j)
}

func sort_comp(L *lua_State, a int, b int) int {
	if !lua_isnil(L, 2) {
		// function?
		lua_pushvalue(L, 2)
		lua_pushvalue(L, a-1) // -1 to compensate function
		lua_pushvalue(L, b-2) // -2 to compensate function and `a'
		lua_call(L, 2, 1)
		res := lua_toboolean(L, -1)
		lua_pop(L, 1)
		return res
	}
	// a < b?
	return lua_lessthan(L, a, b)
}

func auxsort_loop1(L *lua_State, i []int) int { //ref
	i[0]++
	lua_rawgeti(L, 1, i[0])
	return sort_comp(L, -1, -2)
}

func auxsort_loop2(L *lua_State, j []int) int { //ref
	j[0]--
	lua_rawgeti(L, 1, j[0])
	return sort_comp(L, -3, -1)
}

func auxsort(L *lua_State, l int, u int) {
	for l < u {
		// for tail recursion
		var i, j int
		// sort elements a[l], a[(l+u)/2] and a[u]
		lua_rawgeti(L, 1, l)
		lua_rawgeti(L, 1, u)
		if sort_comp(L, -1, -2) != 0 { // a[u] < a[l]?
			set2(L, l, u) // swap a[l] - a[u]
		} else {
			lua_pop(L, 2)
		}
		if u-l == 1 {
			break // only 2 elements
		}
		i = (l + u) / 2
		lua_rawgeti(L, 1, i)
		lua_rawgeti(L, 1, l)
		if sort_comp(L, -2, -1) != 0 { // a[i]<a[l]?
			set2(L, i, l)
		} else {
			lua_pop(L, 1) // remove a[l]
			lua_rawgeti(L, 1, u)
			if sort_comp(L, -1, -2) != 0 { // a[u]<a[i]?
				set2(L, i, u)
			} else {
				lua_pop(L, 2)
			}
		}
		if u-l == 2 {
			break // only 3 elements
		}
		lua_rawgeti(L, 1, i) // Pivot
		lua_pushvalue(L, -1)
		lua_rawgeti(L, 1, u-1)
		set2(L, i, u-1)
		// a[l] <= P == a[u-1] <= a[u], only need to sort from l+1 to u-2
		i = l
		j = u - 1
		for {
			// invariant: a[l..i] <= P <= a[j..u]
			// repeat ++i until a[i] >= P
			for {
				i_ref := make([]int, 1)
				i_ref[0] = i
				ret_1 := auxsort_loop1(L, i_ref) //ref
				i = i_ref[0]
				if !(ret_1 != 0) {
					break
				}
				if i > u {
					luaL_error(L, charptr("invalid order function for sorting"))
				}
				lua_pop(L, 1) // remove a[i]
			}
			// repeat --j until a[j] <= P
			for {
				j_ref := make([]int, 1)
				// The Java source initialises this ref from `i'
				// (`j_ref[0] = i;'), not from `j'. That is a bug of its
				// mechanical ref-extraction -- the C original continues from
				// `j' -- and it mis-orders arrays longer than three elements.
				// Fixed here (the only behavioural fix in the table library):
				// continue from `j', as ltablib.c does.
				j_ref[0] = j
				ret_2 := auxsort_loop2(L, j_ref) //ref
				j = j_ref[0]
				if !(ret_2 != 0) {
					break
				}
				if j < l {
					luaL_error(L, charptr("invalid order function for sorting"))
				}
				lua_pop(L, 1) // remove a[j]
			}
			if j < i {
				lua_pop(L, 3) // pop pivot, a[i], a[j]
				break
			}
			set2(L, i, j)
		}
		lua_rawgeti(L, 1, u-1)
		lua_rawgeti(L, 1, i)
		set2(L, u-1, i) // swap pivot (a[u-1]) with a[i]
		// a[l..i-1] <= a[i] == P <= a[i+1..u]
		// adjust so that smaller half is in [j..i] and larger one in [l..u]
		if i-l < u-i {
			j = l
			i = i - 1
			l = i + 2
		} else {
			j = i + 1
			i = u
			u = j - 2
		}
		auxsort(L, j, i) // call recursively the smaller one
	} // repeat the routine for the larger one
}

// Go: renamed from LuaTableLib.sort: `tsort' avoids shadowing the standard
// library package name `sort' inside this package.
func tsort(L *lua_State) int {
	n := aux_getn(L, 1)
	luaL_checkstack(L, 40, charptr("")) // assume array is smaller than 2^40
	if !lua_isnoneornil(L, 2) {         // is there a 2nd argument?
		luaL_checktype(L, 2, LUA_TFUNCTION)
	}
	lua_settop(L, 2) // make sure there is two arguments
	auxsort(L, 1, n)
	return 0
}

// }======================================================

var tab_funcs = []*luaL_Reg{
	newLuaL_Reg(charptr("concat"), lua_CFunction(tconcat)),
	newLuaL_Reg(charptr("foreach"), lua_CFunction(_foreach)),
	newLuaL_Reg(charptr("foreachi"), lua_CFunction(foreachi)),
	newLuaL_Reg(charptr("getn"), lua_CFunction(getn)),
	newLuaL_Reg(charptr("maxn"), lua_CFunction(maxn)),
	newLuaL_Reg(charptr("insert"), lua_CFunction(tinsert)),
	newLuaL_Reg(charptr("remove"), lua_CFunction(tremove)),
	newLuaL_Reg(charptr("setn"), lua_CFunction(setn)),
	newLuaL_Reg(charptr("sort"), lua_CFunction(tsort)),
	newLuaL_Reg(nil, nil),
}

func luaopen_table(L *lua_State) int {
	luaL_register(L, charptr(LUA_TABLIBNAME), tab_funcs)
	return 1
}
