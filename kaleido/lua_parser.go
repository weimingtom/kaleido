package kaleido

//
// ** $Id: lparser.c,v 2.42.1.3 2007/12/28 15:32:23 roberto Exp $
// ** Lua Parser
// ** See Copyright Notice in lua.h
//

/*
 ** Expression descriptor
 */
// Java's `LuaParser.expkind' enum becomes an integer type with the same
// explicit values (the declaration order is relied upon by `priority').
type expkind int

const (
	VVOID      expkind = 0  /* no value */
	VNIL       expkind = 1  /* */
	VTRUE      expkind = 2  /* */
	VFALSE     expkind = 3  /* */
	VK         expkind = 4  /* info = index of constant in `k' */
	VKNUM      expkind = 5  /* nval = numerical value */
	VLOCAL     expkind = 6  /* info = local register */
	VUPVAL     expkind = 7  /* info = index of upvalue in `upvalues' */
	VGLOBAL    expkind = 8  /* info = index of table; aux = index of global name in `k' */
	VINDEXED   expkind = 9  /* info = table register; aux = index register (or `k') */
	VJMP       expkind = 10 /* info = instruction pc */
	VRELOCABLE expkind = 11 /* info = instruction pc */
	VNONRELOC  expkind = 12 /* info = result register */
	VCALL      expkind = 13 /* info = instruction pc */
	VVARARG    expkind = 14 /* info = instruction pc */
)

func (e expkind) getValue() int {
	return int(e)
}

func expkindToInt(exp expkind) int {
	switch exp {
	case VVOID:
		return 0
	case VNIL:
		return 1
	case VTRUE:
		return 2
	case VFALSE:
		return 3
	case VK:
		return 4
	case VKNUM:
		return 5
	case VLOCAL:
		return 6
	case VUPVAL:
		return 7
	case VGLOBAL:
		return 8
	case VINDEXED:
		return 9
	case VJMP:
		return 10
	case VRELOCABLE:
		return 11
	case VNONRELOC:
		return 12
	case VCALL:
		return 13
	case VVARARG:
		return 14
	}
	panic("expkindToInt error")
}

type expdesc_u_s struct {
	info int
	aux  int
}

func (s *expdesc_u_s) Copy(copy *expdesc_u_s) {
	s.info = copy.info
	s.aux = copy.aux
}

type expdesc_u struct {
	s    expdesc_u_s
	nval float64 /*Double*/ /*lua_Number*/
}

func (u *expdesc_u) Copy(copy *expdesc_u) {
	u.s.Copy(&copy.s)
	u.nval = copy.nval
}

type expdesc struct {
	u expdesc_u

	t int /* patch list of `exit when true' */
	f int /* patch list of `exit when false' */

	k expkind
}

func newExpdesc() *expdesc {
	return &expdesc{k: VVOID}
}

func (e *expdesc) Copy(copy *expdesc) {
	e.k = copy.k
	e.u.Copy(&copy.u)
	e.t = copy.t
	e.f = copy.f
}

type upvaldesc struct {
	k    byte /*Byte*/ /*lu_byte*/
	info byte /*Byte*/ /*lu_byte*/
}

// state needed to generate code for a given function
type FuncState struct {
	f          *Proto       /* current function header */
	h          *Table       /* table to find (and reuse) elements in `k' */
	prev       *FuncState   /* enclosing function */
	ls         *LexState    /* lexical state */
	L          *lua_State   /* copy of the Lua state */
	bl         *BlockCnt    /* chain of current blocks */
	pc         int          /* next position to code (equivalent to `ncode') */
	lasttarget int          /* `pc' of last `jump target' */
	jpc        int          /* list of pending jumps to `pc' */
	freereg    int          /* first free register */
	nk         int          /* number of elements in `k' */
	np         int          /* number of elements in `p' */
	nlocvars   int16        /* number of elements in `locvars' */
	nactvar    byte         /*Byte*/ /*lu_byte*/ /* number of active local variables */
	upvalues   []*upvaldesc /* upvalues */
	actvar     []int        /*ushort[]*/ /* declared-variable stack */
}

func newFuncState() *FuncState {
	fs := &FuncState{}
	fs.upvalues = make([]*upvaldesc, LUAI_MAXUPVALUES)
	for i := 0; i < len(fs.upvalues); i++ {
		fs.upvalues[i] = &upvaldesc{}
	}
	fs.actvar = make([]int, LUAI_MAXVARS) /*ushort*/
	return fs
}

func hasmultret(k expkind) int {
	if k == VCALL || k == VVARARG {
		return 1
	}
	return 0
}

func getlocvar(fs *FuncState, i int) *LocVar {
	return fs.f.locvars[fs.actvar[i]]
}

func luaY_checklimit(fs *FuncState, v int, l int, m *CharPtr) {
	if v > l {
		errorlimit(fs, l, m)
	}
}

/*
** nodes for block list (list of active blocks)
 */
type BlockCnt struct {
	previous    *BlockCnt /* chain */
	breaklist   int       /* list of jumps out of this loop */
	nactvar     byte      /*Byte lu_byte*/ /* # active locals outside the breakable structure */
	upval       byte      /*Byte lu_byte*/ /* true if some variable in the block is an upvalue */
	isbreakable byte      /*Byte lu_byte*/ /* true if `block' is a loop */
}

func anchor_token(ls *LexState) {
	if ls.t.token == TK_NAME || ls.t.token == TK_STRING {
		ts := ls.t.seminfo.ts
		luaX_newstring(ls, getstr(ts), ts.getTsv().len)
	}
}

func error_expected(ls *LexState, token int) {
	luaX_syntaxerror(ls, luaO_pushfstring(ls.L, charptr(getLUA_QS().toString()+" expected"), luaX_token2str(ls, token)))
}

func errorlimit(fs *FuncState, limit int, what *CharPtr) {
	var msg *CharPtr
	if fs.f.linedefined == 0 {
		msg = luaO_pushfstring(fs.L, charptr("main function has more than %d %s"), limit, what)
	} else {
		msg = luaO_pushfstring(fs.L, charptr("function at line %d has more than %d %s"), fs.f.linedefined, limit, what)
	}
	luaX_lexerror(fs.ls, msg, 0)
}

func testnext(ls *LexState, c int) int {
	if ls.t.token == c {
		luaX_next(ls)
		return 1
	}
	return 0
}

func check(ls *LexState, c int) {
	if ls.t.token != c {
		error_expected(ls, c)
	}
}

