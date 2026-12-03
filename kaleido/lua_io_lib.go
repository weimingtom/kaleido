package kaleido

//
// ** $Id: liolib.c,v 2.73.1.3 2008/01/18 17:47:43 roberto Exp $
// ** Standard I/O (and system) library
// ** See Copyright Notice in lua.h
//
// using lua_Number = System.Double;
// using lua_Integer = System.Int32;

// FilePtr is the userdata payload of an io file: it wraps the emulated
// C `FILE *' exactly like the Java class wrapped a StreamProxy.
type FilePtr struct {
	file *StreamProxy
}

func newFilePtr() *FilePtr {
	return &FilePtr{}
}

// Go: FilePtr has no members of its own in Java beyond the wrapper field, so
// this helper only emulates the Java downcast idiom
// `(FilePtr)(x instanceof FilePtr ? x : null)': a value of another dynamic
// type becomes nil instead of a failed type assertion.
func asFilePtr(ud interface{}) *FilePtr {
	if f, ok := ud.(*FilePtr); ok {
		return f
	}
	return nil
}

const IO_INPUT = 1
const IO_OUTPUT = 2

var fnames = []string{"input", "output"}

func pushresult(L *lua_State, i int, filename *CharPtr) int {
	en := errno() // calls to Lua API may change this value
	if i != 0 {
		lua_pushboolean(L, 1)
		return 1
	}
	lua_pushnil(L)
	if charptr_isNotEqual(filename, nil) {
		lua_pushfstring(L, charptr("%s: %s"), filename, strerror(en))
	} else {
		lua_pushfstring(L, charptr("%s"), strerror(en))
	}
	lua_pushinteger(L, en)
	return 3
}

func fileerror(L *lua_State, arg int, filename *CharPtr) {
	lua_pushfstring(L, charptr("%s: %s"), filename, strerror(errno()))
	luaL_argerror(L, arg, lua_tostring(L, -1))
}

func tofilep(L *lua_State) *FilePtr {
	f, _ := luaL_checkudata(L, 1, charptr(LUA_FILEHANDLE)).(*FilePtr)
	return f
}

func io_type(L *lua_State) int {
	luaL_checkany(L, 1)
	ud := lua_touserdata(L, 1)
	lua_getfield(L, LUA_REGISTRYINDEX, charptr(LUA_FILEHANDLE))
	if ud == nil || lua_getmetatable(L, 1) == 0 || lua_rawequal(L, -2, -1) == 0 {
		lua_pushnil(L) // not a file
	} else if asFilePtr(ud).file == nil {
		lua_pushliteral(L, charptr("closed file"))
	} else {
		lua_pushliteral(L, charptr("file"))
	}
	return 1
}

func tofile(L *lua_State) *StreamProxy {
	f := tofilep(L)
	if f.file == nil {
		luaL_error(L, charptr("attempt to use a closed file"))
	}
	return f.file
}

//
//		 ** When creating file files, always creates a `closed' file file
//		 ** before opening the actual file; so, if there is a memory error, the
//		 ** file is not left opened.
//

func newfile(L *lua_State) *FilePtr {
	pf := lua_newuserdata_type(L, newClassType(TYPE_FILEPTR)).(*FilePtr) //FilePtr
	pf.file = nil                                                        // file file is currently `closed'
	luaL_getmetatable(L, charptr(LUA_FILEHANDLE))
	lua_setmetatable(L, -2)
	return pf
}

//
//		 ** function to (not) close the standard files stdin, stdout, and stderr
//

func io_noclose(L *lua_State) int {
	lua_pushnil(L)
	lua_pushliteral(L, charptr("cannot close standard file"))
	return 2
}

//
//		 ** function to close 'popen' files
//

func io_pclose(L *lua_State) int {
	p := tofilep(L)
	ok := 0
	if lua_pclose(L, p.file) == 0 {
		ok = 1
	}
	p.file = nil
	return pushresult(L, ok, nil)
}

//
//		 ** function to close regular files
//

