package kaleido

import (
	"fmt"
	"os"
)

//
// ** $Id: ldo.c,v 2.38.1.3 2008/01/18 22:31:22 roberto Exp $
// ** Stack and Call structure of Lua
// ** See Copyright Notice in lua.h
//

// using lua_Integer = System.Int32;
// using ptrdiff_t = System.Int32;
// using TValue = Lua.TValue;
// using StkId = TValue;
// using lu_byte = System.Byte;

func luaD_checkstack(L *lua_State, n int) {
	if tvalue_diff(L.stack_last, L.top) <= n {
		luaD_growstack(L, n)
	} else {
		// /#if HARDSTACKTESTS
		// luaD_reallocstack(L, L.stacksize - EXTRA_STACK - 1);
		// /#endif
	}
}

func incr_top(L *lua_State) {
	luaD_checkstack(L, 1)
	top := make([]*TValue, 1)
	top[0] = L.top
	tvalue_inc(top) // ref
	L.top = top[0]
}

// in the original C code these values save and restore the stack by number of
// bytes. marshalling sizeof isn't that straightforward in managed languages,
// so i implement these by index instead.
func savestack(L *lua_State, p *TValue) int { // StkId
	return tvalue_index(p)
}

func restorestack(L *lua_State, n int) *TValue { // StkId
	return L.stack[n]
}

func saveci(L *lua_State, p *CallInfo) int {
	return callinfo_arrayIndex(p, L.base_ci)
}

func restoreci(L *lua_State, n int) *CallInfo {
	return L.base_ci[n]
}

// results from luaD_precall
const PCRLUA = 0   // initiated a call to a Lua function
const PCRC = 1     // did a call to a C function
const PCRYIELD = 2 // C funtion yielded

// Pfunc is the type of protected functions, to be ran by `runprotected'
// (Java's LuaDo.Pfunc interface).
type Pfunc func(L *lua_State, ud interface{})

/*
 ** {======================================================
 ** Error-recovery functions
 ** =======================================================
 */

// luai_jmpbuf is Java's LuaDo.luai_jmpbuf interface. It is dormant in this
// exception-based build (`luai_jmpbuf` is a dummy `int' there), but the field
// is kept for fidelity with the C original.
type luai_jmpbuf interface {
	/*Int32*/
	/*lua_Integer*/
	exec(b int)
}

/* chain list of long jump buffers */
type lua_longjmp struct {
	previous *lua_longjmp
	b        luai_jmpbuf
	status   int /* error code */
}

func luaD_seterrorobj(L *lua_State, errcode int, oldtop *TValue) { // StkId
	switch errcode {
	case LUA_ERRMEM:
		setsvalue2s(L, oldtop, luaS_newliteral(L, charptr(MEMERRMSG)).GCObjectPtr())
	case LUA_ERRERR:
		setsvalue2s(L, oldtop, luaS_newliteral(L, charptr("error in error handling")).GCObjectPtr())
	case LUA_ERRSYNTAX, LUA_ERRRUN:
		setobjs2s(L, oldtop, tvalue_minus(L.top, 1)) // error message on current top
	}
	L.top = tvalue_plus(oldtop, 1)
}

// seterrorobj is the name the C sources use for the function above.
func seterrorobj(L *lua_State, errcode int, oldtop *TValue) {
	luaD_seterrorobj(L, errcode, oldtop)
}

// checkstack is the name the C sources use for luaD_checkstack (a macro there).
func checkstack(L *lua_State, n int) {
	luaD_checkstack(L, n)
}

func restore_stack_limit(L *lua_State) {
	lua_assert(tvalue_index(L.stack_last) == L.stacksize-EXTRA_STACK-1)
	if L.size_ci > LUAI_MAXCALLS {
		// there was an overflow?
		inuse := callinfo_arrayIndex(L.ci, L.base_ci)
		if inuse+1 < LUAI_MAXCALLS { // can `undo' overflow?
			luaD_reallocCI(L, LUAI_MAXCALLS)
		}
	}
}

func resetstack(L *lua_State, status int) {
	L.ci = L.base_ci[0]
	L.base_ = L.ci.base_
	luaF_close(L, L.base_) // close eventual pending closures
	luaD_seterrorobj(L, status, L.base_)
	L.nCcalls = L.baseCcalls
	L.allowhook = 1
	restore_stack_limit(L)
	L.errfunc = 0
	L.errorJmp = nil
}

