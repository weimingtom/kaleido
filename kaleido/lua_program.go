package kaleido

//
// ** $Id: lua.c,v 1.160.1.2 2007/12/28 15:32:23 roberto Exp $
// ** Lua stand-alone interpreter
// ** See Copyright Notice in lua.h
//

// Java's LuaProgram is a namespace class plus two state-holding nested classes:
// its members become package level declarations here (PORTING.md §2).

///#define lua_c

///#include "lua.h"

///#include "lauxlib.h"
///#include "lualib.h"

var globalL *lua_State = nil

var progname = charptr(LUA_PROGNAME)

func lstop(L *lua_State, ar *lua_Debug) {
	lua_sethook(L, nil, 0, 0)
	luaL_error(L, charptr("interrupted!"))
}

// Go: Java's LuaProgram.lstop_delegate is deleted (PORTING.md §6): lstop is
// itself a lua_Hook and is passed directly.

func laction(i int) {
	//signal(i, SIG_DFL); /* if another SIGINT happens before lstop,
	//						  terminate process (default action) */
	lua_sethook(globalL, lstop, LUA_MASKCALL|LUA_MASKRET|LUA_MASKCOUNT, 1)
}

func print_usage() {
	StreamProxyErrorWrite("usage: " + progname.toString() + " [options] [script [args]].\n" + "Available options are:\n" + "  -e stat  execute string " + LUA_QL("stat").toString() + "\n" + "  -l name  require library " + LUA_QL("name").toString() + "\n" + "  -i       enter interactive mode after executing " + LUA_QL("script").toString() + "\n" + "  -v       show version information\n" + "  --       stop handling options\n" + "  -        execute stdin and stop handling options\n")
}

func l_message(pname *CharPtr, msg *CharPtr) {
	if charptr_isNotEqual(pname, nil) {
		fprintf(stderr, charptr("%s: "), pname)
	}
	fprintf(stderr, charptr("%s\n"), msg)
	fflush(stderr)
}

func report(L *lua_State, status int) int {
	if status != 0 && !lua_isnil(L, -1) {
		msg := lua_tostring(L, -1)
		if charptr_isEqual(msg, nil) {
			msg = charptr("(error object is not a string)")
		}
		l_message(progname, msg)
		lua_pop(L, 1)
	}
	return status
}

// Go: Java's traceback_delegate is deleted (PORTING.md §6); lua_pushcfunction
// receives traceback itself.

func traceback(L *lua_State) int {
	if lua_isstring(L, 1) == 0 { // 'message' not a string?
		return 1 // keep it intact
	}
	lua_getfield(L, LUA_GLOBALSINDEX, charptr("debug"))
	if !lua_istable(L, -1) {
		lua_pop(L, 1)
		return 1
	}
	lua_getfield(L, -1, charptr("traceback"))
	if !lua_isfunction(L, -1) {
		lua_pop(L, 2)
		return 1
	}
	lua_pushvalue(L, 1)   // pass error message
	lua_pushinteger(L, 2) // skip this function and traceback
	lua_call(L, 2, 1)     // call debug.traceback
	return 1
}

func docall(L *lua_State, narg int, clear int) int {
	var status int
	base_ := lua_gettop(L) - narg   // function index
	lua_pushcfunction(L, traceback) // push traceback function
	lua_insert(L, base_)            // put it under chunk and args
	//signal(SIGINT, laction);
	nresults := LUA_MULTRET
	if clear != 0 {
		nresults = 0
	}
	status = lua_pcall(L, narg, nresults, base_)
	//signal(SIGINT, SIG_DFL);
	lua_remove(L, base_) // remove traceback function
	// force a complete garbage collection in case of errors
	if status != 0 {
		lua_gc(L, LUA_GCCOLLECT, 0)
	}
	return status
}

func print_version() {
	l_message(nil, charptr(LUA_RELEASE+"  "+LUA_COPYRIGHT))
}

func getargs(L *lua_State, argv []string, n int) int {
	var narg int
	var i int
	argc := len(argv)     // count total number of arguments
	narg = argc - (n + 1) // number of arguments to the script
	luaL_checkstack(L, narg+3, charptr("too many arguments to script"))
	for i = n + 1; i < argc; i++ {
		lua_pushstring(L, charptr(argv[i]))
	}
	lua_createtable(L, narg, n+1)
	for i = 0; i < argc; i++ {
		lua_pushstring(L, charptr(argv[i]))
		lua_rawseti(L, -2, i-n)
	}
	return narg
}

func dofile(L *lua_State, name *CharPtr) int {
	var status int
	if luaL_loadfile(L, name) != 0 || docall(L, 0, 1) != 0 {
		status = 1
	}
	return report(L, status)
}

func dostring(L *lua_State, s *CharPtr, name *CharPtr) int {
	var status int
	if luaL_loadbuffer(L, s, strlen(s), name) != 0 || docall(L, 0, 1) != 0 { //(uint)
		status = 1
	}
	return report(L, status)
}

func dolibrary(L *lua_State, name *CharPtr) int {
	lua_getglobal(L, charptr("require"))
	lua_pushstring(L, name)
	return report(L, docall(L, 1, 1))
}

