package kaleido

//
// ** $Id: lmem.c,v 1.70.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Interface to Memory Manager
// ** See Copyright Notice in lua.h
//

const MEMERRMSG = "not enough memory"

//-------------------------------

func luaM_reallocv_char(L *lua_State, block []byte, new_size int, t *ClassType) []byte {
	return luaM_realloc__char(L, block, new_size, t)
}

func luaM_reallocv_TValue(L *lua_State, block []*TValue, new_size int, t *ClassType) []*TValue {
	return luaM_realloc__TValue(L, block, new_size, t)
}

func luaM_reallocv_TString(L *lua_State, block []*TString, new_size int, t *ClassType) []*TString {
	return luaM_realloc__TString(L, block, new_size, t)
}

func luaM_reallocv_CallInfo(L *lua_State, block []*CallInfo, new_size int, t *ClassType) []*CallInfo {
	return luaM_realloc__CallInfo(L, block, new_size, t)
}

func luaM_reallocv_long(L *lua_State, block []int64, new_size int, t *ClassType) []int64 {
	return luaM_realloc__long(L, block, new_size, t)
}

func luaM_reallocv_int(L *lua_State, block []int, new_size int, t *ClassType) []int {
	return luaM_realloc__int(L, block, new_size, t)
}

func luaM_reallocv_Proto(L *lua_State, block []*Proto, new_size int, t *ClassType) []*Proto {
	return luaM_realloc__Proto(L, block, new_size, t)
}

func luaM_reallocv_LocVar(L *lua_State, block []*LocVar, new_size int, t *ClassType) []*LocVar {
	return luaM_realloc__LocVar(L, block, new_size, t)
}

func luaM_reallocv_Node(L *lua_State, block []*Node, new_size int, t *ClassType) []*Node {
	return luaM_realloc__Node(L, block, new_size, t)
}

func luaM_reallocv_GCObject(L *lua_State, block []*GCObject, new_size int, t *ClassType) []*GCObject {
	return luaM_realloc__GCObject(L, block, new_size, t)
}

//-------------------------------

///#define luaM_freemem(L, b, s)	luaM_realloc_(L, (b), (s), 0)
///#define luaM_free(L, b)		luaM_realloc_(L, (b), sizeof(*(b)), 0)
//public static void luaM_freearray(lua_State L, object b, int n, Type t) { luaM_reallocv(L, b, n, 0, Marshal.SizeOf(b)); }

// Go has its own gc, so nothing to do here...in theory...
func luaM_freemem_Udata(L *lua_State, b *Udata, t *ClassType) {
	luaM_realloc__Udata(L, []*Udata{b}, 0, t)
}

func luaM_freemem_TString(L *lua_State, b *TString, t *ClassType) {
	luaM_realloc__TString(L, []*TString{b}, 0, t)
}

//-------------------------------

func luaM_free_Table(L *lua_State, b *Table, t *ClassType) {
	luaM_realloc__Table(L, []*Table{b}, 0, t)
}

func luaM_free_UpVal(L *lua_State, b *UpVal, t *ClassType) {
	luaM_realloc__UpVal(L, []*UpVal{b}, 0, t)
}

func luaM_free_Proto(L *lua_State, b *Proto, t *ClassType) {
	luaM_realloc__Proto(L, []*Proto{b}, 0, t)
}

//-------------------------------

func luaM_freearray_long(L *lua_State, b []int64, t *ClassType) {
	luaM_reallocv_long(L, b, 0, t)
}

func luaM_freearray_Proto(L *lua_State, b []*Proto, t *ClassType) {
	luaM_reallocv_Proto(L, b, 0, t)
}

func luaM_freearray_TValue(L *lua_State, b []*TValue, t *ClassType) {
	luaM_reallocv_TValue(L, b, 0, t)
}

func luaM_freearray_int(L *lua_State, b []int, t *ClassType) {
	luaM_reallocv_int(L, b, 0, t)
}

