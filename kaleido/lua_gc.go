package kaleido

//
// ** $Id: lgc.c,v 2.38.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Garbage Collector
// ** See Copyright Notice in lua.h
//

//using lu_int32 = System.UInt32;
//using l_mem = System.Int32;
//using lu_mem = System.UInt32;
//using TValue = Lua.TValue;
//using StkId = TValue;
//using lu_byte = System.Byte;
//using Instruction = System.UInt32;

// ** Possible states of the Garbage Collector
const GCSpause = 0
const GCSpropagate = 1
const GCSsweepstring = 2
const GCSsweep = 3
const GCSfinalize = 4

// ** some userful bit tricks
func resetbits(x []byte, m int) int { //lu_byte - ref
	x[0] &= ^byte(m) //lu_byte
	return int(x[0])
}

func setbits(x []byte, m int) int { //lu_byte - ref
	x[0] |= byte(m) //lu_byte
	return int(x[0])
}

func testbits(x byte, m int) bool { //lu_byte
	return (x & byte(m)) != 0 //lu_byte
}

func bitmask(b int) int {
	return 1 << uint(b)
}

func bit2mask(b1 int, b2 int) int {
	return bitmask(b1) | bitmask(b2)
}

func l_setbit(x []byte, b int) int { //lu_byte - ref
	return setbits(x, bitmask(b)) //ref
}

func resetbit(x []byte, b int) int { //lu_byte - ref
	return resetbits(x, bitmask(b)) //ref
}

func testbit(x byte, b int) bool { //lu_byte
	return testbits(x, bitmask(b))
}

func set2bits(x []byte, b1 int, b2 int) int { //lu_byte - ref
	return setbits(x, bit2mask(b1, b2)) //ref
}

func reset2bits(x []byte, b1 int, b2 int) int { //lu_byte - ref
	return resetbits(x, bit2mask(b1, b2)) //ref
}

func test2bits(x byte, b1 int, b2 int) bool { //lu_byte
	return testbits(x, bit2mask(b1, b2))
}

// ** Layout for bit use in `marked' field:
// ** bit 0 - object is white (type 0)
// ** bit 1 - object is white (type 1)
// ** bit 2 - object is black
// ** bit 3 - for userdata: has been finalized
// ** bit 3 - for tables: has weak keys
// ** bit 4 - for tables: has weak values
// ** bit 5 - object is fixed (should not be collected)
// ** bit 6 - object is "super" fixed (only the main thread)
const WHITE0BIT = 0
const WHITE1BIT = 1
const BLACKBIT = 2
const FINALIZEDBIT = 3
const KEYWEAKBIT = 3
const VALUEWEAKBIT = 4
const FIXEDBIT = 5
const SFIXEDBIT = 6

// WHITEBITS is Java's `public final static int WHITEBITS', computed from the
// bit masks; Go needs a variable because bit2mask is a function.
var WHITEBITS = bit2mask(WHITE0BIT, WHITE1BIT)

func iswhite(x *GCObject) bool {
	return test2bits(x.getGch().marked, WHITE0BIT, WHITE1BIT)
}

func isblack(x *GCObject) bool {
	return testbit(x.getGch().marked, BLACKBIT)
}

func isgray(x *GCObject) bool {
	return !isblack(x) && !iswhite(x)
}

func otherwhite(g *global_State) int {
	return int(g.currentwhite) ^ WHITEBITS
}

func isdead(g *global_State, v *GCObject) bool {
	return (v.getGch().marked & byte(otherwhite(g)) & byte(WHITEBITS)) != 0
}

func changewhite(x *GCObject) {
	x.getGch().marked ^= byte(WHITEBITS)
}

func gray2black(x *GCObject) {
	marked_ref := make([]byte, 1)
	gcheader := x.getGch()
	marked_ref[0] = gcheader.marked
	l_setbit(marked_ref, BLACKBIT) //ref
	gcheader.marked = marked_ref[0]
}

func valiswhite(x *TValue) bool {
	return iscollectable(x) && iswhite(gcvalue(x))
}

func luaC_white(g *global_State) byte {
	return g.currentwhite & byte(WHITEBITS)
}

