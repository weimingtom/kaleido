package kaleido

import "reflect"

//
// ** $Id: lobject.c,v 2.22.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Some generic functions over Lua objects
// ** See Copyright Notice in lua.h
//

// tags for values visible from Lua
const LAST_TAG = LUA_TTHREAD

const NUM_TAGS = LAST_TAG + 1

// ** Extra tags for non-values
const LUA_TPROTO = LAST_TAG + 1
const LUA_TUPVAL = LAST_TAG + 2
const LUA_TDEADKEY = LAST_TAG + 3

// ArrayElement is the Java LuaObject.ArrayElement interface: the emulation of
// a `T *' pointing into an array of T.
type ArrayElement interface {
	set_index(index int)
	set_array(array interface{})
}

// CommonHeader is the header shared by all collectable objects.
type CommonHeader struct {
	next   *GCObject
	tt     int  /*lu_byte*/
	marked byte /*lu_byte*/
}

// GCheader is the header in struct form.
type GCheader struct {
	CommonHeader
}

// Value is the union of all Lua values.
type Value struct {
	gc *GCObject
	p  interface{}
	n  float64 /*lua_Number*/
	b  int
}

func (v *Value) copyFrom(copy *Value) {
	v.gc = copy.gc
	v.p = copy.p
	v.n = copy.n
	v.b = copy.b
}

// TValue is a tagged value. The values/index pair emulates a `TValue *'
// pointing into the TValue slice `values'. Java's source carries both
// `TValue[] values` and the constructor set; kept verbatim.
type TValue struct {
	values []*TValue
	index  int

	value Value
	tt    int
}

func newTValue() *TValue {
	return &TValue{index: 0, value: Value{}, tt: 0}
}

// copyTValue is the Java constructor TValue(TValue value).
func copyTValue(val *TValue) *TValue {
	return &TValue{
		values: val.values,
		index:  val.index,
		value:  val.value,
		tt:     val.tt,
	}
}

// newTValueWith is the Java constructor TValue(Value value, int tt).
func newTValueWith(val Value, tt int) *TValue {
	return &TValue{index: 0, value: val, tt: tt}
}

func (v *TValue) set_index(index int) { v.index = index }

func (v *TValue) set_array(array interface{}) {
	values, _ := array.([]*TValue)
	v.values = values
	Assert(v.values != nil)
}

// TValue this[int offset]
func (v *TValue) get(offset int) *TValue {
	return v.values[v.index+offset]
}

// TValue.plus
func tvalue_plus(value *TValue, offset int) *TValue {
	return value.values[value.index+offset]
}

// TValue.minus(value, offset)
func tvalue_minus(value *TValue, offset int) *TValue {
	return value.values[value.index-offset]
}

// TValue.minus(value, array) -> index
func tvalue_arrayIndex(value *TValue, array []*TValue) int {
	Assert(samePtrSlice(value.values, array))
	return value.index
}

// TValue.minus(a, b) -> int
func tvalue_diff(a *TValue, b *TValue) int {
	Assert(samePtrSlice(a.values, b.values))
	return a.index - b.index
}

func tvalue_lt(a *TValue, b *TValue) bool {
	Assert(samePtrSlice(a.values, b.values))
	return a.index < b.index
}

func tvalue_le(a *TValue, b *TValue) bool {
	Assert(samePtrSlice(a.values, b.values))
	return a.index <= b.index
}

func tvalue_gt(a *TValue, b *TValue) bool {
	Assert(samePtrSlice(a.values, b.values))
	return a.index > b.index
}

func tvalue_ge(a *TValue, b *TValue) bool {
	Assert(samePtrSlice(a.values, b.values))
	return a.index >= b.index
}

func tvalue_inc(value []*TValue) *TValue {
	value[0] = value[0].get(1)
	return value[0].get(-1)
}

func tvalue_dec(value []*TValue) *TValue {
	value[0] = value[0].get(-1)
	return value[0].get(1)
}

// TValue.toInt
func tvalue_index(value *TValue) int {
	return value.index
}

// samePtrSlice reports whether two pointer slices share the same backing array.
func samePtrSlice(a []*TValue, b []*TValue) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	return &a[0] == &b[0]
}