func get_prompt(L *lua_State, firstline int) *CharPtr {
	var p *CharPtr
	if firstline != 0 {
		lua_getfield(L, LUA_GLOBALSINDEX, charptr("_PROMPT"))
	} else {
		lua_getfield(L, LUA_GLOBALSINDEX, charptr("_PROMPT2"))
	}
	p = lua_tostring(L, -1)
	if charptr_isEqual(p, nil) {
		if firstline != 0 {
			p = charptr(LUA_PROMPT)
		} else {
			p = charptr(LUA_PROMPT2)
		}
	}
	lua_pop(L, 1) // remove global
	return p
}

func incomplete(L *lua_State, status int) int {
	if status == LUA_ERRSYNTAX {
		lmsg := make([]int, 1)            //uint
		msg := lua_tolstring(L, -1, lmsg) //out
		tp := charptr_plus(msg, lmsg[0]-(strlen(LUA_QL("<eof>"))))
		if charptr_isEqual(strstr(msg, LUA_QL("<eof>")), tp) {
			lua_pop(L, 1)
			return 1
		}
	}
	return 0 // else...
}

func pushline(L *lua_State, firstline int) int {
	buffer := charptrBytes(make([]byte, LUA_MAXINPUT))
	b := charptrOf(buffer.chars, buffer.index)
	prmt := get_prompt(L, firstline)
	if !lua_readline(L, b, prmt) {
		return 0 // no input
	}
	l := strlen(b)
	if l > 0 && b.get(l-1) == '\n' { // line ends with newline?
		b.set(l-1, 0) // remove it
	}
	if firstline != 0 && b.get(0) == '=' { // first line starts with `=' ?
		lua_pushfstring(L, charptr("return %s"), charptr_plus(b, 1)) // change it to `return'
	} else {
		lua_pushstring(L, b)
	}
	lua_freeline(L, b)
	return 1
}

func loadline(L *lua_State) int {
	var status int
	lua_settop(L, 0)
	if pushline(L, 1) == 0 {
		return -1 // no input
	}
	for { // repeat until gets a complete line
		status = luaL_loadbuffer(L, lua_tostring(L, 1), lua_strlen(L, 1), charptr("=stdin"))
		if incomplete(L, status) == 0 {
			break // cannot try to add lines?
		}
		if pushline(L, 0) == 0 { // no more input?
			return -1
		}
		lua_pushliteral(L, charptr("\n")) // add a new line...
		lua_insert(L, -2)                 //...between the two lines
		lua_concat(L, 3)                  // join them
	}
	lua_saveline(L, 1)
	lua_remove(L, 1) // remove line
	return status
}

func dotty(L *lua_State) {
	var status int
	oldprogname := progname
	progname = nil
	for {
		status = loadline(L)
		if status == -1 {
			break
		}
		if status == 0 {
			status = docall(L, 0, 0)
		}
		report(L, status)
		if status == 0 && lua_gettop(L) > 0 {
			// any result to print?
			lua_getglobal(L, charptr("print"))
			lua_insert(L, 1)
			if lua_pcall(L, lua_gettop(L)-1, 0, 0) != 0 {
				l_message(progname, lua_pushfstring(L, charptr("error calling "+LUA_QL("print").toString()+" (%s)"), lua_tostring(L, -1)))
			}
		}
	}
	lua_settop(L, 0) // clear stack
	fputs(charptr("\n"), stdout)
	fflush(stdout)
	progname = oldprogname
}

func handle_script(L *lua_State, argv []string, n int) int {
	var status int
	var fname *CharPtr
	narg := getargs(L, argv, n) // collect arguments
	lua_setglobal(L, charptr("arg"))
	fname = charptr(argv[n])
	if strcmp(fname, charptr("-")) == 0 && strcmp(charptr(argv[n-1]), charptr("--")) != 0 {
		fname = nil // stdin
	}
	status = luaL_loadfile(L, fname)
	lua_insert(L, -(narg + 1))
	if status == 0 {
		status = docall(L, narg, 0)
	} else {
		lua_pop(L, narg)
	}
	return report(L, status)
}

// check that argument has no extra characters at the end
///#define notail(x)	{if ((x)[2] != '\0') return -1;}

func collectargs(argv []string, pi []int, pv []int, pe []int) int { //ref - ref - ref
	var i int
	for i = 1; i < len(argv); i++ {
		if charAt(argv[i], 0) != '-' { // not an option?
			return i
		}
		ch := charAt(argv[i], 1)
		switch ch {
		// option
		case '-':
			if len(argv[i]) != 2 {
				return -1
			}
			if (i + 1) >= len(argv) {
				return i + 1
			}
			return 0
		case '\x00':
			return i
		case 'i':
			if len(argv[i]) != 2 {
				return -1
			}
			pi[0] = 1
			if len(argv[i]) != 2 {
				return -1
			}
			pv[0] = 1
		case 'v':
			if len(argv[i]) != 2 {
				return -1
			}
			pv[0] = 1
		case 'e':
			pe[0] = 1
			if len(argv[i]) == 2 {
				i++
				// Java tested `argv[i] == null', which in C is argv[argc]; Go
				// would index out of range, so the bounds test stands in for it.
				if i >= len(argv) {
					return -1
				}
			}
		case 'l':
			if len(argv[i]) == 2 {
				i++
				if i >= len(argv) {
					return -1
				}
			}
		default:
			return -1 // invalid option
		}
	}
	return 0
}