func luaC_checkGC(L *lua_State) {
	//condhardstacktests(luaD_reallocstack(L, L.stacksize - EXTRA_STACK - 1));
	//luaD_reallocstack(L, L.stacksize - EXTRA_STACK - 1);
	if G(L).totalbytes >= G(L).GCthreshold {
		luaC_step(L)
	}
}

func luaC_barrier(L *lua_State, p interface{}, v *TValue) {
	if valiswhite(v) && isblack(obj2gco(p)) {
		luaC_barrierf(L, obj2gco(p), gcvalue(v))
	}
}

func luaC_barriert(L *lua_State, t *Table, v *TValue) {
	if valiswhite(v) && isblack(obj2gco(t)) {
		luaC_barrierback(L, t)
	}
}

func luaC_objbarrier(L *lua_State, p interface{}, o interface{}) {
	if iswhite(obj2gco(o)) && isblack(obj2gco(p)) {
		luaC_barrierf(L, obj2gco(p), obj2gco(o))
	}
}

func luaC_objbarriert(L *lua_State, t *Table, o interface{}) {
	if iswhite(obj2gco(o)) && isblack(obj2gco(t)) {
		luaC_barrierback(L, t)
	}
}

const GCSTEPSIZE = 1024 //uint
const GCSWEEPMAX = 40
const GCSWEEPCOST = 10
const GCFINALIZECOST = 100

var maskmarks = byte(^(bitmask(BLACKBIT) | WHITEBITS))

func makewhite(g *global_State, x *GCObject) {
	x.getGch().marked = byte(x.getGch().marked&maskmarks | luaC_white(g))
}

func white2gray(x *GCObject) {
	marked_ref := make([]byte, 1)
	gcheader := x.getGch()
	marked_ref[0] = gcheader.marked
	reset2bits(marked_ref, WHITE0BIT, WHITE1BIT) //ref
	gcheader.marked = marked_ref[0]
}

func black2gray(x *GCObject) {
	marked_ref := make([]byte, 1)
	gcheader := x.getGch()
	marked_ref[0] = gcheader.marked
	resetbit(marked_ref, BLACKBIT) //ref
	gcheader.marked = marked_ref[0]
}

func stringmark(s *TString) {
	marked_ref := make([]byte, 1)
	gcheader := s.getGch()
	marked_ref[0] = gcheader.marked
	reset2bits(marked_ref, WHITE0BIT, WHITE1BIT) //ref
	gcheader.marked = marked_ref[0]
}

func isfinalized(u *Udata_uv) bool {
	return testbit(u.marked, FINALIZEDBIT)
}

func markfinalized(u *Udata_uv) {
	marked := u.marked // can't pass properties in as ref - lu_byte
	marked_ref := make([]byte, 1)
	marked_ref[0] = marked
	l_setbit(marked_ref, FINALIZEDBIT) //ref
	marked = marked_ref[0]
	u.marked = marked
}

var KEYWEAK = bitmask(KEYWEAKBIT)
var VALUEWEAK = bitmask(VALUEWEAKBIT)

func markvalue(g *global_State, o *TValue) {
	checkconsistency(o)
	if iscollectable(o) && iswhite(gcvalue(o)) {
		reallymarkobject(g, gcvalue(o))
	}
}

func markobject(g *global_State, t interface{}) {
	if iswhite(obj2gco(t)) {
		reallymarkobject(g, obj2gco(t))
	}
}

func setthreshold(g *global_State) {
	g.GCthreshold = (g.estimate / 100) * int64(g.gcpause) //(uint)
}

func removeentry(n *Node) {
	lua_assert(ttisnil(gval(n)))
	if iscollectable(&gkey(n).TValue) {
		setttype(&gkey(n).TValue, LUA_TDEADKEY) // dead key; remove it
	}
}

