package kaleido

//
// ** $Id: lstrlib.c,v 1.132.1.4 2008/07/11 17:27:21 roberto Exp $
// ** Standard library for string operations and pattern-matching
// ** See Copyright Notice in lua.h
//
//using ptrdiff_t = System.Int32;
//using lua_Integer = System.Int32;
//using LUA_INTFRM_T = System.Int64;
//using UNSIGNED_LUA_INTFRM_T = System.UInt64;

func str_len(L *lua_State) int {
	l := make([]int, 1)        //uint
	luaL_checklstring(L, 1, l) //out
	lua_pushinteger(L, l[0])   //(int)
	return 1
}

func posrelat(pos int, len int) int { //uint - ptrdiff_t - Int32 - ptrdiff_t - Int32
	// relative string position: negative means back from end
	if pos < 0 {
		pos += len + 1 //ptrdiff_t - Int32
	}
	if pos >= 0 {
		return pos
	}
	return 0
}

func str_sub(L *lua_State) int {
	l := make([]int, 1)                              //uint
	s := luaL_checklstring(L, 1, l)                  //out
	start := posrelat(luaL_checkinteger(L, 2), l[0]) //ptrdiff_t - Int32
	end := posrelat(luaL_optinteger(L, 3, -1), l[0]) //ptrdiff_t - Int32
	if start < 1 {
		start = 1
	}
	if end > l[0] { //ptrdiff_t - Int32
		end = l[0] //ptrdiff_t - Int32
	}
	if start <= end {
		lua_pushlstring(L, charptr_plus(s, start-1), end-start+1) //(uint)
	} else {
		lua_pushliteral(L, charptr(""))
	}
	return 1
}

func str_reverse(L *lua_State) int {
	l := make([]int, 1) //uint
	b := newLuaL_Buffer()
	s := luaL_checklstring(L, 1, l) //out
	luaL_buffinit(L, b)
	for l[0] != 0 {
		l[0]--
		luaL_addchar(b, s.get(l[0]))
	}
	luaL_pushresult(b)
	return 1
}

func str_lower(L *lua_State) int {
	l := make([]int, 1) //uint
	b := newLuaL_Buffer()
	s := luaL_checklstring(L, 1, l) //out
	luaL_buffinit(L, b)
	for i := 0; i < l[0]; i++ { //uint
		luaL_addchar(b, byte(tolower(int(s.get(i)))))
	}
	luaL_pushresult(b)
	return 1
}

func str_upper(L *lua_State) int {
	l := make([]int, 1) //uint
	b := newLuaL_Buffer()
	s := luaL_checklstring(L, 1, l) //out
	luaL_buffinit(L, b)
	for i := 0; i < l[0]; i++ { //uint
		luaL_addchar(b, byte(toupper(int(s.get(i)))))
	}
	luaL_pushresult(b)
	return 1
}

func str_rep(L *lua_State) int {
	l := make([]int, 1) //uint
	b := newLuaL_Buffer()
	s := luaL_checklstring(L, 1, l) //out
	n := luaL_checkint(L, 2)
	luaL_buffinit(L, b)
	for n > 0 {
		n--
		luaL_addlstring(b, s, l[0])
	}
	luaL_pushresult(b)
	return 1
}

func str_byte(L *lua_State) int {
	l := make([]int, 1)                                 //uint
	s := luaL_checklstring(L, 1, l)                     //out
	posi := posrelat(luaL_optinteger(L, 2, 1), l[0])    //ptrdiff_t - Int32
	pose := posrelat(luaL_optinteger(L, 3, posi), l[0]) //ptrdiff_t - Int32
	if posi <= 0 {
		posi = 1
	}
	if pose > l[0] { //uint
		pose = l[0] //ptrdiff_t - Int32
	}
	if posi > pose {
		return 0 // empty interval; return no values
	}
	n := pose - posi + 1
	if posi+n <= pose { // overflow?
		luaL_error(L, charptr("string slice too long"))
	}
	luaL_checkstack(L, n, charptr("string slice too long"))
	for i := 0; i < n; i++ {
		lua_pushinteger(L, int(s.get(posi+i-1)))
	}
	return n
}

