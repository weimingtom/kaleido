package kaleido

//
// ** $Id: ldebug.c,v 2.29.1.6 2008/05/08 16:56:26 roberto Exp $
// ** Debug Interface
// ** See Copyright Notice in lua.h
//

// using TValue = Lua.TValue;
// using StkId = TValue;
// using Instruction = System.UInt32;

func pcRel(pc *InstructionPtr, p *Proto) int {
	Assert(sameInstructionCodes(pc.codes, p.code)) // ClassType.Assert(pc.codes == p.code)
	return pc.pc - 1
}

func getline(f *Proto, pc int) int {
	if f.lineinfo != nil {
		return f.lineinfo[pc]
	}
	return 0
}

func resethookcount(L *lua_State) {
	L.hookcount = L.basehookcount
}

func currentpc(L *lua_State, ci *CallInfo) int {
	if !isLua(ci) {
		return -1 // function is not a Lua function?
	}
	if ci == L.ci {
		ci.savedpc = instructionptr_Assign(L.savedpc)
	}
	return pcRel(ci.savedpc, ci_func(ci).l.p)
}

func currentline(L *lua_State, ci *CallInfo) int {
	pc := currentpc(L, ci)
	if pc < 0 {
		return -1 // only active lua functions have current-line information
	}
	return getline(ci_func(ci).l.p, pc)
}

// ** this function can be called asynchronous (e.g. during a signal)
func lua_sethook(L *lua_State, f lua_Hook, mask int, count int) int { // Go: renamed from func
	if f == nil || mask == 0 {
		// turn off hooks?
		mask = 0
		f = nil
	}
	L.hook = f
	L.basehookcount = count
	resethookcount(L)
	L.hookmask = cast_byte(mask)
	return 1
}

func lua_gethook(L *lua_State) lua_Hook {
	return L.hook
}

func lua_gethookmask(L *lua_State) int {
	return int(L.hookmask)
}

func lua_gethookcount(L *lua_State) int {
	return L.basehookcount
}

func lua_getstack(L *lua_State, level int, ar *lua_Debug) int {
	var status int
	ci := make([]*CallInfo, 1)
	ci[0] = newCallInfo()
	lua_lock(L)
	for ci[0] = L.ci; level > 0 && callinfo_gt(ci[0], L.base_ci[0]); callinfo_dec(ci) { // ref
		level--
		if f_isLua(ci[0]) { // Lua function?
			level -= ci[0].tailcalls // skip lost tail calls
		}
	}
	if level == 0 && callinfo_gt(ci[0], L.base_ci[0]) {
		// level found?
		status = 1
		ar.i_ci = callinfo_diff(ci[0], L.base_ci[0])
	} else if level < 0 {
		// level is of a lost tail call?
		status = 1
		ar.i_ci = 0
	} else {
		status = 0 // no such level
	}
	lua_unlock(L)
	return status
}

func getluaproto(ci *CallInfo) *Proto {
	if isLua(ci) {
		return ci_func(ci).l.p
	}
	return nil
}

func findlocal(L *lua_State, ci *CallInfo, n int) *CharPtr {
	var name *CharPtr
	fp := getluaproto(ci)
	if fp != nil {
		name = luaF_getlocalname(fp, n, currentpc(L, ci))
	}
	if (fp != nil) && charptr_isNotEqual(name, nil) {
		return name // is a local variable in a Lua function
	}
	var limit *TValue // StkId
	if ci == L.ci {
		limit = L.top
	} else {
		limit = callinfo_plus(ci, 1).func_
	}
	if tvalue_diff(limit, ci.base_) >= n && n > 0 { // is 'n' inside 'ci' stack?
		return charptr("(*temporary)")
	}
	return nil
}

func lua_getlocal(L *lua_State, ar *lua_Debug, n int) *CharPtr {
	ci := L.base_ci[ar.i_ci]
	name := findlocal(L, ci, n)
	lua_lock(L)
	if charptr_isNotEqual(name, nil) {
		luaA_pushobject(L, ci.base_.get(n-1))
	}
	lua_unlock(L)
	return name
}

func lua_setlocal(L *lua_State, ar *lua_Debug, n int) *CharPtr {
	ci := L.base_ci[ar.i_ci]
	name := findlocal(L, ci, n)
	lua_lock(L)
	if charptr_isNotEqual(name, nil) {
		setobjs2s(L, ci.base_.get(n-1), tvalue_minus(L.top, 1))
	}
	top := make([]*TValue, 1)
	top[0] = L.top
	tvalue_dec(top) // pop value - ref
	L.top = top[0]
	lua_unlock(L)
	return name
}

