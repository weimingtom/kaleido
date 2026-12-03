package kaleido

import "strings"

//
// ** $Id: lvm.c,v 2.63.1.3 2007/12/28 15:32:23 roberto Exp $
// ** Lua virtual machine
// ** See Copyright Notice in lua.h
//

//using TValue = Lua.TValue;
//using StkId = TValue;
//using lua_Number = System.Double;
//using lu_byte = System.Byte;
//using ptrdiff_t = System.Int32;
//using Instruction = System.UInt32;

func tostring(L *lua_State, o *TValue) int { //StkId
	res := 0
	if ttype(o) == LUA_TSTRING || luaV_tostring(L, o) != 0 {
		res = 1
	}
	return res
}

// Go: Java's `tonumber` keeps its name; the Java `TValue[] o` ref parameter is
// the single-element slice idiom used throughout the port.
func tonumber(o []*TValue, n *TValue) int { //StkId - ref
	res := 0
	if ttype(o[0]) == LUA_TNUMBER {
		res = 1
	} else if o[0] = luaV_tonumber(o[0], n); o[0] != nil {
		res = 1
	}
	return res
}

func equalobj(L *lua_State, o1 *TValue, o2 *TValue) int {
	res := 0
	if ttype(o1) == ttype(o2) && luaV_equalval(L, o1, o2) != 0 {
		res = 1
	}
	return res
}

// limit for table tag-method chains (to avoid loops)
const MAXTAGLOOP = 100

func luaV_tonumber(obj *TValue, n *TValue) *TValue {
	num := make([]float64, 1) //lua_Number
	if ttisnumber(obj) {
		return obj
	}
	if ttisstring(obj) && luaO_str2d(svalue(obj), num) != 0 { //out
		setnvalue(n, num[0])
		return n
	} else {
		return nil
	}
}

func luaV_tostring(L *lua_State, obj *TValue) int { //StkId
	if !ttisnumber(obj) {
		return 0
	} else {
		n := nvalue(obj) //lua_Number
		s := lua_number2str(n)
		setsvalue2s(L, obj, luaS_new(L, s).GCObjectPtr())
		return 1
	}
}

func traceexec(L *lua_State, pc *InstructionPtr) {
	mask := L.hookmask //lu_byte
	oldpc := instructionptr_Assign(L.savedpc)
	L.savedpc = instructionptr_Assign(pc)
	if (mask&LUA_MASKCOUNT) != 0 && L.hookcount == 0 {
		resethookcount(L)
		luaD_callhook(L, LUA_HOOKCOUNT, -1)
	}
	if (mask & LUA_MASKLINE) != 0 {
		p := ci_func(L.ci).l.p
		npc := pcRel(pc, p)
		newline := getline(p, npc)
		//                 call linehook when enter a new function, when jump back (loop),
		//			   or when enter a new line
		// Go: Java calls InstructionPtr.lessEqual, whose body is `p1.pc < p2.pc'.
		if npc == 0 || instructionptr_lessEqual(pc, oldpc) || newline != getline(p, pcRel(oldpc, p)) {
			luaD_callhook(L, LUA_HOOKLINE, newline)
		}
	}
}

func callTMres(L *lua_State, res *TValue, f *TValue, p1 *TValue, p2 *TValue) { //StkId
	result := savestack(L, res)            //ptrdiff_t - Int32
	setobj2s(L, L.top, f)                  // push function
	setobj2s(L, tvalue_plus(L.top, 1), p1) // 1st argument
	setobj2s(L, tvalue_plus(L.top, 2), p2) // 2nd argument
	luaD_checkstack(L, 3)
	L.top = tvalue_plus(L.top, 3)
	luaD_call(L, tvalue_minus(L.top, 3), 1)
	res = restorestack(L, result)
	top := make([]*TValue, 1)
	top[0] = L.top
	//StkId
	tvalue_dec(top) //ref
	L.top = top[0]
	setobjs2s(L, res, L.top)
}

func callTM(L *lua_State, f *TValue, p1 *TValue, p2 *TValue, p3 *TValue) {
	setobj2s(L, L.top, f)                  // push function
	setobj2s(L, tvalue_plus(L.top, 1), p1) // 1st argument
	setobj2s(L, tvalue_plus(L.top, 2), p2) // 2nd argument
	setobj2s(L, tvalue_plus(L.top, 3), p3) // 3th argument
	luaD_checkstack(L, 4)
	L.top = tvalue_plus(L.top, 4)
	luaD_call(L, tvalue_minus(L.top, 4), 0)
}

func luaV_gettable(L *lua_State, t *TValue, key *TValue, val *TValue) { //StkId
	var loop int
	for loop = 0; loop < MAXTAGLOOP; loop++ {
		var tm *TValue
		if ttistable(t) {
			// `t' is a table?
			h := hvalue(t)
			res := luaH_get(h, key) // do a primitive get
			if !ttisnil(res) {
				// result is no nil?
				setobj2s(L, val, res)
				return
			}
			tm = fasttm(L, h.metatable, TM_INDEX)
			if tm == nil {
				// or no TM?
				setobj2s(L, val, res)
				return
			}
			// else will try the tag method
		} else if tm = luaT_gettmbyobj(L, t, TM_INDEX); ttisnil(tm) {
			luaG_typeerror(L, t, charptr("index"))
		}
		if ttisfunction(tm) {
			callTMres(L, val, tm, t, key)
			return
		}
		t = tm // else repeat with `tm'
	}
	luaG_runerror(L, charptr("loop in gettable"))
}