func luaD_throw(L *lua_State, errcode int) {
	if L.errorJmp != nil {
		L.errorJmp.status = errcode
		// the status is stored *before* the throw so it survives the unwind
		LUAI_THROW(L, L.errorJmp)
	} else {
		L.status = cast_byte(errcode)
		if G(L).panic != nil {
			resetstack(L, errcode)
			lua_unlock(L)
			G(L).panic(L)
		}
		// System.exit(CLib.EXIT_FAILURE)
		os.Exit(1)
	}
}

func luaD_rawrunprotected(L *lua_State, f Pfunc, ud interface{}) (status int) {
	lj := &lua_longjmp{}
	lj.status = 0
	lj.previous = L.errorJmp // chain new error handler
	L.errorJmp = lj
	// The Java original runs f inside LUAI_TRY: it catches java.lang.Exception
	// when LuaConf.CATCH_EXCEPTIONS is set and LuaConf.LuaException otherwise.
	// Go's recover() cannot be restricted by type, and PORTING.md §7 asks for
	// every recovered panic to be reported as status -1, so both branches of
	// the Java code collapse into this handler.
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(*LuaException); !ok {
				// a Go-level panic: report it, mirroring the Java code's
				// catch(java.lang.Exception) which silently swallowed these.
				os.Stderr.WriteString("runtime panic: " + fmt.Sprint(r) + "\n")
			}
			if lj.status == 0 {
				lj.status = -1
			}
			L.errorJmp = lj.previous // restore old error handler
			status = lj.status
		}
	}()
	f(L, ud)
	L.errorJmp = lj.previous // restore old error handler
	return lj.status
}

// }======================================================

func correctstack(L *lua_State, oldstack []*TValue) {
	// don't need to do this
	// CallInfo ci;
	// GCObject up;
	// L.top = L.stack[L.top - oldstack];
	// for (up = L.openupval; up != null; up = up.gch.next)
	//   gco2uv(up).v = L.stack[gco2uv(up).v - oldstack];
	// for (ci = L.base_ci[0]; ci <= L.ci; callinfo_inc(ref ci)) {
	//   ci.top = L.stack[ci.top - oldstack];
	//   ci.base_ = L.stack[ci.base_ - oldstack];
	//   ci.func = L.stack[ci.func - oldstack];
	// }
	// L.base_ = L.stack[L.base_ - oldstack];
}

func luaD_reallocstack(L *lua_State, newsize int) {
	oldstack := L.stack
	realsize := newsize + 1 + EXTRA_STACK
	lua_assert(tvalue_index(L.stack_last) == L.stacksize-EXTRA_STACK-1)
	stack := make([][]*TValue, 1)
	stack[0] = L.stack
	luaM_reallocvector_TValue(L, stack, L.stacksize, realsize, newClassType(TYPE_TVALUE)) // , TValue - ref
	L.stack = stack[0]
	L.stacksize = realsize
	L.stack_last = L.stack[newsize]
	correctstack(L, oldstack)
}

func luaD_reallocCI(L *lua_State, newsize int) {
	oldci := L.base_ci[0]
	base_ci := make([][]*CallInfo, 1)
	base_ci[0] = L.base_ci
	luaM_reallocvector_CallInfo(L, base_ci, L.size_ci, newsize, newClassType(TYPE_CALLINFO)) // , CallInfo - ref
	L.base_ci = base_ci[0]
	L.size_ci = newsize
	L.ci = L.base_ci[callinfo_diff(L.ci, oldci)]
	L.end_ci = L.base_ci[L.size_ci-1]
}

func luaD_growstack(L *lua_State, n int) {
	if n <= L.stacksize { // double size is enough?
		luaD_reallocstack(L, 2*L.stacksize)
	} else {
		luaD_reallocstack(L, L.stacksize+n)
	}
}

func growCI(L *lua_State) *CallInfo {
	if L.size_ci > LUAI_MAXCALLS { // overflow while handling overflow?
		luaD_throw(L, LUA_ERRERR)
	} else {
		luaD_reallocCI(L, 2*L.size_ci)
		if L.size_ci > LUAI_MAXCALLS {
			luaG_runerror(L, charptr("stack overflow"))
		}
	}
	ci_ref := make([]*CallInfo, 1)
	ci_ref[0] = L.ci
	callinfo_inc(ci_ref) // ref
	L.ci = ci_ref[0]
	return L.ci
}