func reallymarkobject(g *global_State, o *GCObject) {
	lua_assert(iswhite(o) && !isdead(g, o))
	white2gray(o)
	switch o.getGch().tt {
	case LUA_TSTRING:
		return
	case LUA_TUSERDATA:
		mt := gco2u(o).metatable
		gray2black(o) // udata are never gray
		if mt != nil {
			markobject(g, mt)
		}
		markobject(g, gco2u(o).env)
		return
	case LUA_TUPVAL:
		uv := gco2uv(o)
		markvalue(g, uv.v)
		if uv.v == uv.u.value { // closed?
			gray2black(o) // open upvalues are never black
		}
		return
	case LUA_TFUNCTION:
		gco2cl(o).c.setGclist(g.gray)
		g.gray = o
	case LUA_TTABLE:
		gco2h(o).gclist = g.gray
		g.gray = o
	case LUA_TTHREAD:
		gco2th(o).gclist = g.gray
		g.gray = o
	case LUA_TPROTO:
		gco2p(o).gclist = g.gray
		g.gray = o
	default:
		lua_assert(0)
	}
}

func marktmu(g *global_State) {
	u := g.tmudata
	if u != nil {
		for {
			u = u.getGch().next
			makewhite(g, u) // may be marked, if left from previous GC
			reallymarkobject(g, u)
			if u == g.tmudata {
				break
			}
		}
	}
}

// gcUdata is the collector's unchecked `gco2u' downcast.
//
// The C original casts the GCObject union member, i.e. it reinterprets the
// object address, and Java's gco2u type test goes through LuaLimits.check_exp,
// which is compiled out. `luaC_separateudata' walks the whole `rootgc' list,
// which holds every collectable, so the downcast must not assert the object
// type here; only the common `marked' header of a non-udata object is touched.
func gcUdata(o *GCObject) *Udata_uv {
	return &o.getU().Udata_uv
}

// move `dead' udata that need finalization to list `tmudata'
func luaC_separateudata(L *lua_State, all int) int { //uint
	g := G(L)
	deadmem := 0 //uint
	var p GCObjectRef = newNextRef(g.mainthread.getGch())
	var curr *GCObject
	for {
		curr = p.get()
		if curr == nil {
			break
		}
		// A non-udata object can never have a finalizer, so it is skipped the
		// same way the C code ends up skipping it (there only the common
		// `marked' header of a non-udata object is inspected).
		if !(iswhite(curr) || all != 0) || isfinalized(gcUdata(curr)) {
			p = newNextRef(curr.getGch()) // don't bother with them
		} else if curr.getGch().tt != LUA_TUSERDATA ||
			fasttm(L, gco2u(curr).metatable, TM_GC) == nil {
			markfinalized(gcUdata(curr)) // don't need finalization
			p = newNextRef(curr.getGch())
		} else {
			// must call its gc method
			deadmem += sizeudata(rawgco2u(curr)) //(uint)
			markfinalized(gcUdata(curr))
			p.set(curr.getGch().next)
			// link `curr' at the end of `tmudata' list
			if g.tmudata == nil { // list is empty?
				g.tmudata = curr
				curr.getGch().next = curr // creates a circular list
			} else {
				curr.getGch().next = g.tmudata.getGch().next
				g.tmudata.getGch().next = curr
				g.tmudata = curr
			}
		}
	}
	return deadmem
}

func traversetable(g *global_State, h *Table) int {
	var i int
	weakkey := 0
	weakvalue := 0
	//const
	var mode *TValue
	if h.metatable != nil {
		markobject(g, h.metatable)
	}
	mode = gfasttm(g, h.metatable, TM_MODE)
	if mode != nil && ttisstring(mode) {
		// is there a weak mode?
		weakkey = 0
		if charptr_isNotEqual(strchr(svalue(mode), 'k'), nil) {
			weakkey = 1
		}
		weakvalue = 0
		if charptr_isNotEqual(strchr(svalue(mode), 'v'), nil) {
			weakvalue = 1
		}
		if weakkey != 0 || weakvalue != 0 {
			// is really weak?
			h.marked &= byte(^(KEYWEAK | VALUEWEAK)) // clear bits
			h.marked |= cast_byte((weakkey << KEYWEAKBIT) | (weakvalue << VALUEWEAKBIT))
			h.gclist = g.weak   // must be cleared after GC,...
			g.weak = obj2gco(h) //... so put in the appropriate list
		}
	}
	if weakkey != 0 && weakvalue != 0 {
		return 1
	}
	if weakvalue == 0 {
		i = h.sizearray
		for i != 0 { // Java's `while ((i--) != 0)'
			i--
			markvalue(g, h.array[i])
		}
	}
	i = sizenode(h)
	for i != 0 {
		i--
		n := gnode(h, i)
		lua_assert(ttype(&gkey(n).TValue) != LUA_TDEADKEY || ttisnil(gval(n)))
		if ttisnil(gval(n)) {
			removeentry(n) // remove empty entries
		} else {
			lua_assert(ttisnil(&gkey(n).TValue))
			if weakkey == 0 {
				markvalue(g, &gkey(n).TValue)
			}
			if weakvalue == 0 {
				markvalue(g, gval(n))
			}
		}
	}
	if weakkey != 0 || weakvalue != 0 {
		return 1
	}
	return 0
}

