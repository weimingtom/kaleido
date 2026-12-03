package kaleido

//
// ** $Id: lopcodes.c,v 1.37.1.1 2007/12/27 13:02:25 roberto Exp $
// ** See Copyright Notice in lua.h
//

//using lu_byte = System.Byte;
//using Instruction = System.UInt32;

//
// The Java source is a namespace class (LuaOpCodes); as required by the porting
// contract its members are package-level declarations here.
//
// Go has no overloading, so the Java overload sets are split. The name without a
// suffix is the one the Java C-macro equivalent has (`Instruction' = int64); the
// `*_ptr' forms take the `Instruction *' emulation (InstructionPtr) and are
// documented with `// Go: renamed from ...' at their declaration. The same rule
// is applied to SET_OPCODE, whose Java `long[]' (ref parameter) forms are named
// SET_OPCODE_ref/SET_OPCODE_refOpCode.
//

//        ===========================================================================
//		  We assume that instructions are unsigned numbers.
//		  All instructions have an opcode in the first 6 bits.
//		  Instructions can have the following fields:
//			`A' : 8 bits
//			`B' : 9 bits
//			`C' : 9 bits
//			`Bx' : 18 bits (`B' and `C' together)
//			`sBx' : signed Bx
//
//		  A signed argument is represented in excess K; that is, the number
//		  value is the unsigned value minus K. K is exactly the maximum value
//		  for that argument (so that -max is represented by 0, and +max is
//		  represented by 2*max), which is half the maximum for the corresponding
//		  unsigned argument.
//		===========================================================================

type OpMode int

const (
	/* basic instruction format */
	iABC OpMode = iota
	iABx
	iAsBx
)

func (m OpMode) getValue() int {
	return int(m)
}

// OpModeforValue is Java's OpMode.forValue.
func OpModeforValue(value int) OpMode {
	return OpMode(value)
}

// ** size and position of opcode arguments.
const SIZE_C = 9
const SIZE_B = 9
const SIZE_Bx = (SIZE_C + SIZE_B)
const SIZE_A = 8

const SIZE_OP = 6

const POS_OP = 0
const POS_A = (POS_OP + SIZE_OP)
const POS_C = (POS_A + SIZE_A)
const POS_B = (POS_C + SIZE_C)
const POS_Bx = POS_C

//	** limits for opcode arguments.
//	** we use (signed) int to manipulate most arguments,
//	** so they must fit in LUAI_BITSINT-1 bits (-1 for sign)
//
// /#if SIZE_Bx < LUAI_BITSINT-1
const MAXARG_Bx = ((1 << SIZE_Bx) - 1)
const MAXARG_sBx = (MAXARG_Bx >> 1) // `sBx' is signed
///#else
//public const int MAXARG_Bx			= System.Int32.MaxValue;
//public const int MAXARG_sBx			= System.Int32.MaxValue;
///#endif

// public const uint MAXARG_A = (uint)((1 << (int)SIZE_A) -1);
// public const uint MAXARG_B = (uint)((1 << (int)SIZE_B) -1);
// public const uint MAXARG_C = (uint)((1 << (int)SIZE_C) -1);
const MAXARG_A = int64(((1 << SIZE_A) - 1) & 0xffffffff)
const MAXARG_B = int64(((1 << SIZE_B) - 1) & 0xffffffff)
const MAXARG_C = int64(((1 << SIZE_C) - 1) & 0xffffffff)

// creates a mask with `n' 1 bits at position `p'
// public static int MASK1(int n, int p) { return ((~((~(Instruction)0) << n)) << p); }
func MASK1(n int, p int) int64 { //uint
	//return (uint)((~((~0) << n)) << p);
	return int64(((^(^0 << uint(n))) << uint(p)) & 0xffffffff)
}

// creates a mask with `n' 0 bits at position `p'
func MASK0(n int, p int) int64 { //uint
	//return (uint)(~MASK1(n, p));
	// In Java `~MASK1(n, p)' is a long and `0xffffffff' is the int literal -1,
	// so `& 0xffffffff' is the identity there; keeping the negation only is the
	// faithful translation (masking to 32 bits here would change the value).
	return ^MASK1(n, p)
}

// ** the following macros help to manipulate instructions
func GET_OPCODE(i int64) OpCode { //Instruction - UInt32
	return longToOpCode((i >> POS_OP) & MASK1(SIZE_OP, 0))
}

