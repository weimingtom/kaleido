package kaleido

import "unsafe"

//
// ** $Id: lstate.c,v 2.36.1.2 2008/01/03 15:20:39 roberto Exp $
// ** Global State
// ** See Copyright Notice in lua.h
//

// gt is the table of globals
func gt(L *lua_State) *TValue { return L.l_gt }

// registry
func registry(L *lua_State) *TValue { return G(L).l_registry }

// extra stack space to handle TM calls and some other extras
const EXTRA_STACK = 5

const BASIC_CI_SIZE = 8

const BASIC_STACK_SIZE = 2 * LUA_MINSTACK

type stringtable struct {
	hash []*GCObject
	nuse int64 /* number of elements */
	size int
}

func newStringtable() *stringtable {
	return &stringtable{}
}

// informations about a call
type CallInfo struct {
	values []*CallInfo
	index  int

	base_ *TValue /* base for this function */
	// `func' is a Go keyword, so Java's field is renamed with a trailing
	// underscore.
	func_     *TValue /* function index in the stack */
	top       *TValue /* top for this function */
	savedpc   *InstructionPtr
	nresults  int /* expected number of results from this function */
	tailcalls int /* number of tail calls lost under this entry */
}

func newCallInfo() *CallInfo {
	return &CallInfo{values: nil, index: -1}
}

func (ci *CallInfo) set_index(index int) { ci.index = index }

func (ci *CallInfo) set_array(array interface{}) {
	values, _ := array.([]*CallInfo)
	ci.values = values
	Assert(ci.values != nil)
}

func (ci *CallInfo) get(offset int) *CallInfo { return ci.values[ci.index+offset] }

func callinfo_plus(value *CallInfo, offset int) *CallInfo {
	return value.values[value.index+offset]
}

func callinfo_minus(value *CallInfo, offset int) *CallInfo {
	return value.values[value.index-offset]
}

func callinfo_arrayIndex(ci *CallInfo, values []*CallInfo) int {
	Assert(sameCallInfoSlice(ci.values, values))
	return ci.index
}

func callinfo_diff(ci1 *CallInfo, ci2 *CallInfo) int {
	Assert(sameCallInfoSlice(ci1.values, ci2.values))
	return ci1.index - ci2.index
}

func callinfo_lt(ci1 *CallInfo, ci2 *CallInfo) bool {
	Assert(sameCallInfoSlice(ci1.values, ci2.values))
	return ci1.index < ci2.index
}

func callinfo_le(ci1 *CallInfo, ci2 *CallInfo) bool {
	Assert(sameCallInfoSlice(ci1.values, ci2.values))
	return ci1.index <= ci2.index
}

func callinfo_gt(ci1 *CallInfo, ci2 *CallInfo) bool {
	Assert(sameCallInfoSlice(ci1.values, ci2.values))
	return ci1.index > ci2.index
}

func callinfo_ge(ci1 *CallInfo, ci2 *CallInfo) bool {
	Assert(sameCallInfoSlice(ci1.values, ci2.values))
	return ci1.index >= ci2.index
}

func callinfo_inc(value []*CallInfo) *CallInfo {
	value[0] = value[0].get(1)
	return value[0].get(-1)
}

func callinfo_dec(value []*CallInfo) *CallInfo {
	value[0] = value[0].get(-1)
	return value[0].get(1)
}

func sameCallInfoSlice(a []*CallInfo, b []*CallInfo) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	return &a[0] == &b[0]
}

func curr_func(L *lua_State) *Closure {
	return clvalue(L.ci.func_)
}

func ci_func(ci *CallInfo) *Closure {
	return clvalue(ci.func_)
}

func f_isLua(ci *CallInfo) bool {
	return ci_func(ci).c.getIsC() == 0
}

func isLua(ci *CallInfo) bool {
	return ttisfunction(ci.func_) && f_isLua(ci)
}

