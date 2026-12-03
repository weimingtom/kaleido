package kaleido

import "os"

//
// ** $Id: luac.c,v 1.54 2006/06/02 17:37:11 lhf Exp $
// ** Lua compiler (saves bytecodes to files; also list bytecodes)
// ** See Copyright Notice in lua.h
//

//using Instruction = System.UInt32;

///#include <errno.h>
///#include <stdio.h>
///#include <stdlib.h>
///#include <string.h>

///#define luac_c
///#define LUA_CORE

///#include "lua.h"
///#include "lauxlib.h"

///#include "ldo.h"
///#include "lfunc.h"
///#include "lmem.h"
///#include "lobject.h"
///#include "lopcodes.h"
///#include "lstring.h"
///#include "lundump.h"

// Java's LuacProgram is a namespace class: its static members become package
// level declarations here (PORTING.md §2). `progname' would collide with the
// interpreter's variable in lua_program.go, so it is spelled `luac_progname'.

var PROGNAME = charptr("luac")                     // default program name
var OUTPUT = charptr(PROGNAME.toString() + ".out") // default output file

var listing = 0              // list bytecodes?
var dumping = 1              // dump bytecodes?
var stripping = 0            // strip debug information?
var Output = OUTPUT          // default output file name
var output = Output          // actual output file name
var luac_progname = PROGNAME // actual program name

func fatal(message *CharPtr) {
	fprintf(stderr, charptr("%s: %s\n"), luac_progname, message)
	os.Exit(EXIT_FAILURE)
}

func cannot(what *CharPtr) {
	fprintf(stderr, charptr("%s: cannot %s %s: %s\n"), luac_progname, what, output, strerror(errno()))
	os.Exit(EXIT_FAILURE)
}

func usage(message *CharPtr) {
	if message.get(0) == '-' {
		fprintf(stderr, charptr("%s: unrecognized option "+getLUA_QS().toString()+"\n"), luac_progname, message)
	} else {
		fprintf(stderr, charptr("%s: %s\n"), luac_progname, message)
	}
	fprintf(stderr, charptr("usage: %s [options] [filenames].\n"+"Available options are:\n"+"  -        process stdin\n"+"  -l       list\n"+"  -o name  output to file "+LUA_QL("name").toString()+" (default is \"%s\")\n"+"  -p       parse only\n"+"  -s       strip debug information\n"+"  -v       show version information\n"+"  --       stop handling options\n"), luac_progname, Output)
	os.Exit(EXIT_FAILURE)
}

///#define	IS(s)	(strcmp(argv[i],s)==0)

func doargs(argc int, argv []string) int {
	var i int
	version := 0
	if len(argv) > 0 && argv[0] != "" {
		luac_progname = charptr(argv[0])
	}
	for i = 1; i < argc; i++ {
		if charAt(argv[i], 0) != '-' { // end of options; keep it
			break
		} else if strcmp(charptr(argv[i]), charptr("--")) == 0 { // end of options; skip it
			i++
			if version != 0 {
				version++
			}
			break
		} else if strcmp(charptr(argv[i]), charptr("-")) == 0 { // end of options; use stdin
			break
		} else if strcmp(charptr(argv[i]), charptr("-l")) == 0 { // list
			listing++
		} else if strcmp(charptr(argv[i]), charptr("-o")) == 0 { // output file
			i++
			// C tested `argv[i] == NULL' here (the option was the last
			// argument); Go must not index past the end.
			if i >= argc {
				usage(charptr(LUA_QL("-o").toString() + " needs argument"))
			}
			output = charptr(argv[i])
			if charptr_isEqual(output, nil) || output.get(0) == 0 {
				usage(charptr(LUA_QL("-o").toString() + " needs argument"))
			}
			if strcmp(charptr(argv[i]), charptr("-")) == 0 {
				output = nil
			}
		} else if strcmp(charptr(argv[i]), charptr("-p")) == 0 { // parse only
			dumping = 0
		} else if strcmp(charptr(argv[i]), charptr("-s")) == 0 { // strip debug information
			stripping = 1
		} else if strcmp(charptr(argv[i]), charptr("-v")) == 0 { // show version
			version++
		} else { // unknown option
			usage(charptr(argv[i]))
		}
	}
	if i == argc && (listing != 0 || dumping == 0) {
		dumping = 0
		i--
		argv[i] = Output.toString()
	}
	if version != 0 {
		printf(charptr("%s  %s\n"), LUA_RELEASE, LUA_COPYRIGHT)
		if version == argc-1 {
			os.Exit(EXIT_SUCCESS)
		}
	}
	return i
}

func toproto(L *lua_State, i int) *Proto {
	return clvalue(tvalue_plus(L.top, i)).l.p
}

