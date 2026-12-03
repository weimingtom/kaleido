package kaleido

//
// ** $Id: loadlib.c,v 1.52.1.3 2008/08/06 13:29:28 roberto Exp $
// ** Dynamic library loader for Lua
// ** See Copyright Notice in lua.h
// **
// ** This module contains an implementation of loadlib for Unix systems
// ** that have dlfcn, an implementation for Darwin (Mac OS X), an
// ** implementation for Windows, and a stub for other systems.
//

// prefix for open functions in C libraries
const LUA_POF = "luaopen_"

// separator for open functions in C libraries
const LUA_OFSEP = "_"

const LIBPREFIX = "LOADLIB: "

const POF = LUA_POF
const LIB_FAIL = "open"

// error codes for ll_loadfunc
const ERRLIB = 1
const ERRFUNC = 2

// public static void setprogdir(lua_State L) { }

func setprogdir(L *lua_State) {
	buff := charptr(StreamProxyGetCurrentDirectory())
	luaL_gsub(L, lua_tostring(L, -1), charptr(LUA_EXECDIR), buff)
	lua_remove(L, -2) // remove original string
}

///#if LUA_DL_DLOPEN
//	/*
//	 ** {========================================================================
//	 ** This is an implementation of loadlib based on the dlfcn interface.
//	 ** The dlfcn interface is available in Linux, SunOS, Solaris, IRIX, FreeBSD,
//	 ** NetBSD, AIX 4.2, HPUX 11, and  probably most other Unix flavors, at least
//	 ** as an emulation layer on top of native functions.
//	 ** =========================================================================
//	 */
//
//	//#include <dlfcn.h>
//
//	static void ll_unloadlib (void *lib)
//	{
//		dlclose(lib);
//	}
//
//	static void *ll_load (lua_State L, readonly CharPtr path)
//	{
//		void *lib = dlopen(path, RTLD_NOW);
//		if (lib == null)
//		{
//			lua_pushstring(L, dlerror());
//		}
//		return lib;
//	}
//
//	static lua_CFunction ll_sym (lua_State L, void *lib, readonly CharPtr sym)
//	{
//		lua_CFunction f = (lua_CFunction)dlsym(lib, sym);
//		if (f == null)
//		{
//			lua_pushstring(L, dlerror());
//		}
//		return f;
//	}
//
//	/* }====================================================== */
//
//
//
//	//#elif defined(LUA_DL_DLL)
//	/*
//	 ** {======================================================================
//	 ** This is an implementation of loadlib for Windows using native functions.
//	 ** =======================================================================
//	 */
//
//	//#include <windows.h>
//
//
//	//#undef setprogdir
//
//	static void setprogdir (lua_State L)
//	{
//		char buff[MAX_PATH + 1];
//		char *lb;
//		DWORD nsize = sizeof(buff)/GetUnmanagedSize(typeof(char));
//		DWORD n = GetModuleFileNameA(null, buff, nsize);
//		if (n == 0 || n == nsize || (lb = strrchr(buff, '\\')) == null)
//		{
//			luaL_error(L, "unable to get ModuleFileName");
//		}
//		else
//		{
//			*lb = '\0';
//			luaL_gsub(L, lua_tostring(L, -1), LUA_EXECDIR, buff);
//			lua_remove(L, -2);  /* remove original string */
//		}
//	}
//
//	static void pusherror (lua_State L)
//	{
//		int error = GetLastError();
//		char buffer[128];
//		if (FormatMessageA(FORMAT_MESSAGE_IGNORE_INSERTS | FORMAT_MESSAGE_FROM_SYSTEM,
//		                   null, error, 0, buffer, sizeof(buffer), null))
//		{
//			lua_pushstring(L, buffer);
//		}
//		else
//		{
//			lua_pushfstring(L, "system error %d\n", error);
//		}
//	}
//
//	static void ll_unloadlib(void *lib)
//	{
//		FreeLibrary((HINSTANCE)lib);
//	}
//
//	static void *ll_load (lua_State L, readonly CharPtr path)
//	{
//		HINSTANCE lib = LoadLibraryA(path);
//		if (lib == null)
//		{
//			pusherror(L);
//		}
//		return lib;
//	}
//
//	static lua_CFunction ll_sym (lua_State L, void *lib, readonly CharPtr sym)
//	{
//		lua_CFunction f = (lua_CFunction)GetProcAddress((HINSTANCE)lib, sym);
//		if (f == null)
//		{
//			pusherror(L);
//		}
//		return f;
//	}
//
//	/* }====================================================== */
//
//	#elif LUA_DL_DYLD
//	/*
//	 ** {======================================================================
//	 ** Native Mac OS X / Darwin Implementation
//	 ** =======================================================================
//	 */
//
//	//#include <mach-o/dyld.h>
//
//
//	/* Mac appends a `_' before C function names */
//	//#undef POF
//	//#define POF	"_" LUA_POF
//
//	static void pusherror (lua_State L)
//	{
//		CharPtr err_str;
//		CharPtr err_file;
//		NSLinkEditErrors err;
//		int err_num;
//		NSLinkEditError(err, err_num, err_file, err_str);
//		lua_pushstring(L, err_str);
//	}
//
//
//	static CharPtr errorfromcode (NSObjectFileImageReturnCode ret)
//	{
//		switch (ret)
//		{
//			case NSObjectFileImageInappropriateFile:
//				{
//					return "file is not a bundle";
//				}
//			case NSObjectFileImageArch:
//				{
//					return "library is for wrong CPU type";
//				}
//			case NSObjectFileImageFormat:
//				{
//					return "bad format";
//				}
//			case NSObjectFileImageAccess:
//				{
//					return "cannot access file";
//				}
//			case NSObjectFileImageFailure:
//			default:
//				{
//					return "unable to load library";
//				}
//		}
//	}
//
//	static void ll_unloadlib (void *lib)
//	{
//		NSUnLinkModule((NSModule)lib, NSUNLINKMODULE_OPTION_RESET_LAZY_REFERENCES);
//	}
//
//	static void *ll_load (lua_State L, readonly CharPtr path)
//	{
//		NSObjectFileImage img;
//		NSObjectFileImageReturnCode ret;
//		/* this would be a rare case, but prevents crashing if it happens */
//		if(!_dyld_present()) {
//			lua_pushliteral(L, "dyld not present");
//			return null;
//		}
//		ret = NSCreateObjectFileImageFromFile(path, img);
//		if (ret == NSObjectFileImageSuccess) {
//			NSModule mod = NSLinkModule(img, path, NSLINKMODULE_OPTION_PRIVATE |
//			                            NSLINKMODULE_OPTION_RETURN_ON_ERROR);
//			NSDestroyObjectFileImage(img);
//			if (mod == null) pusherror(L);
//			return mod;
//		}
//		lua_pushstring(L, errorfromcode(ret));
//		return null;
//	}
//
//	static lua_CFunction ll_sym (lua_State L, void *lib, readonly CharPtr sym)
//	{
//		NSSymbol nss = NSLookupSymbolInModule((NSModule)lib, sym);
//		if (nss == null)
//		{
//			lua_pushfstring(L, "symbol " + LUA_QS + " not found", sym);
//			return null;
//		}
//		return (lua_CFunction)NSAddressOfSymbol(nss);
//	}
//
//	/* }====================================================== */