// Go: renamed from LuaOpCodes.GET_OPCODE(LuaCode.InstructionPtr) (Go has no
// overloading; the int64 form above keeps the plain name).
func GET_OPCODE_ptr(i *InstructionPtr) OpCode {
	return GET_OPCODE(i.get(0))
}

// Go: renamed from LuaOpCodes.SET_OPCODE(long[], long) (the Java `long[]' is a
// ref parameter).
func SET_OPCODE_ref(i []int64, o int64) { //Instruction - UInt32 - Instruction - UInt32 - ref
	i[0] = int64(i[0]&MASK0(SIZE_OP, POS_OP)) | ((o << POS_OP) & MASK1(SIZE_OP, POS_OP)) //Instruction - UInt32
}

// Go: renamed from LuaOpCodes.SET_OPCODE(long[], OpCode) (the Java `long[]' is a
// ref parameter).
func SET_OPCODE_refOpCode(i []int64, opcode OpCode) { //Instruction - UInt32 - ref
	i[0] = int64(i[0]&MASK0(SIZE_OP, POS_OP)) | ((int64(opcode.getValue()) << POS_OP) & MASK1(SIZE_OP, POS_OP)) //uint - Instruction - UInt32
}

func SET_OPCODE(i *InstructionPtr, opcode OpCode) {
	c_ref := make([]int64, 1)
	c_ref[0] = i.codes[i.pc]
	SET_OPCODE_refOpCode(c_ref, opcode) //ref
	i.codes[i.pc] = c_ref[0]
}

func GETARG_A(i int64) int { //Instruction - UInt32
	return int((i >> POS_A) & MASK1(SIZE_A, 0))
}

// Go: renamed from LuaOpCodes.GETARG_A(LuaCode.InstructionPtr).
func GETARG_A_ptr(i *InstructionPtr) int {
	return GETARG_A(i.get(0))
}

func SETARG_A(i *InstructionPtr, u int) {
	i.set(0, int64((i.get(0)&MASK0(SIZE_A, POS_A))|((int64(u)<<POS_A)&MASK1(SIZE_A, POS_A)))) //Instruction - UInt32
}

func GETARG_B(i int64) int { //Instruction - UInt32
	return int((i >> POS_B) & MASK1(SIZE_B, 0))
}

// Go: renamed from LuaOpCodes.GETARG_B(LuaCode.InstructionPtr).
func GETARG_B_ptr(i *InstructionPtr) int {
	return GETARG_B(i.get(0))
}

func SETARG_B(i *InstructionPtr, b int) {
	i.set(0, int64((i.get(0)&MASK0(SIZE_B, POS_B))|((int64(b)<<POS_B)&MASK1(SIZE_B, POS_B)))) //Instruction - UInt32
}

func GETARG_C(i int64) int { //Instruction - UInt32
	return int((i >> POS_C) & MASK1(SIZE_C, 0))
}

// Go: renamed from LuaOpCodes.GETARG_C(LuaCode.InstructionPtr).
func GETARG_C_ptr(i *InstructionPtr) int {
	return GETARG_C(i.get(0))
}

func SETARG_C(i *InstructionPtr, b int) {
	i.set(0, int64((i.get(0)&MASK0(SIZE_C, POS_C))|((int64(b)<<POS_C)&MASK1(SIZE_C, POS_C)))) //Instruction - UInt32
}

func GETARG_Bx(i int64) int { //Instruction - UInt32
	return int((i >> POS_Bx) & MASK1(SIZE_Bx, 0))
}

// Go: renamed from LuaOpCodes.GETARG_Bx(LuaCode.InstructionPtr).
func GETARG_Bx_ptr(i *InstructionPtr) int {
	return GETARG_Bx(i.get(0))
}

func SETARG_Bx(i *InstructionPtr, b int) {
	i.set(0, int64((i.get(0)&MASK0(SIZE_Bx, POS_Bx))|((int64(b)<<POS_Bx)&MASK1(SIZE_Bx, POS_Bx)))) //Instruction - UInt32
}

func GETARG_sBx(i int64) int { //Instruction - UInt32
	return (GETARG_Bx(i) - MAXARG_sBx)
}

// Go: renamed from LuaOpCodes.GETARG_sBx(LuaCode.InstructionPtr).
func GETARG_sBx_ptr(i *InstructionPtr) int {
	return GETARG_sBx(i.get(0))
}

func SETARG_sBx(i *InstructionPtr, b int) {
	SETARG_Bx(i, b+MAXARG_sBx)
}