// ** All marks are conditional because a GC may happen while the
// ** prototype is still being created
func traverseproto(g *global_State, f *Proto) {
	var i int
	if f.source != nil {
		stringmark(f.source)
	}
	for i = 0; i < f.sizek; i++ { // mark literals
		markvalue(g, f.k[i])
	}
	for i = 0; i < f.sizeupvalues; i++ {
		// mark upvalue names
		if f.upvalues[i] != nil {
			stringmark(f.upvalues[i])
		}
	}
	for i = 0; i < f.sizep; i++ {
		// mark nested protos
		if f.p[i] != nil {
			markobject(g, f.p[i])
		}
	}
	for i = 0; i < f.sizelocvars; i++ {
		// mark local-variable names
		if f.locvars[i].varname != nil {
			stringmark(f.locvars[i].varname)
		}
	}
}

func traverseclosure(g *global_State, cl *Closure) {
	markobject(g, cl.c.getEnv())
	if cl.c.getIsC() != 0 {
		var i int
		for i = 0; i < int(cl.c.getNupvalues()); i++ { // mark its upvalues
			markvalue(g, cl.c.upvalue[i])
		}
	} else {
		var i int
		lua_assert(cl.l.getNupvalues() == cl.l.p.nups)
		markobject(g, cl.l.p)
		for i = 0; i < int(cl.l.getNupvalues()); i++ { // mark its upvalues
			markobject(g, cl.l.upvals[i])
		}
	}
}

func checkstacksizes(L *lua_State, max *TValue) { //StkId
	ci_used := cast_int(callinfo_diff(L.ci, L.base_ci[0])) // number of `ci' in use
	s_used := cast_int(tvalue_arrayIndex(max, L.stack))    // part of stack in use
	if L.size_ci > LUAI_MAXCALLS {                         // handling overflow?
		return // do not touch the stacks
	}
	if 4*ci_used < L.size_ci && 2*BASIC_CI_SIZE < L.size_ci {
		luaD_reallocCI(L, L.size_ci/2) // still big enough...
	}
	//condhardstacktests(luaD_reallocCI(L, ci_used + 1));
	if 4*s_used < L.stacksize && 2*(BASIC_STACK_SIZE+EXTRA_STACK) < L.stacksize {
		luaD_reallocstack(L, L.stacksize/2) // still big enough...
	}
	//condhardstacktests(luaD_reallocstack(L, s_used));
}

func traversestack(g *global_State, l *lua_State) {
	o := make([]*TValue, 1) //StkId
	o[0] = newTValue()
	var lim *TValue //StkId
	ci := make([]*CallInfo, 1)
	ci[0] = newCallInfo()
	markvalue(g, gt(l))
	lim = l.top
	for ci[0] = l.base_ci[0]; callinfo_le(ci[0], l.ci); callinfo_inc(ci) { //ref
		lua_assert(tvalue_le(ci[0].top, l.stack_last))
		if tvalue_lt(lim, ci[0].top) {
			lim = ci[0].top
		}
	}
	for o[0] = l.stack[0]; tvalue_lt(o[0], l.top); tvalue_inc(o) { //ref - StkId
		markvalue(g, o[0])
	}
	for ; tvalue_le(o[0], lim); tvalue_inc(o) { //ref - StkId
		setnilvalue(o[0])
	}
	checkstacksizes(l, lim)
}

