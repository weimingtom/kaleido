package kaleido

//
// ** $Id: print.c,v 1.55a 2006/05/31 13:30:05 lhf Exp $
// ** print bytecodes
// ** See Copyright Notice in lua.h
//

//using TValue = Lua.TValue;
//using Instruction = System.UInt32;

// Java's LuaPrint is a pure namespace class: all its members become package
// level declarations here (PORTING.md §2).

func luaU_print(f *Proto, full int) {
	PrintFunction(f, full)
}

///#define Sizeof(x)	((int)sizeof(x))
///#define VOID(p)		((const void*)(p))

func PrintString(ts *TString) {
	s := getstr(ts)
	n := ts.getTsv().len //uint
	putchar('"')
	for i := 0; i < n; i++ {
		c := int(s.get(i))
		switch c {
		case '"':
			printf(charptr("\\\""))
		case '\\':
			printf(charptr("\\\\"))
		case '\u0007': //'\a': //FIXME:
			printf(charptr("\\a"))
		case '\b':
			printf(charptr("\\b"))
		case '\f':
			printf(charptr("\\f"))
		case '\n':
			printf(charptr("\\n"))
		case '\r':
			printf(charptr("\\r"))
		case '\t':
			printf(charptr("\\t"))
		case '\u000B': //case '\v': //FIXME:
			printf(charptr("\\v"))
		default:
			if isprint(byte(c)) {
				putchar(byte(c))
			} else {
				printf(charptr("\\%03u"), byte(c))
			}
		}
	}
	putchar('"')
}

func PrintConstant(f *Proto, i int) {
	//const
	o := f.k[i]
	switch ttype(o) {
	case LUA_TNIL:
		printf(charptr("nil"))
	case LUA_TBOOLEAN:
		if bvalue(o) != 0 {
			printf(charptr("true"))
		} else {
			printf(charptr("false"))
		}
	case LUA_TNUMBER:
		printf(charptr(LUA_NUMBER_FMT), nvalue(o))
	case LUA_TSTRING:
		PrintString(rawtsvalue(o))
	default:
		// cannot happen
		printf(charptr("? type=%d"), ttype(o))
	}
}

func PrintCode(f *Proto) {
	code := f.code //Instruction[] - UInt32[]
	n := f.sizecode
	for pc := 0; pc < n; pc++ {
		i := f.code[pc] //Instruction - UInt32
		o := GET_OPCODE(i)
		a := GETARG_A(i)
		b := GETARG_B(i)
		c := GETARG_C(i)
		bx := GETARG_Bx(i)
		sbx := GETARG_sBx(i)
		line := getline(f, pc)
		printf(charptr("\t%d\t"), pc+1)
		if line > 0 {
			printf(charptr("[%d]\t"), line)
		} else {
			printf(charptr("[-]\t"))
		}
		printf(charptr("%-9s\t"), luaP_opnames[o.getValue()])
		switch getOpMode(o) {
		case iABC:
			printf(charptr("%d"), a)
			if getBMode(o) != OpArgN {
				if ISK(b) != 0 {
					printf(charptr(" %d"), -1-INDEXK(b))
				} else {
					printf(charptr(" %d"), b)
				}
			}
			if getCMode(o) != OpArgN {
				if ISK(c) != 0 {
					printf(charptr(" %d"), -1-INDEXK(c))
				} else {
					printf(charptr(" %d"), c)
				}
			}
		case iABx:
			if getBMode(o) == OpArgK {
				printf(charptr("%d %d"), a, -1-bx)
			} else {
				printf(charptr("%d %d"), a, bx)
			}
		case iAsBx:
			if o == OP_JMP {
				printf(charptr("%d"), sbx)
			} else {
				printf(charptr("%d %d"), a, sbx)
			}
		}
		switch o {
		case OP_LOADK:
			printf(charptr("\t; "))
			PrintConstant(f, bx)
		case OP_GETUPVAL, OP_SETUPVAL:
			var uv *CharPtr
			if f.sizeupvalues > 0 {
				uv = getstr(f.upvalues[b])
			} else {
				uv = charptr("-")
			}
			printf(charptr("\t; %s"), uv)
		case OP_GETGLOBAL, OP_SETGLOBAL:
			printf(charptr("\t; %s"), svalue(f.k[bx]))
		case OP_GETTABLE, OP_SELF:
			if ISK(c) != 0 {
				printf(charptr("\t; "))
				PrintConstant(f, INDEXK(c))
			}
		case OP_SETTABLE,
			OP_ADD,
			OP_SUB,
			OP_MUL,
			OP_DIV,
			OP_POW,
			OP_EQ,
			OP_LT,
			OP_LE:
			if ISK(b) != 0 || ISK(c) != 0 {
				printf(charptr("\t; "))
				if ISK(b) != 0 {
					PrintConstant(f, INDEXK(b))
				} else {
					printf(charptr("-"))
				}
				printf(charptr(" "))
				if ISK(c) != 0 {
					PrintConstant(f, INDEXK(c))
				} else {
					printf(charptr("-"))
				}
			}
		case OP_JMP, OP_FORLOOP, OP_FORPREP:
			printf(charptr("\t; to %d"), sbx+pc+2)
		case OP_CLOSURE:
			// Java passed CLib.VOID(f.p[bx]) here; ptrHash emulates the identity
			// hash Java's `%p' printed.
			printf(charptr("\t; %p"), ptrHash(f.p[bx]))
		case OP_SETLIST:
			if c == 0 {
				pc++
				printf(charptr("\t; %d"), int(code[pc]))
			} else {
				printf(charptr("\t; %d"), c)
			}
		}
		printf(charptr("\n"))
	}
}