// FIXME:long
func CREATE_ABC(o OpCode, a int, b int, c int) int {
	return int((o.getValue() << POS_OP) | (a << POS_A) | (b << POS_B) | (c << POS_C))
}

// FIXME:long
func CREATE_ABx(o OpCode, a int, bc int) int {
	// The Java body evaluates the same expression twice (into `result' and then
	// again in the return statement); the value is identical, so it is computed
	// once here and returned.
	result := int((o.getValue() << POS_OP) | (a << POS_A) | (bc << POS_Bx))
	return result
}

//
//		 ** Macros to operate RK indices
//

// this bit 1 means constant (0 means register)
const BITRK = (1 << (SIZE_B - 1))

// test whether value is a constant
func ISK(x int) int {
	return x & BITRK
}

// gets the index of the constant
func INDEXK(r int) int {
	return r & (^BITRK)
}

const MAXINDEXRK = BITRK - 1

// code a constant index as a RK value
func RKASK(x int) int {
	return x | BITRK
}

// ** invalid register that fits in 8 bits
const NO_REG = int(MAXARG_A)

//
//		 ** R(x) - register
//		 ** Kst(x) - constant (in constant table)
//		 ** RK(x) == if ISK(x) then Kst(INDEXK(x)) else R(x)
//

type OpCode int

const (
	/*----------------------------------------------------------------------
	name		args	description
	------------------------------------------------------------------------*/
	OP_MOVE     OpCode = iota /*	A B	R(A) := R(B)					*/
	OP_LOADK                  /*	A Bx	R(A) := Kst(Bx)					*/
	OP_LOADBOOL               /*	A B C	R(A) := (Bool)B; if (C) pc++			*/
	OP_LOADNIL                /*	A B	R(A) := ... := R(B) := nil			*/
	OP_GETUPVAL               /*	A B	R(A) := UpValue[B]				*/

	OP_GETGLOBAL /*	A Bx	R(A) := Gbl[Kst(Bx)]				*/
	OP_GETTABLE  /*	A B C	R(A) := R(B)[RK(C)]				*/

	OP_SETGLOBAL /*	A Bx	Gbl[Kst(Bx)] := R(A)				*/
	OP_SETUPVAL  /*	A B	UpValue[B] := R(A)				*/
	OP_SETTABLE  /*	A B C	R(A)[RK(B)] := RK(C)				*/

	OP_NEWTABLE /*	A B C	R(A) := {} (size = B,C)				*/

	OP_SELF /*	A B C	R(A+1) := R(B); R(A) := R(B)[RK(C)]		*/

	OP_ADD /*	A B C	R(A) := RK(B) + RK(C)				*/
	OP_SUB /*	A B C	R(A) := RK(B) - RK(C)				*/
	OP_MUL /*	A B C	R(A) := RK(B) * RK(C)				*/
	OP_DIV /*	A B C	R(A) := RK(B) / RK(C)				*/
	OP_MOD /*	A B C	R(A) := RK(B) % RK(C)				*/
	OP_POW /*	A B C	R(A) := RK(B) ^ RK(C)				*/
	OP_UNM /*	A B	R(A) := -R(B)					*/
	OP_NOT /*	A B	R(A) := not R(B)				*/
	OP_LEN /*	A B	R(A) := length of R(B)				*/

	OP_CONCAT /*	A B C	R(A) := R(B).. ... ..R(C)			*/

	OP_JMP /*	sBx	pc+=sBx					*/

	OP_EQ /*	A B C	if ((RK(B) == RK(C)) ~= A) then pc++		*/
	OP_LT /*	A B C	if ((RK(B) <  RK(C)) ~= A) then pc++  		*/
	OP_LE /*	A B C	if ((RK(B) <= RK(C)) ~= A) then pc++  		*/

	OP_TEST    /*	A C	if not (R(A) <=> C) then pc++			*/
	OP_TESTSET /*	A B C	if (R(B) <=> C) then R(A) := R(B) else pc++	*/

	OP_CALL     /*	A B C	R(A), ... ,R(A+C-2) := R(A)(R(A+1), ... ,R(A+B-1)) */
	OP_TAILCALL /*	A B C	return R(A)(R(A+1), ... ,R(A+B-1))		*/
	OP_RETURN   /*	A B	return R(A), ... ,R(A+B-2)	(see note)	*/

	OP_FORLOOP /*	A sBx	R(A)+=R(A+2);
		if R(A) <?= R(A+1) then { pc+=sBx; R(A+3)=R(A) }*/
	OP_FORPREP /*	A sBx	R(A)-=R(A+2); pc+=sBx				*/

	OP_TFORLOOP /*	A C	R(A+3), ... ,R(A+2+C) := R(A)(R(A+1), R(A+2));
		if R(A+3) ~= nil then R(A+2)=R(A+3) else pc++	*/
	OP_SETLIST /*	A B C	R(A)[(C-1)*FPF+i] := R(A+i), 1 <= i <= B	*/

	OP_CLOSE   /*	A 	close all variables in the stack up to (>=) R(A)*/
	OP_CLOSURE /*	A Bx	R(A) := closure(KPROTO[Bx], R(A), ... ,R(A+n))	*/

	OP_VARARG /*	A B	R(A), R(A+1), ..., R(A+B-1) = vararg		*/
)