func runargs(L *lua_State, argv []string, n int) int {
	var i int
	for i = 1; i < n; i++ {
		// Java skipped `argv[i] == null' entries; a Go []string has no nil
		// element, so there is nothing to skip here.
		lua_assert(charAt(argv[i], 0) == '-')
		ch := charAt(argv[i], 1)
		switch ch {
		// option
		case 'e':
			chunk := argv[i][2:]
			if chunk == "" {
				i++
				chunk = argv[i]
			}
			lua_assert(chunk != "")
			if dostring(L, charptr(chunk), charptr("=(command line)")) != 0 {
				return 1
			}
		case 'l':
			filename := argv[i][2:]
			if filename == "" {
				i++
				filename = argv[i]
			}
			lua_assert(filename != "")
			if dolibrary(L, charptr(filename)) != 0 {
				return 1 // stop if file fails
			}
		default:
		}
	}
	return 0
}

func handle_luainit(L *lua_State) int {
	init := getenv(charptr(LUA_INIT))
	if charptr_isEqual(init, nil) {
		return 0 // status OK
	} else if init.get(0) == '@' {
		return dofile(L, charptr_plus(init, 1))
	} else {
		return dostring(L, init, charptr("="+LUA_INIT))
	}
}

// Go: Java's LuaProgram.SmainLua is the state bag passed through lua_cpcall;
// `SmainLua' is the exported entry function below, so the state type keeps its
// name in lower case.
type smainLua struct {
	argc   int
	argv   []string
	status int
}

func pmain(L *lua_State) int {
	s := lua_touserdata(L, 1).(*smainLua)
	argv := s.argv
	var script int
	has_i := make([]int, 1)
	has_v := make([]int, 1)
	has_e := make([]int, 1)
	has_i[0] = 0
	has_v[0] = 0
	has_e[0] = 0
	globalL = L
	if len(argv) > 0 && argv[0] != "" {
		progname = charptr(argv[0])
	}
	lua_gc(L, LUA_GCSTOP, 0) // stop collector during initialization
	luaL_openlibs(L)         // open libraries
	lua_gc(L, LUA_GCRESTART, 0)
	s.status = handle_luainit(L)
	if s.status != 0 {
		return 0
	}
	script = collectargs(argv, has_i, has_v, has_e) //ref - ref - ref
	if script < 0 {
		// invalid args?
		print_usage()
		s.status = 1
		return 0
	}
	if has_v[0] != 0 {
		print_version()
	}
	runargsN := s.argc // (script > 0) ? script : s.argc
	if script > 0 {
		runargsN = script
	}
	s.status = runargs(L, argv, runargsN)
	if s.status != 0 {
		return 0
	}
	if script != 0 {
		s.status = handle_script(L, argv, script)
	}
	if s.status != 0 {
		return 0
	}
	if has_i[0] != 0 {
		dotty(L)
	} else if script == 0 && has_e[0] == 0 && has_v[0] == 0 {
		if lua_stdin_is_tty() != 0 {
			print_version()
			dotty(L)
		} else {
			dofile(L, nil) // executes stdin as a file
		}
	}
	return 0
}

// Go: Java's pmain_delegate is deleted (PORTING.md §6); lua_cpcall receives
// pmain itself.

// SmainLua is Java's LuaProgram.MainLua as a plain function: `progname' names
// the interpreter (it shadows the variable above, which the driver sets from
// argv[0]) and `args' is os.Args-shaped, so unlike Java there is no need to
// prepend the executable name.
func SmainLua(progname string, args []string) int {
	argv := args
	if len(argv) == 0 {
		argv = []string{progname}
	}

	var status int
	s := &smainLua{}
	L := lua_open() // create state
	if L == nil {
		l_message(charptr(argv[0]), charptr("cannot create state: not enough memory"))
		return EXIT_FAILURE
	}
	s.argc = len(argv)
	s.argv = argv
	status = lua_cpcall(L, pmain, s)
	report(L, status)
	lua_close(L)
	if status != 0 || s.status != 0 {
		return EXIT_FAILURE
	}
	return EXIT_SUCCESS
}

// MainLua is the exported entry point of the lua interpreter binary.
func MainLua(progname string, args []string) int { return SmainLua(progname, args) }

// MainLuac is the exported entry point of the luac compiler binary.
func MainLuac(progname string, args []string) int { return SmainLuac(progname, args) }

// charAt is Java's String.charAt, except that an index past the end yields 0
// instead of throwing. The Java driver called argv[i].charAt(1) on one-byte
// arguments (e.g. "-"), which throws there; yielding 0 reproduces the C
// original, where a NUL byte in argv[i] is an ordinary test.
func charAt(s string, i int) byte {
	if i < 0 || i >= len(s) {
		return 0
	}
	return s[i]
}