// Macros to test type
func ttisnil(o *TValue) bool           { return ttype(o) == LUA_TNIL }
func ttisnumber(o *TValue) bool        { return ttype(o) == LUA_TNUMBER }
func ttisstring(o *TValue) bool        { return ttype(o) == LUA_TSTRING }
func ttistable(o *TValue) bool         { return ttype(o) == LUA_TTABLE }
func ttisfunction(o *TValue) bool      { return ttype(o) == LUA_TFUNCTION }
func ttisboolean(o *TValue) bool       { return ttype(o) == LUA_TBOOLEAN }
func ttisuserdata(o *TValue) bool      { return ttype(o) == LUA_TUSERDATA }
func ttisthread(o *TValue) bool        { return ttype(o) == LUA_TTHREAD }
func ttislightuserdata(o *TValue) bool { return ttype(o) == LUA_TLIGHTUSERDATA }

// Macros to access values
func ttype(o *TValue) int { return o.tt }

// gcTType is Java's ttype(CommonHeader) overload (Go has no overloading).
func gcTType(o *CommonHeader) int { return o.tt }

func gcvalue(o *TValue) *GCObject {
	Assert(iscollectable(o))
	return o.value.gc
}

func pvalue(o *TValue) interface{} {
	Assert(ttislightuserdata(o))
	return o.value.p
}

func nvalue(o *TValue) float64 { /*lua_Number*/
	Assert(ttisnumber(o))
	return o.value.n
}

func rawtsvalue(o *TValue) *TString {
	Assert(ttisstring(o))
	return o.value.gc.getTs()
}

func tsvalue(o *TValue) *TString_tsv {
	return rawtsvalue(o).getTsv()
}

func rawuvalue(o *TValue) *Udata {
	Assert(ttisuserdata(o))
	return o.value.gc.getU()
}

func uvalue(o *TValue) *Udata_uv {
	return rawuvalue(o).uv
}

func clvalue(o *TValue) *Closure {
	Assert(ttisfunction(o))
	return o.value.gc.getCl()
}

func hvalue(o *TValue) *Table {
	Assert(ttistable(o))
	return o.value.gc.getH()
}

func bvalue(o *TValue) int {
	Assert(ttisboolean(o))
	return o.value.b
}

func thvalue(o *TValue) *lua_State {
	Assert(ttisthread(o))
	return o.value.gc.getTh()
}

func l_isfalse(o *TValue) int {
	if ttisnil(o) || (ttisboolean(o) && bvalue(o) == 0) {
		return 1
	}
	return 0
}

// ** for internal debug only
func checkconsistency(obj *TValue) {
	Assert(!iscollectable(obj) || (ttype(obj) == obj.value.gc.getGch().tt))
}

func checkliveness(g *global_State, obj *TValue) {
	Assert(!iscollectable(obj) || ((ttype(obj) == obj.value.gc.getGch().tt) && !isdead(g, obj.value.gc)))
}

// Macros to set values
func setnilvalue(obj *TValue) {
	obj.tt = LUA_TNIL
}

func setnvalue(obj *TValue, x float64) { /*lua_Number*/
	obj.value.n = x
	obj.tt = LUA_TNUMBER
}

func setpvalue(obj *TValue, x interface{}) {
	obj.value.p = x
	obj.tt = LUA_TLIGHTUSERDATA
}

func setbvalue(obj *TValue, x int) {
	obj.value.b = x
	obj.tt = LUA_TBOOLEAN
}

func setsvalue(L *lua_State, obj *TValue, x *GCObject) {
	obj.value.gc = x
	obj.tt = LUA_TSTRING
	checkliveness(G(L), obj)
}

func setuvalue(L *lua_State, obj *TValue, x *GCObject) {
	obj.value.gc = x
	obj.tt = LUA_TUSERDATA
	checkliveness(G(L), obj)
}

func setthvalue(L *lua_State, obj *TValue, x *GCObject) {
	obj.value.gc = x
	obj.tt = LUA_TTHREAD
	checkliveness(G(L), obj)
}

func setclvalue(L *lua_State, obj *TValue, x *Closure) {
	obj.value.gc = x.GCObjectPtr()
	obj.tt = LUA_TFUNCTION
	checkliveness(G(L), obj)
}

func sethvalue(L *lua_State, obj *TValue, x *Table) {
	obj.value.gc = x.GCObjectPtr()
	obj.tt = LUA_TTABLE
	checkliveness(G(L), obj)
}

func setptvalue(L *lua_State, obj *TValue, x *Proto) {
	obj.value.gc = x.GCObjectPtr()
	obj.tt = LUA_TPROTO
	checkliveness(G(L), obj)
}