func (o OpCode) getValue() int {
	return int(o)
}

// OpCodeforValue is Java's OpCode.forValue (a HashMap lookup there; the enum
// values are dense 0..OP_VARARG).
func OpCodeforValue(value int) OpCode {
	return OpCode(value)
}

func opCodeToLong(code OpCode) int64 {
	switch code {
	case OP_MOVE:
		return 0
	case OP_LOADK:
		return 1
	case OP_LOADBOOL:
		return 2
	case OP_LOADNIL:
		return 3
	case OP_GETUPVAL:
		return 4
	case OP_GETGLOBAL:
		return 5
	case OP_GETTABLE:
		return 6
	case OP_SETGLOBAL:
		return 7
	case OP_SETUPVAL:
		return 8
	case OP_SETTABLE:
		return 9
	case OP_NEWTABLE:
		return 10
	case OP_SELF:
		return 11
	case OP_ADD:
		return 12
	case OP_SUB:
		return 13
	case OP_MUL:
		return 14
	case OP_DIV:
		return 15
	case OP_MOD:
		return 16
	case OP_POW:
		return 17
	case OP_UNM:
		return 18
	case OP_NOT:
		return 19
	case OP_LEN:
		return 20
	case OP_CONCAT:
		return 21
	case OP_JMP:
		return 22
	case OP_EQ:
		return 23
	case OP_LT:
		return 24
	case OP_LE:
		return 25
	case OP_TEST:
		return 26
	case OP_TESTSET:
		return 27
	case OP_CALL:
		return 28
	case OP_TAILCALL:
		return 29
	case OP_RETURN:
		return 30
	case OP_FORLOOP:
		return 31
	case OP_FORPREP:
		return 32
	case OP_TFORLOOP:
		return 33
	case OP_SETLIST:
		return 34
	case OP_CLOSE:
		return 35
	case OP_CLOSURE:
		return 36
	case OP_VARARG:
		return 37
	}
	panic("OpCode error")
}

func longToOpCode(code int64) OpCode {
	switch int(code) {
	case 0:
		return OP_MOVE
	case 1:
		return OP_LOADK
	case 2:
		return OP_LOADBOOL
	case 3:
		return OP_LOADNIL
	case 4:
		return OP_GETUPVAL
	case 5:
		return OP_GETGLOBAL
	case 6:
		return OP_GETTABLE
	case 7:
		return OP_SETGLOBAL
	case 8:
		return OP_SETUPVAL
	case 9:
		return OP_SETTABLE
	case 10:
		return OP_NEWTABLE
	case 11:
		return OP_SELF
	case 12:
		return OP_ADD
	case 13:
		return OP_SUB
	case 14:
		return OP_MUL
	case 15:
		return OP_DIV
	case 16:
		return OP_MOD
	case 17:
		return OP_POW
	case 18:
		return OP_UNM
	case 19:
		return OP_NOT
	case 20:
		return OP_LEN
	case 21:
		return OP_CONCAT
	case 22:
		return OP_JMP
	case 23:
		return OP_EQ
	case 24:
		return OP_LT
	case 25:
		return OP_LE
	case 26:
		return OP_TEST
	case 27:
		return OP_TESTSET
	case 28:
		return OP_CALL
	case 29:
		return OP_TAILCALL
	case 30:
		return OP_RETURN
	case 31:
		return OP_FORLOOP
	case 32:
		return OP_FORPREP
	case 33:
		return OP_TFORLOOP
	case 34:
		return OP_SETLIST
	case 35:
		return OP_CLOSE
	case 36:
		return OP_CLOSURE
	case 37:
		return OP_VARARG
	}
	panic("OpCode error")
}

