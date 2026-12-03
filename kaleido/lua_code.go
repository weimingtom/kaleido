package kaleido

import "math"

//
// ** $Id: lcode.c,v 2.25.1.3 2007/12/28 15:32:23 roberto Exp $
// ** Code generator for Lua
// ** See Copyright Notice in lua.h
//

//using TValue = Lua.TValue;
//using lua_Number = System.Double;
//using Instruction = System.UInt32;

// The Java source is a namespace class (LuaCode); as required by the porting
// contract its members are package-level declarations here.
//
// InstructionPtr emulates the C `Instruction *' (and the Java
// LuaCode.InstructionPtr) that points into a `Instruction[]': it carries the
// instruction array (Go slice, exactly like the Java array reference) plus the
// current index. Java's Instruction is a `long' holding a UInt32, so the element
// type is int64 and every bit mask stays exactly as the Java source has it.
type InstructionPtr struct {
	codes []int64 /*UInt32[]*/ /*Instruction[]*/
	pc    int
}

func newInstructionPtr() *InstructionPtr {
	return &InstructionPtr{codes: nil, pc: -1}
}

// newInstructionPtrWith is the Java constructor InstructionPtr(long[] codes, int pc).
func newInstructionPtrWith(codes []int64, pc int) *InstructionPtr {
	return &InstructionPtr{codes: codes, pc: pc}
}

// instructionptr_Assign is Java's static InstructionPtr.Assign (reached through
// the type, so it gets the typeprefix per the porting contract).
func instructionptr_Assign(ptr *InstructionPtr) *InstructionPtr {
	if ptr == nil {
		return nil
	}
	return newInstructionPtrWith(ptr.codes, ptr.pc)
}

// UInt32/*Instruction*/ this[int index]
func (i *InstructionPtr) get(index int) int64 {
	return i.codes[i.pc+index]
}

func (i *InstructionPtr) set(index int, val int64) {
	i.codes[i.pc+index] = val
}

// instructionptr_inc is Java's static InstructionPtr.inc (a `ref' parameter in
// Java, so it takes the single-element slice idiom here).
func instructionptr_inc(ptr []*InstructionPtr) *InstructionPtr {
	result := newInstructionPtrWith(ptr[0].codes, ptr[0].pc)
	ptr[0].pc++
	return result
}

// instructionptr_dec is Java's static InstructionPtr.dec.
func instructionptr_dec(ptr []*InstructionPtr) *InstructionPtr {
	result := newInstructionPtrWith(ptr[0].codes, ptr[0].pc)
	ptr[0].pc--
	return result
}

// sameInstructionCodes is Java's `p1.codes == p2.codes': a comparison of the two
// array references (Go slices cannot be compared with `==', so the backing
// arrays are compared through their first element, like sameNodeSlice does).
func sameInstructionCodes(a []int64, b []int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return &a[0] == &b[0]
}

// operator <
func instructionptr_lessThan(p1 *InstructionPtr, p2 *InstructionPtr) bool {
	Assert(sameInstructionCodes(p1.codes, p2.codes))
	return p1.pc < p2.pc
}

// operator >
func instructionptr_greaterThan(p1 *InstructionPtr, p2 *InstructionPtr) bool {
	Assert(sameInstructionCodes(p1.codes, p2.codes))
	return p1.pc > p2.pc
}

// operator <=
func instructionptr_lessEqual(p1 *InstructionPtr, p2 *InstructionPtr) bool {
	Assert(sameInstructionCodes(p1.codes, p2.codes))
	// The Java source compares with `<` (not `<=`) here; kept verbatim.
	return p1.pc < p2.pc
}

// operator >=
func instructionptr_greaterEqual(p1 *InstructionPtr, p2 *InstructionPtr) bool {
	Assert(sameInstructionCodes(p1.codes, p2.codes))
	// The Java source compares with `>` (not `>=`) here; kept verbatim.
	return p1.pc > p2.pc
}

// ** Marks the end of a patch list. It is an invalid value both as an absolute
// ** address, and as a list link (would link an element to itself).
const NO_JUMP = (-1)

/*
 ** grep "ORDER OPR" if you change these enums
 */
type BinOpr int

const (
	OPR_ADD BinOpr = iota
	OPR_SUB
	OPR_MUL
	OPR_DIV
	OPR_MOD
	OPR_POW
	OPR_CONCAT
	OPR_NE
	OPR_EQ
	OPR_LT
	OPR_LE
	OPR_GT
	OPR_GE
	OPR_AND
	OPR_OR
	OPR_NOBINOPR
)