func str_char(L *lua_State) int {
	n := lua_gettop(L) // number of arguments
	b := newLuaL_Buffer()
	luaL_buffinit(L, b)
	for i := 1; i <= n; i++ {
		c := luaL_checkint(L, i)
		luaL_argcheck(L, int(byte(c)) == c, i, "invalid value")
		luaL_addchar(b, byte(c))
	}
	luaL_pushresult(b)
	return 1
}

func writer(L *lua_State, b *CharPtr, size int, B interface{}) int { //uint
	// Java's writer received `Object b' plus a ClassType and reinterpreted `b'
	// as a CharPtr when the type id was TYPE_CHARPTR (see the FIXME there); the
	// Go callback type is already CharPtr, so that branch disappears.
	luaL_addlstring(B.(*luaL_Buffer), b, size)
	return 0
}

func str_dump(L *lua_State) int {
	b := newLuaL_Buffer()
	luaL_checktype(L, 1, LUA_TFUNCTION)
	lua_settop(L, 1)
	luaL_buffinit(L, b)
	if lua_dump(L, lua_Writer(writer), b) != 0 {
		luaL_error(L, charptr("unable to dump given function"))
	}
	luaL_pushresult(b)
	return 1
}

//
//		 ** {======================================================
//		 ** PATTERN MATCHING
//		 ** =======================================================
//

const CAP_UNFINISHED = (-1)
const CAP_POSITION = (-2)

// MatchState_capture is the hoisted Java nested class
// LuaStrLib.MatchState.capture_.
type MatchState_capture struct {
	init *CharPtr
	len  int /*Int32*/ /*ptrdiff_t*/
}

type MatchState struct {
	src_init *CharPtr /* init of source string */
	src_end  *CharPtr /* end (`\0') of source string */
	L        *lua_State
	level    int /* total number of captures (finished or unfinished) */

	capture []*MatchState_capture
}

func newMatchState() *MatchState {
	ms := &MatchState{}
	ms.capture = make([]*MatchState_capture, LUA_MAXCAPTURES)
	for i := 0; i < LUA_MAXCAPTURES; i++ {
		ms.capture[i] = &MatchState_capture{}
	}
	return ms
}

const L_ESC = '%'
const SPECIALS = "^$*+?.([%-"

func check_capture(ms *MatchState, l int) int {
	l -= '1'
	if l < 0 || l >= ms.level || ms.capture[l].len == CAP_UNFINISHED {
		return luaL_error(ms.L, charptr("invalid capture index"))
	}
	return l
}

func capture_to_close(ms *MatchState) int {
	level := ms.level
	for level--; level >= 0; level-- {
		if ms.capture[level].len == CAP_UNFINISHED {
			return level
		}
	}
	return luaL_error(ms.L, charptr("invalid pattern capture"))
}

func classend(ms *MatchState, p *CharPtr) *CharPtr {
	c := p.get(0)
	p = p.next()
	switch c {
	case L_ESC:
		if p.get(0) == 0 {
			luaL_error(ms.L, charptr("malformed pattern (ends with "+LUA_QL("%%").toString()+")"))
		}
		return charptr_plus(p, 1)
	case '[':
		if p.get(0) == '^' {
			p = p.next()
		}
		for {
			// look for a `]'
			if p.get(0) == 0 {
				luaL_error(ms.L, charptr("malformed pattern (missing "+LUA_QL("]").toString()+")"))
			}
			c = p.get(0)
			p = p.next()
			if c == L_ESC && p.get(0) != 0 {
				p = p.next() // skip escapes (e.g. `%]')
			}
			if p.get(0) == ']' {
				break
			}
		}
		return charptr_plus(p, 1)
	default:
		return p
	}
}

func match_class(c int, cl int) int {
	var res bool
	switch tolower(cl) {
	case 'a':
		res = isalpha(c)
	case 'c':
		res = iscntrl(c)
	case 'd':
		res = isdigit(c)
	case 'l':
		res = islower(c)
	case 'p':
		res = ispunct(c)
	case 's':
		res = isspace(c)
	case 'u':
		res = isupper(c)
	case 'w':
		res = isalnum(c)
	case 'x':
		res = isxdigit(c)
	case 'z':
		res = (c == 0)
	default:
		if cl == c {
			return 1
		}
		return 0
	}
	if islower(cl) {
		if res {
			return 1
		}
		return 0
	}
	if !res {
		return 1
	}
	return 0
}