func luaV_settable(L *lua_State, t *TValue, key *TValue, val *TValue) { //StkId
	var loop int

	for loop = 0; loop < MAXTAGLOOP; loop++ {
		var tm *TValue
		if ttistable(t) {
			// `t' is a table?
			h := hvalue(t)
			oldval := luaH_set(L, h, key) // do a primitive set
			if !ttisnil(oldval) {
				// result is no nil?
				setobj2t(L, oldval, val)
				luaC_barriert(L, h, val)
				return
			}
			tm = fasttm(L, h.metatable, TM_NEWINDEX)
			if tm == nil {
				// or no TM?
				setobj2t(L, oldval, val)
				luaC_barriert(L, h, val)
				return
			}
			// else will try the tag method
		} else if tm = luaT_gettmbyobj(L, t, TM_NEWINDEX); ttisnil(tm) {
			luaG_typeerror(L, t, charptr("index"))
		}
		if ttisfunction(tm) {
			callTM(L, tm, t, key, val)
			return
		}
		t = tm // else repeat with `tm'
	}
	luaG_runerror(L, charptr("loop in settable"))
}

func call_binTM(L *lua_State, p1 *TValue, p2 *TValue, res *TValue, event_ TMS) int { //StkId
	tm := luaT_gettmbyobj(L, p1, event_) // try first operand
	if ttisnil(tm) {
		tm = luaT_gettmbyobj(L, p2, event_) // try second operand
	}
	if ttisnil(tm) {
		return 0
	}
	callTMres(L, res, tm, p1, p2)
	return 1
}

func get_compTM(L *lua_State, mt1 *Table, mt2 *Table, event_ TMS) *TValue {
	tm1 := fasttm(L, mt1, event_)
	var tm2 *TValue
	if tm1 == nil {
		return nil // no metamethod
	}
	if mt1 == mt2 {
		return tm1 // same metatables => same metamethods
	}
	tm2 = fasttm(L, mt2, event_)
	if tm2 == nil {
		return nil // no metamethod
	}
	if luaO_rawequalObj(tm1, tm2) != 0 { // same metamethods?
		return tm1
	}
	return nil
}

func call_orderTM(L *lua_State, p1 *TValue, p2 *TValue, event_ TMS) int {
	tm1 := luaT_gettmbyobj(L, p1, event_)
	var tm2 *TValue
	if ttisnil(tm1) {
		return -1 // no metamethod?
	}
	tm2 = luaT_gettmbyobj(L, p2, event_)
	if luaO_rawequalObj(tm1, tm2) == 0 { // different metamethods?
		return -1
	}
	callTMres(L, L.top, tm1, p1, p2)
	if l_isfalse(L.top) == 0 {
		return 1
	}
	return 0
}

func l_strcmp(ls *TString, rs *TString) int {
	l := getstr(ls)
	ll := ls.getTsv().len //uint
	r := getstr(rs)
	lr := rs.getTsv().len //uint
	for {
		//int temp = strcoll(l, r);
		temp := strings.Compare(l.toString(), r.toString())
		if temp != 0 {
			return temp
		} else {
			// strings are equal up to a `\0'
			length := len(l.toString()) // index of first `\0' in both strings  - (uint) - uint
			if length == lr {           // r is finished?
				if length == ll {
					return 0
				}
				return 1
			} else if length == ll { // l is finished?
				return -1 // l is smaller than r (because r is not finished)
			}
			// both strings longer than `len'; go on comparing (after the `\0')
			length++
			l = charptr_plus(l, length)
			ll -= length
			r = charptr_plus(r, length)
			lr -= length
		}
	}
}

func luaV_lessthan(L *lua_State, l *TValue, r *TValue) int {
	var res int
	if ttype(l) != ttype(r) {
		return luaG_ordererror(L, l, r)
	} else if ttisnumber(l) {
		if luai_numlt(nvalue(l), nvalue(r)) {
			return 1
		}
		return 0
	} else if ttisstring(l) {
		if l_strcmp(rawtsvalue(l), rawtsvalue(r)) < 0 {
			return 1
		}
		return 0
	} else if res = call_orderTM(L, l, r, TM_LT); res != -1 {
		return res
	}
	return luaG_ordererror(L, l, r)
}

func lessequal(L *lua_State, l *TValue, r *TValue) int {
	var res int
	if ttype(l) != ttype(r) {
		return luaG_ordererror(L, l, r)
	} else if ttisnumber(l) {
		if luai_numle(nvalue(l), nvalue(r)) {
			return 1
		}
		return 0
	} else if ttisstring(l) {
		if l_strcmp(rawtsvalue(l), rawtsvalue(r)) <= 0 {
			return 1
		}
		return 0
	} else if res = call_orderTM(L, l, r, TM_LE); res != -1 { // first try `le'
		return res
	} else if res = call_orderTM(L, r, l, TM_LT); res != -1 { // else try `lt'
		if res == 0 {
			return 1
		}
		return 0
	}
	return luaG_ordererror(L, l, r)
}

