package kaleido

//
// ** $Id: ltable.c,v 2.32.1.2 2007/12/28 15:32:23 roberto Exp $
// ** Lua tables (hash)
// ** See Copyright Notice in lua.h
//

//using TValue = Lua.TValue;
//using StkId = TValue;
//using lua_Number = System.Double;

//
// ** Implementation of tables (aka arrays, objects, or hash tables).
// ** Tables keep its elements in two parts: an array part and a hash part.
// ** Non-negative integer keys are all candidates to be kept in the array
// ** part. The actual size of the array is the largest `n' such that at
// ** least half the slots between 0 and n are in use.
// ** Hash uses a mix of chained scatter table with Brent's variation.
// ** A main invariant of these tables is that, if an element is not
// ** in its main position (i.e. the `original' position that its hash gives
// ** to it), then the colliding element is in its own main position.
// ** Hence even when the load factor reaches 100%, performance remains good.
//

func gnode(t *Table, i int) *Node {
	return t.node[i]
}

func gkey(n *Node) *TKey_nk {
	return n.i_key.nk
}

func gval(n *Node) *TValue {
	return n.i_val
}

func gnext(n *Node) *Node {
	return n.i_key.nk.next
}

func gnext_set(n *Node, v *Node) {
	n.i_key.nk.next = v
}

func key2tval(n *Node) *TValue {
	return n.i_key.getTvk()
}

//
// ** max size of array part is 2^MAXBITS
//

// /#if LUAI_BITSINT > 26
const MAXBITS = 26 // in the dotnet port LUAI_BITSINT is 32

///#else
//public const int MAXBITS		= (LUAI_BITSINT-2);
///#endif

const MAXASIZE = (1 << MAXBITS)

// public static Node gnode(Table t, int i)	{return t.node[i];}
func hashpow2(t *Table, n float64) *Node { //lua_Number
	return gnode(t, int(lmod(n, float64(sizenode(t)))))
}

func hashstr(t *Table, str *TString) *Node {
	return hashpow2(t, float64(str.getTsv().hash))
}

func hashboolean(t *Table, p int) *Node {
	return hashpow2(t, cast_num(p))
}

// ** for some types, it is better to avoid modulus by power of 2, as
// ** they tend to have many 2 factors.
func hashmod(t *Table, n int) *Node {
	return gnode(t, (n % ((sizenode(t) - 1) | 1)))
}

func hashpointer(t *Table, p interface{}) *Node {
	// Java calls Object.hashCode(); ptrHash emulates it for Go values.
	return hashmod(t, int(ptrHash(p)))
}

// ** number of ints inside a lua_Number
var numints = GetNumInts() //const

// static const Node dummynode_ = {
// {{null}, LUA_TNIL},  /* value */
// {{{null}, LUA_TNIL, null}}  /* key */
// };
var dummynode_ = newNodeWith(newTValueWith(Value{}, LUA_TNIL), newTKeyWith(Value{}, LUA_TNIL, nil))
var dummynode = dummynode_

// ** hash for lua_Numbers
func hashnum(t *Table, n float64) *Node { //lua_Number
	a := GetBytes(n)
	for i := 1; i < len(a); i++ {
		a[0] += a[i]
	}
	return hashmod(t, (a[0] & 0xff))
}

// ** returns the `main' position of an element in a table (that is, the index
// ** of its hash value)
func mainposition(t *Table, key *TValue) *Node {
	switch ttype(key) {
	case LUA_TNUMBER:
		return hashnum(t, nvalue(key))
	case LUA_TSTRING:
		return hashstr(t, rawtsvalue(key))
	case LUA_TBOOLEAN:
		return hashboolean(t, bvalue(key))
	case LUA_TLIGHTUSERDATA:
		return hashpointer(t, pvalue(key))
	default:
		return hashpointer(t, gcvalue(key))
	}
}

// ** returns the index for `key' if `key' is an appropriate key to live in
// ** the array part of the table, -1 otherwise.
func arrayindex(key *TValue) int {
	if ttisnumber(key) {
		n := nvalue(key) //lua_Number
		k := make([]int, 1)
		lua_number2int(k, n) //out
		if luai_numeq(cast_num(k[0]), n) {
			return k[0]
		}
	}
	return -1 // `key' did not match some condition
}