func matchbracketclass(c int, p *CharPtr, ec *CharPtr) int {
	sig := 1
	if p.get(1) == '^' {
		sig = 0
		p = p.next() // skip the `^'
	}
	for {
		p = p.next()
		if !charptr_lessThan(p, ec) {
			break
		}
		if charptr_isEqualChar(p, L_ESC) {
			p = p.next()
			if match_class(c, int(p.get(0))) != 0 {
				return sig
			}
		} else if (p.get(1) == '-') && (charptr_lessThan(charptr_plus(p, 2), ec)) {
			p = charptr_plus(p, 2)
			if (int(p.get(-2)) <= c) && (c <= int(p.get(0))) {
				return sig
			}
		} else if int(p.get(0)) == c {
			return sig
		}
	}
	if sig == 0 {
		return 1
	}
	return 0
}

func singlematch(c int, p *CharPtr, ep *CharPtr) int {
	switch p.get(0) {
	case '.':
		return 1 // matches any char
	case L_ESC:
		return match_class(c, int(p.get(1)))
	case '[':
		return matchbracketclass(c, p, charptr_minus(ep, 1))
	default:
		if int(p.get(0)) == c {
			return 1
		}
		return 0
	}
}

func matchbalance(ms *MatchState, s *CharPtr, p *CharPtr) *CharPtr {
	if (p.get(0) == 0) || (p.get(1) == 0) {
		luaL_error(ms.L, charptr("unbalanced pattern"))
	}
	if s.get(0) != p.get(0) {
		return nil
	}
	b := int(p.get(0))
	e := int(p.get(1))
	cont := 1
	for {
		s = s.next()
		if !charptr_lessThan(s, ms.src_end) {
			break
		}
		if int(s.get(0)) == e {
			cont--
			if cont == 0 {
				return charptr_plus(s, 1)
			}
		} else if int(s.get(0)) == b {
			cont++
		}
	}
	return nil // string ends out of balance
}

func max_expand(ms *MatchState, s *CharPtr, p *CharPtr, ep *CharPtr) *CharPtr {
	i := 0 // counts maximum expand for item  - ptrdiff_t - Int32
	for charptr_lessThan(charptr_plus(s, i), ms.src_end) && (singlematch(int(s.get(i)), p, ep) != 0) {
		i++
	}
	// keeps trying to match with the maximum repetitions
	for i >= 0 {
		res := match(ms, charptr_plus(s, i), charptr_plus(ep, 1))
		if charptr_isNotEqual(res, nil) {
			return res
		}
		i-- // else didn't match; reduce 1 repetition to try again
	}
	return nil
}

func min_expand(ms *MatchState, s *CharPtr, p *CharPtr, ep *CharPtr) *CharPtr {
	for {
		res := match(ms, s, charptr_plus(ep, 1))
		if charptr_isNotEqual(res, nil) {
			return res
		} else if charptr_lessThan(s, ms.src_end) && (singlematch(int(s.get(0)), p, ep) != 0) {
			s = s.next() // try with one more repetition
		} else {
			return nil
		}
	}
}

func start_capture(ms *MatchState, s *CharPtr, p *CharPtr, what int) *CharPtr {
	level := ms.level
	if level >= LUA_MAXCAPTURES {
		luaL_error(ms.L, charptr("too many captures"))
	}
	ms.capture[level].init = s
	ms.capture[level].len = what
	ms.level = level + 1
	res := match(ms, s, p)
	if charptr_isEqual(res, nil) { // match failed?
		ms.level-- // undo capture
	}
	return res
}

func end_capture(ms *MatchState, s *CharPtr, p *CharPtr) *CharPtr {
	l := capture_to_close(ms)
	ms.capture[l].len = charptr_minus_ptr(s, ms.capture[l].init) // close capture
	res := match(ms, s, p)
	if charptr_isEqual(res, nil) { // match failed?
		ms.capture[l].len = CAP_UNFINISHED // undo capture
	}
	return res
}