var mybuff *CharPtr

func luaV_equalval(L *lua_State, t1 *TValue, t2 *TValue) int {
	var tm *TValue
	lua_assert(ttype(t1) == ttype(t2))
	switch ttype(t1) {
	case LUA_TNIL:
		return 1
	case LUA_TNUMBER:
		if luai_numeq(nvalue(t1), nvalue(t2)) {
			return 1
		}
		return 0
	case LUA_TBOOLEAN:
		if bvalue(t1) == bvalue(t2) { // true must be 1 !!
			return 1
		}
		return 0
	case LUA_TLIGHTUSERDATA:
		// Go: Java compares the two Object references with `=='; interfaceEqual
		// reproduces reference equality for the light-userdata payloads.
		if interfaceEqual(pvalue(t1), pvalue(t2)) {
			return 1
		}
		return 0
	case LUA_TUSERDATA:
		if uvalue(t1) == uvalue(t2) {
			return 1
		}
		tm = get_compTM(L, uvalue(t1).metatable, uvalue(t2).metatable, TM_EQ)
		// will try TM
	case LUA_TTABLE:
		if hvalue(t1) == hvalue(t2) {
			return 1
		}
		tm = get_compTM(L, hvalue(t1).metatable, hvalue(t2).metatable, TM_EQ)
		// will try TM
	default:
		if gcvalue(t1) == gcvalue(t2) {
			return 1
		}
		return 0
	}
	if tm == nil {
		return 0 // no TM?
	}
	callTMres(L, L.top, tm, t1, t2) // call TM
	if l_isfalse(L.top) == 0 {
		return 1
	}
	return 0
}

func luaV_concat(L *lua_State, total int, last int) {
	for {
		top := tvalue_plus(L.base_, last+1) //StkId
		n := 2                              // number of elements handled in this pass (at least 2)
		if !(ttisstring(tvalue_minus(top, 2)) || ttisnumber(tvalue_minus(top, 2))) || tostring(L, tvalue_minus(top, 1)) == 0 {
			if call_binTM(L, tvalue_minus(top, 2), tvalue_minus(top, 1), tvalue_minus(top, 2), TM_CONCAT) == 0 {
				luaG_concaterror(L, tvalue_minus(top, 2), tvalue_minus(top, 1))
			}
		} else if tsvalue(tvalue_minus(top, 1)).len == 0 { // second op is empty?
			tostring(L, tvalue_minus(top, 2)) // result is first op (as string)
		} else {
			// at least two string values; get as many as possible
			tl := tsvalue(tvalue_minus(top, 1)).len //uint
			var buffer *CharPtr
			var i int
			// collect total length
			for n = 1; n < total && tostring(L, tvalue_minus(tvalue_minus(top, n), 1)) != 0; n++ { //FIXME:
				l := tsvalue(tvalue_minus(tvalue_minus(top, n), 1)).len //uint
				if l >= MAX_SIZET-tl {
					luaG_runerror(L, charptr("string length overflow"))
				}
				tl += l
			}
			buffer = luaZ_openspace(L, G(L).buff, tl)
			if charptr_isEqual(mybuff, nil) {
				mybuff = buffer
			}
			tl = 0
			for i = n; i > 0; i-- {
				// concat all strings
				l := tsvalue(tvalue_minus(top, i)).len //uint
				memcpy_char_offset(buffer.chars, tl, svalue(tvalue_minus(top, i)).chars, l)
				tl += l
			}
			setsvalue2s(L, tvalue_minus(top, n), luaS_newlstr(L, buffer, tl).GCObjectPtr())
		}
		total -= n - 1 // got `n' strings to create 1 new
		last -= n - 1
		if total <= 1 { // repeat until only 1 result left
			break
		}
	}
}

// Arith is Java's `LuaVM.Arith`. There is no `Arith' enumeration in the Java
// source: the operation is selected by the LuaTM.TMS value `op' (TM_ADD ...
// TM_UNM), exactly as in lvm.c.
func Arith(L *lua_State, ra *TValue, rb *TValue, rc *TValue, op TMS) { //StkId
	tempb := newTValue()
	tempc := newTValue()
	var b, c *TValue
	if b = luaV_tonumber(rb, tempb); b != nil {
		c = luaV_tonumber(rc, tempc)
	}
	if b != nil && c != nil {
		nb := nvalue(b)
		nc := nvalue(c) //lua_Number
		switch op {
		case TM_ADD:
			setnvalue(ra, luai_numadd(nb, nc))
		case TM_SUB:
			setnvalue(ra, luai_numsub(nb, nc))
		case TM_MUL:
			setnvalue(ra, luai_nummul(nb, nc))
		case TM_DIV:
			setnvalue(ra, luai_numdiv(nb, nc))
		case TM_MOD:
			setnvalue(ra, luai_nummod(nb, nc))
		case TM_POW:
			setnvalue(ra, luai_numpow(nb, nc))
		case TM_UNM:
			setnvalue(ra, luai_numunm(nb))
		default:
			lua_assert(false)
		}
	} else if call_binTM(L, rb, rc, ra, op) == 0 {
		luaG_aritherror(L, rb, rc)
	}
}