func SS(x int) string {
	if x == 1 {
		return ""
	}
	return "s"
}

///#define S(x)	x,SS(x)

func PrintHeader(f *Proto) {
	s := getstr(f.source)
	if s.get(0) == '@' || s.get(0) == '=' {
		s = s.next()
	} else if s.get(0) == LUA_SIGNATURE[0] {
		s = charptr("(bstring)")
	} else {
		s = charptr("(string)")
	}
	what := "function" // (f.linedefined == 0) ? "main" : "function"
	if f.linedefined == 0 {
		what = "main"
	}
	// Java passed CLib.VOID(f) for `%p'; ptrHash is its Go emulation.
	printf(charptr("\n%s <%s:%d,%d> (%d Instruction%s, %d bytes at %p)\n"), what, s, f.linedefined, f.lastlinedefined, f.sizecode, SS(f.sizecode), f.sizecode*GetUnmanagedSize(newClassType(TYPE_LONG)), ptrHash(f))
	//typeof(long/*UInt32*//*Instruction*/)
	var vararg string
	if f.is_vararg != 0 {
		vararg = "+"
	}
	printf(charptr("%d%s param%s, %d slot%s, %d upvalue%s, "), int(f.numparams), vararg, SS(int(f.numparams)), int(f.maxstacksize), SS(int(f.maxstacksize)), int(f.nups), SS(int(f.nups)))
	printf(charptr("%d local%s, %d constant%s, %d function%s\n"), f.sizelocvars, SS(f.sizelocvars), f.sizek, SS(f.sizek), f.sizep, SS(f.sizep))
}

func PrintConstants(f *Proto) {
	n := f.sizek
	// Java passed CLib.VOID(f) for `%p'; ptrHash is its Go emulation.
	printf(charptr("constants (%d) for %p:\n"), n, ptrHash(f))
	for i := 0; i < n; i++ {
		printf(charptr("\t%d\t"), i+1)
		PrintConstant(f, i)
		printf(charptr("\n"))
	}
}

func PrintLocals(f *Proto) {
	n := f.sizelocvars
	// Java passed CLib.VOID(f) for `%p'; ptrHash is its Go emulation.
	printf(charptr("locals (%d) for %p:\n"), n, ptrHash(f))
	for i := 0; i < n; i++ {
		printf(charptr("\t%d\t%s\t%d\t%d\n"), i, getstr(f.locvars[i].varname), f.locvars[i].startpc+1, f.locvars[i].endpc+1)
	}
}

func PrintUpvalues(f *Proto) {
	n := f.sizeupvalues
	// Java passed CLib.VOID(f) for `%p'; ptrHash is its Go emulation.
	printf(charptr("upvalues (%d) for %p:\n"), n, ptrHash(f))
	if f.upvalues == nil {
		return
	}
	for i := 0; i < n; i++ {
		printf(charptr("\t%d\t%s\n"), i, getstr(f.upvalues[i]))
	}
}

func PrintFunction(f *Proto, full int) {
	n := f.sizep
	PrintHeader(f)
	PrintCode(f)
	if full != 0 {
		PrintConstants(f)
		PrintLocals(f)
		PrintUpvalues(f)
	}
	for i := 0; i < n; i++ {
		PrintFunction(f.p[i], full)
	}
}