func checknext(ls *LexState, c int) {
	check(ls, c)
	luaX_next(ls)
}

func check_condition(ls *LexState, c bool, msg *CharPtr) {
	if !c {
		luaX_syntaxerror(ls, msg)
	}
}

func check_match(ls *LexState, what int, who int, where int) {
	if testnext(ls, what) == 0 {
		if where == ls.linenumber {
			error_expected(ls, what)
		} else {
			luaX_syntaxerror(ls, luaO_pushfstring(ls.L, charptr(getLUA_QS().toString()+" expected (to close "+getLUA_QS().toString()+" at line %d)"), luaX_token2str(ls, what), luaX_token2str(ls, who), where))
		}
	}
}

func str_checkname(ls *LexState) *TString {
	check(ls, TK_NAME)
	ts := ls.t.seminfo.ts
	luaX_next(ls)
	return ts
}

func init_exp(e *expdesc, k expkind, i int) {
	e.f = NO_JUMP
	e.t = NO_JUMP
	e.k = k
	e.u.s.info = i
}

func codestring(ls *LexState, e *expdesc, s *TString) {
	init_exp(e, VK, luaK_stringK(ls.fs, s))
}

func checkname(ls *LexState, e *expdesc) {
	codestring(ls, e, str_checkname(ls))
}

func registerlocalvar(ls *LexState, varname *TString) int {
	fs := ls.fs
	f := fs.f
	oldsize := f.sizelocvars
	locvars_ref := make([][]*LocVar, 1)
	locvars_ref[0] = f.locvars
	sizelocvars_ref := make([]int, 1)
	sizelocvars_ref[0] = f.sizelocvars
	luaM_growvector_LocVar(ls.L, locvars_ref, int(fs.nlocvars), sizelocvars_ref, SHRT_MAX, charptr("too many local variables"), newClassType(TYPE_LOCVAR)) //ref - ref
	f.sizelocvars = sizelocvars_ref[0]
	f.locvars = locvars_ref[0]
	for oldsize < f.sizelocvars {
		f.locvars[oldsize].varname = nil
		oldsize++
	}
	f.locvars[int(fs.nlocvars)].varname = varname
	luaC_objbarrier(ls.L, f, varname)
	fs.nlocvars++
	return int(fs.nlocvars) - 1
}

func new_localvarliteral(ls *LexState, v *CharPtr, n int) {
	new_localvar(ls, luaX_newstring(ls, charptr(""+v.toString()), len(v.chars)-1), n) //(uint)
}

func new_localvar(ls *LexState, name *TString, n int) {
	fs := ls.fs
	luaY_checklimit(fs, int(fs.nactvar)+n+1, LUAI_MAXVARS, charptr("local variables"))
	fs.actvar[int(fs.nactvar)+n] = registerlocalvar(ls, name) //ushort
}

func adjustlocalvars(ls *LexState, nvars int) {
	fs := ls.fs
	fs.nactvar = cast_byte(int(fs.nactvar) + nvars)
	for ; nvars != 0; nvars-- {
		getlocvar(fs, int(fs.nactvar)-nvars).startpc = fs.pc
	}
}

func removevars(ls *LexState, tolevel int) {
	fs := ls.fs
	for int(fs.nactvar) > tolevel {
		fs.nactvar--
		getlocvar(fs, int(fs.nactvar)).endpc = fs.pc
	}
}

func indexupvalue(fs *FuncState, name *TString, v *expdesc) int {
	f := fs.f
	oldsize := f.sizeupvalues
	for i := 0; i < int(f.nups); i++ {
		if int(fs.upvalues[i].k) == expkindToInt(v.k) && int(fs.upvalues[i].info) == v.u.s.info {
			lua_assert(f.upvalues[i] == name)
			return i
		}
	}
	// new one
	luaY_checklimit(fs, int(f.nups)+1, LUAI_MAXUPVALUES, charptr("upvalues"))
	upvalues_ref := make([][]*TString, 1)
	upvalues_ref[0] = f.upvalues
	sizeupvalues_ref := make([]int, 1)
	sizeupvalues_ref[0] = f.sizeupvalues
	luaM_growvector_TString(fs.L, upvalues_ref, int(f.nups), sizeupvalues_ref, MAX_INT, charptr(""), newClassType(TYPE_TSTRING)) //ref - ref
	f.sizeupvalues = sizeupvalues_ref[0]
	f.upvalues = upvalues_ref[0]
	for oldsize < f.sizeupvalues {
		f.upvalues[oldsize] = nil
		oldsize++
	}
	f.upvalues[f.nups] = name
	luaC_objbarrier(fs.L, f, name)
	lua_assert(v.k == VLOCAL || v.k == VUPVAL)
	fs.upvalues[f.nups].k = cast_byte(expkindToInt(v.k))
	fs.upvalues[f.nups].info = cast_byte(v.u.s.info)
	f.nups++
	return int(f.nups) - 1
}

func searchvar(fs *FuncState, n *TString) int {
	for i := int(fs.nactvar) - 1; i >= 0; i-- {
		if n == getlocvar(fs, i).varname {
			return i
		}
	}
	return -1 // not found
}

func markupval(fs *FuncState, level int) {
	bl := fs.bl
	for bl != nil && int(bl.nactvar) > level {
		bl = bl.previous
	}
	if bl != nil {
		bl.upval = 1
	}
}

func singlevaraux(fs *FuncState, n *TString, var_ *expdesc, base_ int) expkind {
	if fs == nil {
		// no more levels?
		init_exp(var_, VGLOBAL, NO_REG) // default is global variable
		return VGLOBAL
	}
	v := searchvar(fs, n) // look up at current level
	if v >= 0 {
		init_exp(var_, VLOCAL, v)
		if base_ == 0 {
			markupval(fs, v) // local will be used as an upval
		}
		return VLOCAL
	}
	// not found at current level; try upper one
	if singlevaraux(fs.prev, n, var_, 0) == VGLOBAL {
		return VGLOBAL
	}
	var_.u.s.info = indexupvalue(fs, n, var_) // else was LOCAL or UPVAL
	var_.k = VUPVAL                           // upvalue in this level
	return VUPVAL
}

func singlevar(ls *LexState, var_ *expdesc) {
	varname := str_checkname(ls)
	fs := ls.fs
	if singlevaraux(fs, varname, var_, 1) == VGLOBAL {
		var_.u.s.info = luaK_stringK(fs, varname) // info points to global name
	}
}