func match_capture(ms *MatchState, s *CharPtr, l int) *CharPtr {
	l = check_capture(ms, l)
	len := ms.capture[l].len                                                                    //(uint)
	if (charptr_minus_ptr(ms.src_end, s) >= len) && (memcmp(ms.capture[l].init, s, len) == 0) { //uint
		return charptr_plus(s, len)
	}
	return nil
}

func match(ms *MatchState, s *CharPtr, p *CharPtr) *CharPtr {
	//init: /* using goto's to optimize tail recursion */
init:
	for {
		switch p.get(0) {
		case '(':
			// start capture
			if p.get(1) == ')' { // position capture?
				return start_capture(ms, s, charptr_plus(p, 2), CAP_POSITION)
			}
			return start_capture(ms, s, charptr_plus(p, 1), CAP_UNFINISHED)
		case ')':
			// end capture
			return end_capture(ms, s, charptr_plus(p, 1))
		case L_ESC:
			switch p.get(1) {
			case 'b':
				// balanced string?
				s = matchbalance(ms, s, charptr_plus(p, 2))
				if charptr_isEqual(s, nil) {
					return nil
				}
				p = charptr_plus(p, 4)
				//goto init;  /* else return match(ms, s, p+4); */
				goto init
			case 'f':
				// frontier?
				p = charptr_plus(p, 2)
				if p.get(0) != '[' {
					luaL_error(ms.L, charptr("missing "+LUA_QL("[").toString()+" after "+LUA_QL("%%f").toString()+" in pattern"))
				}
				ep := classend(ms, p) // points to what is next
				var previous byte
				if charptr_isEqual(s, ms.src_init) {
					previous = 0
				} else {
					previous = s.get(-1)
				}
				if (matchbracketclass(int(previous), p, charptr_minus(ep, 1)) != 0) || (matchbracketclass(int(s.get(0)), p, charptr_minus(ep, 1)) == 0) {
					return nil
				}
				p = ep
				//goto init;  /* else return match(ms, s, ep); */
				goto init
			default:
				if isdigit(int(p.get(1))) {
					// capture results (%0-%9)?
					s = match_capture(ms, s, int(p.get(1)))
					if charptr_isEqual(s, nil) {
						return nil
					}
					p = charptr_plus(p, 2)
					//goto init;
					// else return match(ms, s, p+2)
					goto init
				}
				//goto dflt;
			}
		case 0:
			// end of pattern
			return s // match succeeded
		case '$':
			if p.get(1) == 0 { // is the `$' the last char in pattern?
				if charptr_isEqual(s, ms.src_end) {
					return s
				}
				return nil // check end of string
			}
			//goto dflt;
		}
		//dflt:
		// it is a pattern item
		ep := classend(ms, p) // points to what is next
		m := 0
		if charptr_lessThan(s, ms.src_end) && (singlematch(int(s.get(0)), p, ep) != 0) {
			m = 1
		}
		switch ep.get(0) {
		case '?':
			// optional
			if m != 0 {
				res := match(ms, charptr_plus(s, 1), charptr_plus(ep, 1))
				if charptr_isNotEqual(res, nil) {
					return res
				}
			}
			p = charptr_plus(ep, 1)
			//goto init;  /* else return match(ms, s, ep+1); */
			goto init
		case '*':
			// 0 or more repetitions
			return max_expand(ms, s, p, ep)
		case '+':
			// 1 or more repetitions
			if m != 0 {
				return max_expand(ms, charptr_plus(s, 1), p, ep)
			}
			return nil
		case '-':
			// 0 or more repetitions (minimum)
			return min_expand(ms, s, p, ep)
		default:
			if m == 0 {
				return nil
			}
			s = s.next()
			p = ep
			//goto init;  /* else return match(ms, s+1, ep); */
			goto init
		}
	}
	// Java's `return null; /*FIXME:unreachable*/' (there to satisfy javac) is
	// dropped: the loop above is terminating, so Go does not need it.
}