// ** returns the index of a `key' for table traversals. First goes all
// ** elements in the array part, then elements in the hash part. The
// ** beginning of a traversal is signalled by -1.
func findindex(L *lua_State, t *Table, key *TValue) int { //StkId
	var i int
	if ttisnil(key) {
		return -1 // first iteration
	}
	i = arrayindex(key)
	if 0 < i && i <= t.sizearray { // is `key' inside array part?
		return i - 1 // yes; that's the index (corrected to C)
	}
	// else:
	n := mainposition(t, key)
	for {
		// check whether `key' is somewhere in the chain
		// key may be dead already, but it is ok to use it in `next'
		if (luaO_rawequalObj(key2tval(n), key) != 0) || (ttype(&gkey(n).TValue) == LUA_TDEADKEY && iscollectable(key) && gcvalue(&gkey(n).TValue) == gcvalue(key)) {
			// Java's `LuaObject.Node.minus(n, gnode(t, 0))'
			i = cast_int(node_diff(n, gnode(t, 0))) // key index in hash table
			// hash elements are numbered after array ones
			return i + t.sizearray
		}
		n = gnext(n)
		if node_isEqual(n, nil) {
			break
		}
	}
	// key not found
	luaG_runerror(L, charptr("invalid key to "+LUA_QL("next").toString()))
	return 0 // to avoid warnings
}

func luaH_next(L *lua_State, t *Table, key *TValue) int { //StkId
	i := findindex(L, t, key) // find original element
	for i++; i < t.sizearray; i++ {
		// try first array part
		if !ttisnil(t.array[i]) {
			// a non-nil value?
			setnvalue(key, cast_num(i+1))
			setobj2s(L, tvalue_plus(key, 1), t.array[i])
			return 1
		}
	}
	for i -= t.sizearray; i < sizenode(t); i++ {
		// then hash part
		if !ttisnil(gval(gnode(t, i))) {
			// a non-nil value?
			setobj2s(L, key, key2tval(gnode(t, i)))
			setobj2s(L, tvalue_plus(key, 1), gval(gnode(t, i)))
			return 1
		}
	}
	return 0 // no more elements
}

//
// ** {=============================================================
// ** Rehash
// ** ==============================================================
//

func computesizes(nums []int, narray []int) int { //ref
	var i int
	var twotoi int // 2^i
	a := 0         // number of elements smaller than 2^i
	na := 0        // number of elements to go to array part
	n := 0         // optimal size for array part
	for i, twotoi = 0, 1; twotoi/2 < narray[0]; i, twotoi = i+1, twotoi*2 {
		if nums[i] > 0 {
			a += nums[i]
			if a > twotoi/2 {
				// more than half elements present?
				n = twotoi // optimal size (till now)
				na = a     // all elements smaller than n will go to array part
			}
		}
		if a == narray[0] {
			break // all elements already counted
		}
	}
	narray[0] = n
	lua_assert(narray[0]/2 <= na && na <= narray[0])
	return na
}

func countint(key *TValue, nums []int) int {
	k := arrayindex(key)
	if 0 < k && k <= MAXASIZE {
		// is `key' an appropriate array index?
		nums[ceillog2(k)]++ // count as such
		return 1
	}
	// else:
	return 0
}

func numusearray(t *Table, nums []int) int {
	var lg int
	var ttlg int // 2^lg
	ause := 0    // summation of `nums'
	i := 1       // count to traverse all array keys
	for lg, ttlg = 0, 1; lg <= MAXBITS; lg, ttlg = lg+1, ttlg*2 {
		// for each slice
		lc := 0 // counter
		lim := ttlg
		if lim > t.sizearray {
			lim = t.sizearray // adjust upper limit
			if i > lim {
				break // no more elements to count
			}
		}
		// count elements in range (2^(lg-1), 2^lg]
		for ; i <= lim; i++ {
			if !ttisnil(t.array[i-1]) {
				lc++
			}
		}
		nums[lg] += lc
		ause += lc
	}
	return ause
}

func numusehash(t *Table, nums []int, pnasize []int) int { //ref
	totaluse := 0 // total number of elements
	ause := 0     // summation of `nums'
	i := sizenode(t)
	for i != 0 { // Java's `while ((i--) != 0)'
		i--
		n := t.node[i]
		if !ttisnil(gval(n)) {
			ause += countint(key2tval(n), nums)
			totaluse++
		}
	}
	pnasize[0] += ause
	return totaluse
}