func luaD_callhook(L *lua_State, event_ int, line int) {
	hook := L.hook
	if (hook != nil) && (L.allowhook != 0) {
		top := savestack(L, L.top)       // ptrdiff_t - Int32
		ci_top := savestack(L, L.ci.top) // ptrdiff_t - Int32
		ar := newLuaDebug()
		ar.event_ = event_
		ar.currentline = line
		if event_ == LUA_HOOKTAILRET {
			ar.i_ci = 0 // tail call; no debug information about it
		} else {
			ar.i_ci = callinfo_arrayIndex(L.ci, L.base_ci)
		}
		luaD_checkstack(L, LUA_MINSTACK) // ensure minimum stack size
		L.ci.top = tvalue_plus(L.top, LUA_MINSTACK)
		lua_assert(tvalue_le(L.ci.top, L.stack_last))
		L.allowhook = 0 // cannot call hooks inside a hook
		lua_unlock(L)
		hook(L, ar)
		lua_lock(L)
		lua_assert(L.allowhook == 0)
		L.allowhook = 1
		L.ci.top = restorestack(L, ci_top)
		L.top = restorestack(L, top)
	}
}

func adjust_varargs(L *lua_State, p *Proto, actual int) *TValue { // StkId
	var i int
	nfixargs := int(p.numparams)
	var htab *Table
	var base_, fixed_ *TValue // StkId
	for ; actual < nfixargs; actual++ {
		top := make([]*TValue, 1)
		top[0] = L.top
		ret := tvalue_inc(top) // ref - StkId
		L.top = top[0]
		setnilvalue(ret)
	}
	// /#if LUA_COMPAT_VARARG
	if (int(p.is_vararg) & VARARG_NEEDSARG) != 0 { // compat. with old-style vararg?
		nvar := actual - nfixargs // number of extra arguments
		lua_assert(int(p.is_vararg) & VARARG_HASARG)
		luaC_checkGC(L)
		htab = luaH_new(L, nvar, 1) // create `arg' table
		for i = 0; i < nvar; i++ {  // put extra arguments into `arg' table
			setobj2n(L, luaH_setnum(L, htab, i+1), tvalue_plus(tvalue_minus(L.top, nvar), i)) // FIXME:
		}
		// store counter in field `n'
		setnvalue(luaH_setstr(L, htab, luaS_newliteral(L, charptr("n"))), cast_num(nvar))
	}
	// /#endif
	// move fixed parameters to final position
	fixed_ = tvalue_minus(L.top, actual) // first fixed argument
	base_ = L.top                        // final position of first argument
	for i = 0; i < nfixargs; i++ {
		top := make([]*TValue, 1)
		top[0] = L.top
		ret := tvalue_inc(top) // ref - StkId
		L.top = top[0]
		setobjs2s(L, ret, tvalue_plus(fixed_, i))
		setnilvalue(tvalue_plus(fixed_, i))
	}
	// add `arg' parameter
	if htab != nil {
		top := L.top // StkId
		top_ref := make([]*TValue, 1)
		top_ref[0] = L.top
		tvalue_inc(top_ref) // ref
		L.top = top_ref[0]
		sethvalue(L, top, htab)
		lua_assert(iswhite(obj2gco(htab)))
	}
	return base_
}

func tryfuncTM(L *lua_State, func_ *TValue) *TValue { // StkId - StkId
	// const
	tm := luaT_gettmbyobj(L, func_, TM_CALL)
	p := make([]*TValue, 1) // StkId
	p[0] = newTValue()
	funcr := savestack(L, func_) // ptrdiff_t - Int32
	if !ttisfunction(tm) {
		luaG_typeerror(L, func_, charptr("call"))
	}
	// Open a hole inside the stack at `func'
	for p[0] = L.top; tvalue_gt(p[0], func_); tvalue_dec(p) { // ref - StkId
		setobjs2s(L, p[0], tvalue_minus(p[0], 1))
	}
	incr_top(L)
	func_ = restorestack(L, funcr) // previous call may change stack
	setobj2s(L, func_, tm)         // tag method is the new function to be called
	return func_
}