func lmemfind(s1 *CharPtr, l1 int, s2 *CharPtr, l2 int) *CharPtr { //uint - uint
	if l2 == 0 {
		return s1 // empty strings are everywhere
	} else if l2 > l1 {
		return nil // avoids a negative `l1'
	}
	// to search for a `*s2' inside `s1'
	l2--         // 1st char will be checked by `memchr'
	l1 = l1 - l2 // `s2' cannot be found after that
	for l1 > 0 {
		init := memchr(s1, s2.get(0), l1)
		if charptr_isEqual(init, nil) {
			break
		}
		init = init.next() // 1st char is already checked
		if memcmp(init, charptr_plus(s2, 1), l2) == 0 {
			return charptr_minus(init, 1)
		}
		// correct `l1' and `s1' to try again
		l1 -= charptr_minus_ptr(init, s1) //uint
		s1 = init
	}
	return nil // not found
}

func push_onecapture(ms *MatchState, i int, s *CharPtr, e *CharPtr) {
	if i >= ms.level {
		if i == 0 { // ms.level == 0, too
			lua_pushlstring(ms.L, s, charptr_minus_ptr(e, s)) // add whole match  - (uint)
		} else {
			luaL_error(ms.L, charptr("invalid capture index"))
		}
	} else {
		l := ms.capture[i].len //ptrdiff_t - Int32
		if l == CAP_UNFINISHED {
			luaL_error(ms.L, charptr("unfinished capture"))
		}
		if l == CAP_POSITION {
			lua_pushinteger(ms.L, charptr_minus_ptr(ms.capture[i].init, ms.src_init)+1)
		} else {
			lua_pushlstring(ms.L, ms.capture[i].init, l) //(uint)
		}
	}
}

func push_captures(ms *MatchState, s *CharPtr, e *CharPtr) int {
	var nlevels int
	if (ms.level == 0) && (charptr_isNotEqual(s, nil)) {
		nlevels = 1
	} else {
		nlevels = ms.level
	}
	luaL_checkstack(ms.L, nlevels, charptr("too many captures"))
	for i := 0; i < nlevels; i++ {
		push_onecapture(ms, i, s, e)
	}
	return nlevels // number of strings pushed
}

func str_find_aux(L *lua_State, find int) int {
	l1 := make([]int, 1)                                  //uint
	l2 := make([]int, 1)                                  //uint
	s := luaL_checklstring(L, 1, l1)                      //out
	p := luaL_checklstring(L, 2, l2)                      //out
	init := posrelat(luaL_optinteger(L, 3, 1), l1[0]) - 1 //ptrdiff_t - Int32
	if init < 0 {
		init = 0
	} else if init > l1[0] { //uint
		init = l1[0] //ptrdiff_t - Int32
	}
	if (find != 0) && ((lua_toboolean(L, 4) != 0) || charptr_isEqual(strpbrk(p, charptr(SPECIALS)), nil)) { // explicit request?
		// or no special characters?
		// do a plain search
		s2 := lmemfind(charptr_plus(s, init), l1[0]-init, p, l2[0]) //uint - uint
		if charptr_isNotEqual(s2, nil) {
			lua_pushinteger(L, charptr_minus_ptr(s2, s)+1)
			lua_pushinteger(L, charptr_minus_ptr(s2, s)+l2[0])
			return 2
		}
	} else {
		ms := newMatchState()
		anchor := 0
		if p.get(0) == '^' {
			p = p.next()
			anchor = 1
		}
		s1 := charptr_plus(s, init)
		ms.L = L
		ms.src_init = s
		ms.src_end = charptr_plus(s, l1[0])
		for {
			ms.level = 0
			res := match(ms, s1, p)
			if charptr_isNotEqual(res, nil) {
				if find != 0 {
					lua_pushinteger(L, charptr_minus_ptr(s1, s)+1) // start
					lua_pushinteger(L, charptr_minus_ptr(res, s))  // end
					return push_captures(ms, nil, nil) + 2
				}
				return push_captures(ms, s1, res)
			}
			s1 = s1.next()
			if !(charptr_lessEqual(s1, ms.src_end) && (anchor == 0)) {
				break
			}
		}
	}
	lua_pushnil(L) // not found
	return 1
}

func str_find(L *lua_State) int {
	return str_find_aux(L, 1)
}

func str_match(L *lua_State) int {
	return str_find_aux(L, 0)
}