func funcinfo(ar *lua_Debug, cl *Closure) {
	if cl.c.getIsC() != 0 {
		ar.source = charptr("=[C]")
		ar.linedefined = -1
		ar.lastlinedefined = -1
		ar.what = charptr("C")
	} else {
		ar.source = getstr(cl.l.p.source)
		ar.linedefined = cl.l.p.linedefined
		ar.lastlinedefined = cl.l.p.lastlinedefined
		if ar.linedefined == 0 {
			ar.what = charptr("main")
		} else {
			ar.what = charptr("Lua")
		}
	}
	luaO_chunkid(ar.short_src, ar.source, LUA_IDSIZE)
}

func info_tailcall(ar *lua_Debug) {
	ar.name = charptr("")
	ar.namewhat = charptr("")
	ar.what = charptr("tail")
	ar.linedefined = -1
	ar.lastlinedefined = -1
	ar.currentline = -1
	ar.source = charptr("=(tail call)")
	luaO_chunkid(ar.short_src, ar.source, LUA_IDSIZE)
	ar.nups = 0
}

func collectvalidlines(L *lua_State, f *Closure) {
	if f == nil || (f.c.getIsC() != 0) {
		setnilvalue(L.top)
	} else {
		t := luaH_new(L, 0, 0)
		lineinfo := f.l.p.lineinfo
		for i := 0; i < f.l.p.sizelineinfo; i++ {
			setbvalue(luaH_setnum(L, t, lineinfo[i]), 1)
		}
		sethvalue(L, L.top, t)
	}
	incr_top(L)
}

func auxgetinfo(L *lua_State, what *CharPtr, ar *lua_Debug, f *Closure, ci *CallInfo) int {
	status := 1
	if f == nil {
		info_tailcall(ar)
		return status
	}
	for ; what.get(0) != 0; what = what.next() {
		switch what.get(0) {
		case 'S':
			funcinfo(ar, f)
		case 'l':
			if ci != nil {
				ar.currentline = currentline(L, ci)
			} else {
				ar.currentline = -1
			}
		case 'u':
			ar.nups = int(f.c.getNupvalues())
		case 'n':
			name_ref := make([]*CharPtr, 1)
			name_ref[0] = ar.name
			if ci != nil {
				ar.namewhat = getfuncname(L, ci, name_ref) // ref
			} else {
				ar.namewhat = nil
			}
			ar.name = name_ref[0]
			if charptr_isEqual(ar.namewhat, nil) {
				ar.namewhat = charptr("") // not found
				ar.name = nil
			}
		case 'L', 'f': // handled by lua_getinfo
		default:
			status = 0 // invalid option
		}
	}
	return status
}

func lua_getinfo(L *lua_State, what *CharPtr, ar *lua_Debug) int {
	var status int
	var f *Closure
	var ci *CallInfo
	lua_lock(L)
	if charptr_isEqualChar(what, '>') {
		func_ := tvalue_minus(L.top, 1) // StkId
		luai_apicheck(L, ttisfunction(func_))
		what = what.next() // skip the '>'
		f = clvalue(func_)
		top := make([]*TValue, 1)
		top[0] = L.top
		tvalue_dec(top) // pop function - ref
		L.top = top[0]
	} else if ar.i_ci != 0 {
		// no tail call?
		ci = L.base_ci[ar.i_ci]
		lua_assert(ttisfunction(ci.func_))
		f = clvalue(ci.func_)
	}
	status = auxgetinfo(L, what, ar, f, ci)
	if charptr_isNotEqual(strchr(what, 'f'), nil) {
		if f == nil {
			setnilvalue(L.top)
		} else {
			setclvalue(L, L.top, f)
		}
		incr_top(L)
	}
	if charptr_isNotEqual(strchr(what, 'L'), nil) {
		collectvalidlines(L, f)
	}
	lua_unlock(L)
	return status
}

//
// ** {======================================================
// ** Symbolic Execution and code checker
// ** =======================================================
//

func checkjump(pt *Proto, pc int) int {
	if !(0 <= pc && pc < pt.sizecode) {
		return 0
	}
	return 1
}

func checkreg(pt *Proto, reg int) int {
	if !(reg < int(pt.maxstacksize)) {
		return 0
	}
	return 1
}