func adjust_assign(ls *LexState, nvars int, nexps int, e *expdesc) {
	fs := ls.fs
	extra := nvars - nexps
	if hasmultret(e.k) != 0 {
		extra++ // includes call itself
		if extra < 0 {
			extra = 0
		}
		luaK_setreturns(fs, e, extra) // last exp. provides the difference
		if extra > 1 {
			luaK_reserveregs(fs, extra-1)
		}
	} else {
		if e.k != VVOID {
			luaK_exp2nextreg(fs, e) // close last expression
		}
		if extra > 0 {
			reg := fs.freereg
			luaK_reserveregs(fs, extra)
			luaK_nil(fs, reg, extra)
		}
	}
}

func enterlevel(ls *LexState) {
	ls.L.nCcalls++
	if ls.L.nCcalls > LUAI_MAXCCALLS {
		luaX_lexerror(ls, charptr("chunk has too many syntax levels"), 0)
	}
}

func leavelevel(ls *LexState) {
	ls.L.nCcalls--
}

func enterblock(fs *FuncState, bl *BlockCnt, isbreakable byte) { //lu_byte
	bl.breaklist = NO_JUMP
	bl.isbreakable = isbreakable
	bl.nactvar = fs.nactvar
	bl.upval = 0
	bl.previous = fs.bl
	fs.bl = bl
	lua_assert(fs.freereg == int(fs.nactvar))
}

func leaveblock(fs *FuncState) {
	bl := fs.bl
	fs.bl = bl.previous
	removevars(fs.ls, int(bl.nactvar))
	if bl.upval != 0 {
		luaK_codeABC(fs, OP_CLOSE, int(bl.nactvar), 0, 0)
	}
	// a block either controls scope or breaks (never both)
	lua_assert(bl.isbreakable == 0 || bl.upval == 0)
	lua_assert(bl.nactvar == fs.nactvar)
	fs.freereg = int(fs.nactvar) // free registers
	luaK_patchtohere(fs, bl.breaklist)
}

// Go: renamed from LuaParser.pushclosure(..., FuncState func, ...) because
// `func' is a Go keyword.
func pushclosure(ls *LexState, func_ *FuncState, v *expdesc) {
	fs := ls.fs
	f := fs.f
	oldsize := f.sizep
	p_ref := make([][]*Proto, 1)
	p_ref[0] = f.p
	sizep_ref := make([]int, 1)
	sizep_ref[0] = f.sizep
	luaM_growvector_Proto(ls.L, p_ref, fs.np, sizep_ref, MAXARG_Bx, charptr("constant table overflow"), newClassType(TYPE_PROTO)) //ref - ref
	f.sizep = sizep_ref[0]
	f.p = p_ref[0]
	for oldsize < f.sizep {
		f.p[oldsize] = nil
		oldsize++
	}
	f.p[fs.np] = func_.f
	fs.np++
	luaC_objbarrier(ls.L, f, func_.f)
	init_exp(v, VRELOCABLE, luaK_codeABx(fs, OP_CLOSURE, 0, fs.np-1))
	for i := 0; i < int(func_.f.nups); i++ {
		var o OpCode
		if int(func_.upvalues[i].k) == VLOCAL.getValue() {
			o = OP_MOVE
		} else {
			o = OP_GETUPVAL
		}
		luaK_codeABC(fs, o, 0, int(func_.upvalues[i].info), 0)
	}
}

func open_func(ls *LexState, fs *FuncState) {
	L := ls.L
	f := luaF_newproto(L)
	fs.f = f
	fs.prev = ls.fs // linked list of funcstates
	fs.ls = ls
	fs.L = L
	ls.fs = fs
	fs.pc = 0
	fs.lasttarget = -1
	fs.jpc = NO_JUMP
	fs.freereg = 0
	fs.nk = 0
	fs.np = 0
	fs.nlocvars = 0
	fs.nactvar = 0
	fs.bl = nil
	f.source = ls.source
	f.maxstacksize = 2 // registers 0/1 are always valid
	fs.h = luaH_new(L, 0, 0)
	// anchor table of constants and prototype (to avoid being collected)
	sethvalue2s(L, L.top, fs.h)
	incr_top(L)
	setptvalue2s(L, L.top, f)
	incr_top(L)
}

var lastfunc *Proto

func close_func(ls *LexState) {
	L := ls.L
	fs := ls.fs
	f := fs.f
	lastfunc = f
	removevars(ls, 0)
	luaK_ret(fs, 0, 0) // final return
	code_ref := make([][]int64, 1)
	code_ref[0] = f.code
	luaM_reallocvector_long(L, code_ref, f.sizecode, fs.pc, newClassType(TYPE_LONG)) //, typeof(Instruction) - ref
	f.code = code_ref[0]
	f.sizecode = fs.pc
	lineinfo_ref := make([][]int, 1)
	lineinfo_ref[0] = f.lineinfo
	luaM_reallocvector_int(L, lineinfo_ref, f.sizelineinfo, fs.pc, newClassType(TYPE_INT)) //, typeof(int) - ref
	f.lineinfo = lineinfo_ref[0]
	f.sizelineinfo = fs.pc
	k_ref := make([][]*TValue, 1)
	k_ref[0] = f.k
	luaM_reallocvector_TValue(L, k_ref, f.sizek, fs.nk, newClassType(TYPE_TVALUE)) //, TValue - ref
	f.k = k_ref[0]
	f.sizek = fs.nk
	p_ref := make([][]*Proto, 1)
	p_ref[0] = f.p
	luaM_reallocvector_Proto(L, p_ref, f.sizep, fs.np, newClassType(TYPE_PROTO)) //, Proto - ref
	f.p = p_ref[0]
	f.sizep = fs.np
	for i := 0; i < len(f.p); i++ {
		f.p[i].protos = f.p
		f.p[i].index = i
	}
	locvars_ref := make([][]*LocVar, 1)
	locvars_ref[0] = f.locvars
	luaM_reallocvector_LocVar(L, locvars_ref, f.sizelocvars, int(fs.nlocvars), newClassType(TYPE_LOCVAR)) //, LocVar - ref
	f.locvars = locvars_ref[0]
	f.sizelocvars = int(fs.nlocvars)
	upvalues_ref := make([][]*TString, 1)
	upvalues_ref[0] = f.upvalues
	luaM_reallocvector_TString(L, upvalues_ref, f.sizeupvalues, int(f.nups), newClassType(TYPE_TSTRING)) //, TString - ref
	f.upvalues = upvalues_ref[0]
	f.sizeupvalues = int(f.nups)
	lua_assert(luaG_checkcode(f))
	lua_assert(fs.bl == nil)
	ls.fs = fs.prev
	L.top = tvalue_minus(L.top, 2) // remove table and prototype from the stack
	// last token read was anchored in defunct function; must reanchor it
	if fs != nil {
		anchor_token(ls)
	}
}