func gmatch_aux(L *lua_State) int {
	ms := newMatchState()
	ls := make([]int, 1)                           //uint
	s := lua_tolstring(L, lua_upvalueindex(1), ls) //out
	p := lua_tostring(L, lua_upvalueindex(2))
	ms.L = L
	ms.src_init = s
	ms.src_end = charptr_plus(s, ls[0])
	for src := charptr_plus(s, lua_tointeger(L, lua_upvalueindex(3))); charptr_lessEqual(src, ms.src_end); src = src.next() { //(uint)
		ms.level = 0
		e := match(ms, src, p)
		if charptr_isNotEqual(e, nil) {
			newstart := charptr_minus_ptr(e, s) //lua_Integer - Int32
			if charptr_isEqual(e, src) {
				newstart++ // empty match? go at least one position
			}
			lua_pushinteger(L, newstart)
			lua_replace(L, lua_upvalueindex(3))
			return push_captures(ms, src, e)
		}
	}
	return 0 // not found
}

func gmatch(L *lua_State) int {
	luaL_checkstring(L, 1)
	luaL_checkstring(L, 2)
	lua_settop(L, 2)
	lua_pushinteger(L, 0)
	lua_pushcclosure(L, lua_CFunction(gmatch_aux), 3)
	return 1
}

func gfind_nodef(L *lua_State) int {
	return luaL_error(L, charptr(LUA_QL("string.gfind").toString()+" was renamed to "+LUA_QL("string.gmatch").toString()))
}

func add_s(ms *MatchState, b *luaL_Buffer, s *CharPtr, e *CharPtr) {
	l := make([]int, 1)               //uint
	news := lua_tolstring(ms.L, 3, l) //out
	for i := 0; i < l[0]; i++ {
		if news.get(i) != L_ESC {
			luaL_addchar(b, news.get(i))
		} else {
			i++ // skip ESC
			if !isdigit(int(news.get(i))) {
				luaL_addchar(b, news.get(i))
			} else if news.get(i) == '0' {
				luaL_addlstring(b, s, charptr_minus_ptr(e, s)) //(uint)
			} else {
				push_onecapture(ms, int(news.get(i))-'1', s, e)
				luaL_addvalue(b) // add capture to accumulated result
			}
		}
	}
}

func add_value(ms *MatchState, b *luaL_Buffer, s *CharPtr, e *CharPtr) {
	L := ms.L
	switch lua_type(L, 3) {
	case LUA_TNUMBER, LUA_TSTRING:
		add_s(ms, b, s, e)
		return
	case LUA_TFUNCTION:
		lua_pushvalue(L, 3)
		n := push_captures(ms, s, e)
		lua_call(L, n, 1)
	case LUA_TTABLE:
		push_onecapture(ms, 0, s, e)
		lua_gettable(L, 3)
	}
	if lua_toboolean(L, -1) == 0 {
		// nil or false?
		lua_pop(L, 1)
		lua_pushlstring(L, s, charptr_minus_ptr(e, s)) // keep original text  - (uint)
	} else if lua_isstring(L, -1) == 0 {
		luaL_error(L, charptr("invalid replacement value (a %s)"), luaL_typename(L, -1))
	}
	luaL_addvalue(b) // add result to accumulator
}

func str_gsub(L *lua_State) int {
	srcl := make([]int, 1)               //uint
	src := luaL_checklstring(L, 1, srcl) //out
	p := luaL_checkstring(L, 2)
	tr := lua_type(L, 3)
	max_s := luaL_optint(L, 4, srcl[0]+1)
	anchor := 0
	if p.get(0) == '^' {
		p = p.next()
		anchor = 1
	}
	n := 0
	ms := newMatchState()
	b := newLuaL_Buffer()
	luaL_argcheck(L, tr == LUA_TNUMBER || tr == LUA_TSTRING || tr == LUA_TFUNCTION || tr == LUA_TTABLE, 3, "string/function/table expected")
	luaL_buffinit(L, b)
	ms.L = L
	ms.src_init = src
	ms.src_end = charptr_plus(src, srcl[0])
	for n < max_s {
		ms.level = 0
		e := match(ms, src, p)
		if charptr_isNotEqual(e, nil) {
			n++
			add_value(ms, b, src, e)
		}
		if (charptr_isNotEqual(e, nil)) && charptr_greaterThan(e, src) { // non empty match?
			src = e // skip it
		} else if charptr_lessThan(src, ms.src_end) {
			c := src.get(0)
			src = src.next()
			luaL_addchar(b, c)
		} else {
			break
		}
		if anchor != 0 {
			break
		}
	}
	luaL_addlstring(b, src, charptr_minus_ptr(ms.src_end, src)) //(uint)
	luaL_pushresult(b)
	lua_pushinteger(L, n) // number of substitutions
	return 2
}