func (o BinOpr) getValue() int {
	return int(o)
}

// BinOprforValue is Java's BinOpr.forValue.
func BinOprforValue(value int) BinOpr {
	return BinOpr(value)
}

type UnOpr int

const (
	OPR_MINUS UnOpr = iota
	OPR_NOT
	OPR_LEN
	OPR_NOUNOPR
)

func (o UnOpr) getValue() int {
	return int(o)
}

// UnOprforValue is Java's UnOpr.forValue.
func UnOprforValue(value int) UnOpr {
	return UnOpr(value)
}

func getcode(fs *FuncState, e *expdesc) *InstructionPtr {
	return newInstructionPtrWith(fs.f.code, e.u.s.info)
}

func luaK_codeAsBx(fs *FuncState, o OpCode, A int, sBx int) int {
	return luaK_codeABx(fs, o, A, sBx+MAXARG_sBx)
}

func luaK_setmultret(fs *FuncState, e *expdesc) {
	luaK_setreturns(fs, e, LUA_MULTRET)
}

func hasjumps(e *expdesc) bool {
	return e.t != e.f
}

func isnumeral(e *expdesc) int {
	if e.k == VKNUM && e.t == NO_JUMP && e.f == NO_JUMP {
		return 1
	}
	return 0
}

func luaK_nil(fs *FuncState, from int, n int) {
	var previous *InstructionPtr
	if fs.pc > fs.lasttarget {
		// no jumps to current position?
		if fs.pc == 0 {
			// function start?
			if from >= int(fs.nactvar) {
				return // positions are already clean
			}
		} else {
			previous = newInstructionPtrWith(fs.f.code, fs.pc-1)
			if GET_OPCODE_ptr(previous) == OP_LOADNIL {
				pfrom := GETARG_A_ptr(previous)
				pto := GETARG_B_ptr(previous)
				if pfrom <= from && from <= pto+1 {
					// can connect both?
					if from+n-1 > pto {
						SETARG_B(previous, from+n-1)
					}
					return
				}
			}
		}
	}
	luaK_codeABC(fs, OP_LOADNIL, from, from+n-1, 0) // else no optimization
}

func luaK_jump(fs *FuncState) int {
	jpc := fs.jpc // save list of jumps to here
	j := make([]int, 1)
	j[0] = 0
	fs.jpc = NO_JUMP
	j[0] = luaK_codeAsBx(fs, OP_JMP, 0, NO_JUMP)
	luaK_concat(fs, j, jpc) // keep them on hold  - ref
	return j[0]
}

func luaK_ret(fs *FuncState, first int, nret int) {
	luaK_codeABC(fs, OP_RETURN, first, nret+1, 0)
}

func condjump(fs *FuncState, op OpCode, A int, B int, C int) int {
	luaK_codeABC(fs, op, A, B, C)
	return luaK_jump(fs)
}

func fixjump(fs *FuncState, pc int, dest int) {
	jmp := newInstructionPtrWith(fs.f.code, pc)
	offset := dest - (pc + 1)
	lua_assert(dest != NO_JUMP)
	if math.Abs(float64(offset)) > float64(MAXARG_sBx) {
		luaX_syntaxerror(fs.ls, charptr("control structure too long"))
	}
	SETARG_sBx(jmp, offset)
}

// ** returns current `pc' and marks it as a jump target (to avoid wrong
// ** optimizations with consecutive instructions not in the same basic block).
func luaK_getlabel(fs *FuncState) int {
	fs.lasttarget = fs.pc
	return fs.pc
}

func getjump(fs *FuncState, pc int) int {
	offset := GETARG_sBx(fs.f.code[pc])
	if offset == NO_JUMP { // point to itself represents end of list
		return NO_JUMP // end of list
	} else {
		return (pc + 1) + offset // turn offset into absolute position
	}
}

func getjumpcontrol(fs *FuncState, pc int) *InstructionPtr {
	pi := newInstructionPtrWith(fs.f.code, pc)
	if pc >= 1 && (testTMode(GET_OPCODE(pi.get(-1))) != 0) {
		return newInstructionPtrWith(pi.codes, pi.pc-1)
	} else {
		return newInstructionPtrWith(pi.codes, pi.pc)
	}
}

// ** check whether list has any jump that do not produce a value
// ** (or produce an inverted value)
func need_value(fs *FuncState, list int) int {
	for ; list != NO_JUMP; list = getjump(fs, list) {
		i := getjumpcontrol(fs, list)
		if GET_OPCODE(i.get(0)) != OP_TESTSET {
			return 1
		}
	}
	return 0 // not found
}