func luaY_parser(L *lua_State, z *ZIO, buff *Mbuffer, name *CharPtr) *Proto {
	lexstate := newLexState()
	funcstate := newFuncState()
	lexstate.buff = buff
	luaX_setinput(L, lexstate, z, luaS_new(L, name))
	open_func(lexstate, funcstate)
	funcstate.f.is_vararg = VARARG_ISVARARG // main func. is always vararg
	luaX_next(lexstate)                     // read first token
	chunk(lexstate)
	check(lexstate, TK_EOS)
	close_func(lexstate)
	lua_assert(funcstate.prev == nil)
	lua_assert(funcstate.f.nups == 0)
	lua_assert(lexstate.fs == nil)
	return funcstate.f
}

//============================================================
// GRAMMAR RULES
//============================================================

func field(ls *LexState, v *expdesc) {
	// field . ['.' | ':'] NAME
	fs := ls.fs
	key := newExpdesc()
	luaK_exp2anyreg(fs, v)
	luaX_next(ls) // skip the dot or colon
	checkname(ls, key)
	luaK_indexed(fs, v, key)
}

func yindex(ls *LexState, v *expdesc) {
	// index . '[' expr ']'
	luaX_next(ls) // skip the '['
	expr(ls, v)
	luaK_exp2val(ls.fs, v)
	checknext(ls, ']')
}

// ** {======================================================================
// ** Rules for Constructors
// ** =======================================================================
type ConsControl struct {
	v       *expdesc /* last list item read */
	t       *expdesc /* table descriptor */
	nh      int      /* total number of `record' elements */
	na      int      /* total number of array elements */
	tostore int      /* number of array elements pending to be stored */
}

func newConsControl() *ConsControl {
	return &ConsControl{v: newExpdesc()}
}

func recfield(ls *LexState, cc *ConsControl) {
	// recfield . (NAME | `['exp1`]') = exp1
	fs := ls.fs
	reg := ls.fs.freereg
	key := newExpdesc()
	val := newExpdesc()
	var rkkey int
	if ls.t.token == TK_NAME {
		luaY_checklimit(fs, cc.nh, MAX_INT, charptr("items in a constructor"))
		checkname(ls, key)
	} else { // ls.t.token == '['
		yindex(ls, key)
	}
	cc.nh++
	checknext(ls, '=')
	rkkey = luaK_exp2RK(fs, key)
	expr(ls, val)
	luaK_codeABC(fs, OP_SETTABLE, cc.t.u.s.info, rkkey, luaK_exp2RK(fs, val))
	fs.freereg = reg // free registers
}

func closelistfield(fs *FuncState, cc *ConsControl) {
	if cc.v.k == VVOID {
		return // there is no list item
	}
	luaK_exp2nextreg(fs, cc.v)
	cc.v.k = VVOID
	if cc.tostore == LFIELDS_PER_FLUSH {
		luaK_setlist(fs, cc.t.u.s.info, cc.na, cc.tostore) // flush
		cc.tostore = 0                                     // no more items pending
	}
}

func lastlistfield(fs *FuncState, cc *ConsControl) {
	if cc.tostore == 0 {
		return
	}
	if hasmultret(cc.v.k) != 0 {
		luaK_setmultret(fs, cc.v)
		luaK_setlist(fs, cc.t.u.s.info, cc.na, LUA_MULTRET)
		cc.na-- // do not count last expression (unknown number of elements)
	} else {
		if cc.v.k != VVOID {
			luaK_exp2nextreg(fs, cc.v)
		}
		luaK_setlist(fs, cc.t.u.s.info, cc.na, cc.tostore)
	}
}

func listfield(ls *LexState, cc *ConsControl) {
	expr(ls, cc.v)
	luaY_checklimit(ls.fs, cc.na, MAX_INT, charptr("items in a constructor"))
	cc.na++
	cc.tostore++
}

func constructor(ls *LexState, t *expdesc) {
	// constructor . ??
	fs := ls.fs
	line := ls.linenumber
	pc := luaK_codeABC(fs, OP_NEWTABLE, 0, 0, 0)
	cc := newConsControl()
	cc.na = 0
	cc.nh = 0
	cc.tostore = 0
	cc.t = t
	init_exp(t, VRELOCABLE, pc)
	init_exp(cc.v, VVOID, 0)   // no value (yet)
	luaK_exp2nextreg(ls.fs, t) // fix it at stack top (for gc)
	checknext(ls, '{')
	for {
		lua_assert(cc.v.k == VVOID || cc.tostore > 0)
		if ls.t.token == '}' {
			break
		}
		closelistfield(fs, cc)
		switch ls.t.token {
		case TK_NAME:
			// may be listfields or recfields
			luaX_lookahead(ls)
			if ls.lookahead.token != '=' { // expression?
				listfield(ls, cc)
			} else {
				recfield(ls, cc)
			}
		case '[':
			// constructor_item . recfield
			recfield(ls, cc)
		default:
			// constructor_part . listfield
			listfield(ls, cc)
		}
		if !(testnext(ls, ',') != 0 || testnext(ls, ';') != 0) {
			break
		}
	}
	check_match(ls, '}', '{', line)
	lastlistfield(fs, cc)
	// newInstructionPtrWith is Java's `new LuaCode.InstructionPtr(fs.f.code, pc)'
	SETARG_B(newInstructionPtrWith(fs.f.code, pc), luaO_int2fb(cc.na)) // set initial array size - uint
	SETARG_C(newInstructionPtrWith(fs.f.code, pc), luaO_int2fb(cc.nh)) // set initial table size - uint
}

// }======================================================================