// ** traverse one gray object, turning it to black.
// ** Returns `quantity' traversed.
func propagatemark(g *global_State) int { //l_mem - Int32
	o := g.gray
	lua_assert(isgray(o))
	gray2black(o)
	switch o.getGch().tt {
	case LUA_TTABLE:
		h := gco2h(o)
		g.gray = h.gclist
		if traversetable(g, h) != 0 { // table is weak?
			black2gray(o) // keep it gray
		}
		return GetUnmanagedSize(newClassType(TYPE_TABLE)) + GetUnmanagedSize(newClassType(TYPE_TVALUE))*h.sizearray + GetUnmanagedSize(newClassType(TYPE_NODE))*sizenode(h) //typeof(Node) - typeof(TValue) - typeof(Table)
	case LUA_TFUNCTION:
		cl := gco2cl(o)
		g.gray = cl.c.getGclist()
		traverseclosure(g, cl)
		if cl.c.getIsC() != 0 {
			return sizeCclosure(int(cl.c.getNupvalues()))
		}
		return sizeLclosure(int(cl.l.getNupvalues()))
	case LUA_TTHREAD:
		th := gco2th(o)
		g.gray = th.gclist
		th.gclist = g.grayagain
		g.grayagain = o
		black2gray(o)
		traversestack(g, th)
		//typeof(lua_State)
		//typeof(TValue)
		//typeof(CallInfo)
		return GetUnmanagedSize(newClassType(TYPE_LUA_STATE)) + GetUnmanagedSize(newClassType(TYPE_TVALUE))*th.stacksize + GetUnmanagedSize(newClassType(TYPE_CALLINFO))*th.size_ci
	case LUA_TPROTO:
		p := gco2p(o)
		g.gray = p.gclist
		traverseproto(g, p)
		//typeof(Proto)
		//typeof(long/*UInt32*//*Instruction*/)
		//typeof(Proto)
		//typeof(TValue)
		//typeof(int)
		//typeof(LocVar)
		//typeof(TString)
		return GetUnmanagedSize(newClassType(TYPE_PROTO)) + GetUnmanagedSize(newClassType(TYPE_LONG))*p.sizecode + GetUnmanagedSize(newClassType(TYPE_PROTO))*p.sizep + GetUnmanagedSize(newClassType(TYPE_TVALUE))*p.sizek + GetUnmanagedSize(newClassType(TYPE_INT))*p.sizelineinfo + GetUnmanagedSize(newClassType(TYPE_LOCVAR))*p.sizelocvars + GetUnmanagedSize(newClassType(TYPE_TSTRING))*p.sizeupvalues
	default:
		lua_assert(0)
		return 0
	}
}

func propagateall(g *global_State) int { //uint
	m := 0 //uint
	for g.gray != nil {
		m += propagatemark(g) //(uint)
	}
	return m
}

// ** The next function tells whether a key or value can be cleared from
// ** a weak table. Non-collectable objects are never removed from weak
// ** tables. Strings behave as `values', so are never removed too. for
// ** other objects: if really collected, cannot keep them; for userdata
// ** being finalized, keep them in keys, but not in values
func iscleared(o *TValue, iskey bool) bool {
	if !iscollectable(o) {
		return false
	}
	if ttisstring(o) {
		stringmark(rawtsvalue(o)) // strings are `values', so are never weak
		return false
	}
	return iswhite(gcvalue(o)) || (ttisuserdata(o) && (!iskey && isfinalized(uvalue(o))))
}

// ** clear collected entries from weaktables
func cleartable(l *GCObject) {
	for l != nil {
		h := gco2h(l)
		i := h.sizearray
		lua_assert(testbit(h.marked, VALUEWEAKBIT) || testbit(h.marked, KEYWEAKBIT))
		if testbit(h.marked, VALUEWEAKBIT) {
			for i != 0 { // Java's `while (i--!= 0)'
				i--
				o := h.array[i]
				if iscleared(o, false) { // value was collected?
					setnilvalue(o) // remove value
				}
			}
		}
		i = sizenode(h)
		for i != 0 {
			i--
			n := gnode(h, i)
			if !ttisnil(gval(n)) && (iscleared(key2tval(n), true) || iscleared(gval(n), false)) { // non-empty entry?
				setnilvalue(gval(n)) // remove value...
				removeentry(n)       // remove entry from Table
			}
		}
		l = h.gclist
	}
}