///#else
//
//		 ** {======================================================
//		 ** Fallback for other systems
//		 ** =======================================================
//

///#undef LIB_FAIL
///#define LIB_FAIL	"absent"

const DLMSG = "dynamic libraries not enabled; check your Lua installation"

func ll_unloadlib(lib interface{}) {
	//(void)lib;  /* to avoid warnings */
}

func ll_load(L *lua_State, path *CharPtr) interface{} {
	//(void)path;  /* to avoid warnings */
	lua_pushliteral(L, charptr(DLMSG))
	return nil
}

func ll_sym(L *lua_State, lib interface{}, sym *CharPtr) lua_CFunction {
	//(void)lib; (void)sym;  /* to avoid warnings */
	lua_pushliteral(L, charptr(DLMSG))
	return nil
}

// }======================================================

func ll_register(L *lua_State, path *CharPtr) interface{} {
	// todo: the whole usage of plib here is wrong, fix it - mjf
	//void **plib;
	var plib interface{}
	lua_pushfstring(L, charptr("%s%s"), LIBPREFIX, path)
	lua_gettable(L, LUA_REGISTRYINDEX) // check library in registry?
	if !lua_isnil(L, -1) {             // is there an entry?
		plib = lua_touserdata(L, -1)
	} else {
		// no entry yet; create one
		lua_pop(L, 1)
		//plib = lua_newuserdata(L, (uint)Marshal.SizeOf(plib));
		//plib[0] = null;
		luaL_getmetatable(L, charptr("_LOADLIB"))
		lua_setmetatable(L, -2)
		lua_pushfstring(L, charptr("%s%s"), LIBPREFIX, path)
		lua_pushvalue(L, -2)
		lua_settable(L, LUA_REGISTRYINDEX)
	}
	return plib
}