func parlist(ls *LexState) {
	// parlist . [ param { `,' param } ]
	fs := ls.fs
	f := fs.f
	nparams := 0
	f.is_vararg = 0
	if ls.t.token != ')' {
		// is `parlist' not empty?
		for {
			switch ls.t.token {
			case TK_NAME:
				// param . NAME
				new_localvar(ls, str_checkname(ls), nparams)
				nparams++
			case TK_DOTS:
				// param . `...'
				luaX_next(ls)
				///#if LUA_COMPAT_VARARG
				// use `arg' as default name
				new_localvarliteral(ls, charptr("arg"), nparams)
				nparams++
				f.is_vararg = VARARG_HASARG | VARARG_NEEDSARG
				///#endif
				f.is_vararg |= VARARG_ISVARARG
			default:
				luaX_syntaxerror(ls, charptr("<name> or "+LUA_QL("...").toString()+" expected"))
			}
			if !(f.is_vararg == 0 && testnext(ls, ',') != 0) {
				break
			}
		}
	}
	adjustlocalvars(ls, nparams)
	f.numparams = cast_byte(int(fs.nactvar) - (int(f.is_vararg) & VARARG_HASARG))
	luaK_reserveregs(fs, int(fs.nactvar)) // reserve register for parameters
}

func body(ls *LexState, e *expdesc, needself int, line int) {
	// body .  `(' parlist `)' chunk END
	new_fs := newFuncState()
	open_func(ls, new_fs)
	new_fs.f.linedefined = line
	checknext(ls, '(')
	if needself != 0 {
		new_localvarliteral(ls, charptr("self"), 0)
		adjustlocalvars(ls, 1)
	}
	parlist(ls)
	checknext(ls, ')')
	chunk(ls)
	new_fs.f.lastlinedefined = ls.linenumber
	check_match(ls, TK_END, TK_FUNCTION, line)
	close_func(ls)
	pushclosure(ls, new_fs, e)
}

func explist1(ls *LexState, v *expdesc) int {
	// explist1 . expr { `,' expr }
	n := 1 // at least one expression
	expr(ls, v)
	for testnext(ls, ',') != 0 {
		luaK_exp2nextreg(ls.fs, v)
		expr(ls, v)
		n++
	}
	return n
}

func funcargs(ls *LexState, f *expdesc) {
	fs := ls.fs
	args := newExpdesc()
	var base_, nparams int
	line := ls.linenumber
	switch ls.t.token {
	case '(':
		// funcargs . `(' [ explist1 ] `)'
		if line != ls.lastline {
			luaX_syntaxerror(ls, charptr("ambiguous syntax (function call x new statement)"))
		}
		luaX_next(ls)
		if ls.t.token == ')' { // arg list is empty?
			args.k = VVOID
		} else {
			explist1(ls, args)
			luaK_setmultret(fs, args)
		}
		check_match(ls, ')', '(', line)
	case '{':
		// funcargs . constructor
		constructor(ls, args)
	case TK_STRING:
		// funcargs . STRING
		codestring(ls, args, ls.t.seminfo.ts)
		luaX_next(ls) // must use `seminfo' before `next'
	default:
		luaX_syntaxerror(ls, charptr("function arguments expected"))
		return
	}
	lua_assert(f.k == VNONRELOC)
	base_ = f.u.s.info // base_ register for call
	if hasmultret(args.k) != 0 {
		nparams = LUA_MULTRET // open call
	} else {
		if args.k != VVOID {
			luaK_exp2nextreg(fs, args) // close last argument
		}
		nparams = fs.freereg - (base_ + 1)
	}
	init_exp(f, VCALL, luaK_codeABC(fs, OP_CALL, base_, nparams+1, 2))
	luaK_fixline(fs, line)
	fs.freereg = base_ + 1 // call remove function and arguments and leaves
	//									(unless changed) one result
}

//
// ** {======================================================================
// ** Expression parsing
// ** =======================================================================
//

func prefixexp(ls *LexState, v *expdesc) {
	// prefixexp . NAME | '(' expr ')'
	switch ls.t.token {
	case '(':
		line := ls.linenumber
		luaX_next(ls)
		expr(ls, v)
		check_match(ls, ')', '(', line)
		luaK_dischargevars(ls.fs, v)
		return
	case TK_NAME:
		singlevar(ls, v)
		return
	default:
		luaX_syntaxerror(ls, charptr("unexpected symbol"))
		return
	}
}

func primaryexp(ls *LexState, v *expdesc) {
	//             primaryexp .
	//				prefixexp { `.' NAME | `[' exp `]' | `:' NAME funcargs | funcargs }
	fs := ls.fs
	prefixexp(ls, v)
	for {
		switch ls.t.token {
		case '.':
			// field
			field(ls, v)
		case '[':
			// `[' exp1 `]'
			key := newExpdesc()
			luaK_exp2anyreg(fs, v)
			yindex(ls, key)
			luaK_indexed(fs, v, key)
		case ':':
			// `:' NAME funcargs
			key := newExpdesc()
			luaX_next(ls)
			checkname(ls, key)
			luaK_self(fs, v, key)
			funcargs(ls, v)
		case '(', TK_STRING, '{':
			// funcargs
			luaK_exp2nextreg(fs, v)
			funcargs(ls, v)
		default:
			return
		}
	}
}

func simpleexp(ls *LexState, v *expdesc) {
	//             simpleexp . NUMBER | STRING | NIL | true | false | ... |
	//						  constructor | FUNCTION body | primaryexp
	switch ls.t.token {
	case TK_NUMBER:
		init_exp(v, VKNUM, 0)
		v.u.nval = ls.t.seminfo.r
	case TK_STRING:
		codestring(ls, v, ls.t.seminfo.ts)
	case TK_NIL:
		init_exp(v, VNIL, 0)
	case TK_TRUE:
		init_exp(v, VTRUE, 0)
	case TK_FALSE:
		init_exp(v, VFALSE, 0)
	case TK_DOTS:
		// vararg
		fs := ls.fs
		check_condition(ls, fs.f.is_vararg != 0, charptr("cannot use "+LUA_QL("...").toString()+" outside a vararg function"))
		fs.f.is_vararg &= ((byte)((^VARARG_NEEDSARG) & 0xff)) // don't need 'arg' - lu_byte - unchecked
		init_exp(v, VVARARG, luaK_codeABC(fs, OP_VARARG, 0, 1, 0))
	case '{':
		// constructor
		constructor(ls, v)
		return
	case TK_FUNCTION:
		luaX_next(ls)
		body(ls, v, 0, ls.linenumber)
		return
	default:
		primaryexp(ls, v)
		return
	}
	luaX_next(ls)
}

func getunopr(op int) UnOpr {
	switch op {
	case TK_NOT:
		return OPR_NOT
	case '-':
		return OPR_MINUS
	case '#':
		return OPR_LEN
	default:
		return OPR_NOUNOPR
	}
}