func precheck(pt *Proto) int {
	if !(int(pt.maxstacksize) <= MAXSTACK) {
		return 0
	}
	if !(int(pt.numparams)+(int(pt.is_vararg)&VARARG_HASARG) <= int(pt.maxstacksize)) {
		return 0
	}
	if !((int(pt.is_vararg)&VARARG_NEEDSARG) == 0 || (int(pt.is_vararg)&VARARG_HASARG) != 0) {
		return 0
	}
	if !(pt.sizeupvalues <= int(pt.nups)) {
		return 0
	}
	if !(pt.sizelineinfo == pt.sizecode || pt.sizelineinfo == 0) {
		return 0
	}
	if !(pt.sizecode > 0 && GET_OPCODE(pt.code[pt.sizecode-1]) == OP_RETURN) {
		return 0
	}
	return 1
}

func checkopenop(pt *Proto, pc int) int {
	return luaG_checkopenop(pt.code[pc+1])
}

func luaG_checkopenop(i int64) int { // Instruction - UInt32
	switch GET_OPCODE(i) {
	case OP_CALL, OP_TAILCALL, OP_RETURN, OP_SETLIST:
		if !(GETARG_B(i) == 0) {
			return 0
		}
		return 1
	default:
		return 0 // invalid instruction after an open call
	}
}

func checkArgMode(pt *Proto, r int, mode OpArgMask) int {
	switch mode {
	case OpArgN:
		if r != 0 {
			return 0
		}
	case OpArgU:
	case OpArgR:
		checkreg(pt, r)
	case OpArgK:
		// Java: (LuaOpCodes.ISK(r) != 0) ? INDEXK(r) < pt.sizek : r < pt.maxstacksize
		ok := false
		if ISK(r) != 0 {
			ok = INDEXK(r) < pt.sizek
		} else {
			ok = r < int(pt.maxstacksize)
		}
		if !ok {
			return 0
		}
	}
	return 1
}

func symbexec(pt *Proto, lastpc int, reg int) int64 { // Instruction - UInt32
	var pc int
	var last int // stores position of last instruction that changed `reg'
	var dest int
	last = pt.sizecode - 1 // points to final return (a `neutral' instruction)
	if precheck(pt) == 0 {
		return 0
	}
	for pc = 0; pc < lastpc; pc++ {
		i := pt.code[pc] // Instruction - UInt32
		op := GET_OPCODE(i)
		a := GETARG_A(i)
		b := 0
		c := 0
		if !(op.getValue() < NUM_OPCODES) {
			return 0
		}
		checkreg(pt, a)
		switch getOpMode(op) {
		case iABC:
			b = GETARG_B(i)
			c = GETARG_C(i)
			if checkArgMode(pt, b, getBMode(op)) == 0 {
				return 0
			}
			if checkArgMode(pt, c, getCMode(op)) == 0 {
				return 0
			}
		case iABx:
			b = GETARG_Bx(i)
			if getBMode(op) == OpArgK {
				if !(b < pt.sizek) {
					return 0
				}
			}
		case iAsBx:
			b = GETARG_sBx(i)
			if getBMode(op) == OpArgR {
				dest = pc + 1 + b
				if !(0 <= dest && dest < pt.sizecode) {
					return 0
				}
				if dest > 0 {
					j := 0
					// check that it does not jump to a setlist count; this
					// is tricky, because the count from a previous setlist may
					// have the same value of an invalid setlist; so, we must
					// go all the way back to the first of them (if any)
					for ; j < dest; j++ {
						d := pt.code[dest-1-j] // Instruction - UInt32
						if !(GET_OPCODE(d) == OP_SETLIST && GETARG_C(d) == 0) {
							break
						}
					}
					// if 'j' is even, previous value is not a setlist (even if
					// it looks like one)
					if (j & 1) != 0 {
						return 0
					}
				}
			}
		}
		if testAMode(op) != 0 {
			if a == reg {
				last = pc // change register `a'
			}
		}
		if testTMode(op) != 0 {
			if !(pc+2 < pt.sizecode) {
				return 0 // check skip
			}
			if !(GET_OPCODE(pt.code[pc+1]) == OP_JMP) {
				return 0
			}
		}
		switch op {
		case OP_LOADBOOL:
			if c == 1 {
				// does it jump?
				if !(pc+2 < pt.sizecode) {
					return 0 // check its jump
				}
				if !(GET_OPCODE(pt.code[pc+1]) != OP_SETLIST || GETARG_C(pt.code[pc+1]) != 0) {
					return 0
				}
			}
		case OP_LOADNIL:
			if a <= reg && reg <= b {
				last = pc // set registers from `a' to `b'
			}
		case OP_GETUPVAL, OP_SETUPVAL:
			if !(b < int(pt.nups)) {
				return 0
			}
		case OP_GETGLOBAL, OP_SETGLOBAL:
			if !ttisstring(pt.k[b]) {
				return 0
			}
		case OP_SELF:
			checkreg(pt, a+1)
			if reg == a+1 {
				last = pc
			}
		case OP_CONCAT:
			if !(b < c) {
				return 0 // at least two operands
			}
		case OP_TFORLOOP:
			if !(c >= 1) {
				return 0 // at least one result (control variable)
			}
			checkreg(pt, a+2+c) // space for results
			if reg >= a+2 {
				last = pc // affect all regs above its base
			}
		case OP_FORLOOP, OP_FORPREP:
			checkreg(pt, a+3)
			// go through ...no, on second thoughts don't, because this is C#
			dest = pc + 1 + b
			// not full check and jump is forward and do not skip `lastpc'?
			if reg != NO_REG && pc < dest && dest <= lastpc {
				pc += b // do the jump
			}
		case OP_JMP:
			dest = pc + 1 + b
			// not full check and jump is forward and do not skip `lastpc'?
			if reg != NO_REG && pc < dest && dest <= lastpc {
				pc += b // do the jump
			}
		case OP_CALL, OP_TAILCALL:
			if b != 0 {
				checkreg(pt, a+b-1)
			}
			c-- // c = num. returns
			if c == LUA_MULTRET {
				if checkopenop(pt, pc) == 0 {
					return 0
				}
			} else if c != 0 {
				checkreg(pt, a+c-1)
			}
			if reg >= a {
				last = pc // affect all registers above base
			}
		case OP_RETURN:
			b-- // b = num. returns
			if b > 0 {
				checkreg(pt, a+b-1)
			}
		case OP_SETLIST:
			if b > 0 {
				checkreg(pt, a+b)
			}
			if c == 0 {
				pc++
				if !(pc < pt.sizecode-1) {
					return 0
				}
			}
		case OP_CLOSURE:
			if !(b < pt.sizep) {
				return 0
			}
			nup := int(pt.p[b].nups)
			if !(pc+nup < pt.sizecode) {
				return 0
			}
			for j := 1; j <= nup; j++ {
				op1 := GET_OPCODE(pt.code[pc+j])
				if !(op1 == OP_GETUPVAL || op1 == OP_MOVE) {
					return 0
				}
			}
			if reg != NO_REG { // tracing?
				pc += nup // do not 'execute' these pseudo-instructions
			}
		case OP_VARARG:
			if !((int(pt.is_vararg)&VARARG_ISVARARG) != 0 && (int(pt.is_vararg)&VARARG_NEEDSARG) == 0) {
				return 0
			}
			b--
			if b == LUA_MULTRET {
				if checkopenop(pt, pc) == 0 {
					return 0
				}
			}
			checkreg(pt, a+b-1)
		default:
		}
	}
	return pt.code[last]
}