/*===========================================================================
  Notes:
  (*) In OP_CALL, if (B == 0) then B = top. C is the number of returns - 1,
	  and can be 0: OP_CALL then sets `top' to last_result+1, so
	  next open instruction (OP_CALL, OP_RETURN, OP_SETLIST) may use `top'.

  (*) In OP_VARARG, if (B == 0) then use actual number of varargs and
	  set top (like in OP_CALL with C == 0).

  (*) In OP_RETURN, if (B == 0) then return up to `top'

  (*) In OP_SETLIST, if (B == 0) then B = `top';
	  if (C == 0) then next `instruction' is real C

  (*) For comparisons, A specifies what condition the test should accept
	  (true or false).

  (*) All `skips' (pc++) assume that next instruction is a jump
  ===========================================================================*/

/*
 ** masks for instruction properties. The format is:
 ** bits 0-1: op mode
 ** bits 2-3: C arg mode
 ** bits 4-5: B arg mode
 ** bit 6: instruction set register A
 ** bit 7: operator is a test
 */
type OpArgMask int

const (
	OpArgN OpArgMask = iota /* argument is not used */
	OpArgU                  /* argument is used */
	OpArgR                  /* argument is a register or a jump offset */
	OpArgK                  /* argument is a constant or register/constant */
)

func (m OpArgMask) getValue() int {
	return int(m)
}

// OpArgMaskforValue is Java's OpArgMask.forValue.
func OpArgMaskforValue(value int) OpArgMask {
	return OpArgMask(value)
}

// ** grep "ORDER OP" if you change these enums
func getOpMode(m OpCode) OpMode {
	switch int(luaP_opmodes[m.getValue()]) & 3 {
	default:
		fallthrough
	case 0:
		return iABC
	case 1:
		return iABx
	case 2:
		return iAsBx
	}
}

func getBMode(m OpCode) OpArgMask {
	switch (int(luaP_opmodes[m.getValue()]) >> 4) & 3 {
	default:
		fallthrough
	case 0:
		return OpArgN
	case 1:
		return OpArgU
	case 2:
		return OpArgR
	case 3:
		return OpArgK
	}
}

func getCMode(m OpCode) OpArgMask {
	switch (int(luaP_opmodes[m.getValue()]) >> 2) & 3 {
	default:
		fallthrough
	case 0:
		return OpArgN
	case 1:
		return OpArgU
	case 2:
		return OpArgR
	case 3:
		return OpArgK
	}
}

func testAMode(m OpCode) int {
	return int(luaP_opmodes[m.getValue()]) & (1 << 6)
}

func testTMode(m OpCode) int {
	return int(luaP_opmodes[m.getValue()]) & (1 << 7)
}

// number of list items to accumulate before a SETLIST instruction
const LFIELDS_PER_FLUSH = 50

// ORDER OP
var luaP_opnames = []*CharPtr{
	charptr("MOVE"),
	charptr("LOADK"),
	charptr("LOADBOOL"),
	charptr("LOADNIL"),
	charptr("GETUPVAL"),
	charptr("GETGLOBAL"),
	charptr("GETTABLE"),
	charptr("SETGLOBAL"),
	charptr("SETUPVAL"),
	charptr("SETTABLE"),
	charptr("NEWTABLE"),
	charptr("SELF"),
	charptr("ADD"),
	charptr("SUB"),
	charptr("MUL"),
	charptr("DIV"),
	charptr("MOD"),
	charptr("POW"),
	charptr("UNM"),
	charptr("NOT"),
	charptr("LEN"),
	charptr("CONCAT"),
	charptr("JMP"),
	charptr("EQ"),
	charptr("LT"),
	charptr("LE"),
	charptr("TEST"),
	charptr("TESTSET"),
	charptr("CALL"),
	charptr("TAILCALL"),
	charptr("RETURN"),
	charptr("FORLOOP"),
	charptr("FORPREP"),
	charptr("TFORLOOP"),
	charptr("SETLIST"),
	charptr("CLOSE"),
	charptr("CLOSURE"),
	charptr("VARARG"),
}

func opmode(t byte, a byte, b OpArgMask, c OpArgMask, m OpMode) byte { //lu_byte - lu_byte - lu_byte
	bValue := 0
	cValue := 0
	mValue := 0
	switch b {
	case OpArgN:
		bValue = 0
	case OpArgU:
		bValue = 1
	case OpArgR:
		bValue = 2
	case OpArgK:
		bValue = 3
	}
	switch c {
	case OpArgN:
		cValue = 0
	case OpArgU:
		cValue = 1
	case OpArgR:
		cValue = 2
	case OpArgK:
		cValue = 3
	}
	switch m {
	case iABC:
		mValue = 0
	case iABx:
		mValue = 1
	case iAsBx:
		mValue = 2
	}
	return byte((t << 7) | (a << 6) | (byte(bValue) << 4) | (byte(cValue) << 2) | byte(mValue)) //lu_byte - lu_byte - lu_byte - lu_byte
}