func inc_ci(L *lua_State) *CallInfo {
	if L.ci == L.end_ci {
		return growCI(L)
	}
	//   (condhardstacktests(luaD_reallocCI(L, L.size_ci)), ++L.ci))
	ci_ref := make([]*CallInfo, 1)
	ci_ref[0] = L.ci
	callinfo_inc(ci_ref) // ref
	L.ci = ci_ref[0]
	return L.ci
}

func luaD_precall(L *lua_State, func_ *TValue, nresults int) int { // StkId
	if !ttisfunction(func_) { // `func' is not a function?
		func_ = tryfuncTM(L, func_) // check the `function' tag method
	}
	funcr := savestack(L, func_) // ptrdiff_t - Int32
	cl := clvalue(func_).l
	// Java: L.ci.savedpc = LuaCode.InstructionPtr.Assign(L.savedpc);
	L.ci.savedpc = instructionptr_Assign(L.savedpc)
	if cl.getIsC() == 0 {
		// Lua function? prepare its call
		st := make([]*TValue, 1) // StkId
		st[0] = newTValue()
		var base_ *TValue // StkId
		p := cl.p
		luaD_checkstack(L, int(p.maxstacksize))
		func_ = restorestack(L, funcr)
		if p.is_vararg == 0 {
			// no varargs?
			base_ = L.stack[tvalue_index(tvalue_plus(func_, 1))]
			if tvalue_gt(L.top, tvalue_plus(base_, int(p.numparams))) {
				L.top = tvalue_plus(base_, int(p.numparams))
			}
		} else {
			// vararg function
			nargs := tvalue_diff(L.top, func_) - 1
			base_ = adjust_varargs(L, p, nargs)
			func_ = restorestack(L, funcr) // previous call may change the stack
		}
		ci := inc_ci(L) // now `enter' new function
		ci.func_ = func_
		L.base_ = base_
		ci.base_ = base_
		ci.top = tvalue_plus(L.base_, int(p.maxstacksize))
		lua_assert(tvalue_le(ci.top, L.stack_last))
		L.savedpc = newInstructionPtrWith(p.code, 0) // starting point
		ci.tailcalls = 0
		ci.nresults = nresults
		for st[0] = L.top; tvalue_lt(st[0], ci.top); tvalue_inc(st) { // ref - StkId
			setnilvalue(st[0])
		}
		L.top = ci.top
		if (L.hookmask & LUA_MASKCALL) != 0 {
			savedpc_ref := make([]*InstructionPtr, 1)
			savedpc_ref[0] = L.savedpc
			instructionptr_inc(savedpc_ref) // hooks assume 'pc' is already incremented - ref
			L.savedpc = savedpc_ref[0]
			luaD_callhook(L, LUA_HOOKCALL, -1)
			savedpc_ref[0] = L.savedpc
			instructionptr_dec(savedpc_ref) // correct 'pc' - ref
			L.savedpc = savedpc_ref[0]
		}
		return PCRLUA
	}
	// if is a C function, call it
	luaD_checkstack(L, LUA_MINSTACK) // ensure minimum stack size
	ci := inc_ci(L)                  // now `enter' new function
	ci.func_ = restorestack(L, funcr)
	L.base_ = tvalue_plus(ci.func_, 1)
	ci.base_ = L.base_
	ci.top = tvalue_plus(L.top, LUA_MINSTACK)
	lua_assert(tvalue_le(ci.top, L.stack_last))
	ci.nresults = nresults
	if (L.hookmask & LUA_MASKCALL) != 0 {
		luaD_callhook(L, LUA_HOOKCALL, -1)
	}
	lua_unlock(L)
	n := curr_func(L).c.f(L) // do the actual call
	lua_lock(L)
	if n < 0 { // yielding?
		return PCRYIELD
	}
	luaD_poscall(L, tvalue_minus(L.top, n))
	return PCRC
}