// `global state', shared by all threads of this state
type global_State struct {
	strt         *stringtable /* hash table for strings */
	frealloc     lua_Alloc    /* function to reallocate memory */
	ud           interface{}  /* auxiliary data to `frealloc' */
	currentwhite byte         /*lu_byte*/
	gcstate      byte         /*lu_byte*/ /* state of garbage collector */
	sweepstrgc   int          /* position of sweep in `strt' */
	rootgc       *GCObject    /* list of all collectable objects */
	sweepgc      GCObjectRef  /* position of sweep in `rootgc' */
	gray         *GCObject    /* list of gray objects */
	grayagain    *GCObject    /* list of objects to be traversed atomically */
	weak         *GCObject    /* list of weak tables (to be cleared) */
	tmudata      *GCObject    /* last element of list of userdata to be GC */
	buff         *Mbuffer     /* temporary buffer for string concatentation */
	GCthreshold  int64
	totalbytes   int64         /* number of bytes currently allocated */
	estimate     int64         /* an estimate of number of bytes actually in use */
	gcdept       int64         /* how much GC is `behind schedule' */
	gcpause      int           /* size of pause between successive GCs */
	gcstepmul    int           /* GC `granularity' */
	panic        lua_CFunction /* to be called in unprotected errors */
	l_registry   *TValue
	mainthread   *lua_State
	uvhead       *UpVal     /* head of double-linked list of all open upvalues */
	mt           []*Table   /* metatables for basic types */
	tmname       []*TString /* array with tag-method names */
}

func newGlobalState() *global_State {
	g := &global_State{}
	g.strt = newStringtable()
	g.buff = newMbuffer()
	g.l_registry = newTValue()
	g.uvhead = newUpVal()
	g.mt = make([]*Table, NUM_TAGS)
	g.tmname = make([]*TString, int(TM_N))
	return g
}

// `per thread' state
type lua_State struct {
	GCObject
	status        byte /*lu_byte*/
	top           *TValue
	base_         *TValue /* base of current function */
	l_G           *global_State
	ci            *CallInfo       /* call info for current function */
	savedpc       *InstructionPtr /* `savedpc' of current function */
	stack_last    *TValue
	stack         []*TValue
	end_ci        *CallInfo /* points after end of ci array*/
	base_ci       []*CallInfo
	stacksize     int
	size_ci       int  /* size of array `base_ci' */
	nCcalls       int  /* number of nested C calls */
	baseCcalls    int  /* nested C calls when resuming coroutine */
	hookmask      byte /*lu_byte*/
	allowhook     byte /*lu_byte*/
	basehookcount int
	hookcount     int
	hook          lua_Hook
	l_gt          *TValue   /* table of globals */
	env           *TValue   /* temporary place for environments */
	openupval     *GCObject /* list of open upvalues in this stack */
	gclist        *GCObject
	errorJmp      *lua_longjmp /* current error recover point */
	errfunc       int          /* current error handling function (stack index) */
}

func newLuaState() *lua_State {
	L := &lua_State{}
	L.savedpc = newInstructionPtr()
	L.l_gt = newTValue()
	L.env = newTValue()
	return L
}

func G(l *lua_State) *global_State { return l.l_G }

func G_set(l *lua_State, s *global_State) { l.l_G = s }

// Union of all collectable objects (not a union anymore in the C# port)
type GCObject struct {
	GCheader
}

func (g *GCObject) set_index(index int) {}

func (g *GCObject) set_array(array interface{}) {}

func (g *GCObject) getGch() *GCheader { return &g.GCheader }

// The getXxx accessors are Java's downcasts (GCObject -> T). Because GCObject
// is the first field of every collectable structure, the address is the same.
func (g *GCObject) getTs() *TString   { return (*TString)(unsafe.Pointer(g)) }
func (g *GCObject) getU() *Udata      { return (*Udata)(unsafe.Pointer(g)) }
func (g *GCObject) getCl() *Closure   { return (*Closure)(unsafe.Pointer(g)) }
func (g *GCObject) getH() *Table      { return (*Table)(unsafe.Pointer(g)) }
func (g *GCObject) getP() *Proto      { return (*Proto)(unsafe.Pointer(g)) }
func (g *GCObject) getUv() *UpVal     { return (*UpVal)(unsafe.Pointer(g)) }
func (g *GCObject) getTh() *lua_State { return (*lua_State)(unsafe.Pointer(g)) }

