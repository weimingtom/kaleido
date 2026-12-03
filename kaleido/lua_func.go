package kaleido

//
// ** $Id: lfunc.c,v 2.12.1.2 2007/12/28 14:58:43 roberto Exp $
// ** Auxiliary functions to manipulate prototypes and closures
// ** See Copyright Notice in lua.h
//

//using TValue = Lua.TValue;
//using StkId = TValue;
//using Instruction = System.UInt32;

func sizeCclosure(n int) int {
	return GetUnmanagedSize(newClassType(TYPE_CCLOSURE)) + GetUnmanagedSize(newClassType(TYPE_TVALUE))*(n-1) //typeof(CClosure)//typeof(TValue)
}

func sizeLclosure(n int) int {
	return GetUnmanagedSize(newClassType(TYPE_LCLOSURE)) + GetUnmanagedSize(newClassType(TYPE_TVALUE))*(n-1) //typeof(LClosure)//typeof(TValue)
}

func luaF_newCclosure(L *lua_State, nelems int, e *Table) *Closure {
	//Closure c = (Closure)luaM_malloc(L, sizeCclosure(nelems));
	c := luaM_new_Closure(L, newClassType(TYPE_CLOSURE))
	AddTotalBytes(L, sizeCclosure(nelems))
	luaC_link(L, obj2gco(c), byte(LUA_TFUNCTION))
	c.c.setIsC(1)
	c.c.setEnv(e)
	c.c.setNupvalues(cast_byte(nelems))
	c.c.upvalue = make([]*TValue, nelems)
	for i := 0; i < nelems; i++ {
		c.c.upvalue[i] = newTValue()
	}
	return c
}

func luaF_newLclosure(L *lua_State, nelems int, e *Table) *Closure {
	//Closure c = (Closure)luaM_malloc(L, sizeLclosure(nelems));
	c := luaM_new_Closure(L, newClassType(TYPE_CLOSURE))
	AddTotalBytes(L, sizeLclosure(nelems))
	luaC_link(L, obj2gco(c), byte(LUA_TFUNCTION))
	c.l.setIsC(0)
	c.l.setEnv(e)
	c.l.setNupvalues(cast_byte(nelems))
	c.l.upvals = make([]*UpVal, nelems)
	for i := 0; i < nelems; i++ {
		c.l.upvals[i] = newUpVal()
	}
	for nelems > 0 { // Java's `while (nelems-- > 0)'
		nelems--
		c.l.upvals[nelems] = nil
	}
	return c
}

// luaF_newclosure creates a closure with `nupvalues' upvalues. The 5.1 port
// only ever creates L closures here; C closures go through luaF_newCclosure.
// Go: added from the required symbol list (not present in LuaFunc.java).
func luaF_newclosure(L *lua_State, nupvalues int, e *Table) *Closure {
	return luaF_newLclosure(L, nupvalues, e)
}

func luaF_newupval(L *lua_State) *UpVal {
	uv := luaM_new_UpVal(L, newClassType(TYPE_UPVAL))
	luaC_link(L, obj2gco(uv), byte(LUA_TUPVAL))
	uv.v = uv.u.value
	setnilvalue(uv.v)
	return uv
}

func luaF_findupval(L *lua_State, level *TValue) *UpVal { //StkId
	g := G(L)
	var pp GCObjectRef = newOpenValRef(L)
	var p *UpVal
	for pp.get() != nil {
		p = ngcotouv(pp.get())
		if !tvalue_ge(p.v, level) {
			break
		}
		lua_assert(p.v != p.u.value)
		if p.v == level {
			// found a corresponding upvalue?
			if isdead(g, obj2gco(p)) { // is it dead?
				changewhite(obj2gco(p)) // ressurect it
			}
			return p
		}
		// Java: new LuaState.NextRef(p); in Go NextRef holds a GCObject's header.
		pp = newNextRef(p.getGch())
	}
	uv := luaM_new_UpVal(L, newClassType(TYPE_UPVAL)) // not found: create a new one
	uv.tt = LUA_TUPVAL
	uv.marked = luaC_white(g)
	uv.v = level       // current value lives in the stack
	uv.next = pp.get() // chain it in the proper position
	pp.set(obj2gco(uv))
	uv.u.l.prev = g.uvhead // double link it in `uvhead' list
	uv.u.l.next = g.uvhead.u.l.next
	uv.u.l.next.u.l.prev = uv
	g.uvhead.u.l.next = uv
	lua_assert(uv.u.l.next.u.l.prev == uv && uv.u.l.prev.u.l.next == uv)
	return uv
}