func callrethooks(L *lua_State, firstResult *TValue) *TValue { // StkId - StkId
	fr := savestack(L, firstResult) // next call may change stack - ptrdiff_t - Int32
	luaD_callhook(L, LUA_HOOKRET, -1)
	if f_isLua(L.ci) { // Lua function?
		// Java tests `L.ci.tailcalls-- != 0', i.e. it decrements tailcalls even
		// when the test fails; only the value before the decrement matters.
		for (L.hookmask&LUA_MASKRET) != 0 && L.ci.tailcalls != 0 { // tail calls
			L.ci.tailcalls--
			luaD_callhook(L, LUA_HOOKTAILRET, -1)
		}
	}
	return restorestack(L, fr)
}

func luaD_poscall(L *lua_State, firstResult *TValue) int { // StkId
	var res *TValue // StkId
	var wanted, i int
	if (L.hookmask & LUA_MASKRET) != 0 {
		firstResult = callrethooks(L, firstResult)
	}
	ci_ref := make([]*CallInfo, 1)
	ci_ref[0] = L.ci
	ci := callinfo_dec(ci_ref) // ref
	L.ci = ci_ref[0]
	res = ci.func_ // res == final position of 1st result
	wanted = ci.nresults
	L.base_ = callinfo_minus(ci, 1).base_                            // restore base
	L.savedpc = instructionptr_Assign(callinfo_minus(ci, 1).savedpc) // restore savedpc
	// move results to correct place
	for i = wanted; i != 0 && tvalue_lt(firstResult, L.top); i-- {
		setobjs2s(L, res, firstResult)
		res = tvalue_plus(res, 1)
		firstResult = tvalue_plus(firstResult, 1)
	}
	for ; i > 0; i-- {
		res_ref := make([]*TValue, 1)
		res_ref[0] = res
		ret := tvalue_inc(res_ref) // ref - StkId
		res = res_ref[0]
		setnilvalue(ret)
	}
	L.top = res
	return wanted - LUA_MULTRET // 0 iff wanted == LUA_MULTRET
}

// ** Call a function (C or Lua). The function to be called is at *func.
// ** The arguments are on the stack, right after the function.
// ** When returns, all the results are on the stack, starting at the original
// ** function position.
func luaD_call(L *lua_State, func_ *TValue, nResults int) { // StkId
	L.nCcalls++
	if L.nCcalls >= LUAI_MAXCCALLS {
		if L.nCcalls == LUAI_MAXCCALLS {
			luaG_runerror(L, charptr("C stack overflow"))
		} else if L.nCcalls >= (LUAI_MAXCCALLS + (LUAI_MAXCCALLS >> 3)) {
			luaD_throw(L, LUA_ERRERR) // error while handing stack error
		}
	}
	if luaD_precall(L, func_, nResults) == PCRLUA { // is a Lua function?
		luaV_execute(L, 1) // call it
	}
	L.nCcalls--
	luaC_checkGC(L)
}

func resume(L *lua_State, ud interface{}) {
	firstArg := ud.(*TValue) // StkId - StkId
	ci := L.ci
	if L.status == 0 {
		// start coroutine?
		lua_assert(ci == L.base_ci[0] && tvalue_gt(firstArg, L.base_))
		if luaD_precall(L, tvalue_minus(firstArg, 1), LUA_MULTRET) != PCRLUA {
			return
		}
	} else {
		// resuming from previous yield
		lua_assert(L.status == LUA_YIELD)
		L.status = 0
		if !f_isLua(ci) {
			// `common' yield?
			// finish interrupted execution of `OP_CALL'
			lua_assert(GET_OPCODE(callinfo_minus(ci, 1).savedpc.get(-1)) == OP_CALL || GET_OPCODE(callinfo_minus(ci, 1).savedpc.get(-1)) == OP_TAILCALL)
			if luaD_poscall(L, firstArg) != 0 {
				// complete it...
				L.top = L.ci.top // and correct top if not multiple results
			}
		} else {
			// yielded inside a hook: just continue its execution
			L.base_ = L.ci.base_
		}
	}
	luaV_execute(L, callinfo_arrayIndex(L.ci, L.base_ci))
}

func resume_error(L *lua_State, msg *CharPtr) int {
	L.top = L.ci.base_
	setsvalue2s(L, L.top, luaS_new(L, msg).GCObjectPtr())
	incr_top(L)
	lua_unlock(L)
	return LUA_ERRRUN
}