func luaM_freearray_LocVar(L *lua_State, b []*LocVar, t *ClassType) {
	luaM_reallocv_LocVar(L, b, 0, t)
}

func luaM_freearray_TString(L *lua_State, b []*TString, t *ClassType) {
	luaM_reallocv_TString(L, b, 0, t)
}

func luaM_freearray_Node(L *lua_State, b []*Node, t *ClassType) {
	luaM_reallocv_Node(L, b, 0, t)
}

func luaM_freearray_CallInfo(L *lua_State, b []*CallInfo, t *ClassType) {
	luaM_reallocv_CallInfo(L, b, 0, t)
}

func luaM_freearray_GCObject(L *lua_State, b []*GCObject, t *ClassType) {
	luaM_reallocv_GCObject(L, b, 0, t)
}

//-------------------------------

//public static T luaM_malloc<T>(lua_State L, ClassType t)
//{
//	return (T)luaM_realloc_<T>(L, t);
//}

func luaM_new_Proto(L *lua_State, t *ClassType) *Proto {
	return luaM_malloc_Proto(L, t)
}

func luaM_new_Closure(L *lua_State, t *ClassType) *Closure {
	return luaM_realloc__Closure(L, t)
}

func luaM_new_UpVal(L *lua_State, t *ClassType) *UpVal {
	return luaM_malloc_UpVal(L, t)
}

func luaM_new_lua_State(L *lua_State, t *ClassType) *lua_State {
	return luaM_realloc__lua_State(L, t)
}

func luaM_new_Table(L *lua_State, t *ClassType) *Table {
	return luaM_malloc_Table(L, t)
}

//-------------------------------

func luaM_newvector_long(L *lua_State, n int, t *ClassType) []int64 {
	return luaM_reallocv_long(L, nil, n, t)
}

func luaM_newvector_TString(L *lua_State, n int, t *ClassType) []*TString {
	return luaM_reallocv_TString(L, nil, n, t)
}

func luaM_newvector_LocVar(L *lua_State, n int, t *ClassType) []*LocVar {
	return luaM_reallocv_LocVar(L, nil, n, t)
}

func luaM_newvector_int(L *lua_State, n int, t *ClassType) []int {
	return luaM_reallocv_int(L, nil, n, t)
}

func luaM_newvector_Proto(L *lua_State, n int, t *ClassType) []*Proto {
	return luaM_reallocv_Proto(L, nil, n, t)
}

func luaM_newvector_TValue(L *lua_State, n int, t *ClassType) []*TValue {
	return luaM_reallocv_TValue(L, nil, n, t)
}

func luaM_newvector_CallInfo(L *lua_State, n int, t *ClassType) []*CallInfo {
	return luaM_reallocv_CallInfo(L, nil, n, t)
}

func luaM_newvector_Node(L *lua_State, n int, t *ClassType) []*Node {
	return luaM_reallocv_Node(L, nil, n, t)
}

//-------------------------------

func luaM_growvector_long(L *lua_State, v [][]int64, nelems int, size []int, limit int, e *CharPtr, t *ClassType) { //ref - ref
	if nelems+1 > size[0] {
		v[0] = luaM_growaux__long(L, v, size, limit, e, t) //ref - ref
	}
}

func luaM_growvector_Proto(L *lua_State, v [][]*Proto, nelems int, size []int, limit int, e *CharPtr, t *ClassType) { //ref - ref
	if nelems+1 > size[0] {
		v[0] = luaM_growaux__Proto(L, v, size, limit, e, t) //ref - ref
	}
}

func luaM_growvector_TString(L *lua_State, v [][]*TString, nelems int, size []int, limit int, e *CharPtr, t *ClassType) { //ref - ref
	if nelems+1 > size[0] {
		v[0] = luaM_growaux__TString(L, v, size, limit, e, t) //ref - ref
	}
}

