package kaleido

//
// ** $Id: lstring.c,v 2.8.1.1 2007/12/27 13:02:25 roberto Exp $
// ** String table (keeps all strings handled by Lua)
// ** See Copyright Notice in lua.h
//

//using lu_byte = System.Byte;

func sizestring(s *TString) int {
	return (s.len + 1) * GetUnmanagedSize(newClassType(TYPE_CHAR)) //char
}

func sizeudata(u *Udata) int {
	return u.len
}

func luaS_new(L *lua_State, s *CharPtr) *TString {
	return luaS_newlstr(L, s, strlen(s)) //(uint)
}

func luaS_newliteral(L *lua_State, s *CharPtr) *TString {
	return luaS_newlstr(L, s, strlen(s)) //(uint)
}

func luaS_fix(s *TString) {
	marked := s.getTsv().marked // can't pass properties in as ref - lu_byte
	marked_ref := make([]byte, 1)
	marked_ref[0] = marked
	l_setbit(marked_ref, FIXEDBIT) //ref
	marked = marked_ref[0]
	s.getTsv().marked = marked
}

func luaS_resize(L *lua_State, newsize int) {
	var tb *stringtable
	var i int
	if G(L).gcstate == GCSsweepstring {
		return // cannot resize during GC traverse
	}

	// todo: fix this up
	// I'm treating newhash as a regular C# array, but I need to allocate a dummy array
	// so that the garbage collector behaves identical to the C version.
	//newhash = luaM_newvector<GCObjectRef>(L, newsize);
	newhash := make([]*GCObject, newsize)
	AddTotalBytes(L, newsize*GetUnmanagedSize(newClassType(TYPE_GCOBJECTREF))) //typeof(GCObjectRef)

	tb = G(L).strt
	for i = 0; i < newsize; i++ {
		newhash[i] = nil
	}

	// rehash
	for i = 0; i < tb.size; i++ {
		p := tb.hash[i]
		for p != nil {
			// for each node in the list
			next := p.getGch().next                       // save next
			h := gco2ts(p).hash                           //uint - int
			h1 := int(lmod(float64(h), float64(newsize))) // new position
			lua_assert(int(h%int64(newsize)) == h1)
			p.getGch().next = newhash[h1] // chain it
			newhash[h1] = p
			p = next
		}
	}
	//luaM_freearray(L, tb.hash);
	if tb.hash != nil {
		SubtractTotalBytes(L, len(tb.hash)*GetUnmanagedSize(newClassType(TYPE_GCOBJECTREF))) //typeof(GCObjectRef)
	}
	tb.size = newsize
	tb.hash = newhash
}

func newlstr(L *lua_State, str *CharPtr, l int, h int64) *TString { //uint - int - uint
	var tb *stringtable
	if l+1 > MAX_SIZET/GetUnmanagedSize(newClassType(TYPE_CHAR)) { //typeof(char)
		luaM_toobig(L)
	}
	ts := &TString{str: charptrBytes(make([]byte, l+1))}
	AddTotalBytes(L, (l+1)*GetUnmanagedSize(newClassType(TYPE_CHAR))+GetUnmanagedSize(newClassType(TYPE_TSTRING))) //typeof(TString)//typeof(char)
	ts.getTsv().len = l
	ts.getTsv().hash = h
	ts.getTsv().marked = luaC_white(G(L))
	ts.getTsv().tt = LUA_TSTRING
	ts.getTsv().reserved = 0
	//memcpy(ts+1, str, l*GetUnmanagedSize(typeof(char)));
	memcpy_char(ts.str.chars, str.chars, str.index, l)
	ts.str.set(l, 0) // ending 0
	tb = G(L).strt
	h = lmod(float64(h), float64(tb.size)) //uint
	ts.getTsv().next = tb.hash[int(h)]     // chain new entry
	tb.hash[int(h)] = obj2gco(ts)
	tb.nuse++
	if tb.nuse > int64(tb.size) && tb.size <= MAX_INT/2 {
		luaS_resize(L, tb.size*2) // too crowded
	}
	return ts
}

func luaS_newlstr(L *lua_State, str *CharPtr, l int) *TString { //uint
	//FIXME:
	h := int64(l) & 0xffffffff            // seed  - (uint) - uint - int
	step := (l >> 5) + 1                  // if string is too long, don't hash all its chars  - uint
	for l1 := l; l1 >= step; l1 -= step { //uint
		//FIXME:
		// compute hash
		h = int64(0xffffffff) & (h ^ ((h << 5) + (h >> 2) + int64(int8(str.get(l1-1)))))
	}
	for o := G(L).strt.hash[int(lmod(float64(h), float64(G(L).strt.size)))]; o != nil; o = o.getGch().next {
		ts := rawgco2ts(o)
		if ts.getTsv().len == l && memcmp(str, getstr(ts), l) == 0 {
			// string may be dead
			if isdead(G(L), o) {
				changewhite(o)
			}
			return ts
		}
	}
	//return newlstr(L, str, l, h);  /* not found */
	res := newlstr(L, str, l, h)
	return res
}

// luaS_newudata covers both Java overloads
// luaS_newudata(lua_State, int, Table) and
// luaS_newudata(lua_State, ClassType, Table). Go has no overloading, so the
// second parameter accepts either the byte size or the element ClassType, the
// same way cast_byte and lua_assert keep their Java overload sets.
func luaS_newudata(L *lua_State, s interface{}, e *Table) *Udata { //uint
	u := newUdata()
	u.uv.marked = luaC_white(G(L)) // is not finalized
	u.uv.tt = LUA_TUSERDATA
	u.uv.metatable = nil
	u.uv.env = e
	if t, ok := s.(*ClassType); ok {
		// Java: luaS_newudata(lua_State L, ClassType t, Table e)
		u.uv.len = 0
		u.user_data = luaM_realloc_(L, t)
		AddTotalBytes(L, GetUnmanagedSize(newClassType(TYPE_UDATA))) //typeof(Udata)
	} else {
		// Java: luaS_newudata(lua_State L, int s, Table e)
		n := int(toInt64(s))
		u.uv.len = n
		u.user_data = make([]byte, n)
	}
	// chain it on udata list (after main thread)
	u.uv.next = G(L).mainthread.next
	G(L).mainthread.next = obj2gco(u)
	return u
}