//
//		 ** some macros for common tasks in `luaV_execute'
//

func runtime_check(L *lua_State, c bool) {
	Assert(c)
}

///#define RA(i)	(base+GETARG_A(i))
// to be used after possible stack reallocation
///#define RB(i)	check_exp(getBMode(GET_OPCODE(i)) == OpArgMask.OpArgR, base+GETARG_B(i))
///#define RC(i)	check_exp(getCMode(GET_OPCODE(i)) == OpArgMask.OpArgR, base+GETARG_C(i))
///#define RKB(i)	check_exp(getBMode(GET_OPCODE(i)) == OpArgMask.OpArgK, \
//ISK(GETARG_B(i)) ? k+INDEXK(GETARG_B(i)) : base+GETARG_B(i))
///#define RKC(i)	check_exp(getCMode(GET_OPCODE(i)) == OpArgMask.OpArgK, \
//	ISK(GETARG_C(i)) ? k+INDEXK(GETARG_C(i)) : base+GETARG_C(i))
///#define KBx(i)	check_exp(getBMode(GET_OPCODE(i)) == OpArgMask.OpArgK, k+GETARG_Bx(i))

// todo: implement proper checks, as above
func RA(L *lua_State, base_ *TValue, i int64) *TValue { //Instruction - UInt32 - StkId
	return tvalue_plus(base_, GETARG_A(i))
}

func RB(L *lua_State, base_ *TValue, i int64) *TValue { //Instruction - UInt32 - StkId
	return tvalue_plus(base_, GETARG_B(i))
}

func RC(L *lua_State, base_ *TValue, i int64) *TValue { //Instruction - UInt32 - StkId
	return tvalue_plus(base_, GETARG_C(i))
}

func RKB(L *lua_State, base_ *TValue, i int64, k []*TValue) *TValue { //Instruction - UInt32 - StkId
	if ISK(GETARG_B(i)) != 0 {
		return k[INDEXK(GETARG_B(i))]
	}
	return tvalue_plus(base_, GETARG_B(i))
}

func RKC(L *lua_State, base_ *TValue, i int64, k []*TValue) *TValue { //Instruction - UInt32 - StkId
	if ISK(GETARG_C(i)) != 0 {
		return k[INDEXK(GETARG_C(i))]
	}
	return tvalue_plus(base_, GETARG_C(i))
}

func KBx(L *lua_State, i int64, k []*TValue) *TValue { //Instruction - UInt32
	return k[GETARG_Bx(i)]
}

func dojump(L *lua_State, pc *InstructionPtr, i int) {
	pc.pc += i
	luai_threadyield(L)
}

///#define Protect(x)	{ L.savedpc = pc; {x;}; base = L.base_; }

// Go: Java's LuaConf.op_delegate is a bare binary lua_Number operator; the
// `*_delegate' classes are deleted (PORTING.md §6), so the parameter is the
// plain function type and the call sites pass luai_numadd & co. directly.
func arith_op(L *lua_State, op func(a float64, b float64) float64, tm TMS, base_ *TValue, i int64, k []*TValue, ra *TValue, pc *InstructionPtr) { //StkId - Instruction - UInt32 - StkId
	rb := RKB(L, base_, i, k)
	rc := RKC(L, base_, i, k)
	if ttisnumber(rb) && ttisnumber(rc) {
		nb := nvalue(rb)
		nc := nvalue(rc) //lua_Number
		setnvalue(ra, op(nb, nc))
	} else {
		//Protect(
		L.savedpc = instructionptr_Assign(pc)
		Arith(L, ra, rb, rc, tm)
		base_ = L.base_
		//);
	}
}