// }======================================================

// maximum size of each formatted item (> len(format('%99.99f', -1e308)))
const MAX_ITEM = 512

// valid flags in a format specification
const FLAGS = "-+ #0"

// ** maximum size of each format specification (such as '%-099.99d')
// ** (+10 accounts for %99.99x plus margin of error)
const MAX_FORMAT = (len(FLAGS) + 1) + (len(LUA_INTFRMLEN) + 1) + 10

func addquoted(L *lua_State, b *luaL_Buffer, arg int) {
	l := make([]int, 1)               //uint
	s := luaL_checklstring(L, arg, l) //out
	luaL_addchar(b, '"')
	for l[0] != 0 {
		l[0]--
		switch s.get(0) {
		case '"', '\\', '\n':
			luaL_addchar(b, '\\')
			luaL_addchar(b, s.get(0))
		case '\r':
			luaL_addlstring(b, charptr("\\r"), 2)
		case 0:
			luaL_addlstring(b, charptr("\\000"), 4)
		default:
			luaL_addchar(b, s.get(0))
		}
		s = s.next()
	}
	luaL_addchar(b, '"')
}

func scanformat(L *lua_State, strfrmt *CharPtr, form *CharPtr) *CharPtr {
	p := strfrmt
	for p.get(0) != 0 && charptr_isNotEqual(strchr(charptr(FLAGS), p.get(0)), nil) {
		p = p.next() // skip flags
	}
	if charptr_minus_ptr(p, strfrmt) >= (len(FLAGS) + 1) { //uint
		luaL_error(L, charptr("invalid format (repeated flags)"))
	}
	if isdigit(int(p.get(0))) {
		p = p.next() // skip width
	}
	if isdigit(int(p.get(0))) {
		p = p.next() // (2 digits at most)
	}
	if p.get(0) == '.' {
		p = p.next()
		if isdigit(int(p.get(0))) {
			p = p.next() // skip precision
		}
		if isdigit(int(p.get(0))) {
			p = p.next() // (2 digits at most)
		}
	}
	if isdigit(int(p.get(0))) {
		luaL_error(L, charptr("invalid format (width or precision too long)"))
	}
	form.set(0, '%')
	form = form.next()
	strncpy(form, strfrmt, charptr_minus_ptr(p, strfrmt)+1)
	form = charptr_plus(form, charptr_minus_ptr(p, strfrmt)+1)
	form.set(0, 0)
	return p
}

func addintlen(form *CharPtr) {
	l := strlen(form) //(uint) - uint
	spec := form.get(l - 1)
	strcpy(charptr_plus(form, l-1), charptr(LUA_INTFRMLEN))
	form.set(l+(len(LUA_INTFRMLEN)+1)-2, spec)
	form.set(l+(len(LUA_INTFRMLEN)+1)-1, 0)
}