//
//		 ** __gc tag method: calls library's `ll_unloadlib' function with the lib
//		 ** handle
//

func gctm(L *lua_State) int {
	lib := luaL_checkudata(L, 1, charptr("_LOADLIB"))
	if lib != nil {
		ll_unloadlib(lib)
	}
	lib = nil // mark library as closed
	return 0
}

func ll_loadfunc(L *lua_State, path *CharPtr, sym *CharPtr) int {
	reg := ll_register(L, path)
	if reg == nil {
		reg = ll_load(L, path)
	}
	if reg == nil {
		return ERRLIB // unable to load library
	}
	f := ll_sym(L, reg, sym)
	if f == nil {
		return ERRFUNC // unable to find function
	}
	lua_pushcfunction(L, f)
	return 0 // return function
}

func ll_loadlib(L *lua_State) int {
	path := luaL_checkstring(L, 1)
	init := luaL_checkstring(L, 2)
	stat := ll_loadfunc(L, path, init)
	if stat == 0 { // no errors?
		return 1 // return the loaded function
	}
	// error; error message is on stack top
	lua_pushnil(L)
	lua_insert(L, -2)
	if stat == ERRLIB {
		lua_pushstring(L, charptr(LIB_FAIL))
	} else {
		lua_pushstring(L, charptr("init"))
	}
	return 3 // return nil, error message, and where
}

//
//		 ** {======================================================
//		 ** 'require' function
//		 ** =======================================================
//

func readable(filename *CharPtr) int {
	f := fopen(filename, charptr("r")) // try to open file
	if f == nil {                      // open failed
		return 0
	}
	fclose(f)
	return 1
}

func pushnexttemplate(L *lua_State, path *CharPtr) *CharPtr {
	var l *CharPtr
	for path.get(0) == LUA_PATHSEP[0] {
		path = path.next() // skip separators
	}
	// Go: Java's '\0' is not a legal Go rune escape; compare against 0.
	if path.get(0) == 0 {
		return nil // no more templates
	}
	l = strchr(path, LUA_PATHSEP[0]) // find next separator
	if charptr_isEqual(l, nil) {
		l = charptr_plus(path, strlen(path))
	}
	lua_pushlstring(L, path, charptr_minus_ptr(l, path)) // template  - (uint)
	return l
}

func findfile(L *lua_State, name *CharPtr, pname *CharPtr) *CharPtr {
	name = luaL_gsub(L, name, charptr("."), charptr(LUA_DIRSEP))
	lua_getfield(L, LUA_ENVIRONINDEX, pname)
	path := lua_tostring(L, -1)
	if charptr_isEqual(path, nil) {
		luaL_error(L, charptr(LUA_QL("package.%s").toString()+" must be a string"), pname)
	}
	lua_pushliteral(L, charptr("")) // error accumulator
	for {
		path = pushnexttemplate(L, path)
		if charptr_isEqual(path, nil) {
			break // no more templates
		}
		filename := luaL_gsub(L, lua_tostring(L, -1), charptr(LUA_PATH_MARK), name)
		lua_remove(L, -2)            // remove path template
		if readable(filename) != 0 { // does file exist and is readable?
			return filename // return that file name
		}
		lua_pushfstring(L, charptr("\n\tno file "+getLUA_QS().toString()), filename)
		lua_remove(L, -2) // remove file name
		lua_concat(L, 2)  // add entry to possible error message
	}
	return nil // not found
}