func Dump(pc int, i int64) { //Instruction - UInt32
	A := GETARG_A(i)
	B := GETARG_B(i)
	C := GETARG_C(i)
	Bx := GETARG_Bx(i)
	sBx := GETARG_sBx(i)
	if (sBx & 0x100) != 0 {
		sBx = -(sBx & 0xff)
	}
	StreamProxyWrite("" + javaToString(pc) + " (" + javaToString(i) + "): ")   //FIXME:"{0,5} ({1,10}): "
	StreamProxyWrite(luaP_opnames[GET_OPCODE(i).getValue()].toString() + "\t") //"{0,-10}\t"
	switch GET_OPCODE(i) {
	case OP_CLOSE:
		StreamProxyWrite("" + javaToString(A) + "")
	case OP_MOVE,
		OP_LOADNIL,
		OP_GETUPVAL,
		OP_SETUPVAL,
		OP_UNM,
		OP_NOT,
		OP_RETURN:
		StreamProxyWrite("" + javaToString(A) + ", " + javaToString(B) + "")
	case OP_LOADBOOL,
		OP_GETTABLE,
		OP_SETTABLE,
		OP_NEWTABLE,
		OP_SELF,
		OP_ADD,
		OP_SUB,
		OP_MUL,
		OP_DIV,
		OP_POW,
		OP_CONCAT,
		OP_EQ,
		OP_LT,
		OP_LE,
		OP_TEST,
		OP_CALL,
		OP_TAILCALL:
		StreamProxyWrite("" + javaToString(A) + ", " + javaToString(B) + ", " + javaToString(C) + "")
	case OP_LOADK:
		StreamProxyWrite("" + javaToString(A) + ", " + javaToString(Bx) + "")
	case OP_GETGLOBAL,
		OP_SETGLOBAL,
		OP_SETLIST,
		OP_CLOSURE:
		StreamProxyWrite("" + javaToString(A) + ", " + javaToString(Bx) + "")
	case OP_TFORLOOP:
		StreamProxyWrite("" + javaToString(A) + ", " + javaToString(C) + "")
	case OP_JMP,
		OP_FORLOOP,
		OP_FORPREP:
		StreamProxyWrite("" + javaToString(A) + ", " + javaToString(sBx) + "")
	}
	StreamProxyWriteLine()
}