func setobj(L *lua_State, obj1 *TValue, obj2 *TValue) {
	obj1.value.copyFrom(&obj2.value)
	obj1.tt = obj2.tt
	checkliveness(G(L), obj1)
}

//
// ** different types of sets, according to destination
//

// from stack to (same) stack
func setobjs2s(L *lua_State, obj *TValue, x *TValue) { setobj(L, obj, x) }

// to stack (not from same stack)
func setobj2s(L *lua_State, obj *TValue, x *TValue) { setobj(L, obj, x) }

func setsvalue2s(L *lua_State, obj *TValue, x *GCObject) { setsvalue(L, obj, x) }

func sethvalue2s(L *lua_State, obj *TValue, x *Table) { sethvalue(L, obj, x) }

func setptvalue2s(L *lua_State, obj *TValue, x *Proto) { setptvalue(L, obj, x) }

// from table to same table
func setobjt2t(L *lua_State, obj *TValue, x *TValue) { setobj(L, obj, x) }

// to table
func setobj2t(L *lua_State, obj *TValue, x *TValue) { setobj(L, obj, x) }

// to new object
func setobj2n(L *lua_State, obj *TValue, x *TValue) { setobj(L, obj, x) }

func setsvalue2n(L *lua_State, obj *TValue, x *GCObject) { setsvalue(L, obj, x) }

func setttype(obj *TValue, tt int) {
	obj.tt = tt
}

func iscollectable(o *TValue) bool { return ttype(o) >= LUA_TSTRING }

func getstr(ts *TString) *CharPtr { return ts.str }

func svalue(o *TValue) *CharPtr { //StkId
	return getstr(rawtsvalue(o))
}

type Udata_uv struct {
	GCObject
	metatable *Table
	env       *Table
	len       int /*uint*/
}

type Udata struct {
	Udata_uv
	uv *Udata_uv
	// in the original C code the user data was allocated alongside the
	// structure memory; here it is a separate object.
	user_data interface{}
}

func newUdata() *Udata {
	u := &Udata{}
	u.uv = &u.Udata_uv
	return u
}

// String headers for string table
type TString_tsv struct {
	GCObject
	reserved byte /*lu_byte*/
	hash     int64
	len      int /*uint*/
}

func (t *TString_tsv) getTsv() *TString_tsv { return t }

type TString struct {
	TString_tsv
	str *CharPtr
}

func (t *TString) getTsv() *TString_tsv { return &t.TString_tsv }

func (t *TString) toString() string { return t.str.toString() } // for debugging

// Function Prototypes
type Proto struct {
	GCObject

	protos []*Proto
	index  int

	k        []*TValue  /* constants used by the function */
	code     []int64    /*UInt32[]*/ /*Instruction[]*/
	p        []*Proto   /* functions defined inside the function */
	lineinfo []int      /* map from opcodes to source lines */
	locvars  []*LocVar  /* information about local variables */
	upvalues []*TString /* upvalue names */
	source   *TString

	sizeupvalues    int
	sizek           int /* size of `k' */
	sizecode        int
	sizelineinfo    int
	sizep           int /* size of `p' */
	sizelocvars     int
	linedefined     int
	lastlinedefined int
	gclist          *GCObject
	nups            byte /* number of upvalues */
	numparams       byte
	is_vararg       byte
	maxstacksize    byte
}

// Proto this[int offset]
func (p *Proto) get(offset int) *Proto {
	return p.protos[p.index+offset]
}

// masks for new-style vararg
const VARARG_HASARG = 1
const VARARG_ISVARARG = 2
const VARARG_NEEDSARG = 4

type LocVar struct {
	varname *TString
	startpc int /* first point where variable is active */
	endpc   int /* first point where variable is dead */
}

type UpVal_u_l struct {
	prev *UpVal
	next *UpVal
}

// Upvalues
type UpVal_u struct {
	value *TValue /* the value (when closed) */
	l     UpVal_u_l
}

type UpVal struct {
	GCObject
	u UpVal_u
	v *TValue /* points to stack or to its own value */
}

func newUpVal() *UpVal {
	u := &UpVal{}
	u.u.value = newTValue()
	u.v = nil
	return u
}

// Closures
type ClosureHeader struct {
	GCObject
	isC       byte /*lu_byte*/
	nupvalues byte /*lu_byte*/
	gclist    *GCObject
	env       *Table
}

type ClosureType struct {
	header *ClosureHeader
}

// ClosureHeader.toClosureHeader
func toClosureHeader(ctype *ClosureType) *ClosureHeader {
	return ctype.header
}