func freeobj(L *lua_State, o *GCObject) {
	switch o.getGch().tt {
	case LUA_TPROTO:
		luaF_freeproto(L, gco2p(o))
	case LUA_TFUNCTION:
		luaF_freeclosure(L, gco2cl(o))
	case LUA_TUPVAL:
		luaF_freeupval(L, gco2uv(o))
	case LUA_TTABLE:
		luaH_free(L, gco2h(o))
	case LUA_TTHREAD:
		lua_assert(gco2th(o) != L && gco2th(o) != G(L).mainthread)
		luaE_freethread(L, gco2th(o))
	case LUA_TSTRING:
		G(L).strt.nuse--
		SubtractTotalBytes(L, sizestring(rawgco2ts(o)))
		luaM_freemem_TString(L, rawgco2ts(o), newClassType(TYPE_TSTRING))
	case LUA_TUSERDATA:
		SubtractTotalBytes(L, sizeudata(rawgco2u(o)))
		luaM_freemem_Udata(L, rawgco2u(o), newClassType(TYPE_UDATA))
	default:
		lua_assert(0)
	}
}

func sweepwholelist(L *lua_State, p GCObjectRef) {
	sweeplist(L, p, MAX_LUMEM)
}

func sweeplist(L *lua_State, p GCObjectRef, count int64) GCObjectRef { //lu_mem - UInt32
	var curr *GCObject
	g := G(L)
	deadmask := otherwhite(g)
	for {
		curr = p.get()
		if curr == nil || !(count > 0) { // Java's `count-- > 0'
			break
		}
		count--
		if curr.getGch().tt == LUA_TTHREAD { // sweep open upvalues of each thread
			sweepwholelist(L, newOpenValRef(gco2th(curr)))
		}
		if (int(curr.getGch().marked^byte(WHITEBITS)) & deadmask) != 0 {
			// not dead?
			lua_assert(isdead(g, curr) || testbit(curr.getGch().marked, FIXEDBIT))
			makewhite(g, curr) // make it white (for next cycle)
			p = newNextRef(curr.getGch())
		} else {
			// must erase `curr'
			lua_assert(isdead(g, curr) || deadmask == bitmask(SFIXEDBIT))
			p.set(curr.getGch().next)
			if curr == g.rootgc { // is the first element of the list?
				g.rootgc = curr.getGch().next // adjust first
			}
			freeobj(L, curr)
		}
	}
	return p
}

func checkSizes(L *lua_State) {
	g := G(L)
	// check size of string hash
	if g.strt.nuse < int64(g.strt.size/4) && g.strt.size > MINSTRTABSIZE*2 { //lu_int32 - UInt32
		luaS_resize(L, g.strt.size/2) // table is too big
	}
	// check size of buffer
	if luaZ_sizebuffer(g.buff) > LUA_MINBUFFER*2 {
		// buffer too big?
		newsize := luaZ_sizebuffer(g.buff) / 2 //uint
		luaZ_resizebuffer(L, g.buff, newsize)  //(int)
	}
}

func GCTM(L *lua_State) {
	g := G(L)
	o := g.tmudata.getGch().next // get first element
	udata := rawgco2u(o)
	var tm *TValue
	// remove udata from `tmudata'
	if o == g.tmudata { // last element?
		g.tmudata = nil
	} else {
		g.tmudata.getGch().next = udata.uv.next
	}
	udata.uv.next = g.mainthread.next // return it to `root' list
	g.mainthread.next = o
	makewhite(g, o)
	tm = fasttm(L, udata.uv.metatable, TM_GC)
	if tm != nil {
		oldah := L.allowhook             //lu_byte
		oldt := g.GCthreshold            //lu_mem - UInt32 - lu_mem - UInt32
		L.allowhook = 0                  // stop debug hooks during GC tag method
		g.GCthreshold = 2 * g.totalbytes // avoid GC steps
		setobj2s(L, L.top, tm)
		setuvalue(L, tvalue_plus(L.top, 1), udata.GCObjectPtr())
		L.top = tvalue_plus(L.top, 2)
		luaD_call(L, tvalue_minus(L.top, 2), 0)
		L.allowhook = oldah  // restore hooks
		g.GCthreshold = oldt // restore threshold  - (uint)
	}
}