func lua_resume(L *lua_State, nargs int) int {
	var status int
	lua_lock(L)
	if L.status != LUA_YIELD && (L.status != 0 || (L.ci != L.base_ci[0])) {
		return resume_error(L, charptr("cannot resume non-suspended coroutine"))
	}
	if L.nCcalls >= LUAI_MAXCCALLS {
		return resume_error(L, charptr("C stack overflow"))
	}
	luai_userstateresume(L, nargs)
	lua_assert(L.errfunc == 0)
	L.nCcalls++
	L.baseCcalls = L.nCcalls
	status = luaD_rawrunprotected(L, resume, tvalue_minus(L.top, nargs))
	if status != 0 {
		// error?
		L.status = cast_byte(status) // mark thread as `dead'
		luaD_seterrorobj(L, status, L.top)
		L.ci.top = L.top
	} else {
		lua_assert(L.nCcalls == L.baseCcalls)
		status = int(L.status)
	}
	L.nCcalls--
	lua_unlock(L)
	return status
}

// luaD_resume is the C-side name of lua_resume.
func luaD_resume(L *lua_State, nargs int) int {
	return lua_resume(L, nargs)
}

func lua_yield(L *lua_State, nresults int) int {
	luai_userstateyield(L, nresults)
	lua_lock(L)
	if L.nCcalls > L.baseCcalls {
		luaG_runerror(L, charptr("attempt to yield across metamethod/C-call boundary"))
	}
	L.base_ = tvalue_minus(L.top, nresults) // protect stack slots below
	L.status = LUA_YIELD
	lua_unlock(L)
	return -1
}

// luaD_yield is the C-side name of lua_yield.
func luaD_yield(L *lua_State, nresults int) int {
	return lua_yield(L, nresults)
}

func luaD_pcall(L *lua_State, func_ Pfunc, u interface{}, old_top int, ef int) int { // ptrdiff_t - Int32 - ptrdiff_t - Int32
	var status int
	oldnCcalls := L.nCcalls // ushort
	old_ci := saveci(L, L.ci)
	old_allowhooks := L.allowhook
	old_errfunc := L.errfunc // ptrdiff_t - Int32
	L.errfunc = ef
	status = luaD_rawrunprotected(L, func_, u)
	if status != 0 {
		// an error occurred?
		oldtop := restorestack(L, old_top) // StkId
		luaF_close(L, oldtop)              // close eventual pending closures
		luaD_seterrorobj(L, status, oldtop)
		L.nCcalls = oldnCcalls
		L.ci = restoreci(L, old_ci)
		L.base_ = L.ci.base_
		L.savedpc = instructionptr_Assign(L.ci.savedpc)
		L.allowhook = old_allowhooks
		restore_stack_limit(L)
	}
	L.errfunc = old_errfunc
	return status
}

/*
 ** Execute a protected parser.
 */
type SParser struct {
	// data to `f_parser'
	z    *ZIO
	buff *Mbuffer // buffer to be used by the scanner
	name *CharPtr
}

func newSParser() *SParser {
	return &SParser{buff: newMbuffer()}
}

func f_parser(L *lua_State, ud interface{}) {
	var tf *Proto
	p := ud.(*SParser)
	c := luaZ_lookahead(p.z)
	luaC_checkGC(L)
	if c == int(LUA_SIGNATURE[0]) {
		tf = luaU_undump(L, p.z, p.buff, p.name)
	} else {
		tf = luaY_parser(L, p.z, p.buff, p.name)
	}
	cl := luaF_newLclosure(L, int(tf.nups), hvalue(gt(L)))
	cl.l.p = tf
	for i := 0; i < int(tf.nups); i++ { // initialize eventual upvalues
		cl.l.upvals[i] = luaF_newupval(L)
	}
	setclvalue(L, L.top, cl)
	incr_top(L)
}

func luaD_protectedparser(L *lua_State, z *ZIO, name *CharPtr) int {
	p := newSParser()
	var status int
	p.z = z
	p.name = charptrOf(name.chars, name.index)
	luaZ_initbuffer(L, p.buff)
	status = luaD_pcall(L, f_parser, p, savestack(L, L.top), L.errfunc)
	luaZ_freebuffer(L, p.buff)
	return status
}

// type of protected functions, to be ran by `runprotected'
// public delegate void Pfunc(lua_State L, object ud);
// public delegate void luai_jmpbuf(int/*Int32*//*lua_Integer*/ b);