func patchtestreg(fs *FuncState, node int, reg int) int {
	i := getjumpcontrol(fs, node)
	if GET_OPCODE(i.get(0)) != OP_TESTSET {
		return 0 // cannot patch other instructions
	}
	if reg != NO_REG && reg != GETARG_B(i.get(0)) {
		SETARG_A(i, reg)
	} else { // no register to put value or register already has the value
		i.set(0, int64(CREATE_ABC(OP_TEST, GETARG_B(i.get(0)), 0, GETARG_C(i.get(0)))&0xffffffff)) //uint
	}

	return 1
}

func removevalues(fs *FuncState, list int) {
	for ; list != NO_JUMP; list = getjump(fs, list) {
		patchtestreg(fs, list, NO_REG)
	}
}

func patchlistaux(fs *FuncState, list int, vtarget int, reg int, dtarget int) {
	for list != NO_JUMP {
		next := getjump(fs, list)
		if patchtestreg(fs, list, reg) != 0 {
			fixjump(fs, list, vtarget)
		} else {
			fixjump(fs, list, dtarget) // jump to default target
		}
		list = next
	}
}

func dischargejpc(fs *FuncState) {
	patchlistaux(fs, fs.jpc, fs.pc, NO_REG, fs.pc)
	fs.jpc = NO_JUMP
}

func luaK_patchlist(fs *FuncState, list int, target int) {
	if target == fs.pc {
		luaK_patchtohere(fs, list)
	} else {
		lua_assert(target < fs.pc)
		patchlistaux(fs, list, target, NO_REG, target)
	}
}

func luaK_patchtohere(fs *FuncState, list int) {
	luaK_getlabel(fs)
	jpc_ref := make([]int, 1)
	jpc_ref[0] = fs.jpc
	luaK_concat(fs, jpc_ref, list) //ref
	fs.jpc = jpc_ref[0]
}

func luaK_concat(fs *FuncState, l1 []int, l2 int) { //ref
	if l2 == NO_JUMP {
		return
	} else if l1[0] == NO_JUMP {
		l1[0] = l2
	} else {
		list := l1[0]
		next := getjump(fs, list)
		for next != NO_JUMP { // find last element
			list = next
			next = getjump(fs, list)
		}
		fixjump(fs, list, l2)
	}
}

func luaK_checkstack(fs *FuncState, n int) {
	newstack := fs.freereg + n
	if newstack > int(fs.f.maxstacksize) {
		if newstack >= MAXSTACK {
			luaX_syntaxerror(fs.ls, charptr("function or expression too complex"))
		}
		fs.f.maxstacksize = cast_byte(newstack)
	}
}

func luaK_reserveregs(fs *FuncState, n int) {
	luaK_checkstack(fs, n)
	fs.freereg += n
}

func freereg(fs *FuncState, reg int) {
	if ISK(reg) == 0 && reg >= int(fs.nactvar) {
		fs.freereg--
		lua_assert(reg == fs.freereg)
	}
}

func freeexp(fs *FuncState, e *expdesc) {
	if e.k == VNONRELOC {
		freereg(fs, e.u.s.info)
	}
}

func addk(fs *FuncState, k *TValue, v *TValue) int {
	L := fs.L
	idx := luaH_set(L, fs.h, k)
	f := fs.f
	oldsize := f.sizek
	if ttisnumber(idx) {
		lua_assert(luaO_rawequalObj(f.k[cast_int(nvalue(idx))], v) != 0)
		return cast_int(nvalue(idx))
	} else {
		// constant not found; create a new entry
		setnvalue(idx, cast_num(fs.nk))
		k_ref := make([][]*TValue, 1)
		k_ref[0] = f.k
		sizek_ref := make([]int, 1)
		sizek_ref[0] = f.sizek
		luaM_growvector_TValue(L, k_ref, fs.nk, sizek_ref, MAXARG_Bx, charptr("constant table overflow"), newClassType(TYPE_TVALUE)) //ref - ref
		f.sizek = sizek_ref[0]
		f.k = k_ref[0]
		for oldsize < f.sizek {
			setnilvalue(f.k[oldsize])
			oldsize++
		}
		setobj(L, f.k[fs.nk], v)
		luaC_barrier(L, f.GCObjectPtr(), v)
		nk := fs.nk
		fs.nk++
		return nk
	}
}

