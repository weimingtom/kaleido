package kaleido

//
// ** $Id: lzio.c,v 1.31.1.1 2007/12/27 13:02:25 roberto Exp $
// ** a generic input stream interface
// ** See Copyright Notice in lua.h
//

// EOZ is Java's LuaZIO.EOZ: end of stream.
const EOZ = -1

// char2int is Java's char2int(char); Go chars are bytes.
func char2int(c byte) int {
	return int(c)
}

func zgetc(z *ZIO) int {
	if z.n > 0 { // z.n-- > 0
		z.n--
		ch := char2int(z.p.get(0))
		z.p.inc()
		return ch
	}
	return luaZ_fill(z)
}

type Mbuffer struct {
	// buffer may be nil: luaZ_initbuffer sets it to nil and luaZ_resizebuffer
	// re-creates it, exactly as the Java code does.
	buffer   *CharPtr
	n        int /*uint*/
	buffsize int /*uint*/
}

func newMbuffer() *Mbuffer {
	buff := &Mbuffer{}
	buff.buffer = newCharPtr()
	return buff
}

func luaZ_initbuffer(L *lua_State, buff *Mbuffer) {
	buff.buffer = nil
}

func luaZ_buffer(buff *Mbuffer) *CharPtr {
	return buff.buffer
}

func luaZ_sizebuffer(buff *Mbuffer) int { //uint
	return buff.buffsize
}

func luaZ_bufflen(buff *Mbuffer) int { //uint
	return buff.n
}

func luaZ_resetbuffer(buff *Mbuffer) {
	buff.n = 0
}

func luaZ_resizebuffer(L *lua_State, buff *Mbuffer, size int) {
	if charptr_isEqual(buff.buffer, nil) {
		buff.buffer = newCharPtr()
	}
	chars_ref := make([][]byte, 1)
	chars_ref[0] = buff.buffer.chars
	luaM_reallocvector_char(L, chars_ref, buff.buffsize, size, newClassType(TYPE_CHAR)) //(int) - ref
	buff.buffer.chars = chars_ref[0]
	buff.buffsize = len(buff.buffer.chars) //(uint)
}

func luaZ_freebuffer(L *lua_State, buff *Mbuffer) {
	luaZ_resizebuffer(L, buff, 0)
}

// --------- Private Part ------------------

type ZIO struct { //Zio
	n      int      /*uint*/ /* bytes still unread */
	p      *CharPtr /* current position in buffer */
	reader lua_Reader
	data   interface{} /* additional data */
	L      *lua_State  /* Lua state (for reader) */
}

func newZIO() *ZIO {
	return &ZIO{}
}

func luaZ_fill(z *ZIO) int {
	size := make([]int, 1) //uint
	L := z.L
	lua_unlock(L)
	buff := z.reader(L, z.data, size) //out
	lua_lock(L)
	if charptr_isEqual(buff, nil) || size[0] == 0 {
		return EOZ
	}
	z.n = size[0] - 1
	z.p = charptrOf(buff.chars, buff.index)
	result := char2int(z.p.get(0))
	z.p.inc()
	return result
}

func luaZ_lookahead(z *ZIO) int {
	if z.n == 0 {
		if luaZ_fill(z) == EOZ {
			return EOZ
		}
		z.n++ // luaZ_fill removed first byte; put back it
		z.p.dec()
	}
	return char2int(z.p.get(0))
}

func luaZ_init(L *lua_State, z *ZIO, reader lua_Reader, data interface{}) {
	z.L = L
	z.reader = reader
	z.data = data
	z.n = 0
	z.p = nil
}

// --------------------------------------------------------------- read ---
func luaZ_read(z *ZIO, b *CharPtr, n int) int { //uint - uint
	b = charptrOf(b.chars, b.index)
	for n != 0 {
		var m int //uint
		if luaZ_lookahead(z) == EOZ {
			return n // return number of missing bytes
		}
		if n <= z.n {
			m = n
		} else {
			m = z.n // min. between n and z.n
		}
		memcpy(b, z.p, m)
		z.n -= m
		z.p = charptr_plus(z.p, m)
		b = charptr_plus(b, m)
		n -= m
	}
	return 0
}

// ------------------------------------------------------------------------
func luaZ_openspace(L *lua_State, buff *Mbuffer, n int) *CharPtr { //uint
	if n > buff.buffsize {
		if n < LUA_MINBUFFER {
			n = LUA_MINBUFFER
		}
		luaZ_resizebuffer(L, buff, n) //(int)
	}
	return buff.buffer
}