func loaderror(L *lua_State, filename *CharPtr) {
	luaL_error(L, charptr("error loading module "+getLUA_QS().toString()+" from file "+getLUA_QS().toString()+":\n\t%s"), lua_tostring(L, 1), filename, lua_tostring(L, -1))
}

func loader_Lua(L *lua_State) int {
	name := luaL_checkstring(L, 1)
	filename := findfile(L, name, charptr("path"))
	if charptr_isEqual(filename, nil) {
		return 1 // library not found in this path
	}
	if luaL_loadfile(L, filename) != 0 {
		loaderror(L, filename)
	}
	return 1 // library loaded successfully
}

func mkfuncname(L *lua_State, modname *CharPtr) *CharPtr {
	mark := strchr(modname, LUA_IGMARK[0])
	if charptr_isNotEqual(mark, nil) {
		modname = charptr_plus(mark, 1)
	}
	funcname := luaL_gsub(L, modname, charptr("."), charptr(LUA_OFSEP))
	funcname = lua_pushfstring(L, charptr(POF+"%s"), funcname)
	lua_remove(L, -2) // remove 'gsub' result
	return funcname
}

func loader_C(L *lua_State) int {
	name := luaL_checkstring(L, 1)
	filename := findfile(L, name, charptr("cpath"))
	if charptr_isEqual(filename, nil) {
		return 1 // library not found in this path
	}
	funcname := mkfuncname(L, name)
	if ll_loadfunc(L, filename, funcname) != 0 {
		loaderror(L, filename)
	}
	return 1 // library loaded successfully
}

func loader_Croot(L *lua_State) int {
	name := luaL_checkstring(L, 1)
	p := strchr(name, '.')
	if charptr_isEqual(p, nil) {
		return 0 // is root
	}
	lua_pushlstring(L, name, charptr_minus_ptr(p, name)) //(uint)
	filename := findfile(L, lua_tostring(L, -1), charptr("cpath"))
	if charptr_isEqual(filename, nil) {
		return 1 // root not found
	}
	funcname := mkfuncname(L, name)
	if stat := ll_loadfunc(L, filename, funcname); stat != 0 {
		if stat != ERRFUNC {
			loaderror(L, filename) // real error
		}
		lua_pushfstring(L, charptr("\n\tno module "+getLUA_QS().toString()+" in file "+getLUA_QS().toString()), name, filename)
		return 1 // function not found
	}
	return 1
}

func loader_preload(L *lua_State) int {
	name := luaL_checkstring(L, 1)
	lua_getfield(L, LUA_ENVIRONINDEX, charptr("preload"))
	if !lua_istable(L, -1) {
		luaL_error(L, charptr(LUA_QL("package.preload").toString()+" must be a table"))
	}
	lua_getfield(L, -1, name)
	if lua_isnil(L, -1) { // not found?
		lua_pushfstring(L, charptr("\n\tno field package.preload['%s']"), name)
	}
	return 1
}

// Go: `new Object()' identity token. Java compared userdata by reference; a
// pointer to a non-zero-sized struct gives the same uniqueness in Go (a
// zero-sized allocation may legally share its address with other allocations).
var sentinel = &struct{ id int }{}