// GCObjectPtr exposes the embedded header as a *GCObject, which is what the
// Java code gets through an implicit upcast.
func (x *TString) GCObjectPtr() *GCObject   { return &x.GCObject }
func (x *Udata) GCObjectPtr() *GCObject     { return &x.GCObject }
func (x *Closure) GCObjectPtr() *GCObject   { return &x.GCObject }
func (x *Table) GCObjectPtr() *GCObject     { return &x.GCObject }
func (x *Proto) GCObjectPtr() *GCObject     { return &x.GCObject }
func (x *UpVal) GCObjectPtr() *GCObject     { return &x.GCObject }
func (x *lua_State) GCObjectPtr() *GCObject { return &x.GCObject }

// this interface is used for implementing GCObject references, it's used to
// emulate the behaviour of a C-style GCObject
type GCObjectRef interface {
	set(value *GCObject)
	get() *GCObject
}

type ArrayRef struct {
	// ArrayRef is used to reference GCObject objects in an array, the next two
	// members point to that array and the index of the GCObject element we are
	// referencing.
	array_elements []*GCObject
	array_index    int

	// ArrayRef is itself stored in an array and derived from ArrayElement, the
	// next two members refer to itself i.e. the array and index of it's own
	// instance.
	vals  []*ArrayRef
	index int
}

func newArrayRef() *ArrayRef {
	return &ArrayRef{}
}

func newArrayRefAt(array_elements []*GCObject, array_index int) *ArrayRef {
	return &ArrayRef{array_elements: array_elements, array_index: array_index}
}

func (a *ArrayRef) set(value *GCObject) { a.array_elements[a.array_index] = value }

func (a *ArrayRef) get() *GCObject { return a.array_elements[a.array_index] }

func (a *ArrayRef) set_index(index int) { a.index = index }

func (a *ArrayRef) set_array(vals interface{}) {
	// don't actually need this
	v, _ := vals.([]*ArrayRef)
	a.vals = v
	Assert(a.vals != nil)
}

type OpenValRef struct {
	L *lua_State
}

func newOpenValRef(L *lua_State) *OpenValRef { return &OpenValRef{L: L} }

func (o *OpenValRef) set(value *GCObject) { o.L.openupval = value }

func (o *OpenValRef) get() *GCObject { return o.L.openupval }

type RootGCRef struct {
	g *global_State
}

func newRootGCRef(g *global_State) *RootGCRef { return &RootGCRef{g: g} }

func (r *RootGCRef) set(value *GCObject) { r.g.rootgc = value }

func (r *RootGCRef) get() *GCObject { return r.g.rootgc }

type NextRef struct {
	header *GCheader
}

func newNextRef(header *GCheader) *NextRef { return &NextRef{header: header} }

func (n *NextRef) set(value *GCObject) { n.header.next = value }

func (n *NextRef) get() *GCObject { return n.header.next }

// macros to convert a GCObject into a specific value
func rawgco2ts(o *GCObject) *TString {
	Assert(o.getGch().tt == LUA_TSTRING)
	return o.getTs()
}

func gco2ts(o *GCObject) *TString_tsv {
	return rawgco2ts(o).getTsv()
}

func rawgco2u(o *GCObject) *Udata {
	Assert(o.getGch().tt == LUA_TUSERDATA)
	return o.getU()
}

func gco2u(o *GCObject) *Udata_uv {
	return rawgco2u(o).uv
}

func gco2cl(o *GCObject) *Closure {
	Assert(o.getGch().tt == LUA_TFUNCTION)
	return o.getCl()
}

func gco2h(o *GCObject) *Table {
	Assert(o.getGch().tt == LUA_TTABLE)
	return o.getH()
}

func gco2p(o *GCObject) *Proto {
	Assert(o.getGch().tt == LUA_TPROTO)
	return o.getP()
}

func gco2uv(o *GCObject) *UpVal {
	Assert(o.getGch().tt == LUA_TUPVAL)
	return o.getUv()
}

func ngcotouv(o *GCObject) *UpVal {
	Assert(o == nil || o.getGch().tt == LUA_TUPVAL)
	return o.getUv()
}

func gco2th(o *GCObject) *lua_State {
	Assert(o.getGch().tt == LUA_TTHREAD)
	return o.getTh()
}