func io_fclose(L *lua_State) int {
	p := tofilep(L)
	ok := 0
	if fclose(p.file) == 0 {
		ok = 1
	}
	p.file = nil
	return pushresult(L, ok, nil)
}

func aux_close(L *lua_State) int {
	lua_getfenv(L, 1)
	lua_getfield(L, -1, charptr("__close"))
	return lua_tocfunction(L, -1)(L)
}

func io_close(L *lua_State) int {
	if lua_isnone(L, 1) {
		lua_rawgeti(L, LUA_ENVIRONINDEX, IO_OUTPUT)
	}
	tofile(L) // make sure argument is a file
	return aux_close(L)
}

func io_gc(L *lua_State) int {
	f := tofilep(L).file
	// ignore closed files
	if f != nil {
		aux_close(L)
	}
	return 0
}

func io_tostring(L *lua_State) int {
	f := tofilep(L).file
	if f == nil {
		lua_pushliteral(L, charptr("file (closed)"))
	} else {
		lua_pushfstring(L, charptr("file (%p)"), f)
	}
	return 1
}

func io_open(L *lua_State) int {
	filename := luaL_checkstring(L, 1)
	mode := luaL_optstring(L, 2, charptr("r"))
	pf := newfile(L)
	pf.file = fopen(filename, mode)
	if pf.file == nil {
		return pushresult(L, 0, filename)
	}
	return 1
}

//
//		 ** this function has a separated environment, which defines the
//		 ** correct __close for 'popen' files
//

func io_popen(L *lua_State) int {
	filename := luaL_checkstring(L, 1)
	mode := luaL_optstring(L, 2, charptr("r"))
	pf := newfile(L)
	pf.file = lua_popen(L, filename, mode)
	if pf.file == nil {
		return pushresult(L, 0, filename)
	}
	return 1
}

func io_tmpfile(L *lua_State) int {
	pf := newfile(L)
	pf.file = tmpfile()
	if pf.file == nil {
		return pushresult(L, 0, nil)
	}
	return 1
}

func getiofile(L *lua_State, findex int) *StreamProxy {
	lua_rawgeti(L, LUA_ENVIRONINDEX, findex)
	f := asFilePtr(lua_touserdata(L, -1)).file
	if f == nil {
		luaL_error(L, charptr("standard %s file is closed"), fnames[findex-1])
	}
	return f
}

func g_iofile(L *lua_State, f int, mode *CharPtr) int {
	if !lua_isnoneornil(L, 1) {
		filename := lua_tostring(L, 1)
		if charptr_isNotEqual(filename, nil) {
			pf := newfile(L)
			pf.file = fopen(filename, mode)
			if pf.file == nil {
				fileerror(L, 1, filename)
			}
		} else {
			tofile(L) // check that it's a valid file file
			lua_pushvalue(L, 1)
		}
		lua_rawseti(L, LUA_ENVIRONINDEX, f)
	}
	// return current value
	lua_rawgeti(L, LUA_ENVIRONINDEX, f)
	return 1
}

func io_input(L *lua_State) int {
	return g_iofile(L, IO_INPUT, charptr("r"))
}

func io_output(L *lua_State) int {
	return g_iofile(L, IO_OUTPUT, charptr("w"))
}

func aux_lines(L *lua_State, idx int, toclose int) {
	lua_pushvalue(L, idx)
	lua_pushboolean(L, toclose) // close/not close file when finished
	lua_pushcclosure(L, lua_CFunction(io_readline), 2)
}

func f_lines(L *lua_State) int {
	tofile(L) // check that it's a valid file file
	aux_lines(L, 1, 0)
	return 1
}

func io_lines(L *lua_State) int {
	if lua_isnoneornil(L, 1) {
		// no arguments?
		// will iterate over default input
		lua_rawgeti(L, LUA_ENVIRONINDEX, IO_INPUT)
		return f_lines(L)
	}
	filename := luaL_checkstring(L, 1)
	pf := newfile(L)
	pf.file = fopen(filename, charptr("r"))
	if pf.file == nil {
		fileerror(L, 1, filename)
	}
	aux_lines(L, lua_gettop(L), 1)
	return 1
}