// T  A    B       C     mode		   opcode
var luaP_opmodes = []byte{ /*lu_byte[]*/
	opmode(0, 1, OpArgR, OpArgN, iABC),  /* OP_MOVE */
	opmode(0, 1, OpArgK, OpArgN, iABx),  /* OP_LOADK */
	opmode(0, 1, OpArgU, OpArgU, iABC),  /* OP_LOADBOOL */
	opmode(0, 1, OpArgR, OpArgN, iABC),  /* OP_LOADNIL */
	opmode(0, 1, OpArgU, OpArgN, iABC),  /* OP_GETUPVAL */
	opmode(0, 1, OpArgK, OpArgN, iABx),  /* OP_GETGLOBAL */
	opmode(0, 1, OpArgR, OpArgK, iABC),  /* OP_GETTABLE */
	opmode(0, 0, OpArgK, OpArgN, iABx),  /* OP_SETGLOBAL */
	opmode(0, 0, OpArgU, OpArgN, iABC),  /* OP_SETUPVAL */
	opmode(0, 0, OpArgK, OpArgK, iABC),  /* OP_SETTABLE */
	opmode(0, 1, OpArgU, OpArgU, iABC),  /* OP_NEWTABLE */
	opmode(0, 1, OpArgR, OpArgK, iABC),  /* OP_SELF */
	opmode(0, 1, OpArgK, OpArgK, iABC),  /* OP_ADD */
	opmode(0, 1, OpArgK, OpArgK, iABC),  /* OP_SUB */
	opmode(0, 1, OpArgK, OpArgK, iABC),  /* OP_MUL */
	opmode(0, 1, OpArgK, OpArgK, iABC),  /* OP_DIV */
	opmode(0, 1, OpArgK, OpArgK, iABC),  /* OP_MOD */
	opmode(0, 1, OpArgK, OpArgK, iABC),  /* OP_POW */
	opmode(0, 1, OpArgR, OpArgN, iABC),  /* OP_UNM */
	opmode(0, 1, OpArgR, OpArgN, iABC),  /* OP_NOT */
	opmode(0, 1, OpArgR, OpArgN, iABC),  /* OP_LEN */
	opmode(0, 1, OpArgR, OpArgR, iABC),  /* OP_CONCAT */
	opmode(0, 0, OpArgR, OpArgN, iAsBx), /* OP_JMP */
	opmode(1, 0, OpArgK, OpArgK, iABC),  /* OP_EQ */
	opmode(1, 0, OpArgK, OpArgK, iABC),  /* OP_LT */
	opmode(1, 0, OpArgK, OpArgK, iABC),  /* OP_LE */
	opmode(1, 0, OpArgN, OpArgU, iABC),  /* OP_TEST */
	opmode(1, 1, OpArgR, OpArgU, iABC),  /* OP_TESTSET */
	opmode(0, 1, OpArgU, OpArgU, iABC),  /* OP_CALL */
	opmode(0, 1, OpArgU, OpArgU, iABC),  /* OP_TAILCALL */
	opmode(0, 0, OpArgU, OpArgN, iABC),  /* OP_RETURN */
	opmode(0, 1, OpArgR, OpArgN, iAsBx), /* OP_FORLOOP */
	opmode(0, 1, OpArgR, OpArgN, iAsBx), /* OP_FORPREP */
	opmode(1, 0, OpArgN, OpArgU, iABC),  /* OP_TFORLOOP */
	opmode(0, 0, OpArgU, OpArgU, iABC),  /* OP_SETLIST */
	opmode(0, 0, OpArgN, OpArgN, iABC),  /* OP_CLOSE */
	opmode(0, 1, OpArgU, OpArgN, iABx),  /* OP_CLOSURE */
	opmode(0, 1, OpArgU, OpArgN, iABC),  /* OP_VARARG */
}

// Java computes this as OpCode.OP_VARARG.getValue(), i.e. 37, although there are
// 38 opcodes (OP_VARARG is the last one). Kept verbatim.
const NUM_OPCODES = int(OP_VARARG)