func getbinopr(op int) BinOpr {
	switch op {
	case '+':
		return OPR_ADD
	case '-':
		return OPR_SUB
	case '*':
		return OPR_MUL
	case '/':
		return OPR_DIV
	case '%':
		return OPR_MOD
	case '^':
		return OPR_POW
	case TK_CONCAT:
		return OPR_CONCAT
	case TK_NE:
		return OPR_NE
	case TK_EQ:
		return OPR_EQ
	case '<':
		return OPR_LT
	case TK_LE:
		return OPR_LE
	case '>':
		return OPR_GT
	case TK_GE:
		return OPR_GE
	case TK_AND:
		return OPR_AND
	case TK_OR:
		return OPR_OR
	default:
		return OPR_NOBINOPR
	}
}

type priority_ struct {
	left  byte /*Byte*/ /*lu_byte*/ /* left priority for each binary operator */
	right byte /*Byte*/ /*lu_byte*/ /* right priority */
}

// ORDER OPR
// `+' `-' `/' `%'
// power and concat (right associative)
// equality and inequality
// order
// logical (and/or)
var priority = []priority_{
	{6, 6},
	{6, 6},
	{7, 7},
	{7, 7},
	{7, 7},
	{10, 9},
	{5, 4},
	{3, 3},
	{3, 3},
	{3, 3},
	{3, 3},
	{3, 3},
	{3, 3},
	{2, 2},
	{1, 1},
}

const UNARY_PRIORITY = 8 // priority for unary operators

// ** subexpr . (simpleexp | unop subexpr) { binop subexpr }
// ** where `binop' is any binary operator with a priority higher than `limit'
func subexpr(ls *LexState, v *expdesc, limit int) BinOpr { //uint
	enterlevel(ls)
	uop := getunopr(ls.t.token)
	if uop != OPR_NOUNOPR {
		luaX_next(ls)
		subexpr(ls, v, UNARY_PRIORITY)
		luaK_prefix(ls.fs, uop, v)
	} else {
		simpleexp(ls, v)
	}
	// expand while operators have priorities higher than `limit'
	op := getbinopr(ls.t.token)
	for op != OPR_NOBINOPR && int(priority[op.getValue()].left) > limit {
		v2 := newExpdesc()
		luaX_next(ls)
		luaK_infix(ls.fs, op, v)
		// read sub-expression with higher priority
		nextop := subexpr(ls, v2, int(priority[op.getValue()].right))
		luaK_posfix(ls.fs, op, v, v2)
		op = nextop
	}
	leavelevel(ls)
	return op // return first untreated operator
}

func expr(ls *LexState, v *expdesc) {
	subexpr(ls, v, 0)
}

// }====================================================================

//
// ** {======================================================================
// ** Rules for Statements
// ** =======================================================================
//

func block_follow(token int) int {
	switch token {
	case TK_ELSE, TK_ELSEIF, TK_END, TK_UNTIL, TK_EOS:
		return 1
	default:
		return 0
	}
}

func block(ls *LexState) {
	// block . chunk
	fs := ls.fs
	bl := &BlockCnt{}
	enterblock(fs, bl, 0)
	chunk(ls)
	lua_assert(bl.breaklist == NO_JUMP)
	leaveblock(fs)
}

/*
 ** structure to chain all variables in the left-hand side of an
 ** assignment
 */
type LHS_assign struct {
	prev *LHS_assign
	v    *expdesc /* variable (global, local, upvalue, or indexed) */
}

func newLHS_assign() *LHS_assign {
	return &LHS_assign{v: newExpdesc()}
}

// ** check whether, in an assignment to a local variable, the local variable
// ** is needed in a previous assignment (to a table). If so, save original
// ** local value in a safe place and use this safe copy in the previous
// ** assignment.
func check_conflict(ls *LexState, lh *LHS_assign, v *expdesc) {
	fs := ls.fs
	extra := fs.freereg // eventual position to save local variable
	conflict := 0
	for ; lh != nil; lh = lh.prev {
		if lh.v.k == VINDEXED {
			if lh.v.u.s.info == v.u.s.info {
				// conflict?
				conflict = 1
				lh.v.u.s.info = extra // previous assignment will use safe copy
			}
			if lh.v.u.s.aux == v.u.s.info {
				// conflict?
				conflict = 1
				lh.v.u.s.aux = extra // previous assignment will use safe copy
			}
		}
	}
	if conflict != 0 {
		luaK_codeABC(fs, OP_MOVE, fs.freereg, v.u.s.info, 0) // make copy
		luaK_reserveregs(fs, 1)
	}
}

func assignment(ls *LexState, lh *LHS_assign, nvars int) {
	e := newExpdesc()
	check_condition(ls, expkindToInt(VLOCAL) <= expkindToInt(lh.v.k) && expkindToInt(lh.v.k) <= expkindToInt(VINDEXED), charptr("syntax error"))
	if testnext(ls, ',') != 0 {
		// assignment . `,' primaryexp assignment
		nv := newLHS_assign()
		nv.prev = lh
		primaryexp(ls, nv.v)
		if nv.v.k == VLOCAL {
			check_conflict(ls, lh, nv.v)
		}
		luaY_checklimit(ls.fs, nvars, LUAI_MAXCCALLS-ls.L.nCcalls, charptr("variables in assignment"))
		assignment(ls, nv, nvars+1)
	} else {
		// assignment . `=' explist1
		checknext(ls, '=')
		nexps := explist1(ls, e)
		if nexps != nvars {
			adjust_assign(ls, nvars, nexps, e)
			if nexps > nvars {
				ls.fs.freereg -= nexps - nvars // remove extra values
			}
		} else {
			luaK_setoneret(ls.fs, e) // close last expression
			luaK_storevar(ls.fs, lh.v, e)
			return // avoid default
		}
	}
	init_exp(e, VNONRELOC, ls.fs.freereg-1) // default assignment
	luaK_storevar(ls.fs, lh.v, e)
}

func cond(ls *LexState) int {
	// cond . exp
	v := newExpdesc()
	expr(ls, v)      // read condition
	if v.k == VNIL { // `falses' are all equal here
		v.k = VFALSE
	}
	luaK_goiftrue(ls.fs, v)
	return v.f
}