// ** Call all GC tag methods
func luaC_callGCTM(L *lua_State) {
	for G(L).tmudata != nil {
		GCTM(L)
	}
}

func luaC_freeall(L *lua_State) {
	g := G(L)
	var i int
	g.currentwhite = cast_byte(WHITEBITS | bitmask(SFIXEDBIT)) // mask to collect all elements
	sweepwholelist(L, newRootGCRef(g))
	for i = 0; i < g.strt.size; i++ { // free all string lists
		sweepwholelist(L, newArrayRefAt(g.strt.hash, i))
	}
}

func markmt(g *global_State) {
	var i int
	for i = 0; i < NUM_TAGS; i++ {
		if g.mt[i] != nil {
			markobject(g, g.mt[i])
		}
	}
}

// mark root set
func markroot(L *lua_State) {
	g := G(L)
	g.gray = nil
	g.grayagain = nil
	g.weak = nil
	markobject(g, g.mainthread)
	// make global table be traversed before main stack
	markvalue(g, gt(g.mainthread))
	markvalue(g, registry(L))
	markmt(g)
	g.gcstate = GCSpropagate
}

func remarkupvals(g *global_State) {
	var uv *UpVal
	for uv = g.uvhead.u.l.next; uv != g.uvhead; uv = uv.u.l.next {
		lua_assert(uv.u.l.next.u.l.prev == uv && uv.u.l.prev.u.l.next == uv)
		if isgray(obj2gco(uv)) {
			markvalue(g, uv.v)
		}
	}
}

func atomic(L *lua_State) {
	g := G(L)
	var udsize int // total size of userdata to be finalized  - uint
	// remark occasional upvalues of (maybe) dead threads
	remarkupvals(g)
	// traverse objects cautch by write barrier and by 'remarkupvals'
	propagateall(g)
	// remark weak tables
	g.gray = g.weak
	g.weak = nil
	lua_assert(!iswhite(obj2gco(g.mainthread)))
	markobject(g, L) // mark running thread
	markmt(g)        // mark basic metatables (again)
	propagateall(g)
	// remark gray again
	g.gray = g.grayagain
	g.grayagain = nil
	propagateall(g)
	udsize = luaC_separateudata(L, 0) // separate userdata to be finalized
	marktmu(g)                        // mark `preserved' userdata
	udsize += propagateall(g)         // remark, to propagate `preserveness'
	cleartable(g.weak)                // remove collected objects from weak tables
	// flip current white
	g.currentwhite = cast_byte(otherwhite(g))
	g.sweepstrgc = 0
	g.sweepgc = newRootGCRef(g)
	g.gcstate = GCSsweepstring
	g.estimate = g.totalbytes - int64(udsize) // first estimate
}

func singlestep(L *lua_State) int { //l_mem - Int32
	g := G(L)
	//lua_checkmemory(L);
	switch g.gcstate {
	case GCSpause:
		markroot(L) // start a new collection
		return 0
	case GCSpropagate:
		if g.gray != nil {
			return propagatemark(g)
		}
		// no more `gray' objects
		atomic(L) // finish mark phase
		return 0
	case GCSsweepstring:
		old := g.totalbytes //lu_mem - UInt32 - lu_mem - UInt32
		sweepwholelist(L, newArrayRefAt(g.strt.hash, g.sweepstrgc))
		g.sweepstrgc++
		if g.sweepstrgc >= g.strt.size { // nothing more to sweep?
			g.gcstate = GCSsweep // end sweep-string phase
		}
		lua_assert(old >= g.totalbytes)
		g.estimate -= old - g.totalbytes //(uint)
		return GCSWEEPCOST
	case GCSsweep:
		old := g.totalbytes //lu_mem - UInt32 - lu_mem - UInt32
		g.sweepgc = sweeplist(L, g.sweepgc, GCSWEEPMAX)
		if g.sweepgc.get() == nil {
			// nothing more to sweep?
			checkSizes(L)
			g.gcstate = GCSfinalize // end sweep phase
		}
		lua_assert(old >= g.totalbytes)
		g.estimate -= old - g.totalbytes //(uint)
		return GCSWEEPMAX * GCSWEEPCOST
	case GCSfinalize:
		if g.tmudata != nil {
			GCTM(L)
			if g.estimate > GCFINALIZECOST {
				g.estimate -= GCFINALIZECOST
			}
			return GCFINALIZECOST
		}
		g.gcstate = GCSpause // end collection
		g.gcdept = 0
		return 0
	default:
		lua_assert(0)
		return 0
	}
}