func luaK_stringK(fs *FuncState, s *TString) int {
	o := newTValue()
	setsvalue(fs.L, o, s.GCObjectPtr())
	return addk(fs, o, o)
}

func luaK_numberK(fs *FuncState, r float64) int { //lua_Number
	o := newTValue()
	setnvalue(o, r)
	return addk(fs, o, o)
}

func boolK(fs *FuncState, b int) int {
	o := newTValue()
	setbvalue(o, b)
	return addk(fs, o, o)
}

func nilK(fs *FuncState) int {
	k := newTValue()
	v := newTValue()
	setnilvalue(v)
	// cannot use nil as key; instead use table itself to represent nil
	sethvalue(fs.L, k, fs.h)
	return addk(fs, k, v)
}

func luaK_setreturns(fs *FuncState, e *expdesc, nresults int) {
	if e.k == VCALL {
		// expression is an open function call?
		SETARG_C(getcode(fs, e), nresults+1)
	} else if e.k == VVARARG {
		SETARG_B(getcode(fs, e), nresults+1)
		SETARG_A(getcode(fs, e), fs.freereg)
		luaK_reserveregs(fs, 1)
	}
}

func luaK_setoneret(fs *FuncState, e *expdesc) {
	if e.k == VCALL {
		// expression is an open function call?
		e.k = VNONRELOC
		e.u.s.info = GETARG_A_ptr(getcode(fs, e))
	} else if e.k == VVARARG {
		SETARG_B(getcode(fs, e), 2)
		e.k = VRELOCABLE // can relocate its simple result
	}
}

func luaK_dischargevars(fs *FuncState, e *expdesc) {
	switch e.k {
	case VLOCAL:
		{
			e.k = VNONRELOC
		}
	case VUPVAL:
		{
			e.u.s.info = luaK_codeABC(fs, OP_GETUPVAL, 0, e.u.s.info, 0)
			e.k = VRELOCABLE
		}
	case VGLOBAL:
		{
			e.u.s.info = luaK_codeABx(fs, OP_GETGLOBAL, 0, e.u.s.info)
			e.k = VRELOCABLE
		}
	case VINDEXED:
		{
			freereg(fs, e.u.s.aux)
			freereg(fs, e.u.s.info)
			e.u.s.info = luaK_codeABC(fs, OP_GETTABLE, 0, e.u.s.info, e.u.s.aux)
			e.k = VRELOCABLE
		}
	case VVARARG:
		fallthrough
	case VCALL:
		{
			luaK_setoneret(fs, e)
		}
	default:
		{
			// there is one value available (somewhere)
		}
	}
}

func code_label(fs *FuncState, A int, b int, jump int) int {
	luaK_getlabel(fs) // those instructions may be jump targets
	return luaK_codeABC(fs, OP_LOADBOOL, A, b, jump)
}

func discharge2reg(fs *FuncState, e *expdesc, reg int) {
	luaK_dischargevars(fs, e)
	switch e.k {
	case VNIL:
		{
			luaK_nil(fs, reg, 1)
		}
	case VFALSE:
		fallthrough
	case VTRUE:
		{
			b := 0
			if e.k == VTRUE {
				b = 1
			}
			luaK_codeABC(fs, OP_LOADBOOL, reg, b, 0)
		}
	case VK:
		{
			luaK_codeABx(fs, OP_LOADK, reg, e.u.s.info)
		}
	case VKNUM:
		{
			luaK_codeABx(fs, OP_LOADK, reg, luaK_numberK(fs, e.u.nval))
		}
	case VRELOCABLE:
		{
			pc := getcode(fs, e)
			SETARG_A(pc, reg)
		}
	case VNONRELOC:
		{
			if reg != e.u.s.info {
				luaK_codeABC(fs, OP_MOVE, reg, e.u.s.info, 0)
			}
		}
	default:
		{
			lua_assert(e.k == VVOID || e.k == VJMP)
			return // nothing to do...
		}
	}
	e.u.s.info = reg
	e.k = VNONRELOC
}

func discharge2anyreg(fs *FuncState, e *expdesc) {
	if e.k != VNONRELOC {
		luaK_reserveregs(fs, 1)
		discharge2reg(fs, e, fs.freereg-1)
	}
}