func ll_require(L *lua_State) int {
	name := luaL_checkstring(L, 1)
	lua_settop(L, 1) // _LOADED table will be at index 2
	lua_getfield(L, LUA_REGISTRYINDEX, charptr("_LOADED"))
	lua_getfield(L, 2, name)
	if lua_toboolean(L, -1) != 0 {
		// is it there?
		if lua_touserdata(L, -1) == sentinel { // check loops
			luaL_error(L, charptr("loop or previous error loading module "+getLUA_QS().toString()), name)
		}
		return 1 // package is already loaded
	}
	// else must load it; iterate over available loaders
	lua_getfield(L, LUA_ENVIRONINDEX, charptr("loaders"))
	if !lua_istable(L, -1) {
		luaL_error(L, charptr(LUA_QL("package.loaders").toString()+" must be a table"))
	}
	lua_pushliteral(L, charptr("")) // error message accumulator
	for i := 1; ; i++ {
		lua_rawgeti(L, -2, i) // get a loader
		if lua_isnil(L, -1) {
			luaL_error(L, charptr("module "+getLUA_QS().toString()+" not found:%s"), name, lua_tostring(L, -2))
		}
		lua_pushstring(L, name)
		lua_call(L, 1, 1)          // call it
		if lua_isfunction(L, -1) { // did it find module?
			break // module loaded successfully
		} else if lua_isstring(L, -1) != 0 { // loader returned error message?
			lua_concat(L, 2) // accumulate it
		} else {
			lua_pop(L, 1)
		}
	}
	lua_pushlightuserdata(L, sentinel)
	lua_setfield(L, 2, name) // _LOADED[name] = sentinel
	lua_pushstring(L, name)  // pass name as argument to module
	lua_call(L, 1, 1)        // run loaded module
	if !lua_isnil(L, -1) {   // non-nil return?
		lua_setfield(L, 2, name) // _LOADED[name] = returned value
	}
	lua_getfield(L, 2, name)
	if lua_touserdata(L, -1) == sentinel {
		// module did not set a value?
		lua_pushboolean(L, 1)    // use true as result
		lua_pushvalue(L, -1)     // extra copy to be returned
		lua_setfield(L, 2, name) // _LOADED[name] = true
	}
	return 1
}

// }======================================================

//
//		 ** {======================================================
//		 ** 'module' function
//		 ** =======================================================
//

func setfenv(L *lua_State) {
	ar := newLuaDebug()
	if lua_getstack(L, 1, ar) == 0 || lua_getinfo(L, charptr("f"), ar) == 0 || lua_iscfunction(L, -1) { // get calling function
		luaL_error(L, charptr(LUA_QL("module").toString()+" not called from a Lua function"))
	}
	lua_pushvalue(L, -2)
	lua_setfenv(L, -2)
	lua_pop(L, 1)
}

func dooptions(L *lua_State, n int) {
	for i := 2; i <= n; i++ {
		lua_pushvalue(L, i)  // get option (a function)
		lua_pushvalue(L, -2) // module
		lua_call(L, 1, 0)
	}
}

func modinit(L *lua_State, modname *CharPtr) {
	lua_pushvalue(L, -1)
	lua_setfield(L, -2, charptr("_M")) // module._M = module
	lua_pushstring(L, modname)
	lua_setfield(L, -2, charptr("_NAME"))
	dot := strrchr(modname, '.') // look for last dot in module name
	if charptr_isEqual(dot, nil) {
		dot = modname
	} else {
		dot = dot.next()
	}
	// set _PACKAGE as package name (full module name minus last part)
	lua_pushlstring(L, modname, charptr_minus_ptr(dot, modname)) //(uint)
	lua_setfield(L, -2, charptr("_PACKAGE"))
}

func ll_module(L *lua_State) int {
	modname := luaL_checkstring(L, 1)
	loaded := lua_gettop(L) + 1 // index of _LOADED table
	lua_getfield(L, LUA_REGISTRYINDEX, charptr("_LOADED"))
	lua_getfield(L, loaded, modname) // get _LOADED[modname]
	if !lua_istable(L, -1) {
		// not found?
		lua_pop(L, 1) // remove previous result
		// try global variable (and create one if it does not exist)
		if charptr_isNotEqual(luaL_findtable(L, LUA_GLOBALSINDEX, modname, 1), nil) {
			return luaL_error(L, charptr("name conflict for module "+getLUA_QS().toString()), modname)
		}
		lua_pushvalue(L, -1)
		lua_setfield(L, loaded, modname) // _LOADED[modname] = new table
	}
	// check whether table already has a _NAME field
	lua_getfield(L, -1, charptr("_NAME"))
	if !lua_isnil(L, -1) { // is table an initialized module?
		lua_pop(L, 1)
	} else {
		// no; initialize it
		lua_pop(L, 1)
		modinit(L, modname)
	}
	lua_pushvalue(L, -1)
	setfenv(L)
	dooptions(L, loaded-1)
	return 0
}