func breakstat(ls *LexState) {
	fs := ls.fs
	bl := fs.bl
	upval := 0
	for bl != nil && bl.isbreakable == 0 {
		upval |= int(bl.upval)
		bl = bl.previous
	}
	if bl == nil {
		luaX_syntaxerror(ls, charptr("no loop to break"))
	}
	if upval != 0 {
		luaK_codeABC(fs, OP_CLOSE, int(bl.nactvar), 0, 0)
	}
	breaklist_ref := make([]int, 1)
	breaklist_ref[0] = bl.breaklist
	luaK_concat(fs, breaklist_ref, luaK_jump(fs)) //ref
	bl.breaklist = breaklist_ref[0]
}

func whilestat(ls *LexState, line int) {
	// whilestat . WHILE cond DO block END
	fs := ls.fs
	var whileinit int
	var condexit int
	bl := &BlockCnt{}
	luaX_next(ls) // skip WHILE
	whileinit = luaK_getlabel(fs)
	condexit = cond(ls)
	enterblock(fs, bl, 1)
	checknext(ls, TK_DO)
	block(ls)
	luaK_patchlist(fs, luaK_jump(fs), whileinit)
	check_match(ls, TK_END, TK_WHILE, line)
	leaveblock(fs)
	luaK_patchtohere(fs, condexit) // false conditions finish the loop
}

func repeatstat(ls *LexState, line int) {
	// repeatstat . REPEAT block UNTIL cond
	var condexit int
	fs := ls.fs
	repeat_init := luaK_getlabel(fs)
	bl1 := &BlockCnt{}
	bl2 := &BlockCnt{}
	enterblock(fs, bl1, 1) // loop block
	enterblock(fs, bl2, 0) // scope block
	luaX_next(ls)          // skip REPEAT
	chunk(ls)
	check_match(ls, TK_UNTIL, TK_REPEAT, line)
	condexit = cond(ls) // read condition (inside scope block)
	if bl2.upval == 0 {
		// no upvalues?
		leaveblock(fs)                               // finish scope
		luaK_patchlist(ls.fs, condexit, repeat_init) // close the loop
	} else {
		// complete semantics when there are upvalues
		breakstat(ls)                                     // if condition then break
		luaK_patchtohere(ls.fs, condexit)                 // else...
		leaveblock(fs)                                    // finish scope...
		luaK_patchlist(ls.fs, luaK_jump(fs), repeat_init) // and repeat
	}
	leaveblock(fs) // finish loop
}

func exp1(ls *LexState) int {
	e := newExpdesc()
	expr(ls, e)
	k := expkindToInt(e.k)
	luaK_exp2nextreg(ls.fs, e)
	return k
}

func forbody(ls *LexState, base_ int, line int, nvars int, isnum int) {
	// forbody . DO block
	bl := &BlockCnt{}
	fs := ls.fs
	var prep, endfor int
	adjustlocalvars(ls, 3) // control variables
	checknext(ls, TK_DO)
	if isnum != 0 {
		prep = luaK_codeAsBx(fs, OP_FORPREP, base_, NO_JUMP)
	} else {
		prep = luaK_jump(fs)
	}
	enterblock(fs, bl, 0) // scope for declared variables
	adjustlocalvars(ls, nvars)
	luaK_reserveregs(fs, nvars)
	block(ls)
	leaveblock(fs) // end of scope for declared variables
	luaK_patchtohere(fs, prep)
	if isnum != 0 {
		endfor = luaK_codeAsBx(fs, OP_FORLOOP, base_, NO_JUMP)
	} else {
		endfor = luaK_codeABC(fs, OP_TFORLOOP, base_, 0, nvars)
	}
	luaK_fixline(fs, line) // pretend that `OP_FOR' starts the loop
	if isnum != 0 {
		luaK_patchlist(fs, endfor, prep+1)
	} else {
		luaK_patchlist(fs, luaK_jump(fs), prep+1)
	}
}

func fornum(ls *LexState, varname *TString, line int) {
	// fornum . NAME = exp1,exp1[,exp1] forbody
	fs := ls.fs
	base_ := fs.freereg
	new_localvarliteral(ls, charptr("(for index)"), 0)
	new_localvarliteral(ls, charptr("(for limit)"), 1)
	new_localvarliteral(ls, charptr("(for step)"), 2)
	new_localvar(ls, varname, 3)
	checknext(ls, '=')
	exp1(ls) // initial value
	checknext(ls, ',')
	exp1(ls) // limit
	if testnext(ls, ',') != 0 {
		exp1(ls) // optional step
	} else {
		// default step = 1
		luaK_codeABx(fs, OP_LOADK, fs.freereg, luaK_numberK(fs, 1))
		luaK_reserveregs(fs, 1)
	}
	forbody(ls, base_, line, 1, 1)
}

func forlist(ls *LexState, indexname *TString) {
	// forlist . NAME {,NAME} IN explist1 forbody
	fs := ls.fs
	e := newExpdesc()
	nvars := 0
	var line int
	base_ := fs.freereg
	// create control variables
	new_localvarliteral(ls, charptr("(for generator)"), nvars)
	nvars++
	new_localvarliteral(ls, charptr("(for state)"), nvars)
	nvars++
	new_localvarliteral(ls, charptr("(for control)"), nvars)
	nvars++
	// create declared variables
	new_localvar(ls, indexname, nvars)
	nvars++
	for testnext(ls, ',') != 0 {
		new_localvar(ls, str_checkname(ls), nvars)
		nvars++
	}
	checknext(ls, TK_IN)
	line = ls.linenumber
	adjust_assign(ls, 3, explist1(ls, e), e)
	luaK_checkstack(fs, 3) // extra space to call generator
	forbody(ls, base_, line, nvars-3, 0)
}

func forstat(ls *LexState, line int) {
	// forstat . FOR (fornum | forlist) END
	fs := ls.fs
	var varname *TString
	bl := &BlockCnt{}
	enterblock(fs, bl, 1)       // scope for loop and control variables
	luaX_next(ls)               // skip `for'
	varname = str_checkname(ls) // first variable name
	switch ls.t.token {
	case '=':
		fornum(ls, varname, line)
	case ',', TK_IN:
		forlist(ls, varname)
	default:
		luaX_syntaxerror(ls, charptr(LUA_QL("=").toString()+" or "+LUA_QL("in").toString()+" expected"))
	}
	check_match(ls, TK_END, TK_FOR, line)
	leaveblock(fs) // loop scope (`break' jumps to this point)
}

func test_then_block(ls *LexState) int {
	// test_then_block . [IF | ELSEIF] cond THEN block
	var condexit int
	luaX_next(ls) // skip IF or ELSEIF
	condexit = cond(ls)
	checknext(ls, TK_THEN)
	block(ls) // `then' part
	return condexit
}