// /#undef check
// /#undef checkjump
// /#undef checkreg

// }======================================================

func luaG_checkcode(pt *Proto) int {
	if symbexec(pt, pt.sizecode, NO_REG) != 0 {
		return 1
	}
	return 0
}

func kname(p *Proto, c int) *CharPtr {
	if ISK(c) != 0 && ttisstring(p.k[INDEXK(c)]) {
		return svalue(p.k[INDEXK(c)])
	}
	return charptr("?")
}

func getobjname(L *lua_State, ci *CallInfo, stackpos int, name []*CharPtr) *CharPtr { // ref
	if isLua(ci) {
		// a Lua function?
		p := ci_func(ci).l.p
		pc := currentpc(L, ci)
		name[0] = luaF_getlocalname(p, stackpos+1, pc)
		if charptr_isNotEqual(name[0], nil) { // is a local?
			return charptr("local")
		}
		i := symbexec(p, pc, stackpos) // try symbolic execution
		lua_assert(pc != -1)
		switch GET_OPCODE(i) {
		case OP_GETGLOBAL:
			g := GETARG_Bx(i) // global index
			lua_assert(ttisstring(p.k[g]))
			name[0] = svalue(p.k[g])
			return charptr("global")
		case OP_MOVE:
			a := GETARG_A(i)
			b := GETARG_B(i) // move from `b' to `a'
			if b < a {
				return getobjname(L, ci, b, name) // get name for `b' - ref
			}
		case OP_GETTABLE:
			k := GETARG_C(i) // key index
			name[0] = kname(p, k)
			return charptr("field")
		case OP_GETUPVAL:
			u := GETARG_B(i) // upvalue index
			if p.upvalues != nil {
				name[0] = getstr(p.upvalues[u])
			} else {
				name[0] = charptr("?")
			}
			return charptr("upvalue")
		case OP_SELF:
			k := GETARG_C(i) // key index
			name[0] = kname(p, k)
			return charptr("method")
		default:
		}
	}
	return nil // no useful name found
}