func exp2reg(fs *FuncState, e *expdesc, reg int) {
	discharge2reg(fs, e, reg)
	if e.k == VJMP {
		t_ref := make([]int, 1)
		t_ref[0] = e.t
		luaK_concat(fs, t_ref, e.u.s.info) // put this jump in `t' list  - ref
		e.t = t_ref[0]
	}
	if hasjumps(e) {
		var final_ int // position after whole expression
		p_f := NO_JUMP // position of an eventual LOAD false
		p_t := NO_JUMP // position of an eventual LOAD true
		if need_value(fs, e.t) != 0 || need_value(fs, e.f) != 0 {
			fj := NO_JUMP
			if e.k != VJMP {
				fj = luaK_jump(fs)
			}
			p_f = code_label(fs, reg, 0, 1)
			p_t = code_label(fs, reg, 1, 0)
			luaK_patchtohere(fs, fj)
		}
		final_ = luaK_getlabel(fs)
		patchlistaux(fs, e.f, final_, reg, p_f)
		patchlistaux(fs, e.t, final_, reg, p_t)
	}
	e.f = NO_JUMP
	e.t = NO_JUMP
	e.u.s.info = reg
	e.k = VNONRELOC
}

func luaK_exp2nextreg(fs *FuncState, e *expdesc) {
	luaK_dischargevars(fs, e)
	freeexp(fs, e)
	luaK_reserveregs(fs, 1)
	exp2reg(fs, e, fs.freereg-1)
}

func luaK_exp2anyreg(fs *FuncState, e *expdesc) int {
	luaK_dischargevars(fs, e)
	if e.k == VNONRELOC {
		if !hasjumps(e) {
			return e.u.s.info // exp is already in a register
		}
		if e.u.s.info >= int(fs.nactvar) {
			// reg. is not a local?
			exp2reg(fs, e, e.u.s.info) // put value on it
			return e.u.s.info
		}
	}
	luaK_exp2nextreg(fs, e) // default
	return e.u.s.info
}

func luaK_exp2val(fs *FuncState, e *expdesc) {
	if hasjumps(e) {
		luaK_exp2anyreg(fs, e)
	} else {
		luaK_dischargevars(fs, e)
	}
}

func luaK_exp2RK(fs *FuncState, e *expdesc) int {
	luaK_exp2val(fs, e)
	switch e.k {
	case VKNUM, VTRUE, VFALSE, VNIL:
		{
			if fs.nk <= MAXINDEXRK {
				// constant fit in RK operand?
				if e.k == VNIL {
					e.u.s.info = nilK(fs)
				} else if e.k == VKNUM {
					e.u.s.info = luaK_numberK(fs, e.u.nval)
				} else if e.k == VTRUE {
					e.u.s.info = boolK(fs, 1)
				} else {
					e.u.s.info = boolK(fs, 0)
				}
				e.k = VK
				return RKASK(e.u.s.info)
			}
		}
	case VK:
		{
			if e.u.s.info <= MAXINDEXRK { // constant fit in argC?
				return RKASK(e.u.s.info)
			}
		}
	default:
		{
		}
	}
	// not a constant in the right range: put it in a register
	return luaK_exp2anyreg(fs, e)
}

func luaK_storevar(fs *FuncState, var_ *expdesc, ex *expdesc) {
	// Go: the Java parameter is named `var`, a Go keyword, hence `var_'.
	switch var_.k {
	case VLOCAL:
		{
			freeexp(fs, ex)
			exp2reg(fs, ex, var_.u.s.info)
			return
		}
	case VUPVAL:
		{
			e := luaK_exp2anyreg(fs, ex)
			luaK_codeABC(fs, OP_SETUPVAL, e, var_.u.s.info, 0)
		}
	case VGLOBAL:
		{
			e := luaK_exp2anyreg(fs, ex)
			luaK_codeABx(fs, OP_SETGLOBAL, e, var_.u.s.info)
		}
	case VINDEXED:
		{
			e := luaK_exp2RK(fs, ex)
			luaK_codeABC(fs, OP_SETTABLE, var_.u.s.info, var_.u.s.aux, e)
		}
	default:
		{
			lua_assert(0) // invalid var kind to store
		}
	}
	freeexp(fs, ex)
}

func luaK_self(fs *FuncState, e *expdesc, key *expdesc) {
	// Go: the Java local is named `func', a Go keyword, hence `func_'.
	var func_ int
	luaK_exp2anyreg(fs, e)
	freeexp(fs, e)
	func_ = fs.freereg
	luaK_reserveregs(fs, 2)
	luaK_codeABC(fs, OP_SELF, func_, e.u.s.info, luaK_exp2RK(fs, key))
	freeexp(fs, key)
	e.u.s.info = func_
	e.k = VNONRELOC
}

