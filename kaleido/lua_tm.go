package kaleido

//
// ** $Id: ltm.c,v 2.8.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Tag methods
// ** See Copyright Notice in lua.h
//

// WARNING: if you change the order of this enumeration,
// grep "ORDER TM"
type TMS int

const (
	TM_INDEX TMS = iota
	TM_NEWINDEX
	TM_GC
	TM_MODE
	TM_EQ /* last tag method with `fast' access */
	TM_ADD
	TM_SUB
	TM_MUL
	TM_DIV
	TM_MOD
	TM_POW
	TM_UNM
	TM_LEN
	TM_LT
	TM_LE
	TM_CONCAT
	TM_CALL
	TM_N /* number of elements in the enum */
)

func (t TMS) getValue() int { return int(t) }

// TMSforValue is Java's TMS.forValue.
func TMSforValue(value int) TMS { return TMS(value) }

func convertTMStoInt(tms TMS) int {
	return int(tms)
}

func gfasttm(g *global_State, et *Table, e TMS) *TValue {
	if et == nil {
		return nil
	}
	if (int(et.flags) & (1 << uint(e.getValue()))) != 0 {
		return nil
	}
	return luaT_gettm(et, e, g.tmname[e.getValue()])
}

func fasttm(l *lua_State, et *Table, e TMS) *TValue {
	return gfasttm(G(l), et, e)
}

var luaT_typenames = []*CharPtr{
	charptr("nil"),
	charptr("boolean"),
	charptr("userdata"),
	charptr("number"),
	charptr("string"),
	charptr("table"),
	charptr("function"),
	charptr("userdata"),
	charptr("thread"),
	charptr("proto"),
	charptr("upval"),
}

var luaT_eventname = []*CharPtr{
	charptr("__index"),
	charptr("__newindex"),
	charptr("__gc"),
	charptr("__mode"),
	charptr("__eq"),
	charptr("__add"),
	charptr("__sub"),
	charptr("__mul"),
	charptr("__div"),
	charptr("__mod"),
	charptr("__pow"),
	charptr("__unm"),
	charptr("__len"),
	charptr("__lt"),
	charptr("__le"),
	charptr("__concat"),
	charptr("__call"),
}

func luaT_init(L *lua_State) {
	for i := 0; i < TM_N.getValue(); i++ {
		G(L).tmname[i] = luaS_new(L, luaT_eventname[i])
		luaS_fix(G(L).tmname[i]) // never collect these names
	}
}

// ** function to be used with macro "fasttm": optimized for absence of
// ** tag methods
func luaT_gettm(events *Table, event_ TMS, ename *TString) *TValue {
	//const
	tm := luaH_getstr(events, ename)
	lua_assert(convertTMStoInt(event_) <= convertTMStoInt(TM_EQ))
	if ttisnil(tm) {
		// no tag method?
		events.flags |= byte(1 << uint(event_.getValue())) // cache this fact
		return nil
	}
	return tm
}

func luaT_gettmbyobj(L *lua_State, o *TValue, event_ TMS) *TValue {
	var mt *Table
	switch ttype(o) {
	case LUA_TTABLE:
		mt = hvalue(o).metatable
	case LUA_TUSERDATA:
		mt = uvalue(o).metatable
	default:
		mt = G(L).mt[ttype(o)]
	}
	if mt != nil {
		return luaH_getstr(mt, G(L).tmname[event_.getValue()])
	}
	return luaO_nilobject
}