//
//		 ** {======================================================
//		 ** READ
//		 ** =======================================================
//

func read_number(L *lua_State, f *StreamProxy) int {
	//lua_Number d;
	parms := make([]interface{}, 1)
	parms[0] = float64(0.0)
	if fscanf(f, charptr(LUA_NUMBER_SCAN), parms...) == 1 {
		lua_pushnumber(L, parms[0].(float64))
		return 1
	}
	return 0 // read fails
}

func test_eof(L *lua_State, f *StreamProxy) int {
	c := getc(f)
	ungetc(c, f)
	// Go: the Java source passed a null CharPtr here (as the C original passed
	// NULL); an explicit empty string avoids a nil dereference in luaS_newlstr
	// while pushing the same empty string.
	lua_pushlstring(L, charptr(""), 0)
	if c != EOF {
		return 1
	}
	return 0
}

func read_line(L *lua_State, f *StreamProxy) int {
	b := newLuaL_Buffer()
	luaL_buffinit(L, b)
	for {
		p := luaL_prepbuffer(b)
		if charptr_isEqual(fgets(p, f), nil) {
			// eof?
			luaL_pushresult(b) // close buffer
			if lua_objlen(L, -1) > 0 {
				return 1 // check whether read something
			}
			return 0
		}
		l := strlen(p) //int
		if l == 0 || p.get(l-1) != '\n' {
			luaL_addsize(b, l)
		} else {
			luaL_addsize(b, l-1) // do not include `eol'
			luaL_pushresult(b)   // close buffer
			return 1             // read at least an `eol'
		}
	}
}

func read_chars(L *lua_State, f *StreamProxy, n int64) int { //uint
	var rlen int64 // how much to read  - uint
	var nr int     // number of chars actually read  - uint
	b := newLuaL_Buffer()
	luaL_buffinit(L, b)
	rlen = LUAL_BUFFERSIZE // try to read that much each time
	for {
		p := luaL_prepbuffer(b)
		if rlen > n {
			rlen = n // cannot read more than asked
		}
		nr = fread(p, GetUnmanagedSize(newClassType(TYPE_CHAR)), int(rlen), f) //typeof(char) - uint
		luaL_addsize(b, nr)
		n -= int64(nr) // still have to read `n' chars
		if !(n > 0 && int64(nr) == rlen) {
			break // until end of count or eof
		}
	}
	luaL_pushresult(b) // close buffer
	if n == 0 || lua_objlen(L, -1) > 0 {
		return 1
	}
	return 0
}

func g_read(L *lua_State, f *StreamProxy, first int) int {
	nargs := lua_gettop(L) - 1
	var success int
	var n int
	clearerr(f)
	if nargs == 0 {
		// no arguments?
		success = read_line(L, f)
		n = first + 1 // to return 1 result
	} else {
		// ensure stack space for all results and for auxlib's buffer
		luaL_checkstack(L, nargs+LUA_MINSTACK, charptr("too many arguments"))
		success = 1
		for n = first; nargs != 0 && success != 0; n++ {
			nargs--
			if lua_type(L, n) == LUA_TNUMBER {
				l := lua_tointeger(L, n) //uint - uint
				if l == 0 {
					success = test_eof(L, f)
				} else {
					success = read_chars(L, f, int64(l))
				}
			} else {
				p := lua_tostring(L, n)
				luaL_argcheck(L, charptr_isNotEqual(p, nil) && p.get(0) == '*', n, "invalid option")
				switch p.get(1) {
				case 'n': // number
					success = read_number(L, f)
				case 'l': // line
					success = read_line(L, f)
				case 'a': // file
					read_chars(L, f, int64((^int(0))&0xffffffff)) // read MAX_uint chars  - ~((uint)0
					success = 1                                   // always success
				default:
					return luaL_argerror(L, n, charptr("invalid format"))
				}
			}
		}
	}
	if ferror(f) != 0 {
		return pushresult(L, 0, nil)
	}
	if success == 0 {
		lua_pop(L, 1)  // remove last result
		lua_pushnil(L) // push nil instead
	}
	return n - first
}