func invertjump(fs *FuncState, e *expdesc) {
	pc := getjumpcontrol(fs, e.u.s.info)
	lua_assert(testTMode(GET_OPCODE(pc.get(0))) != 0 && GET_OPCODE(pc.get(0)) != OP_TESTSET && GET_OPCODE(pc.get(0)) != OP_TEST)
	cond := 0
	if GETARG_A(pc.get(0)) == 0 {
		cond = 1
	}
	SETARG_A(pc, cond)
}

func jumponcond(fs *FuncState, e *expdesc, cond int) int {
	if e.k == VRELOCABLE {
		ie := getcode(fs, e)
		if GET_OPCODE_ptr(ie) == OP_NOT {
			fs.pc-- // remove previous OP_NOT
			c := 0
			if cond == 0 {
				c = 1
			}
			return condjump(fs, OP_TEST, GETARG_B_ptr(ie), 0, c)
		}
		// else go through
	}
	discharge2anyreg(fs, e)
	freeexp(fs, e)
	return condjump(fs, OP_TESTSET, NO_REG, e.u.s.info, cond)
}

func luaK_goiftrue(fs *FuncState, e *expdesc) {
	var pc int // pc of last jump
	luaK_dischargevars(fs, e)
	switch e.k {
	case VK, VKNUM, VTRUE:
		{
			pc = NO_JUMP // always true; do nothing
		}
	case VFALSE:
		{
			pc = luaK_jump(fs) // always jump
		}
	case VJMP:
		{
			invertjump(fs, e)
			pc = e.u.s.info
		}
	default:
		{
			pc = jumponcond(fs, e, 0)
		}
	}
	f_ref := make([]int, 1)
	f_ref[0] = e.f
	luaK_concat(fs, f_ref, pc) // insert last jump in `f' list  - ref
	e.f = f_ref[0]
	luaK_patchtohere(fs, e.t)
	e.t = NO_JUMP
}

func luaK_goiffalse(fs *FuncState, e *expdesc) {
	var pc int // pc of last jump
	luaK_dischargevars(fs, e)
	switch e.k {
	case VNIL, VFALSE:
		{
			pc = NO_JUMP // always false; do nothing
		}
	case VTRUE:
		{
			pc = luaK_jump(fs) // always jump
		}
	case VJMP:
		{
			pc = e.u.s.info
		}
	default:
		{
			pc = jumponcond(fs, e, 1)
		}
	}
	t_ref := make([]int, 1)
	t_ref[0] = e.t
	luaK_concat(fs, t_ref, pc) // insert last jump in `t' list  - ref
	e.t = t_ref[0]
	luaK_patchtohere(fs, e.f)
	e.f = NO_JUMP
}

func codenot(fs *FuncState, e *expdesc) {
	luaK_dischargevars(fs, e)
	switch e.k {
	case VNIL, VFALSE:
		{
			e.k = VTRUE
		}
	case VK, VKNUM, VTRUE:
		{
			e.k = VFALSE
		}
	case VJMP:
		{
			invertjump(fs, e)
		}
	case VRELOCABLE, VNONRELOC:
		{
			discharge2anyreg(fs, e)
			freeexp(fs, e)
			e.u.s.info = luaK_codeABC(fs, OP_NOT, 0, e.u.s.info, 0)
			e.k = VRELOCABLE
		}
	default:
		{
			lua_assert(0) // cannot happen
		}
	}

	//
	// interchange true and false lists
	//

	if true {
		temp := e.f
		e.f = e.t
		e.t = temp
	}
	removevalues(fs, e.f)
	removevalues(fs, e.t)
}

func luaK_indexed(fs *FuncState, t *expdesc, k *expdesc) {
	t.u.s.aux = luaK_exp2RK(fs, k)
	t.k = VINDEXED
}

func constfolding(op OpCode, e1 *expdesc, e2 *expdesc) int {
	var v1, v2, r float64 //lua_Number
	if (isnumeral(e1) == 0) || (isnumeral(e2) == 0) {
		return 0
	}
	v1 = e1.u.nval
	v2 = e2.u.nval
	switch op {
	case OP_ADD:
		{
			r = luai_numadd(v1, v2)
		}
	case OP_SUB:
		{
			r = luai_numsub(v1, v2)
		}
	case OP_MUL:
		{
			r = luai_nummul(v1, v2)
		}
	case OP_DIV:
		{
			if v2 == 0 {
				return 0 // do not attempt to divide by 0
			}
			r = luai_numdiv(v1, v2)
		}
	case OP_MOD:
		{
			if v2 == 0 {
				return 0 // do not attempt to divide by 0
			}
			r = luai_nummod(v1, v2)
		}
	case OP_POW:
		{
			r = luai_numpow(v1, v2)
		}
	case OP_UNM:
		{
			r = luai_numunm(v1)
		}
	case OP_LEN:
		{
			return 0 // no constant folding for 'len'
		}
	default:
		{
			lua_assert(0)
			r = 0
		}
	}
	if luai_numisnan(r) {
		return 0 // do not attempt to produce NaN
	}
	e1.u.nval = r
	return 1
}