func unlinkupval(uv *UpVal) {
	lua_assert(uv.u.l.next.u.l.prev == uv && uv.u.l.prev.u.l.next == uv)
	uv.u.l.next.u.l.prev = uv.u.l.prev // remove from `uvhead' list
	uv.u.l.prev.u.l.next = uv.u.l.next
}

func luaF_freeupval(L *lua_State, uv *UpVal) {
	if uv.v != uv.u.value { // is it open?
		unlinkupval(uv) // remove from open list
	}
	luaM_free_UpVal(L, uv, newClassType(TYPE_UPVAL)) // free upvalue
}

func luaF_close(L *lua_State, level *TValue) { //StkId
	var uv *UpVal
	g := G(L)
	for L.openupval != nil {
		uv = ngcotouv(L.openupval)
		if !tvalue_ge(uv.v, level) {
			break
		}
		o := obj2gco(uv)
		lua_assert(!isblack(o) && uv.v != uv.u.value)
		L.openupval = uv.next // remove from `open' list
		if isdead(g, o) {
			luaF_freeupval(L, uv) // free upvalue
		} else {
			unlinkupval(uv)
			setobj(L, uv.u.value, uv.v)
			uv.v = uv.u.value     // now current value lives here
			luaC_linkupval(L, uv) // link upvalue into `gcroot' list
		}
	}
}

// luaF_setclose is the C spelling of the actual close routine.
// Go: added from the required symbol list (not present in LuaFunc.java).
func luaF_setclose(L *lua_State, level *TValue) {
	luaF_close(L, level)
}

// callclose closes every upvalue at or above `level' (C 5.3 name for the step
// luaF_close performs here).
// Go: added from the required symbol list (not present in LuaFunc.java).
func callclose(L *lua_State, level *TValue) {
	luaF_close(L, level)
}

func luaF_newproto(L *lua_State) *Proto {
	f := luaM_new_Proto(L, newClassType(TYPE_PROTO))
	luaC_link(L, obj2gco(f), byte(LUA_TPROTO))
	f.k = nil
	f.sizek = 0
	f.p = nil
	f.sizep = 0
	f.code = nil
	f.sizecode = 0
	f.sizelineinfo = 0
	f.sizeupvalues = 0
	f.nups = 0
	f.upvalues = nil
	f.numparams = 0
	f.is_vararg = 0
	f.maxstacksize = 0
	f.lineinfo = nil
	f.sizelocvars = 0
	f.locvars = nil
	f.linedefined = 0
	f.lastlinedefined = 0
	f.source = nil
	return f
}

func luaF_freeproto(L *lua_State, f *Proto) {
	//UInt32
	//Instruction
	luaM_freearray_long(L, f.code, newClassType(TYPE_LONG))
	luaM_freearray_Proto(L, f.p, newClassType(TYPE_PROTO))
	luaM_freearray_TValue(L, f.k, newClassType(TYPE_TVALUE))
	//Int32
	luaM_freearray_int(L, f.lineinfo, newClassType(TYPE_INT32))
	luaM_freearray_LocVar(L, f.locvars, newClassType(TYPE_LOCVAR))
	luaM_freearray_TString(L, f.upvalues, newClassType(TYPE_TSTRING))
	luaM_free_Proto(L, f, newClassType(TYPE_PROTO))
}

// we have a gc, so nothing to do
func luaF_freeclosure(L *lua_State, c *Closure) {
	var size int
	if c.c.getIsC() != 0 {
		size = sizeCclosure(int(c.c.getNupvalues()))
	} else {
		size = sizeLclosure(int(c.l.getNupvalues()))
	}
	//luaM_freemem(L, c, size);
	SubtractTotalBytes(L, size)
}

// ** Look for n-th local variable at line `line' in function `func'.
// ** Returns null if not found.
func luaF_getlocalname(f *Proto, local_number int, pc int) *CharPtr {
	var i int
	for i = 0; i < f.sizelocvars && f.locvars[i].startpc <= pc; i++ {
		if pc < f.locvars[i].endpc {
			// is variable active?
			local_number--
			if local_number == 0 {
				return getstr(f.locvars[i].varname)
			}
		}
	}
	return nil // not found
}