func luaV_execute(L *lua_State, nexeccalls int) {
	var cl *LClosure
	var base_ *TValue //StkId
	var k []*TValue
	//const
	var pc *InstructionPtr
	//reentry:  /* entry point */
	for {
		reentry := false

		lua_assert(isLua(L.ci))
		pc = instructionptr_Assign(L.savedpc)
		cl = clvalue(L.ci.func_).l
		base_ = L.base_
		k = cl.p.k
		// main loop of interpreter
		for {
			pc_ref := make([]*InstructionPtr, 1)
			pc_ref[0] = pc
			ret := instructionptr_inc(pc_ref) //ref
			pc = pc_ref[0]
			//const
			i := ret.get(0) //Instruction - UInt32
			var ra *TValue  //StkId
			// Go: Java's `((--L.hookcount) == 0)' only decrements when the first
			// operand of `&&' is already true, so the decrement is hoisted.
			if (L.hookmask & (LUA_MASKLINE | LUA_MASKCOUNT)) != 0 {
				L.hookcount--
				if L.hookcount == 0 || (L.hookmask&LUA_MASKLINE) != 0 {
					traceexec(L, pc)
					if L.status == LUA_YIELD {
						// did hook yield?
						L.savedpc = newInstructionPtrWith(pc.codes, pc.pc-1)
						return
					}
					base_ = L.base_
				}
			}
			// warning!! several calls may realloc the stack and invalidate `ra'
			ra = RA(L, base_, i)
			lua_assert(base_ == L.base_ && L.base_ == L.ci.base_)
			lua_assert(tvalue_le(base_, L.top) && tvalue_arrayIndex(L.top, L.stack) <= L.stacksize)
			lua_assert(L.top == L.ci.top || luaG_checkopenop(i) != 0)
			//Dump(pc.pc, i);

			reentry2 := false

			switch GET_OPCODE(i) {
			case OP_MOVE:
				setobjs2s(L, ra, RB(L, base_, i))
				continue
			case OP_LOADK:
				setobj2s(L, ra, KBx(L, i, k))
				continue
			case OP_LOADBOOL:
				setbvalue(ra, GETARG_B(i))
				if GETARG_C(i) != 0 {
					pc_ref2 := make([]*InstructionPtr, 1)
					pc_ref2[0] = pc
					instructionptr_inc(pc_ref2) // skip next instruction (if C)  - ref
					pc = pc_ref2[0]
				}
				continue
			case OP_LOADNIL:
				rb := RB(L, base_, i)
				for {
					rb_ref := make([]*TValue, 1)
					rb_ref[0] = rb
					ret2 := tvalue_dec(rb_ref) //ref - StkId
					rb = rb_ref[0]
					setnilvalue(ret2)
					if !tvalue_ge(rb, ra) {
						break
					}
				}
				continue
			case OP_GETUPVAL:
				b := GETARG_B(i)
				setobj2s(L, ra, cl.upvals[b].v)
				continue
			case OP_GETGLOBAL:
				g := newTValue()
				rb := KBx(L, i, k)
				sethvalue(L, g, cl.getEnv())
				lua_assert(ttisstring(rb))
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaV_gettable(L, g, rb, ra)
				base_ = L.base_
				//);
				L.savedpc = instructionptr_Assign(pc)
				continue
			case OP_GETTABLE:
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaV_gettable(L, RB(L, base_, i), RKC(L, base_, i, k), ra)
				base_ = L.base_
				//);
				L.savedpc = instructionptr_Assign(pc)
				continue
			case OP_SETGLOBAL:
				g := newTValue()
				sethvalue(L, g, cl.getEnv())
				lua_assert(ttisstring(KBx(L, i, k)))
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaV_settable(L, g, KBx(L, i, k), ra)
				base_ = L.base_
				//);
				L.savedpc = instructionptr_Assign(pc)
				continue
			case OP_SETUPVAL:
				uv := cl.upvals[GETARG_B(i)]
				setobj(L, uv.v, ra)
				luaC_barrier(L, uv, ra)
				continue
			case OP_SETTABLE:
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaV_settable(L, ra, RKB(L, base_, i, k), RKC(L, base_, i, k))
				base_ = L.base_
				//);
				L.savedpc = instructionptr_Assign(pc)
				continue
			case OP_NEWTABLE:
				b := GETARG_B(i)
				c := GETARG_C(i)
				sethvalue(L, ra, luaH_new(L, luaO_fb2int(b), luaO_fb2int(c)))
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaC_checkGC(L)
				base_ = L.base_
				//);
				L.savedpc = instructionptr_Assign(pc)
				continue
			case OP_SELF:
				//StkId
				rb := RB(L, base_, i)
				setobjs2s(L, tvalue_plus(ra, 1), rb)
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaV_gettable(L, rb, RKC(L, base_, i, k), ra)
				base_ = L.base_
				//);
				L.savedpc = instructionptr_Assign(pc)
				continue
			case OP_ADD:
				arith_op(L, luai_numadd, TM_ADD, base_, i, k, ra, pc)
				continue
			case OP_SUB:
				arith_op(L, luai_numsub, TM_SUB, base_, i, k, ra, pc)
				continue
			case OP_MUL:
				arith_op(L, luai_nummul, TM_MUL, base_, i, k, ra, pc)
				continue
			case OP_DIV:
				arith_op(L, luai_numdiv, TM_DIV, base_, i, k, ra, pc)
				continue
			case OP_MOD:
				arith_op(L, luai_nummod, TM_MOD, base_, i, k, ra, pc)
				continue
			case OP_POW:
				arith_op(L, luai_numpow, TM_POW, base_, i, k, ra, pc)
				continue
			case OP_UNM:
				rb := RB(L, base_, i)
				if ttisnumber(rb) {
					nb := nvalue(rb) //lua_Number
					setnvalue(ra, luai_numunm(nb))
				} else {
					//Protect(
					L.savedpc = instructionptr_Assign(pc)
					Arith(L, ra, rb, rb, TM_UNM)
					base_ = L.base_
					//);
					L.savedpc = instructionptr_Assign(pc)
				}
				continue
			case OP_NOT:
				res := 0
				if l_isfalse(RB(L, base_, i)) != 0 { // next assignment may change this value
					res = 1
				}
				setbvalue(ra, res)
				continue
			case OP_LEN:
				rb := RB(L, base_, i)
				switch ttype(rb) {
				case LUA_TTABLE:
					setnvalue(ra, float64(luaH_getn(hvalue(rb)))) //lua_Number
				case LUA_TSTRING:
					setnvalue(ra, float64(tsvalue(rb).len)) //lua_Number
				default:
					// try metamethod
					//Protect(
					L.savedpc = instructionptr_Assign(pc)
					if call_binTM(L, rb, luaO_nilobject, ra, TM_LEN) == 0 {
						luaG_typeerror(L, rb, charptr("get length of"))
					}
					base_ = L.base_
					//)
				}
				continue
			case OP_CONCAT:
				b := GETARG_B(i)
				c := GETARG_C(i)
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaV_concat(L, c-b+1, c)
				luaC_checkGC(L)
				base_ = L.base_
				//);
				setobjs2s(L, RA(L, base_, i), tvalue_plus(base_, b))
				continue
			case OP_JMP:
				dojump(L, pc, GETARG_sBx(i))
				continue
			case OP_EQ:
				rb := RKB(L, base_, i, k)
				rc := RKC(L, base_, i, k)
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				if equalobj(L, rb, rc) == GETARG_A(i) {
					dojump(L, pc, GETARG_sBx(pc.get(0)))
				}
				base_ = L.base_
				//);
				pc_ref2 := make([]*InstructionPtr, 1)
				pc_ref2[0] = pc
				instructionptr_inc(pc_ref2) //ref
				pc = pc_ref2[0]
				continue
			case OP_LT:
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				if luaV_lessthan(L, RKB(L, base_, i, k), RKC(L, base_, i, k)) == GETARG_A(i) {
					dojump(L, pc, GETARG_sBx(pc.get(0)))
				}
				base_ = L.base_
				//);
				pc_ref3 := make([]*InstructionPtr, 1)
				pc_ref3[0] = pc
				instructionptr_inc(pc_ref3) //ref
				pc = pc_ref3[0]
				continue
			case OP_LE:
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				if lessequal(L, RKB(L, base_, i, k), RKC(L, base_, i, k)) == GETARG_A(i) {
					dojump(L, pc, GETARG_sBx(pc.get(0)))
				}
				base_ = L.base_
				//);
				pc_ref4 := make([]*InstructionPtr, 1)
				pc_ref4[0] = pc
				instructionptr_inc(pc_ref4) //ref
				pc = pc_ref4[0]
				continue
			case OP_TEST:
				if l_isfalse(ra) != GETARG_C(i) {
					dojump(L, pc, GETARG_sBx(pc.get(0)))
				}
				pc_ref5 := make([]*InstructionPtr, 1)
				pc_ref5[0] = pc
				instructionptr_inc(pc_ref5) //ref
				pc = pc_ref5[0]
				continue
			case OP_TESTSET:
				rb := RB(L, base_, i)
				if l_isfalse(rb) != GETARG_C(i) {
					setobjs2s(L, ra, rb)
					dojump(L, pc, GETARG_sBx(pc.get(0)))
				}
				pc_ref6 := make([]*InstructionPtr, 1)
				pc_ref6[0] = pc
				instructionptr_inc(pc_ref6) //ref
				pc = pc_ref6[0]
				continue
			case OP_CALL:
				b := GETARG_B(i)
				nresults := GETARG_C(i) - 1
				if b != 0 {
					L.top = tvalue_plus(ra, b) // else previous instruction set top
				}
				L.savedpc = instructionptr_Assign(pc)
				reentry3 := false
				switch luaD_precall(L, ra, nresults) {
				case PCRLUA:
					nexeccalls++
					//goto reentry;  /* restart luaV_execute over new Lua function */
					reentry3 = true
				case PCRC:
					// it was a C function (`precall' called it); adjust results
					if nresults >= 0 {
						L.top = L.ci.top
					}
					base_ = L.base_
					continue
				default:
					return // yield
				}
				if reentry3 {
					reentry2 = true
				}
			case OP_TAILCALL:
				b := GETARG_B(i)
				if b != 0 {
					L.top = tvalue_plus(ra, b) // else previous instruction set top
				}
				L.savedpc = instructionptr_Assign(pc)
				lua_assert(GETARG_C(i)-1 == LUA_MULTRET)
				reentry4 := false
				switch luaD_precall(L, ra, LUA_MULTRET) {
				case PCRLUA:
					// tail call: put new frame in place of previous one
					ci := callinfo_minus(L.ci, 1) // previous frame
					var aux int
					func_ := ci.func_                   //StkId
					pfunc := callinfo_plus(ci, 1).func_ // previous function index  - StkId
					if L.openupval != nil {
						luaF_close(L, ci.base_)
					}
					newbase := tvalue_plus(ci.func_, tvalue_diff(ci.get(1).base_, pfunc))
					ci.base_ = newbase
					L.base_ = newbase
					for aux = 0; tvalue_lt(tvalue_plus(pfunc, aux), L.top); aux++ { // move frame down
						setobjs2s(L, tvalue_plus(func_, aux), tvalue_plus(pfunc, aux))
					}
					newtop := tvalue_plus(func_, aux)
					ci.top = newtop // correct top
					L.top = newtop
					lua_assert(L.top == tvalue_plus(L.base_, int(clvalue(func_).l.p.maxstacksize)))
					ci.savedpc = instructionptr_Assign(L.savedpc)
					ci.tailcalls++ // one more call lost
					ci_ref3 := make([]*CallInfo, 1)
					ci_ref3[0] = L.ci
					callinfo_dec(ci_ref3) // remove new frame  - ref
					L.ci = ci_ref3[0]
					//goto reentry;
					reentry4 = true
				case PCRC:
					// it was a C function (`precall' called it)
					base_ = L.base_
					continue
				default:
					return // yield
				}
				if reentry4 {
					reentry2 = true
				}
			case OP_RETURN:
				b := GETARG_B(i)
				if b != 0 {
					L.top = tvalue_plus(ra, b-1) //FIXME:
				}
				if L.openupval != nil {
					luaF_close(L, base_)
				}
				L.savedpc = instructionptr_Assign(pc)
				b = luaD_poscall(L, ra)
				nexeccalls--
				if nexeccalls == 0 { // was previous function running `here'?
					return // no: return
				} else {
					// yes: continue its execution
					if b != 0 {
						L.top = L.ci.top
					}
					lua_assert(isLua(L.ci))
					lua_assert(GET_OPCODE(L.ci.savedpc.get(-1)) == OP_CALL)
					//goto reentry;
					reentry2 = true
				}
			case OP_FORLOOP:
				step := nvalue(tvalue_plus(ra, 2))   //lua_Number
				idx := luai_numadd(nvalue(ra), step) // increment index  - lua_Number
				limit := nvalue(tvalue_plus(ra, 1))  //lua_Number
				var cond bool
				if luai_numlt(0, step) {
					cond = luai_numle(idx, limit)
				} else {
					cond = luai_numle(limit, idx)
				}
				if cond {
					dojump(L, pc, GETARG_sBx(i))       // jump back
					setnvalue(ra, idx)                 // update internal index...
					setnvalue(tvalue_plus(ra, 3), idx) //...and external index
				}
				continue
			case OP_FORPREP:
				init := ra
				plimit := tvalue_plus(ra, 1)
				pstep := tvalue_plus(ra, 2)
				L.savedpc = instructionptr_Assign(pc) // next steps may throw errors
				init_ref := make([]*TValue, 1)
				init_ref[0] = init
				retxxx := tonumber(init_ref, ra) //ref
				init = init_ref[0]
				if retxxx == 0 {
					luaG_runerror(L, charptr(LUA_QL("for").toString()+" initial value must be a number"))
				} else {
					plimit_ref := make([]*TValue, 1)
					plimit_ref[0] = plimit
					retxxx = tonumber(plimit_ref, tvalue_plus(ra, 1)) //ref
					plimit = plimit_ref[0]
					if retxxx == 0 {
						luaG_runerror(L, charptr(LUA_QL("for").toString()+" limit must be a number"))
					} else {
						pstep_ref := make([]*TValue, 1)
						pstep_ref[0] = pstep
						retxxx = tonumber(pstep_ref, tvalue_plus(ra, 2)) //ref
						pstep = pstep_ref[0]
						if retxxx == 0 {
							luaG_runerror(L, charptr(LUA_QL("for").toString()+" step must be a number"))
						}
					}
				}
				setnvalue(ra, luai_numsub(nvalue(ra), nvalue(pstep)))
				dojump(L, pc, GETARG_sBx(i))
				continue
			case OP_TFORLOOP:
				cb := tvalue_plus(ra, 3) // call base  - StkId
				setobjs2s(L, tvalue_plus(cb, 2), tvalue_plus(ra, 2))
				setobjs2s(L, tvalue_plus(cb, 1), tvalue_plus(ra, 1))
				setobjs2s(L, cb, ra)
				L.top = tvalue_plus(cb, 3) // func. + 2 args (state and index)
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaD_call(L, cb, GETARG_C(i))
				base_ = L.base_
				//);
				L.top = L.ci.top
				cb = tvalue_plus(RA(L, base_, i), 3) // previous call may change the stack
				if !ttisnil(cb) {
					// continue loop?
					setobjs2s(L, tvalue_minus(cb, 1), cb) // save control variable
					dojump(L, pc, GETARG_sBx(pc.get(0)))  // jump back
				}
				pc_ref3 := make([]*InstructionPtr, 1)
				pc_ref3[0] = pc
				instructionptr_inc(pc_ref3) //ref
				pc = pc_ref3[0]
				continue
			case OP_SETLIST:
				n := GETARG_B(i)
				c := GETARG_C(i)
				var last int
				var h *Table
				if n == 0 {
					n = tvalue_diff(L.top, ra) - 1
					L.top = L.ci.top
				}
				if c == 0 {
					c = cast_int_instruction(pc.get(0))
					pc_ref5 := make([]*InstructionPtr, 1)
					pc_ref5[0] = pc
					instructionptr_inc(pc_ref5) //ref
					pc = pc_ref5[0]
				}
				runtime_check(L, ttistable(ra))
				h = hvalue(ra)
				last = ((c - 1) * LFIELDS_PER_FLUSH) + n
				if last > h.sizearray { // needs more space?
					luaH_resizearray(L, h, last) // pre-alloc it at once
				}
				for ; n > 0; n-- {
					val := tvalue_plus(ra, n)
					setobj2t(L, luaH_setnum(L, h, last), val)
					last--
					luaC_barriert(L, h, val)
				}
				continue
			case OP_CLOSE:
				luaF_close(L, ra)
				continue
			case OP_CLOSURE:
				var p *Proto
				var ncl *Closure
				var nup, j int
				p = cl.p.p[GETARG_Bx(i)]
				nup = int(p.nups)
				ncl = luaF_newLclosure(L, nup, cl.getEnv())
				ncl.l.p = p
				for j = 0; j < nup; {
					if GET_OPCODE(pc.get(0)) == OP_GETUPVAL {
						ncl.l.upvals[j] = cl.upvals[GETARG_B(pc.get(0))]
					} else {
						lua_assert(GET_OPCODE(pc.get(0)) == OP_MOVE)
						ncl.l.upvals[j] = luaF_findupval(L, tvalue_plus(base_, GETARG_B(pc.get(0))))
					}

					j++
					pc_ref4 := make([]*InstructionPtr, 1)
					pc_ref4[0] = pc
					instructionptr_inc(pc_ref4) //ref
					pc = pc_ref4[0]
				}
				setclvalue(L, ra, ncl)
				//Protect(
				L.savedpc = instructionptr_Assign(pc)
				luaC_checkGC(L)
				base_ = L.base_
				//);
				continue
			case OP_VARARG:
				b := GETARG_B(i) - 1
				var j int
				ci := L.ci
				n := tvalue_diff(ci.base_, ci.func_) - int(cl.p.numparams) - 1
				if b == LUA_MULTRET {
					//Protect(
					L.savedpc = instructionptr_Assign(pc)
					luaD_checkstack(L, n)
					base_ = L.base_
					//);
					ra = RA(L, base_, i) // previous call may change the stack
					b = n
					L.top = tvalue_plus(ra, n)
				}
				for j = 0; j < b; j++ {
					if j < n {
						setobjs2s(L, tvalue_plus(ra, j), tvalue_plus(tvalue_minus(ci.base_, n), j)) //FIXME:
					} else {
						setnilvalue(tvalue_plus(ra, j))
					}
				}
				continue
			} //end switch
			if reentry2 == true {
				reentry = true
				break
			}
		} //end for
		if reentry == true {
			continue
		} else {
			break
		}
	} //end while
}