func codearith(fs *FuncState, op OpCode, e1 *expdesc, e2 *expdesc) {
	if constfolding(op, e1, e2) != 0 {
		return
	} else {
		o2 := 0
		if op != OP_UNM && op != OP_LEN {
			o2 = luaK_exp2RK(fs, e2)
		}
		o1 := luaK_exp2RK(fs, e1)
		if o1 > o2 {
			freeexp(fs, e1)
			freeexp(fs, e2)
		} else {
			freeexp(fs, e2)
			freeexp(fs, e1)
		}
		e1.u.s.info = luaK_codeABC(fs, op, 0, o1, o2)
		e1.k = VRELOCABLE
	}
}

func codecomp(fs *FuncState, op OpCode, cond int, e1 *expdesc, e2 *expdesc) {
	o1 := luaK_exp2RK(fs, e1)
	o2 := luaK_exp2RK(fs, e2)
	freeexp(fs, e2)
	freeexp(fs, e1)
	if cond == 0 && op != OP_EQ {
		temp := o1 // exchange args to replace by `<' or `<='
		o1 = o2
		o2 = temp // o1 <==> o2
		cond = 1
	}
	e1.u.s.info = condjump(fs, op, cond, o1, o2)
	e1.k = VJMP
}

func luaK_prefix(fs *FuncState, op UnOpr, e *expdesc) {
	e2 := &expdesc{}
	e2.t = NO_JUMP
	e2.f = NO_JUMP
	e2.k = VKNUM
	e2.u.nval = 0
	switch op {
	case OPR_MINUS:
		{
			if isnumeral(e) == 0 {
				luaK_exp2anyreg(fs, e) // cannot operate on non-numeric constants
			}
			codearith(fs, OP_UNM, e, e2)
		}
	case OPR_NOT:
		{
			codenot(fs, e)
		}
	case OPR_LEN:
		{
			luaK_exp2anyreg(fs, e) // cannot operate on constants
			codearith(fs, OP_LEN, e, e2)
		}
	default:
		{
			lua_assert(0)
		}
	}
}

func luaK_infix(fs *FuncState, op BinOpr, v *expdesc) {
	switch op {
	case OPR_AND:
		{
			luaK_goiftrue(fs, v)
		}
	case OPR_OR:
		{
			luaK_goiffalse(fs, v)
		}
	case OPR_CONCAT:
		{
			luaK_exp2nextreg(fs, v) // operand must be on the `stack'
		}
	case OPR_ADD, OPR_SUB, OPR_MUL, OPR_DIV, OPR_MOD, OPR_POW:
		{
			if isnumeral(v) == 0 {
				luaK_exp2RK(fs, v)
			}
		}
	default:
		{
			luaK_exp2RK(fs, v)
		}
	}
}