func setarrayvector(L *lua_State, t *Table, size int) {
	var i int
	array_ref := make([][]*TValue, 1)
	array_ref[0] = t.array
	luaM_reallocvector_TValue(L, array_ref, t.sizearray, size, newClassType(TYPE_TVALUE)) //, TValue - ref
	t.array = array_ref[0]
	for i = t.sizearray; i < size; i++ {
		setnilvalue(t.array[i])
	}
	t.sizearray = size
}

func setnodevector(L *lua_State, t *Table, size int) {
	var lsize int
	if size == 0 {
		// no elements to hash part?
		t.node = []*Node{dummynode} // use common `dummynode'
		lsize = 0
	} else {
		var i int
		lsize = ceillog2(size)
		if lsize > MAXBITS {
			luaG_runerror(L, charptr("table overflow"))
		}
		size = twoto(lsize)
		nodes := luaM_newvector_Node(L, size, newClassType(TYPE_NODE))
		t.node = nodes
		for i = 0; i < size; i++ {
			n := gnode(t, i)
			gnext_set(n, nil)
			// Java passes the whole TKey_nk (which is a TValue) to setnilvalue.
			setnilvalue(&gkey(n).TValue)
			setnilvalue(gval(n))
		}
	}
	t.lsizenode = cast_byte(lsize)
	t.lastfree = size // all positions are free
}

func resize(L *lua_State, t *Table, nasize int, nhsize int) {
	var i int
	oldasize := t.sizearray
	oldhsize := int(t.lsizenode)
	nold := t.node         // save old hash...
	if nasize > oldasize { // array part must grow?
		setarrayvector(L, t, nasize)
	}
	// create new hash part with appropriate size
	setnodevector(L, t, nhsize)
	if nasize < oldasize {
		// array part must shrink?
		t.sizearray = nasize
		// re-insert elements from vanishing slice
		for i = nasize; i < oldasize; i++ {
			if !ttisnil(t.array[i]) {
				setobjt2t(L, luaH_setnum(L, t, i+1), t.array[i])
			}
		}
		// shrink array
		array_ref := make([][]*TValue, 1)
		array_ref[0] = t.array
		luaM_reallocvector_TValue(L, array_ref, oldasize, nasize, newClassType(TYPE_TVALUE)) //, TValue - ref
		t.array = array_ref[0]
	}
	// re-insert elements from hash part
	for i = twoto(oldhsize) - 1; i >= 0; i-- {
		old := nold[i]
		if !ttisnil(gval(old)) {
			setobjt2t(L, luaH_set(L, t, key2tval(old)), gval(old))
		}
	}
	if !node_isEqual(nold[0], dummynode) {
		luaM_freearray_Node(L, nold, newClassType(TYPE_NODE)) // free old array
	}
}

// luaH_resize is the exported spelling of resize, kept because the C sources
// expose it under this name and other translation units refer to it.
// Go: added from the required symbol list (not present in LuaTable.java).
func luaH_resize(L *lua_State, t *Table, nasize int, nhsize int) {
	resize(L, t, nasize, nhsize)
}

func luaH_resizearray(L *lua_State, t *Table, nasize int) {
	var nsize int
	if node_isEqual(t.node[0], dummynode) {
		nsize = 0
	} else {
		nsize = sizenode(t)
	}
	resize(L, t, nasize, nsize)
}

func rehash(L *lua_State, t *Table, ek *TValue) {
	nasize := make([]int, 1)
	nums := make([]int, MAXBITS+1) // nums[i] = number of keys between 2^(i-1) and 2^i
	var i int
	var totaluse int
	for i = 0; i <= MAXBITS; i++ {
		nums[i] = 0 // reset counts
	}
	nasize[0] = numusearray(t, nums)        // count keys in array part
	totaluse = nasize[0]                    // all those keys are integer keys
	totaluse += numusehash(t, nums, nasize) // count keys in hash part  - ref
	// count extra key
	nasize[0] += countint(ek, nums)
	totaluse++
	// compute new size for array part
	na := computesizes(nums, nasize) //ref
	// resize the table to new computed sizes
	resize(L, t, nasize[0], totaluse-na)
}

//
// ** }=============================================================
//