// macro to convert any Lua object into a GCObject
func obj2gco(v interface{}) *GCObject {
	switch x := v.(type) {
	case *GCObject:
		return x
	case *TString:
		return x.GCObjectPtr()
	case *Udata:
		return x.GCObjectPtr()
	case *Closure:
		return x.GCObjectPtr()
	case *Table:
		return x.GCObjectPtr()
	case *Proto:
		return x.GCObjectPtr()
	case *UpVal:
		return x.GCObjectPtr()
	case *lua_State:
		return x.GCObjectPtr()
	case *LG:
		return &x.GCObject
	}
	Assert(false, "obj2gco: not a collectable object")
	return nil
}

func state_size(x interface{}, t *ClassType) int {
	return t.GetMarshalSizeOf() + LUAI_EXTRASPACE
}

func tostate(l interface{}) *lua_State {
	Assert(LUAI_EXTRASPACE == 0, "LUAI_EXTRASPACE not supported")
	switch x := l.(type) {
	case *lua_State:
		return x
	case *LG:
		return &x.lua_State
	}
	Assert(false, "tostate: not a lua_State")
	return nil
}

// Main thread combines a thread state and the global state
type LG struct {
	lua_State
	g *global_State
}

func newLG() *LG {
	// Java's `new LG()` also runs lua_State's field initialisers (savedpc,
	// l_gt, env), so start from a fully constructed lua_State.
	lg := &LG{lua_State: *newLuaState()}
	lg.g = newGlobalState()
	return lg
}

func (lg *LG) getL() *lua_State { return &lg.lua_State }

func stack_init(L1 *lua_State, L *lua_State) {
	// initialize CallInfo array
	L1.base_ci = luaM_newvector_CallInfo(L, BASIC_CI_SIZE, newClassType(TYPE_CALLINFO))
	L1.ci = L1.base_ci[0]
	L1.size_ci = BASIC_CI_SIZE
	L1.end_ci = L1.base_ci[L1.size_ci-1]
	// initialize stack array
	L1.stack = luaM_newvector_TValue(L, BASIC_STACK_SIZE+EXTRA_STACK, newClassType(TYPE_TVALUE))
	L1.stacksize = BASIC_STACK_SIZE + EXTRA_STACK
	L1.top = L1.stack[0]
	L1.stack_last = L1.stack[L1.stacksize-EXTRA_STACK-1]
	// initialize first ci
	L1.ci.func_ = L1.top
	top := make([]*TValue, 1)
	top[0] = L1.top
	ret := tvalue_inc(top) //ref - StkId
	L1.top = top[0]
	setnilvalue(ret) // `function' entry for this `ci'
	L1.base_ = L1.top
	L1.ci.base_ = L1.top
	L1.ci.top = tvalue_plus(L1.top, LUA_MINSTACK)
}

func freestack(L *lua_State, L1 *lua_State) {
	luaM_freearray_CallInfo(L, L1.base_ci, newClassType(TYPE_CALLINFO))
	luaM_freearray_TValue(L, L1.stack, newClassType(TYPE_TVALUE))
}

// ** open parts that may cause memory-allocation errors
func f_luaopen(L *lua_State, ud interface{}) {
	g := G(L)
	stack_init(L, L)                             // init stack
	sethvalue(L, gt(L), luaH_new(L, 0, 2))       // table of globals
	sethvalue(L, registry(L), luaH_new(L, 0, 2)) // registry
	luaS_resize(L, MINSTRTABSIZE)                // initial size of string table
	luaT_init(L)
	luaX_init(L)
	luaS_fix(luaS_newliteral(L, charptr(MEMERRMSG)))
	g.GCthreshold = 4 * g.totalbytes
}

func preinit_state(L *lua_State, g *global_State) {
	G_set(L, g)
	L.stack = nil
	L.stacksize = 0
	L.errorJmp = nil
	L.hook = nil
	L.hookmask = 0
	L.basehookcount = 0
	L.allowhook = 1
	resethookcount(L)
	L.openupval = nil
	L.size_ci = 0
	L.nCcalls = 0
	L.baseCcalls = 0
	L.status = 0
	L.base_ci = nil
	L.ci = nil
	L.savedpc = newInstructionPtr()
	L.errfunc = 0
	setnilvalue(gt(L))
}