func newClosureType(header *ClosureHeader) ClosureType {
	return ClosureType{header: header}
}

func (c *ClosureType) getIsC() byte { return c.header.isC }

func (c *ClosureType) setIsC(val byte) { c.header.isC = val }

func (c *ClosureType) getNupvalues() byte { return c.header.nupvalues }

func (c *ClosureType) setNupvalues(val byte) { c.header.nupvalues = val }

func (c *ClosureType) getGclist() *GCObject { return c.header.gclist }

func (c *ClosureType) setGclist(val *GCObject) { c.header.gclist = val }

func (c *ClosureType) getEnv() *Table { return c.header.env }

func (c *ClosureType) setEnv(val *Table) { c.header.env = val }

type CClosure struct {
	ClosureType
	f       lua_CFunction
	upvalue []*TValue
}

func newCClosure(header *ClosureHeader) *CClosure {
	return &CClosure{ClosureType: newClosureType(header)}
}

type LClosure struct {
	ClosureType
	p      *Proto
	upvals []*UpVal
}

func newLClosure(header *ClosureHeader) *LClosure {
	return &LClosure{ClosureType: newClosureType(header)}
}

type Closure struct {
	ClosureHeader
	c *CClosure
	l *LClosure
}

func newClosure() *Closure {
	cl := &Closure{}
	cl.c = newCClosure(&cl.ClosureHeader)
	cl.l = newLClosure(&cl.ClosureHeader)
	return cl
}

func iscfunction(o *TValue) bool {
	return ttype(o) == LUA_TFUNCTION && clvalue(o).c.getIsC() != 0
}

func isLfunction(o *TValue) bool {
	return ttype(o) == LUA_TFUNCTION && clvalue(o).c.getIsC() == 0
}

// Tables
type TKey_nk struct {
	TValue
	next *Node /* for chaining */
}

func newTKey_nk() *TKey_nk {
	return &TKey_nk{}
}

func newTKey_nkWith(value Value, tt int, next *Node) *TKey_nk {
	nk := &TKey_nk{next: next}
	nk.value = value
	nk.tt = tt
	return nk
}

type TKey struct {
	nk *TKey_nk
}

func newTKey() *TKey {
	return &TKey{nk: newTKey_nk()}
}

func copyTKey(copy *TKey) *TKey {
	return &TKey{nk: newTKey_nkWith(copy.nk.value, copy.nk.tt, copy.nk.next)}
}

func newTKeyWith(value Value, tt int, next *Node) *TKey {
	return &TKey{nk: newTKey_nkWith(value, tt, next)}
}

func (t *TKey) getTvk() *TValue { return &t.nk.TValue }

type Node struct {
	values []*Node
	index  int

	i_val *TValue
	i_key *TKey
}

var nodeIds = 0

func newNode() *Node {
	n := &Node{}
	n.i_val = newTValue()
	n.i_key = newTKey()
	return n
}

func copyNode(copy *Node) *Node {
	return &Node{
		values: copy.values,
		index:  copy.index,
		i_val:  copyTValue(copy.i_val),
		i_key:  copyTKey(copy.i_key),
	}
}

func newNodeWith(i_val *TValue, i_key *TKey) *Node {
	n := &Node{index: 0, i_val: i_val, i_key: i_key}
	n.values = []*Node{n}
	return n
}

func (n *Node) set_index(index int) { n.index = index }

func (n *Node) set_array(array interface{}) {
	values, _ := array.([]*Node)
	n.values = values
	Assert(n.values != nil)
}

// Node this[int offset]
func (n *Node) get(offset int) *Node { return n.values[n.index+offset] }

// Node.minus(n1, n2) -> int
func node_diff(n1 *Node, n2 *Node) int {
	Assert(sameNodeSlice(n1.values, n2.values))
	return n1.index - n2.index
}

func node_inc(node []*Node) *Node {
	node[0] = node[0].get(1)
	return node[0].get(-1)
}

func node_dec(node []*Node) *Node {
	node[0] = node[0].get(-1)
	return node[0].get(1)
}

func node_gt(n1 *Node, n2 *Node) bool {
	Assert(sameNodeSlice(n1.values, n2.values))
	return n1.index > n2.index
}

func node_ge(n1 *Node, n2 *Node) bool {
	Assert(sameNodeSlice(n1.values, n2.values))
	return n1.index >= n2.index
}