func luaH_new(L *lua_State, narray int, nhash int) *Table {
	t := luaM_new_Table(L, newClassType(TYPE_TABLE))
	luaC_link(L, obj2gco(t), byte(LUA_TTABLE))
	t.metatable = nil
	t.flags = cast_byte(^0)
	// temporary values (kept only if some malloc fails)
	t.array = nil
	t.sizearray = 0
	t.lsizenode = 0
	t.node = []*Node{dummynode}
	setarrayvector(L, t, narray)
	setnodevector(L, t, nhash)
	return t
}

func luaH_free(L *lua_State, t *Table) {
	if !node_isEqual(t.node[0], dummynode) {
		luaM_freearray_Node(L, t.node, newClassType(TYPE_NODE))
	}
	luaM_freearray_TValue(L, t.array, newClassType(TYPE_TVALUE))
	luaM_free_Table(L, t, newClassType(TYPE_TABLE))
}

// free is the C spelling of luaH_free.
// Go: added from the required symbol list (not present in LuaTable.java).
func free(L *lua_State, t *Table) {
	luaH_free(L, t)
}

func getfreepos(t *Table) *Node {
	for t.lastfree > 0 { // Java's `while (t.lastfree-- > 0)'
		t.lastfree--
		if ttisnil(&gkey(t.node[t.lastfree]).TValue) {
			return t.node[t.lastfree]
		}
	}
	// Java's post-decrement also runs on the failing test.
	t.lastfree--
	return nil // could not find a free place
}

// ** inserts a new key into a hash table; first, check whether key's main
// ** position is free. If not, check whether colliding node is in its main
// ** position or not: if it is not, move colliding node to an empty place and
// ** put new key in its main position; otherwise (colliding node is in its main
// ** position), new key goes to an empty position.
func newkey(L *lua_State, t *Table, key *TValue) *TValue {
	mp := mainposition(t, key)
	if !ttisnil(gval(mp)) || node_isEqual(mp, dummynode) {
		var othern *Node
		n := getfreepos(t) // get a free place
		if node_isEqual(n, nil) {
			// cannot find a free place?
			rehash(L, t, key)          // grow table
			return luaH_set(L, t, key) // re-insert key into grown table
		}
		lua_assert(!node_isEqual(n, dummynode))
		othern = mainposition(t, key2tval(mp))
		if !node_isEqual(othern, mp) {
			// is colliding node out of its main position?
			// yes; move colliding node into free position
			for !node_isEqual(gnext(othern), mp) {
				othern = gnext(othern) // find previous
			}
			gnext_set(othern, n)           // redo the chain with `n' in place of `mp'
			n.i_val = copyTValue(mp.i_val) // copy colliding node into free pos. (mp.next also goes)
			n.i_key = copyTKey(mp.i_key)
			gnext_set(mp, nil) // now `mp' is free
			setnilvalue(gval(mp))
		} else {
			// colliding node is in its own main position
			// new node will go into free position
			gnext_set(n, gnext(mp)) // chain new position
			gnext_set(mp, n)
			mp = n
		}
	}
	gkey(mp).value.copyFrom(&key.value)
	gkey(mp).tt = key.tt
	luaC_barriert(L, t, key)
	lua_assert(ttisnil(gval(mp)))
	return gval(mp)
}

// luaH_newkey is the exported spelling of newkey.
// Go: added from the required symbol list (not present in LuaTable.java).
func luaH_newkey(L *lua_State, t *Table, key *TValue) *TValue {
	return newkey(L, t, key)
}

// ** search function for integers
func luaH_getnum(t *Table, key int) *TValue {
	// (1 <= key && key <= t.sizearray)
	if (int64(key-1) & 0xffffffff) < (int64(t.sizearray) & 0xffffffff) { //uint - uint
		return t.array[key-1]
	}
	// else:
	nk := cast_num(key) //lua_Number
	n := hashnum(t, nk)
	for {
		// check whether `key' is somewhere in the chain
		if ttisnumber(&gkey(n).TValue) && luai_numeq(nvalue(&gkey(n).TValue), nk) {
			return gval(n) // that's it
		}
		n = gnext(n)
		if node_isEqual(n, nil) {
			break
		}
	}
	return luaO_nilobject
}

// ** search function for strings
func luaH_getstr(t *Table, key *TString) *TValue {
	n := hashstr(t, key)
	for {
		// check whether `key' is somewhere in the chain
		if ttisstring(&gkey(n).TValue) && rawtsvalue(&gkey(n).TValue) == key {
			return gval(n) // that's it
		}
		n = gnext(n)
		if node_isEqual(n, nil) {
			break
		}
	}
	return luaO_nilobject
}