func ifstat(ls *LexState, line int) {
	// ifstat . IF cond THEN block {ELSEIF cond THEN block} [ELSE block] END
	fs := ls.fs
	var flist int
	escapelist := make([]int, 1)
	escapelist[0] = NO_JUMP
	flist = test_then_block(ls) // IF cond THEN block
	for ls.t.token == TK_ELSEIF {
		luaK_concat(fs, escapelist, luaK_jump(fs)) //ref
		luaK_patchtohere(fs, flist)
		flist = test_then_block(ls) // ELSEIF cond THEN block
	}
	if ls.t.token == TK_ELSE {
		luaK_concat(fs, escapelist, luaK_jump(fs)) //ref
		luaK_patchtohere(fs, flist)
		luaX_next(ls) // skip ELSE (after patch, for correct line info)
		block(ls)     // `else' part
	} else {
		luaK_concat(fs, escapelist, flist) //ref
	}
	luaK_patchtohere(fs, escapelist[0])
	check_match(ls, TK_END, TK_IF, line)
}

func localfunc(ls *LexState) {
	v := newExpdesc()
	b := newExpdesc()
	fs := ls.fs
	new_localvar(ls, str_checkname(ls), 0)
	init_exp(v, VLOCAL, fs.freereg)
	luaK_reserveregs(fs, 1)
	adjustlocalvars(ls, 1)
	body(ls, b, 0, ls.linenumber)
	luaK_storevar(fs, v, b)
	// debug information will only see the variable after this point!
	getlocvar(fs, int(fs.nactvar)-1).startpc = fs.pc
}

func localstat(ls *LexState) {
	// stat . LOCAL NAME {`,' NAME} [`=' explist1]
	nvars := 0
	var nexps int
	e := newExpdesc()
	for {
		new_localvar(ls, str_checkname(ls), nvars)
		nvars++
		if !(testnext(ls, ',') != 0) {
			break
		}
	}
	if testnext(ls, '=') != 0 {
		nexps = explist1(ls, e)
	} else {
		e.k = VVOID
		nexps = 0
	}
	adjust_assign(ls, nvars, nexps, e)
	adjustlocalvars(ls, nvars)
}

func funcname(ls *LexState, v *expdesc) int {
	// funcname . NAME {field} [`:' NAME]
	needself := 0
	singlevar(ls, v)
	for ls.t.token == '.' {
		field(ls, v)
	}
	if ls.t.token == ':' {
		needself = 1
		field(ls, v)
	}
	return needself
}

func funcstat(ls *LexState, line int) {
	// funcstat . FUNCTION funcname body
	var needself int
	v := newExpdesc()
	b := newExpdesc()
	luaX_next(ls) // skip FUNCTION
	needself = funcname(ls, v)
	body(ls, b, needself, line)
	luaK_storevar(ls.fs, v, b)
	luaK_fixline(ls.fs, line) // definition `happens' in the first line
}

func exprstat(ls *LexState) {
	// stat . func | assignment
	fs := ls.fs
	v := newLHS_assign()
	primaryexp(ls, v.v)
	if v.v.k == VCALL { // stat. func
		SETARG_C(getcode(fs, v.v), 1) // call statement uses no results
	} else {
		// stat . assignment
		v.prev = nil
		assignment(ls, v, 1)
	}
}

func retstat(ls *LexState) {
	// stat . RETURN explist
	fs := ls.fs
	e := newExpdesc()
	var first, nret int // registers with returned values
	luaX_next(ls)       // skip RETURN
	if block_follow(ls.t.token) != 0 || ls.t.token == ';' {
		first = 0
		nret = 0 // return no values
	} else {
		nret = explist1(ls, e) // optional return values
		if hasmultret(e.k) != 0 {
			luaK_setmultret(fs, e)
			if e.k == VCALL && nret == 1 {
				// tail call?
				SET_OPCODE(getcode(fs, e), OP_TAILCALL)
				lua_assert(GETARG_A_ptr(getcode(fs, e)) == int(fs.nactvar))
			}
			first = int(fs.nactvar)
			nret = LUA_MULTRET // return all values
		} else {
			if nret == 1 { // only one single value?
				first = luaK_exp2anyreg(fs, e)
			} else {
				luaK_exp2nextreg(fs, e) // values must go to the `stack'
				first = int(fs.nactvar) // return all `active' values
				lua_assert(nret == fs.freereg-first)
			}
		}
	}
	luaK_ret(fs, first, nret)
}

func statement(ls *LexState) int {
	line := ls.linenumber // may be needed for error messages
	switch ls.t.token {
	case TK_IF:
		// stat . ifstat
		ifstat(ls, line)
		return 0
	case TK_WHILE:
		// stat . whilestat
		whilestat(ls, line)
		return 0
	case TK_DO:
		// stat . DO block END
		luaX_next(ls) // skip DO
		block(ls)
		check_match(ls, TK_END, TK_DO, line)
		return 0
	case TK_FOR:
		// stat . forstat
		forstat(ls, line)
		return 0
	case TK_REPEAT:
		// stat . repeatstat
		repeatstat(ls, line)
		return 0
	case TK_FUNCTION:
		funcstat(ls, line) // stat. funcstat
		return 0
	case TK_LOCAL:
		// stat . localstat
		luaX_next(ls)                       // skip LOCAL
		if testnext(ls, TK_FUNCTION) != 0 { // local function?
			localfunc(ls)
		} else {
			localstat(ls)
		}
		return 0
	case TK_RETURN:
		// stat . retstat
		retstat(ls)
		return 1 // must be last statement
	case TK_BREAK:
		// stat . breakstat
		luaX_next(ls) // skip BREAK
		breakstat(ls)
		return 1 // must be last statement
	default:
		exprstat(ls)
		return 0 // to avoid warnings
	}
}

func chunk(ls *LexState) {
	// chunk . { stat [`;'] }
	islast := 0
	enterlevel(ls)
	for islast == 0 && block_follow(ls.t.token) == 0 {
		islast = statement(ls)
		testnext(ls, ';')
		lua_assert(int(ls.fs.f.maxstacksize) >= ls.fs.freereg && ls.fs.freereg >= int(ls.fs.nactvar))
		ls.fs.freereg = int(ls.fs.nactvar) // free registers
	}
	leavelevel(ls)
}

// }======================================================================