func getfuncname(L *lua_State, ci *CallInfo, name []*CharPtr) *CharPtr { // ref
	var i int64 // Instruction - UInt32
	if (isLua(ci) && ci.tailcalls > 0) || !isLua(callinfo_minus(ci, 1)) {
		return nil // calling function is not Lua (or is unknown)
	}
	ci_ref := make([]*CallInfo, 1)
	ci_ref[0] = ci
	callinfo_dec(ci_ref) // calling function - ref
	ci = ci_ref[0]
	i = ci_func(ci).l.p.code[currentpc(L, ci)]
	if GET_OPCODE(i) == OP_CALL || GET_OPCODE(i) == OP_TAILCALL || GET_OPCODE(i) == OP_TFORLOOP {
		return getobjname(L, ci, GETARG_A(i), name) // ref
	}
	return nil // no useful name can be found
}

// only ANSI way to check whether a pointer points to an array
func isinstack(ci *CallInfo, o *TValue) int {
	p := make([]*TValue, 1) // StkId
	p[0] = newTValue()
	for p[0] = ci.base_; tvalue_lt(p[0], ci.top); tvalue_inc(p) { // ref - StkId
		if o == p[0] {
			return 1
		}
	}
	return 0
}

func luaG_typeerror(L *lua_State, o *TValue, op *CharPtr) {
	var name *CharPtr
	t := luaT_typenames[ttype(o)]
	name_ref := make([]*CharPtr, 1)
	name_ref[0] = name
	var kind *CharPtr
	if isinstack(L.ci, o) != 0 {
		kind = getobjname(L, L.ci, cast_int(tvalue_diff(o, L.base_)), name_ref) // ref
	} else {
		kind = nil
	}
	name = name_ref[0]
	if charptr_isNotEqual(kind, nil) {
		luaG_runerror(L, charptr("attempt to %s %s "+getLUA_QS().toString()+" (a %s value)"), op, kind, name, t)
	} else {
		luaG_runerror(L, charptr("attempt to %s a %s value"), op, t)
	}
}

func luaG_concaterror(L *lua_State, p1 *TValue, p2 *TValue) { // StkId - StkId
	if ttisstring(p1) || ttisnumber(p1) {
		p1 = p2
	}
	lua_assert(!ttisstring(p1) && !ttisnumber(p1))
	luaG_typeerror(L, p1, charptr("concatenate"))
}

func luaG_aritherror(L *lua_State, p1 *TValue, p2 *TValue) {
	temp := newTValue()
	if luaV_tonumber(p1, temp) == nil {
		p2 = p1 // first operand is wrong
	}
	luaG_typeerror(L, p2, charptr("perform arithmetic on"))
}

func luaG_ordererror(L *lua_State, p1 *TValue, p2 *TValue) int {
	t1 := luaT_typenames[ttype(p1)]
	t2 := luaT_typenames[ttype(p2)]
	if t1.get(2) == t2.get(2) {
		luaG_runerror(L, charptr("attempt to compare two %s values"), t1)
	} else {
		luaG_runerror(L, charptr("attempt to compare %s with %s"), t1, t2)
	}
	return 0
}

func addinfo(L *lua_State, msg *CharPtr) {
	ci := L.ci
	if isLua(ci) {
		// is Lua code?
		buff := charptrBytes(make([]byte, LUA_IDSIZE)) // add file:line information
		line := currentline(L, ci)
		luaO_chunkid(buff, getstr(getluaproto(ci).source), LUA_IDSIZE)
		luaO_pushfstring(L, charptr("%s:%d: %s"), buff, line, msg)
	}
}

func luaG_errormsg(L *lua_State) {
	if L.errfunc != 0 {
		// is there an error handling function?
		errfunc := restorestack(L, L.errfunc) // StkId
		if !ttisfunction(errfunc) {
			luaD_throw(L, LUA_ERRERR)
		}
		setobjs2s(L, L.top, tvalue_minus(L.top, 1))   // move argument
		setobjs2s(L, tvalue_minus(L.top, 1), errfunc) // push function
		incr_top(L)
		luaD_call(L, tvalue_minus(L.top, 2), 1) // call it
	}
	luaD_throw(L, LUA_ERRRUN)
}

func luaG_runerror(L *lua_State, fmt *CharPtr, argp ...interface{}) {
	addinfo(L, luaO_pushvfstring(L, fmt, argp...))
	luaG_errormsg(L)
}