func ll_seeall(L *lua_State) int {
	luaL_checktype(L, 1, LUA_TTABLE)
	if lua_getmetatable(L, 1) == 0 {
		lua_createtable(L, 0, 1) // create new metatable
		lua_pushvalue(L, -1)
		lua_setmetatable(L, 1)
	}
	lua_pushvalue(L, LUA_GLOBALSINDEX)
	lua_setfield(L, -2, charptr("__index")) // mt.__index = _G
	return 0
}

// }======================================================

// auxiliary mark (for internal use)
// Go: Java wrote String.format("%1$s", (char)1), i.e. a one-byte marker.
const AUXMARK = "\x01"

func setpath(L *lua_State, fieldname *CharPtr, envname *CharPtr, def *CharPtr) {
	path := getenv(envname)
	if charptr_isEqual(path, nil) { // no environment variable?
		lua_pushstring(L, def) // use default
	} else {
		// replace ";;" by ";AUXMARK;" and then AUXMARK by default path
		path = luaL_gsub(L, path, charptr(LUA_PATHSEP+LUA_PATHSEP), charptr(LUA_PATHSEP+AUXMARK+LUA_PATHSEP))
		luaL_gsub(L, path, charptr(AUXMARK), def)
		lua_remove(L, -2)
	}
	setprogdir(L)
	lua_setfield(L, -2, fieldname)
}

var pk_funcs = []*luaL_Reg{
	newLuaL_Reg(charptr("loadlib"), lua_CFunction(ll_loadlib)),
	newLuaL_Reg(charptr("seeall"), lua_CFunction(ll_seeall)),
	newLuaL_Reg(nil, nil),
}

var ll_funcs = []*luaL_Reg{
	newLuaL_Reg(charptr("module"), lua_CFunction(ll_module)),
	newLuaL_Reg(charptr("require"), lua_CFunction(ll_require)),
	newLuaL_Reg(nil, nil),
}

var loaders = []lua_CFunction{lua_CFunction(loader_preload), lua_CFunction(loader_Lua), lua_CFunction(loader_C), lua_CFunction(loader_Croot), nil}

func luaopen_package(L *lua_State) int {
	var i int
	// create new type _LOADLIB
	luaL_newmetatable(L, charptr("_LOADLIB"))
	lua_pushcfunction(L, lua_CFunction(gctm))
	lua_setfield(L, -2, charptr("__gc"))
	// create `package' table
	luaL_register(L, charptr(LUA_LOADLIBNAME), pk_funcs)
	///#if LUA_COMPAT_LOADLIB
	//			lua_getfield(L, -1, "loadlib");
	//			lua_setfield(L, LUA_GLOBALSINDEX, "loadlib");
	///#endif
	lua_pushvalue(L, -1)
	lua_replace(L, LUA_ENVIRONINDEX)
	// create `loaders' table
	lua_createtable(L, 0, len(loaders)-1)
	// fill it with pre-defined loaders
	for i = 0; loaders[i] != nil; i++ {
		lua_pushcfunction(L, loaders[i])
		lua_rawseti(L, -2, i+1)
	}
	lua_setfield(L, -2, charptr("loaders"))                                      // put it in field `loaders'
	setpath(L, charptr("path"), charptr(LUA_PATH), charptr(LUA_PATH_DEFAULT))    // set field `path'
	setpath(L, charptr("cpath"), charptr(LUA_CPATH), charptr(LUA_CPATH_DEFAULT)) // set field `cpath'
	// store config information
	lua_pushliteral(L, charptr(LUA_DIRSEP+"\n"+LUA_PATHSEP+"\n"+LUA_PATH_MARK+"\n"+LUA_EXECDIR+"\n"+LUA_IGMARK))
	lua_setfield(L, -2, charptr("config"))
	// set field `loaded'
	luaL_findtable(L, LUA_REGISTRYINDEX, charptr("_LOADED"), 2)
	lua_setfield(L, -2, charptr("loaded"))
	// set field `preload'
	lua_newtable(L)
	lua_setfield(L, -2, charptr("preload"))
	lua_pushvalue(L, LUA_GLOBALSINDEX)
	luaL_register(L, nil, ll_funcs) // open lib into global table
	lua_pop(L, 1)
	return 1 // return 'package' table
}