func io_read(L *lua_State) int {
	return g_read(L, getiofile(L, IO_INPUT), 1)
}

func f_read(L *lua_State) int {
	return g_read(L, tofile(L), 2)
}

func io_readline(L *lua_State) int {
	f := asFilePtr(lua_touserdata(L, lua_upvalueindex(1))).file
	if f == nil { // file is already closed?
		luaL_error(L, charptr("file is already closed"))
	}
	sucess := read_line(L, f)
	if ferror(f) != 0 {
		return luaL_error(L, charptr("%s"), strerror(errno()))
	}
	if sucess != 0 {
		return 1
	}
	// EOF
	if lua_toboolean(L, lua_upvalueindex(2)) != 0 {
		// generator created file?
		lua_settop(L, 0)
		lua_pushvalue(L, lua_upvalueindex(1))
		aux_close(L) // close it
	}
	return 0
}

// }======================================================

func g_write(L *lua_State, f *StreamProxy, arg int) int {
	nargs := lua_gettop(L) - 1
	status := 1
	for ; nargs != 0; arg++ {
		nargs--
		if lua_type(L, arg) == LUA_TNUMBER {
			// optimization: could be done exactly as for strings
			if status != 0 && fprintf(f, charptr(LUA_NUMBER_FMT), lua_tonumber(L, arg)) > 0 {
				status = 1
			} else {
				status = 0
			}
		} else {
			l := make([]int, 1) //uint
			s := luaL_checklstring(L, arg, l)
			if status != 0 && fwrite(s, GetUnmanagedSize(newClassType(TYPE_CHAR)), l[0], f) == l[0] { //typeof(char)
				status = 1
			} else {
				status = 0
			}
		}
	}
	return pushresult(L, status, nil)
}

func io_write(L *lua_State) int {
	return g_write(L, getiofile(L, IO_OUTPUT), 1)
}

func f_write(L *lua_State) int {
	return g_write(L, tofile(L), 2)
}

func f_seek(L *lua_State) int {
	mode := []int{
		SEEK_SET,
		SEEK_CUR,
		SEEK_END,
	}
	modenames := []*CharPtr{
		charptr("set"),
		charptr("cur"),
		charptr("end"),
		nil,
	}
	f := tofile(L)
	op := luaL_checkoption(L, 2, charptr("cur"), modenames)
	offset := luaL_optlong(L, 3, 0)
	op = fseek(f, offset, mode[op])
	if op != 0 {
		return pushresult(L, 0, nil) // error
	}
	lua_pushinteger(L, ftell(f))
	return 1
}

func f_setvbuf(L *lua_State) int {
	modenames := []*CharPtr{
		charptr("no"),
		charptr("full"),
		charptr("line"),
		nil,
	}
	mode := []int{_IONBF, _IOFBF, _IOLBF}
	f := tofile(L)
	op := luaL_checkoption(L, 2, nil, modenames)
	sz := luaL_optinteger(L, 3, LUAL_BUFFERSIZE) //lua_Integer - Int32
	res := setvbuf(f, nil, mode[op], sz)         //uint
	if res == 0 {
		return pushresult(L, 1, nil)
	}
	return pushresult(L, 0, nil)
}

func io_flush(L *lua_State) int {
	result := 1
	// Go: Java wrapped this in try/catch(java.lang.Exception); StreamProxy.Flush
	// does not report failures, so there is nothing to catch here.
	getiofile(L, IO_OUTPUT).Flush()
	return pushresult(L, result, nil)
}

func f_flush(L *lua_State) int {
	result := 1
	// Go: Java wrapped this in try/catch(java.lang.Exception); StreamProxy.Flush
	// does not report failures, so there is nothing to catch here.
	tofile(L).Flush()
	return pushresult(L, result, nil)
}