func close_state(L *lua_State) {
	g := G(L)
	luaF_close(L, L.stack[0]) // close all upvalues for this thread
	luaC_freeall(L)           // collect all objects
	lua_assert(g.rootgc == obj2gco(L))
	lua_assert(g.strt.nuse == 0)
	luaM_freearray_GCObject(L, G(L).strt.hash, newClassType(TYPE_GCOBJECT))
	luaZ_freebuffer(L, g.buff)
	freestack(L, L)
	lua_assert(g.totalbytes == int64(GetUnmanagedSize(newClassType(TYPE_LG)))) //typeof(LG)
}

func luaE_newthread(L *lua_State) *lua_State {
	L1 := luaM_new_lua_State(L, newClassType(TYPE_LUA_STATE))
	luaC_link(L, obj2gco(L1), byte(LUA_TTHREAD))
	preinit_state(L1, G(L))
	stack_init(L1, L)          // init stack
	setobj2n(L, gt(L1), gt(L)) // share table of globals
	L1.hookmask = L.hookmask
	L1.basehookcount = L.basehookcount
	L1.hook = L.hook
	resethookcount(L1)
	lua_assert(iswhite(obj2gco(L1)))
	return L1
}

func luaE_freethread(L *lua_State, L1 *lua_State) {
	luaF_close(L1, L1.stack[0]) // close all upvalues for this thread
	lua_assert(L1.openupval == nil)
	luai_userstatefree(L1)
	freestack(L, L1)
}

func lua_newstate(f lua_Alloc, ud interface{}) *lua_State {
	var L *lua_State
	var g *global_State
	l := f(newClassType(TYPE_LG)) //typeof(LG)
	if l == nil {
		return nil
	}
	L = tostate(l)
	g = tostate(l).l_G
	if lg, ok := l.(*LG); ok {
		g = lg.g
	}
	L.next = nil
	L.tt = LUA_TTHREAD
	g.currentwhite = cast_byte(bit2mask(WHITE0BIT, FIXEDBIT))
	L.marked = luaC_white(g)
	marked_ref := make([]byte, 1)
	marked_ref[0] = L.marked
	set2bits(marked_ref, FIXEDBIT, SFIXEDBIT) //ref
	L.marked = marked_ref[0]
	preinit_state(L, g)
	g.frealloc = f
	g.ud = ud
	g.mainthread = L
	g.uvhead.u.l.prev = g.uvhead
	g.uvhead.u.l.next = g.uvhead
	g.GCthreshold = 0 // mark it as unfinished state
	g.strt.size = 0
	g.strt.nuse = 0
	g.strt.hash = nil
	setnilvalue(registry(L))
	luaZ_initbuffer(L, g.buff)
	g.panic = nil
	g.gcstate = GCSpause
	g.rootgc = obj2gco(L)
	g.sweepstrgc = 0
	g.sweepgc = newRootGCRef(g)
	g.gray = nil
	g.grayagain = nil
	g.weak = nil
	g.tmudata = nil
	g.totalbytes = int64(GetUnmanagedSize(newClassType(TYPE_LG))) //typeof(LG)
	g.gcpause = LUAI_GCPAUSE
	g.gcstepmul = LUAI_GCMUL
	g.gcdept = 0
	for i := 0; i < NUM_TAGS; i++ {
		g.mt[i] = nil
	}
	if luaD_rawrunprotected(L, f_luaopen, nil) != 0 {
		// memory allocation error: free partial state
		close_state(L)
		L = nil
	} else {
		luai_userstateopen(L)
	}
	return L
}

func callallgcTM(L *lua_State, ud interface{}) {
	luaC_callGCTM(L) // call GC metamethods for all udata
}

func lua_close(L *lua_State) {
	L = G(L).mainthread // only the main thread can be closed
	lua_lock(L)
	luaF_close(L, L.stack[0]) // close all upvalues for this thread
	luaC_separateudata(L, 1)  // separate udata that have GC metamethods
	L.errfunc = 0             // no error function during GC metamethods
	for {
		// repeat until no more errors
		L.ci = L.base_ci[0]
		L.base_ = L.ci.base_
		L.top = L.ci.base_
		L.nCcalls = 0
		L.baseCcalls = 0
		if luaD_rawrunprotected(L, callallgcTM, nil) == 0 {
			break
		}
	}
	lua_assert(G(L).tmudata == nil)
	luai_userstateclose(L)
	close_state(L)
}