func combine(L *lua_State, n int) *Proto {
	if n == 1 {
		return toproto(L, -1)
	} else {
		var i, pc int
		f := luaF_newproto(L)
		setptvalue2s(L, L.top, f)
		incr_top(L)
		f.source = luaS_newliteral(L, charptr("=("+PROGNAME.toString()+")"))
		f.maxstacksize = 1
		pc = 2*n + 1
		//UInt32[]
		//Instruction[]
		//UInt32
		//Instruction
		f.code = luaM_newvector_long(L, pc, newClassType(TYPE_LONG))
		f.sizecode = pc
		f.p = luaM_newvector_Proto(L, n, newClassType(TYPE_PROTO))
		f.sizep = n
		pc = 0
		for i = 0; i < n; i++ {
			f.p[i] = toproto(L, i-n-1)
			f.code[pc] = int64(CREATE_ABx(OP_CLOSURE, 0, i)) //uint
			pc++
			f.code[pc] = int64(CREATE_ABC(OP_CALL, 0, 1, 1)) //uint
			pc++
		}
		f.code[pc] = int64(CREATE_ABC(OP_RETURN, 0, 1, 0)) //uint
		pc++
		return f
	}
}

//FIXME:StreamProxy/*object*/ u

// Go: Java's LuacProgram.writer is spelled `luac_writer' because lua_str_lib.go
// already declares a package level `writer' with the same shape.
func luac_writer(L *lua_State, p *CharPtr, size int, u interface{}) int { //uint
	//UNUSED(L);
	if fwrite(p, size, 1, u.(*StreamProxy)) != 1 && size != 0 {
		return 1
	}
	return 0
}

// Go: Java's writer_delegate is deleted (PORTING.md §6); luaU_dump receives
// luac_writer itself.

// Go: Java's LuacProgram.SmainLuac is the state bag passed through lua_cpcall;
// `SmainLuac' is the exported entry function, so the state type is lower case.
type smainLuac struct {
	argc   int
	argv   []string
	status int
}

func luac_pmain(L *lua_State) int {
	s := lua_touserdata(L, 1).(*smainLuac)
	argc := s.argc
	argv := s.argv
	var f *Proto
	var i int
	if lua_checkstack(L, argc) == 0 {
		fatal(charptr("too many input files"))
	}
	for i = 0; i < argc; i++ {
		var filename *CharPtr
		if strcmp(charptr(argv[i]), charptr("-")) == 0 {
			filename = nil
		} else {
			filename = charptr(argv[i])
		}
		if luaL_loadfile(L, filename) != 0 {
			fatal(lua_tostring(L, -1))
		}
	}
	f = combine(L, argc)
	if listing != 0 {
		full := 0 // (listing > 1) ? 1 : 0
		if listing > 1 {
			full = 1
		}
		luaU_print(f, full)
	}
	if dumping != 0 {
		var D *StreamProxy
		if charptr_isEqual(output, nil) {
			D = stdout
		} else {
			D = fopen(output, charptr("wb"))
		}
		if D == nil {
			cannot(charptr("open"))
		}
		lua_lock(L)
		luaU_dump(L, f, lua_Writer(luac_writer), D, stripping)
		lua_unlock(L)
		if ferror(D) != 0 {
			cannot(charptr("write"))
		}
		if fclose(D) != 0 {
			cannot(charptr("close"))
		}
	}
	return 0
}

// Go: Java's pmain_delegate is deleted (PORTING.md §6); lua_cpcall receives
// luac_pmain itself.

// SmainLuac is Java's LuacProgram.MainLuac as a plain function: `progname'
// names the compiler (it is only the default, since doargs renames it from
// argv[0]) and `args' is os.Args-shaped, so unlike Java there is no need to
// prepend the executable name.
func SmainLuac(progname string, args []string) int {
	argv := args
	if len(argv) == 0 {
		argv = []string{progname}
	}

	var L *lua_State
	s := &smainLuac{}
	argc := len(argv)
	i := doargs(argc, argv)
	// Java rebuilt the remaining argument list with a broken index computation
	// (it allocated len-i slots but copied the last i entries, which throws for
	// every ordinary command line); the intent, and what the C original does
	// with `argv += i', is to drop the options that were just parsed.
	argv = argv[i:]
	argc -= i
	if argc <= 0 {
		usage(charptr("no input files given"))
	}
	L = lua_open()
	if L == nil {
		fatal(charptr("not enough memory for state"))
	}
	s.argc = argc
	s.argv = argv
	if lua_cpcall(L, luac_pmain, s) != 0 {
		fatal(lua_tostring(L, -1))
	}
	lua_close(L)
	return EXIT_SUCCESS
}