var iolib = []*luaL_Reg{
	newLuaL_Reg(charptr("close"), lua_CFunction(io_close)),
	newLuaL_Reg(charptr("flush"), lua_CFunction(io_flush)),
	newLuaL_Reg(charptr("input"), lua_CFunction(io_input)),
	newLuaL_Reg(charptr("lines"), lua_CFunction(io_lines)),
	newLuaL_Reg(charptr("open"), lua_CFunction(io_open)),
	newLuaL_Reg(charptr("output"), lua_CFunction(io_output)),
	newLuaL_Reg(charptr("popen"), lua_CFunction(io_popen)),
	newLuaL_Reg(charptr("read"), lua_CFunction(io_read)),
	newLuaL_Reg(charptr("tmpfile"), lua_CFunction(io_tmpfile)),
	newLuaL_Reg(charptr("type"), lua_CFunction(io_type)),
	newLuaL_Reg(charptr("write"), lua_CFunction(io_write)),
	newLuaL_Reg(nil, nil),
}

var flib = []*luaL_Reg{
	newLuaL_Reg(charptr("close"), lua_CFunction(io_close)),
	newLuaL_Reg(charptr("flush"), lua_CFunction(f_flush)),
	newLuaL_Reg(charptr("lines"), lua_CFunction(f_lines)),
	newLuaL_Reg(charptr("read"), lua_CFunction(f_read)),
	newLuaL_Reg(charptr("seek"), lua_CFunction(f_seek)),
	newLuaL_Reg(charptr("setvbuf"), lua_CFunction(f_setvbuf)),
	newLuaL_Reg(charptr("write"), lua_CFunction(f_write)),
	newLuaL_Reg(charptr("__gc"), lua_CFunction(io_gc)),
	newLuaL_Reg(charptr("__tostring"), lua_CFunction(io_tostring)),
	newLuaL_Reg(nil, nil),
}

func createmeta(L *lua_State) {
	luaL_newmetatable(L, charptr(LUA_FILEHANDLE)) // create metatable for file files
	lua_pushvalue(L, -1)                          // push metatable
	lua_setfield(L, -2, charptr("__index"))       // metatable.__index = metatable
	luaL_register(L, nil, flib)                   // file methods
}

func createstdfile(L *lua_State, f *StreamProxy, k int, fname *CharPtr) {
	newfile(L).file = f
	if k > 0 {
		lua_pushvalue(L, -1)
		lua_rawseti(L, LUA_ENVIRONINDEX, k)
	}
	lua_pushvalue(L, -2) // copy environment
	lua_setfenv(L, -2)   // set it
	lua_setfield(L, -3, fname)
}

func newfenv(L *lua_State, cls lua_CFunction) {
	lua_createtable(L, 0, 1)
	lua_pushcfunction(L, cls)
	lua_setfield(L, -2, charptr("__close"))
}

func luaopen_io(L *lua_State) int {
	createmeta(L)
	// create (private) environment (with fields IO_INPUT, IO_OUTPUT, __close)
	newfenv(L, lua_CFunction(io_fclose))
	lua_replace(L, LUA_ENVIRONINDEX)
	// open library
	luaL_register(L, charptr(LUA_IOLIBNAME), iolib)
	// create (and set) default files
	newfenv(L, lua_CFunction(io_noclose)) // close function for default files
	createstdfile(L, stdin, IO_INPUT, charptr("stdin"))
	createstdfile(L, stdout, IO_OUTPUT, charptr("stdout"))
	createstdfile(L, stderr, 0, charptr("stderr"))
	lua_pop(L, 1) // pop environment for default files
	lua_getfield(L, -1, charptr("popen"))
	newfenv(L, lua_CFunction(io_pclose)) // create environment for 'popen'
	lua_setfenv(L, -2)                   // set fenv for 'popen'
	lua_pop(L, 1)                        // pop 'popen'
	return 1
}