func str_format(L *lua_State) int {
	arg := 1
	sfl := make([]int, 1)                     //uint
	strfrmt := luaL_checklstring(L, arg, sfl) //out
	strfrmt_end := charptr_plus(strfrmt, sfl[0])
	b := newLuaL_Buffer()
	luaL_buffinit(L, b)
	for charptr_lessThan(strfrmt, strfrmt_end) {
		if strfrmt.get(0) != L_ESC {
			luaL_addchar(b, strfrmt.get(0))
			strfrmt = strfrmt.next()
		} else if strfrmt.get(1) == L_ESC {
			luaL_addchar(b, strfrmt.get(0)) // %%
			strfrmt = charptr_plus(strfrmt, 2)
		} else {
			// format item
			strfrmt = strfrmt.next()
			form := charptrBytes(make([]byte, MAX_FORMAT)) // to store the format (`%...')
			buff := charptrBytes(make([]byte, MAX_ITEM))   // to store the formatted item
			arg++
			strfrmt = scanformat(L, strfrmt, form)
			ch := strfrmt.get(0)
			strfrmt = strfrmt.next()
			switch ch {
			case 'c':
				sprintf(buff, form, int(luaL_checknumber(L, arg)))
			case 'd', 'i':
				addintlen(form)
				sprintf(buff, form, int64(luaL_checknumber(L, arg))) //LUA_INTFRM_T - Int64
			case 'o', 'u', 'x', 'X':
				addintlen(form)
				sprintf(buff, form, int64(luaL_checknumber(L, arg))) //UNSIGNED_LUA_INTFRM_T - UInt64
			case 'e', 'E', 'f', 'g', 'G':
				sprintf(buff, form, luaL_checknumber(L, arg))
			case 'q':
				addquoted(L, b, arg)
				continue // skip the 'addsize' at the end
			case 's':
				l := make([]int, 1)               //uint
				s := luaL_checklstring(L, arg, l) //out
				if charptr_isEqual(strchr(form, '.'), nil) && l[0] >= 100 {
					//                                     no precision and string is too long to be formatted;
					//									 keep original string
					lua_pushvalue(L, arg)
					luaL_addvalue(b)
					continue // skip the `addsize' at the end
				}
				sprintf(buff, form, s)
			default: // also treat cases `pnLlh'
				return luaL_error(L, charptr("invalid option "+LUA_QL("%%%c").toString()+" to "+LUA_QL("format").toString()), int(strfrmt.get(-1)))
			}
			luaL_addlstring(b, buff, strlen(buff)) //(uint)
		}
	}
	luaL_pushresult(b)
	return 1
}

var strlib = []*luaL_Reg{
	newLuaL_Reg(charptr("byte"), lua_CFunction(str_byte)),
	newLuaL_Reg(charptr("char"), lua_CFunction(str_char)),
	newLuaL_Reg(charptr("dump"), lua_CFunction(str_dump)),
	newLuaL_Reg(charptr("find"), lua_CFunction(str_find)),
	newLuaL_Reg(charptr("format"), lua_CFunction(str_format)),
	newLuaL_Reg(charptr("gfind"), lua_CFunction(gfind_nodef)),
	newLuaL_Reg(charptr("gmatch"), lua_CFunction(gmatch)),
	newLuaL_Reg(charptr("gsub"), lua_CFunction(str_gsub)),
	newLuaL_Reg(charptr("len"), lua_CFunction(str_len)),
	newLuaL_Reg(charptr("lower"), lua_CFunction(str_lower)),
	newLuaL_Reg(charptr("match"), lua_CFunction(str_match)),
	newLuaL_Reg(charptr("rep"), lua_CFunction(str_rep)),
	newLuaL_Reg(charptr("reverse"), lua_CFunction(str_reverse)),
	newLuaL_Reg(charptr("sub"), lua_CFunction(str_sub)),
	newLuaL_Reg(charptr("upper"), lua_CFunction(str_upper)),
	newLuaL_Reg(nil, nil),
}

func createmetatable(L *lua_State) {
	lua_createtable(L, 0, 1)        // create metatable for strings
	lua_pushliteral(L, charptr("")) // dummy string
	lua_pushvalue(L, -2)
	lua_setmetatable(L, -2)                 // set string metatable
	lua_pop(L, 1)                           // pop dummy string
	lua_pushvalue(L, -2)                    // string library...
	lua_setfield(L, -2, charptr("__index")) //...is the __index metamethod
	lua_pop(L, 1)                           // pop metatable
}

// ** Open string library
func luaopen_string(L *lua_State) int {
	luaL_register(L, charptr(LUA_STRLIBNAME), strlib)
	///#if LUA_COMPAT_GFIND
	lua_getfield(L, -1, charptr("gmatch"))
	lua_setfield(L, -2, charptr("gfind"))
	///#endif
	createmetatable(L)
	return 1
}