func luaK_posfix(fs *FuncState, op BinOpr, e1 *expdesc, e2 *expdesc) {
	switch op {
	case OPR_AND:
		{
			lua_assert(e1.t == NO_JUMP) // list must be closed
			luaK_dischargevars(fs, e2)
			f_ref := make([]int, 1)
			f_ref[0] = e2.f
			luaK_concat(fs, f_ref, e1.f) //ref
			e2.f = f_ref[0]
			e1.Copy(e2)
		}
	case OPR_OR:
		{
			lua_assert(e1.f == NO_JUMP) // list must be closed
			luaK_dischargevars(fs, e2)
			t_ref := make([]int, 1)
			t_ref[0] = e2.t
			luaK_concat(fs, t_ref, e1.t) //ref
			e2.t = t_ref[0]
			e1.Copy(e2)
		}
	case OPR_CONCAT:
		{
			luaK_exp2val(fs, e2)
			if e2.k == VRELOCABLE && GET_OPCODE_ptr(getcode(fs, e2)) == OP_CONCAT {
				lua_assert(e1.u.s.info == GETARG_B_ptr(getcode(fs, e2))-1)
				freeexp(fs, e1)
				SETARG_B(getcode(fs, e2), e1.u.s.info)
				e1.k = VRELOCABLE
				e1.u.s.info = e2.u.s.info
			} else {
				luaK_exp2nextreg(fs, e2) // operand must be on the 'stack'
				codearith(fs, OP_CONCAT, e1, e2)
			}
		}
	case OPR_ADD:
		{
			codearith(fs, OP_ADD, e1, e2)
		}
	case OPR_SUB:
		{
			codearith(fs, OP_SUB, e1, e2)
		}
	case OPR_MUL:
		{
			codearith(fs, OP_MUL, e1, e2)
		}
	case OPR_DIV:
		{
			codearith(fs, OP_DIV, e1, e2)
		}
	case OPR_MOD:
		{
			codearith(fs, OP_MOD, e1, e2)
		}
	case OPR_POW:
		{
			codearith(fs, OP_POW, e1, e2)
		}
	case OPR_EQ:
		{
			codecomp(fs, OP_EQ, 1, e1, e2)
		}
	case OPR_NE:
		{
			codecomp(fs, OP_EQ, 0, e1, e2)
		}
	case OPR_LT:
		{
			codecomp(fs, OP_LT, 1, e1, e2)
		}
	case OPR_LE:
		{
			codecomp(fs, OP_LE, 1, e1, e2)
		}
	case OPR_GT:
		{
			codecomp(fs, OP_LT, 0, e1, e2)
		}
	case OPR_GE:
		{
			codecomp(fs, OP_LE, 0, e1, e2)
		}
	default:
		{
			lua_assert(0)
		}
	}
}

func luaK_fixline(fs *FuncState, line int) {
	fs.f.lineinfo[fs.pc-1] = line
}

func luaK_code(fs *FuncState, i int, line int) int {
	f := fs.f
	dischargejpc(fs) // `pc' will change
	// put new instruction in code array
	code_ref := make([][]int64, 1)
	code_ref[0] = f.code
	sizecode_ref := make([]int, 1)
	sizecode_ref[0] = f.sizecode
	luaM_growvector_long(fs.L, code_ref, fs.pc, sizecode_ref, MAX_INT, charptr("code size overflow"), newClassType(TYPE_LONG)) //ref - ref
	f.sizecode = sizecode_ref[0]
	f.code = code_ref[0]
	f.code[fs.pc] = int64(i) //uint
	// save corresponding line information
	lineinfo_ref := make([][]int, 1)
	lineinfo_ref[0] = f.lineinfo
	sizelineinfo_ref := make([]int, 1)
	sizelineinfo_ref[0] = f.sizelineinfo
	luaM_growvector_int(fs.L, lineinfo_ref, fs.pc, sizelineinfo_ref, MAX_INT, charptr("code size overflow"), newClassType(TYPE_INT)) //ref - ref
	f.sizelineinfo = sizelineinfo_ref[0]
	f.lineinfo = lineinfo_ref[0]
	f.lineinfo[fs.pc] = line
	pc := fs.pc
	fs.pc++
	return pc
}

func luaK_codeABC(fs *FuncState, o OpCode, a int, b int, c int) int {
	lua_assert(getOpMode(o) == iABC)
	lua_assert(getBMode(o) != OpArgN || b == 0)
	lua_assert(getCMode(o) != OpArgN || c == 0)
	return luaK_code(fs, CREATE_ABC(o, a, b, c), fs.ls.lastline)
}

func luaK_codeABx(fs *FuncState, o OpCode, a int, bc int) int {
	lua_assert(getOpMode(o) == iABx || getOpMode(o) == iAsBx)
	lua_assert(getCMode(o) == OpArgN)
	return luaK_code(fs, CREATE_ABx(o, a, bc), fs.ls.lastline)
}

func luaK_setlist(fs *FuncState, base_ int, nelems int, tostore int) {
	c := (nelems-1)/LFIELDS_PER_FLUSH + 1
	b := tostore
	if tostore == LUA_MULTRET {
		b = 0
	}
	lua_assert(tostore != 0)
	if int64(c) <= MAXARG_C {
		luaK_codeABC(fs, OP_SETLIST, base_, b, c)
	} else {
		luaK_codeABC(fs, OP_SETLIST, base_, b, 0)
		luaK_code(fs, c, fs.ls.lastline)
	}
	fs.freereg = base_ + 1 // free registers with list values
}