func node_lt(n1 *Node, n2 *Node) bool {
	Assert(sameNodeSlice(n1.values, n2.values))
	return n1.index < n2.index
}

func node_le(n1 *Node, n2 *Node) bool {
	Assert(sameNodeSlice(n1.values, n2.values))
	return n1.index <= n2.index
}

func node_isEqual(n1 *Node, n2 *Node) bool {
	if n1 == nil && n2 == nil {
		return true
	}
	if n1 == nil || n2 == nil {
		return false
	}
	if !sameNodeSlice(n1.values, n2.values) {
		return false
	}
	return n1.index == n2.index
}

func sameNodeSlice(a []*Node, b []*Node) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	return &a[0] == &b[0]
}

type Table struct {
	GCObject
	flags     byte /* 1<<p means tagmethod(p) is not present */
	lsizenode byte /* log2 of size of `node' array */
	metatable *Table
	array     []*TValue /* array part */
	node      []*Node
	lastfree  int /* any free position is before this position */
	gclist    *GCObject
	sizearray int /* size of `array' array */
}

func newTable() *Table {
	return &Table{}
}

// ** `module' operation for hashing (size is always a power of 2)
func twoto(x int) int { return 1 << uint(x) }

func sizenode(t *Table) int { return twoto(int(t.lsizenode)) }

var luaO_nilobject_ = newTValueWith(Value{}, LUA_TNIL)
var luaO_nilobject = luaO_nilobject_

func ceillog2(x int) int {
	return luaO_log2(int64(x-1)) + 1 /*uint*/
}

// ** converts an integer to a "floating point byte", represented as
// ** (eeeeexxx), where the real value is (1xxx) * 2^(eeeee - 1) if
// ** eeeee != 0 and (xxx) otherwise.
func luaO_int2fb(x int) int { //uint
	e := 0 // expoent
	for x >= 16 {
		x = (x + 1) >> 1
		e++
	}
	if x < 8 {
		return x
	}
	return ((e + 1) << 3) | (cast_int(x) - 8)
}

// converts back
func luaO_fb2int(x int) int {
	e := (x >> 3) & 31
	if e == 0 {
		return x
	}
	return ((x & 7) + 8) << uint(e-1)
}

var log_2 = []byte{0, 1, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8}

func luaO_log2(x int64) int { //uint
	l := -1
	for x >= 256 {
		l += 8
		x >>= 8
	}
	return l + int(log_2[int(x)])
}

func luaO_rawequalObj(t1 *TValue, t2 *TValue) int {
	if ttype(t1) != ttype(t2) {
		return 0
	}
	switch ttype(t1) {
	case LUA_TNIL:
		return 1
	case LUA_TNUMBER:
		if luai_numeq(nvalue(t1), nvalue(t2)) {
			return 1
		}
		return 0
	case LUA_TBOOLEAN:
		if bvalue(t1) == bvalue(t2) {
			return 1
		}
		return 0
	case LUA_TLIGHTUSERDATA:
		if interfaceEqual(pvalue(t1), pvalue(t2)) {
			return 1
		}
		return 0
	default:
		Assert(iscollectable(t1))
		if gcvalue(t1) == gcvalue(t2) {
			return 1
		}
		return 0
	}
}

// interfaceEqual compares two light-userdata payloads the way Java's `==`
// compares object references, without panicking on uncomparable types.
func interfaceEqual(a interface{}, b interface{}) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	if va.Type() != vb.Type() {
		return false
	}
	switch va.Kind() {
	case reflect.Ptr, reflect.Chan, reflect.UnsafePointer, reflect.Func, reflect.Map, reflect.Slice:
		return va.Pointer() == vb.Pointer()
	}
	if !va.Type().Comparable() {
		return false
	}
	return a == b
}

func luaO_str2d(s *CharPtr, result []float64) int { /*lua_Number - out*/
	endptr := make([]*CharPtr, 1)
	endptr[0] = newCharPtr()
	result[0] = lua_str2number(s, endptr)
	if charptr_isEqual(endptr[0], s) {
		return 0 // conversion failed
	}
	if endptr[0].get(0) == 'x' || endptr[0].get(0) == 'X' { // maybe an hexadecimal constant?
		result[0] = cast_num(strtoul(s, endptr, 16))
	}
	if endptr[0].get(0) == 0 {
		return 1 // most common case
	}
	for isspace(int(endptr[0].get(0))) {
		endptr[0] = endptr[0].next()
	}
	if endptr[0].get(0) != 0 {
		return 0 // invalid trailing characters?
	}
	return 1
}