func luaC_step(L *lua_State) {
	g := G(L)
	lim := (GCSTEPSIZE / 100) * g.gcstepmul //l_mem - Int32 - l_mem - Int32
	if lim == 0 {
		lim = int((MAX_LUMEM - 1) / 2) // no limit  - l_mem - Int32
	}
	g.gcdept += g.totalbytes - g.GCthreshold
	for {
		lim -= singlestep(L)
		if g.gcstate == GCSpause {
			break
		}
		if !(lim > 0) {
			break
		}
	}
	if g.gcstate != GCSpause {
		if g.gcdept < GCSTEPSIZE {
			g.GCthreshold = g.totalbytes + GCSTEPSIZE // - lim/g.gcstepmul;
		} else {
			g.gcdept -= GCSTEPSIZE
			g.GCthreshold = g.totalbytes
		}
	} else {
		lua_assert(g.totalbytes >= g.estimate)
		setthreshold(g)
	}
}

func luaC_fullgc(L *lua_State) {
	g := G(L)
	if g.gcstate <= GCSpropagate {
		// reset sweep marks to sweep all elements (returning them to white)
		g.sweepstrgc = 0
		g.sweepgc = newRootGCRef(g)
		// reset other collector lists
		g.gray = nil
		g.grayagain = nil
		g.weak = nil
		g.gcstate = GCSsweepstring
	}
	lua_assert(g.gcstate != GCSpause && g.gcstate != GCSpropagate)
	// finish any pending sweep phase
	for g.gcstate != GCSfinalize {
		lua_assert(g.gcstate == GCSsweepstring || g.gcstate == GCSsweep)
		singlestep(L)
	}
	markroot(L)
	for g.gcstate != GCSpause {
		singlestep(L)
	}
	setthreshold(g)
}

func luaC_barrierf(L *lua_State, o *GCObject, v *GCObject) {
	g := G(L)
	lua_assert(isblack(o) && iswhite(v) && !isdead(g, v) && !isdead(g, o))
	lua_assert(g.gcstate != GCSfinalize && g.gcstate != GCSpause)
	lua_assert(gcTType(&o.getGch().CommonHeader) != LUA_TTABLE)
	// must keep invariant?
	if g.gcstate == GCSpropagate {
		reallymarkobject(g, v) // restore invariant
	} else { // don't mind
		makewhite(g, o) // mark as white just to avoid other barriers
	}
}

func luaC_barrierback(L *lua_State, t *Table) {
	g := G(L)
	o := obj2gco(t)
	lua_assert(isblack(o) && !isdead(g, o))
	lua_assert(g.gcstate != GCSfinalize && g.gcstate != GCSpause)
	black2gray(o) // make table gray (again)
	t.gclist = g.grayagain
	g.grayagain = o
}

func luaC_link(L *lua_State, o *GCObject, tt byte) { //lu_byte
	g := G(L)
	o.getGch().next = g.rootgc
	g.rootgc = o
	o.getGch().marked = luaC_white(g)
	o.getGch().tt = int(tt)
}

func luaC_linkupval(L *lua_State, uv *UpVal) {
	g := G(L)
	o := obj2gco(uv)
	o.getGch().next = g.rootgc // link upvalue into `rootgc' list
	g.rootgc = o
	if isgray(o) {
		if g.gcstate == GCSpropagate {
			gray2black(o) // closed upvalues need barrier
			luaC_barrier(L, uv, uv.v)
		} else {
			// sweep phase: sweep it (turning it into white)
			makewhite(g, o)
			lua_assert(g.gcstate != GCSfinalize && g.gcstate != GCSpause)
		}
	}
}