// getgeneric is the generic chain search. The Java source inlines this loop in
// both branches of luaH_get; it is factored out here because the required Go
// symbol list names it (it is `getgeneric' in the C sources).
func getgeneric(t *Table, key *TValue) *TValue {
	node := mainposition(t, key)
	for {
		// check whether `key' is somewhere in the chain
		if luaO_rawequalObj(key2tval(node), key) != 0 {
			return gval(node) // that's it
		}
		node = gnext(node)
		if node_isEqual(node, nil) {
			break
		}
	}
	return luaO_nilobject
}

// ** main search function
func luaH_get(t *Table, key *TValue) *TValue {
	switch ttype(key) {
	case LUA_TNIL:
		return luaO_nilobject
	case LUA_TSTRING:
		return luaH_getstr(t, rawtsvalue(key))
	case LUA_TNUMBER:
		k := make([]int, 1)
		n := nvalue(key)                             //lua_Number
		lua_number2int(k, n)                         //out
		if luai_numeq(cast_num(k[0]), nvalue(key)) { // index is int?
			return luaH_getnum(t, k[0]) // use specialized version
		}
		// else go through ... actually on second thoughts don't, because this is C#
		return getgeneric(t, key)
	default:
		return getgeneric(t, key)
	}
}

func luaH_set(L *lua_State, t *Table, key *TValue) *TValue {
	p := luaH_get(t, key)
	t.flags = 0
	if p != luaO_nilobject {
		return p
	}
	// else:
	if ttisnil(key) {
		luaG_runerror(L, charptr("table index is nil"))
	} else if ttisnumber(key) && luai_numisnan(nvalue(key)) {
		luaG_runerror(L, charptr("table index is NaN"))
	}
	return newkey(L, t, key)
}

func luaH_setnum(L *lua_State, t *Table, key int) *TValue {
	p := luaH_getnum(t, key)
	if p != luaO_nilobject {
		return p
	}
	// else:
	k := newTValue()
	setnvalue(k, cast_num(key))
	return newkey(L, t, k)
}

func luaH_setstr(L *lua_State, t *Table, key *TString) *TValue {
	p := luaH_getstr(t, key)
	if p != luaO_nilobject {
		return p
	}
	// else:
	k := newTValue()
	setsvalue(L, k, key.GCObjectPtr())
	return newkey(L, t, k)
}

func unbound_search(t *Table, j int) int { //uint
	i := j // i is zero or a present index  - uint
	j++
	// find `i' and `j' such that i is present and j is not
	for !ttisnil(luaH_getnum(t, j)) {
		i = j
		j *= 2
		if j > MAX_INT { //uint
			// overflow?
			// table was built with bad purposes: resort to linear search
			i = 1
			for !ttisnil(luaH_getnum(t, i)) {
				i++
			}
			return (i - 1)
		}
	}
	// now do a binary search between them
	for j-i > 1 {
		m := (i + j) / 2 //uint
		if ttisnil(luaH_getnum(t, m)) {
			j = m
		} else {
			i = m
		}
	}
	return i
}

// ** Try to find a boundary in table `t'. A `boundary' is an integer index
// ** such that t[i] is non-nil and t[i+1] is nil (and 0 if t[1] is nil).
func luaH_getn(t *Table) int {
	j := t.sizearray //uint - uint
	if j > 0 && ttisnil(t.array[j-1]) {
		// there is a boundary in the array part: (binary) search for it
		i := 0 //uint
		for j-i > 1 {
			m := (i + j) / 2 //uint
			if ttisnil(t.array[m-1]) {
				j = m
			} else {
				i = m
			}
		}
		return i
	} else if node_isEqual(t.node[0], dummynode) { // hash part is empty?
		return j // that is easy...
	}
	// else must find a boundary in hash part
	return unbound_search(t, j)
}

///#if defined(LUA_DEBUG)

//Node *luaH_mainposition (const Table *t, const TValue *key) {
//  return mainposition(t, key);
//}

// luaH_mainposition is the exported spelling of mainposition.
// Go: added from the required symbol list (it is compiled out in LuaTable.java).
func luaH_mainposition(t *Table, key *TValue) *Node {
	return mainposition(t, key)
}

//int luaH_isdummy (Node *n) { return n == dummynode; }

///#endif