func pushstr(L *lua_State, str *CharPtr) {
	setsvalue2s(L, L.top, luaS_new(L, str).GCObjectPtr())
	incr_top(L)
}

// this function handles only `%d', `%c', %f, %p, and `%s' formats
func luaO_pushvfstring(L *lua_State, fmt *CharPtr, argp ...interface{}) *CharPtr {
	parm_index := 0
	n := 1
	pushstr(L, charptr(""))
	for {
		e := strchr(fmt, '%')
		if charptr_isEqual(e, nil) {
			break
		}
		setsvalue2s(L, L.top, luaS_newlstr(L, fmt, charptr_minus_ptr(e, fmt)).GCObjectPtr())
		incr_top(L)
		switch e.get(1) {
		case 's':
			var o interface{}
			if parm_index < len(argp) {
				o = argp[parm_index]
				parm_index++
			}
			s, _ := o.(*CharPtr)
			if charptr_isEqual(s, nil) {
				if str, ok := o.(string); ok {
					s = charptr(str)
				}
			}
			if charptr_isEqual(s, nil) {
				s = charptr("(null)")
			}
			pushstr(L, s)
		case 'c':
			buff := charptrBytes(make([]byte, 2))
			var ch byte
			if parm_index < len(argp) {
				ch = byte(toInt64(argp[parm_index]))
				parm_index++
			}
			buff.set(0, ch)
			buff.set(1, 0)
			pushstr(L, buff)
		case 'd':
			var v int
			if parm_index < len(argp) {
				v = int(toInt64(argp[parm_index]))
				parm_index++
			}
			setnvalue(L.top, float64(v))
			incr_top(L)
		case 'f':
			var v float64
			if parm_index < len(argp) {
				v, _ = toFloat(argp[parm_index])
				parm_index++
			}
			setnvalue(L.top, v)
			incr_top(L)
		case 'p':
			buff := charptrBytes(make([]byte, 32))
			var h int64
			if parm_index < len(argp) {
				h = ptrHash(argp[parm_index])
				parm_index++
			}
			sprintf(buff, charptr("0x%08x"), h)
			pushstr(L, buff)
		case '%':
			pushstr(L, charptr("%"))
		default:
			buff := charptrBytes(make([]byte, 3))
			buff.set(0, '%')
			buff.set(1, e.get(1))
			buff.set(2, 0)
			pushstr(L, buff)
		}
		n += 2
		fmt = charptr_plus(e, 2)
	}
	pushstr(L, fmt)
	luaV_concat(L, n+1, cast_int(tvalue_diff(L.top, L.base_))-1)
	L.top = tvalue_minus(L.top, n)
	return svalue(tvalue_minus(L.top, 1))
}

func luaO_pushfstring(L *lua_State, fmt *CharPtr, args ...interface{}) *CharPtr {
	return luaO_pushvfstring(L, fmt, args...)
}

// ptrHash emulates Java's Object.hashCode for the `%p' conversion.
func ptrHash(v interface{}) int64 {
	if v == nil {
		return 0
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Chan, reflect.UnsafePointer, reflect.Map, reflect.Func, reflect.Slice:
		return int64(rv.Pointer())
	case reflect.String:
		return int64(rv.Len())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int()
	}
	return 0
}

func luaO_chunkid(out_ *CharPtr, source *CharPtr, bufflen int) { //uint
	if source.get(0) == '=' {
		strncpy(out_, charptr_plus(source, 1), bufflen) // remove first char
		out_.set(bufflen-1, 0)                          // ensures null termination
	} else {
		// out = "source", or "...source"
		if source.get(0) == '@' {
			source = source.next() // skip the `@'
			bufflen -= len(" '...' ") + 1
			l := strlen(source)
			strcpy(out_, charptr(""))
			if l > bufflen {
				source = charptr_plus(source, l-bufflen) // get last part of file name
				strcat(out_, charptr("..."))
			}
			strcat(out_, source)
		} else {
			// out = [string "string"]
			length := strcspn(source, charptr("\n\r")) // stop at first newline
			bufflen -= len(" [string \"...\"] ") + 1
			if length > bufflen {
				length = bufflen
			}
			strcpy(out_, charptr("[string \""))
			if source.get(length) != 0 {
				// must truncate?
				strncat(out_, source, length)
				strcat(out_, charptr("..."))
			} else {
				strcat(out_, source)
			}
			strcat(out_, charptr("\"]"))
		}
	}
}