func luaM_growvector_TValue(L *lua_State, v [][]*TValue, nelems int, size []int, limit int, e *CharPtr, t *ClassType) { //ref - ref
	if nelems+1 > size[0] {
		v[0] = luaM_growaux__TValue(L, v, size, limit, e, t) //ref - ref
	}
}

func luaM_growvector_LocVar(L *lua_State, v [][]*LocVar, nelems int, size []int, limit int, e *CharPtr, t *ClassType) { //ref - ref
	if nelems+1 > size[0] {
		v[0] = luaM_growaux__LocVar(L, v, size, limit, e, t) //ref - ref
	}
}

func luaM_growvector_int(L *lua_State, v [][]int, nelems int, size []int, limit int, e *CharPtr, t *ClassType) { //ref - ref
	if nelems+1 > size[0] {
		v[0] = luaM_growaux__int(L, v, size, limit, e, t) //ref - ref
	}
}

//-------------------------------

func luaM_reallocvector_char(L *lua_State, v [][]byte, oldn int, n int, t *ClassType) []byte { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_char(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_TValue(L *lua_State, v [][]*TValue, oldn int, n int, t *ClassType) []*TValue { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_TValue(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_TString(L *lua_State, v [][]*TString, oldn int, n int, t *ClassType) []*TString { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_TString(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_CallInfo(L *lua_State, v [][]*CallInfo, oldn int, n int, t *ClassType) []*CallInfo { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_CallInfo(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_long(L *lua_State, v [][]int64, oldn int, n int, t *ClassType) []int64 { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_long(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_int(L *lua_State, v [][]int, oldn int, n int, t *ClassType) []int { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_int(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_Proto(L *lua_State, v [][]*Proto, oldn int, n int, t *ClassType) []*Proto { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_Proto(L, v[0], n, t)
	return v[0]
}

func luaM_reallocvector_LocVar(L *lua_State, v [][]*LocVar, oldn int, n int, t *ClassType) []*LocVar { //ref
	Assert((v[0] == nil && oldn == 0) || (len(v[0]) == oldn))
	v[0] = luaM_reallocv_LocVar(L, v[0], n, t)
	return v[0]
}

//-------------------------------

// ** About the realloc function:
// ** void * frealloc (void *ud, void *ptr, uint osize, uint nsize);
// ** (`osize' is the old size, `nsize' is the new size)
// **
// ** Lua ensures that (ptr == null) iff (osize == 0).
// **
// ** * frealloc(ud, null, 0, x) creates a new block of size `x'
// **
// ** * frealloc(ud, p, x, 0) frees the block `p'
// ** (in this specific case, frealloc must return null).
// ** particularly, frealloc(ud, null, 0, 0) does nothing
// ** (which is equivalent to free(null) in ANSI C)
// **
// ** frealloc returns null if it cannot create or reallocate the area
// ** (any reallocation to an equal or smaller size cannot fail!)
const MINSIZEARRAY = 4

func luaM_growaux__long(L *lua_State, block [][]int64, size []int, limit int, errormsg *CharPtr, t *ClassType) []int64 { //ref - ref
	var newblock []int64
	var newsize int
	if size[0] >= limit/2 {
		// cannot double it?
		if size[0] >= limit { // cannot grow even a little?
			luaG_runerror(L, errormsg)
		}
		newsize = limit // still have at least one free place
	} else {
		newsize = size[0] * 2
		if newsize < MINSIZEARRAY {
			newsize = MINSIZEARRAY // minimum size
		}
	}
	newblock = luaM_reallocv_long(L, block[0], newsize, t)
	size[0] = newsize // update only when everything else is OK
	return newblock
}

func luaM_growaux__Proto(L *lua_State, block [][]*Proto, size []int, limit int, errormsg *CharPtr, t *ClassType) []*Proto { //ref - ref
	var newblock []*Proto
	var newsize int
	if size[0] >= limit/2 {
		// cannot double it?
		if size[0] >= limit { // cannot grow even a little?
			luaG_runerror(L, errormsg)
		}
		newsize = limit // still have at least one free place
	} else {
		newsize = size[0] * 2
		if newsize < MINSIZEARRAY {
			newsize = MINSIZEARRAY // minimum size
		}
	}
	newblock = luaM_reallocv_Proto(L, block[0], newsize, t)
	size[0] = newsize // update only when everything else is OK
	return newblock
}

func luaM_growaux__TString(L *lua_State, block [][]*TString, size []int, limit int, errormsg *CharPtr, t *ClassType) []*TString { //ref - ref
	var newblock []*TString
	var newsize int
	if size[0] >= limit/2 {
		// cannot double it?
		if size[0] >= limit { // cannot grow even a little?
			luaG_runerror(L, errormsg)
		}
		newsize = limit // still have at least one free place
	} else {
		newsize = size[0] * 2
		if newsize < MINSIZEARRAY {
			newsize = MINSIZEARRAY // minimum size
		}
	}
	newblock = luaM_reallocv_TString(L, block[0], newsize, t)
	size[0] = newsize // update only when everything else is OK
	return newblock
}

func luaM_growaux__TValue(L *lua_State, block [][]*TValue, size []int, limit int, errormsg *CharPtr, t *ClassType) []*TValue { //ref - ref
	var newblock []*TValue
	var newsize int
	if size[0] >= limit/2 {
		// cannot double it?
		if size[0] >= limit { // cannot grow even a little?
			luaG_runerror(L, errormsg)
		}
		newsize = limit // still have at least one free place
	} else {
		newsize = size[0] * 2
		if newsize < MINSIZEARRAY {
			newsize = MINSIZEARRAY // minimum size
		}
	}
	newblock = luaM_reallocv_TValue(L, block[0], newsize, t)
	size[0] = newsize // update only when everything else is OK
	return newblock
}

func luaM_growaux__LocVar(L *lua_State, block [][]*LocVar, size []int, limit int, errormsg *CharPtr, t *ClassType) []*LocVar { //ref - ref
	var newblock []*LocVar
	var newsize int
	if size[0] >= limit/2 {
		// cannot double it?
		if size[0] >= limit { // cannot grow even a little?
			luaG_runerror(L, errormsg)
		}
		newsize = limit // still have at least one free place
	} else {
		newsize = size[0] * 2
		if newsize < MINSIZEARRAY {
			newsize = MINSIZEARRAY // minimum size
		}
	}
	newblock = luaM_reallocv_LocVar(L, block[0], newsize, t)
	size[0] = newsize // update only when everything else is OK
	return newblock
}

func luaM_growaux__int(L *lua_State, block [][]int, size []int, limit int, errormsg *CharPtr, t *ClassType) []int { //ref - ref
	var newblock []int
	var newsize int
	if size[0] >= limit/2 {
		// cannot double it?
		if size[0] >= limit { // cannot grow even a little?
			luaG_runerror(L, errormsg)
		}
		newsize = limit // still have at least one free place
	} else {
		newsize = size[0] * 2
		if newsize < MINSIZEARRAY {
			newsize = MINSIZEARRAY // minimum size
		}
	}
	newblock = luaM_reallocv_int(L, block[0], newsize, t)
	size[0] = newsize // update only when everything else is OK
	return newblock
}

//-------------------------------

func luaM_toobig(L *lua_State) interface{} {
	luaG_runerror(L, charptr("memory allocation error: block too big"))
	return nil // to avoid warnings
}

// ** generic allocation routine.
func luaM_realloc_(L *lua_State, t *ClassType) interface{} {
	unmanaged_size := GetUnmanagedSize(t)
	nsize := unmanaged_size
	new_obj := t.Alloc()
	AddTotalBytes(L, nsize)
	return new_obj
}

// Go: renamed from LuaMem.luaM_realloc__Proto(lua_State, ClassType): Go has no
// overloading and the array form luaM_realloc__Proto(L, block, new_size, t)
// keeps the plain Java name. This is Java's single-object `luaM_malloc'.
func luaM_malloc_Proto(L *lua_State, t *ClassType) *Proto {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	nsize := unmanaged_size
	new_obj := t.Alloc().(*Proto)
	AddTotalBytes(L, nsize)
	return new_obj
}

func luaM_realloc__Closure(L *lua_State, t *ClassType) *Closure {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	nsize := unmanaged_size
	new_obj := t.Alloc().(*Closure)
	AddTotalBytes(L, nsize)
	return new_obj
}

// Go: renamed from LuaMem.luaM_realloc__UpVal(lua_State, ClassType): see
// luaM_malloc_Proto.
func luaM_malloc_UpVal(L *lua_State, t *ClassType) *UpVal {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	nsize := unmanaged_size
	new_obj := t.Alloc().(*UpVal)
	AddTotalBytes(L, nsize)
	return new_obj
}

func luaM_realloc__lua_State(L *lua_State, t *ClassType) *lua_State {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	nsize := unmanaged_size
	new_obj := t.Alloc().(*lua_State)
	AddTotalBytes(L, nsize)
	return new_obj
}

// Go: renamed from LuaMem.luaM_realloc__Table(lua_State, ClassType): see
// luaM_malloc_Proto.
func luaM_malloc_Table(L *lua_State, t *ClassType) *Table {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	nsize := unmanaged_size
	new_obj := t.Alloc().(*Table)
	AddTotalBytes(L, nsize)
	return new_obj
}

//---------------------------------

//public static object luaM_realloc_<T>(lua_State L, T obj, ClassType t)
//{
//	int unmanaged_size = (int)t.GetUnmanagedSize();//GetUnmanagedSize(typeof(T))
//	int old_size = (obj == null) ? 0 : unmanaged_size;
//	int osize = old_size * unmanaged_size;
//	int nsize = unmanaged_size;
//   T new_obj = (T)t.Alloc(); //System.Activator.CreateInstance(typeof(T))
//	SubtractTotalBytes(L, osize);
//	AddTotalBytes(L, nsize);
//	return new_obj;
//}

//public static object luaM_realloc_<T>(lua_State L, T[] old_block, int new_size, ClassType t)
//{
//	int unmanaged_size = (int)t.GetUnmanagedSize();//GetUnmanagedSize(typeof(T))
//	int old_size = (old_block == null) ? 0 : old_block.Length;
//	int osize = old_size * unmanaged_size;
//	int nsize = new_size * unmanaged_size;
//	T[] new_block = new T[new_size];
//	for (int i = 0; i < Math.Min(old_size, new_size); i++)
//	{
//		new_block[i] = old_block[i];
//	}
//	for (int i = old_size; i < new_size; i++)
//	{
//       new_block[i] = (T)t.Alloc();// System.Activator.CreateInstance(typeof(T));
//	}
//	if (CanIndex(t))
//	{
//		for (int i = 0; i < new_size; i++)
//		{
//			ArrayElement elem = new_block[i] as ArrayElement;
//			ClassType.Assert(elem != null, String.Format("Need to derive type {0} from ArrayElement", t.GetTypeString()));
//			elem.set_index(i);
//			elem.set_array(new_block);
//		}
//	}
//	SubtractTotalBytes(L, osize);
//	AddTotalBytes(L, nsize);
//	return new_block;
//}

// fixArrayElements performs the array bookkeeping the Java helper functions do
// for every element of a freshly allocated array: an element that emulates a
// `T *' into that array (TValue, Node, CallInfo) is told where it lives. The
// remaining element types do not implement ArrayElement (Java's `instanceof'
// test yields null for them as well, only the port cannot express that as an
// assertion without failing on legitimate Proto/TString/LocVar allocations).
func fixArrayElements(new_block interface{}, new_size int, t *ClassType) {
	if !CanIndex(t) {
		return
	}
	for i := 0; i < new_size; i++ {
		elem, ok := arrayElementAt(new_block, i)
		if !ok {
			return // this element type does not emulate a pointer
		}
		elem.set_index(i)
		elem.set_array(new_block)
	}
}

// arrayElementAt is Java's `new_block[i] instanceof ArrayElement' test.
func arrayElementAt(new_block interface{}, i int) (ArrayElement, bool) {
	switch b := new_block.(type) {
	case []*TValue:
		return b[i], true
	case []*Node:
		return b[i], true
	case []*CallInfo:
		return b[i], true
	}
	return nil, false
}

func luaM_realloc__Table(L *lua_State, old_block []*Table, new_size int, t *ClassType) []*Table {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*Table, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*Table) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__UpVal(L *lua_State, old_block []*UpVal, new_size int, t *ClassType) []*UpVal {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*UpVal, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*UpVal) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__char(L *lua_State, old_block []byte, new_size int, t *ClassType) []byte {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]byte, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(byte) // System.Activator.CreateInstance(typeof(T));
	}
	// if CanIndex(t) { // FIXME:not necessary
	// 	(marked off in the Java source as well)
	// }
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__TValue(L *lua_State, old_block []*TValue, new_size int, t *ClassType) []*TValue {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*TValue, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*TValue) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__TString(L *lua_State, old_block []*TString, new_size int, t *ClassType) []*TString {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*TString, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*TString) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__Udata(L *lua_State, old_block []*Udata, new_size int, t *ClassType) []*Udata {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*Udata, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*Udata) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__CallInfo(L *lua_State, old_block []*CallInfo, new_size int, t *ClassType) []*CallInfo {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*CallInfo, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*CallInfo) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__long(L *lua_State, old_block []int64, new_size int, t *ClassType) []int64 {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]int64, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(int64) // System.Activator.CreateInstance(typeof(T));
	}
	// if CanIndex(t) { //FIXME: not necessary
	// 	(marked off in the Java source as well)
	// }
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__int(L *lua_State, old_block []int, new_size int, t *ClassType) []int {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]int, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(int) // System.Activator.CreateInstance(typeof(T));
	}
	// if CanIndex(t) { //FIXME: not necessary
	// 	(marked off in the Java source as well)
	// }
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__Proto(L *lua_State, old_block []*Proto, new_size int, t *ClassType) []*Proto {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*Proto, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*Proto) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__LocVar(L *lua_State, old_block []*LocVar, new_size int, t *ClassType) []*LocVar {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*LocVar, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*LocVar) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__Node(L *lua_State, old_block []*Node, new_size int, t *ClassType) []*Node {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*Node, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*Node) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func luaM_realloc__GCObject(L *lua_State, old_block []*GCObject, new_size int, t *ClassType) []*GCObject {
	unmanaged_size := t.GetUnmanagedSize() //GetUnmanagedSize(newClassType(TYPE_T))?
	old_size := 0
	if old_block != nil {
		old_size = len(old_block)
	}
	osize := old_size * unmanaged_size
	nsize := new_size * unmanaged_size
	new_block := make([]*GCObject, new_size)
	for i := 0; i < min(old_size, new_size); i++ {
		new_block[i] = old_block[i]
	}
	for i := old_size; i < new_size; i++ {
		new_block[i] = t.Alloc().(*GCObject) // System.Activator.CreateInstance(typeof(T));
	}
	fixArrayElements(new_block, new_size, t)
	SubtractTotalBytes(L, osize)
	AddTotalBytes(L, nsize)
	return new_block
}

func CanIndex(t *ClassType) bool {
	return t.CanIndex()
}

func AddTotalBytes(L *lua_State, num_bytes int) {
	G(L).totalbytes += int64(num_bytes) //uint
}

func SubtractTotalBytes(L *lua_State, num_bytes int) {
	G(L).totalbytes -= int64(num_bytes) //uint
}

//static void AddTotalBytes(lua_State L, uint num_bytes) {G(L).totalbytes += num_bytes;}
//static void SubtractTotalBytes(lua_State L, uint num_bytes) {G(L).totalbytes -= num_bytes;}
