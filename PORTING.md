# Java → Go porting contract (kurumi Lua VM)

This document is the authoritative translation rule set for the mechanical
conversion of `java/src/kurumi/*.java` into `golang/kurumi/*.go`.
Every ported file MUST follow it; consistency across files matters more than
Go style.

The Java code is itself a C#→Java port of the PUC-Rio Lua 5.1 C sources, and it
emulates C pointers explicitly (`TValue` carrying `values[]`+`index`,
`CLib.CharPtr` carrying `chars[]`+`index`, single-element arrays used as `ref`
parameters). **Keep those emulations.** Do not "improve" them into idiomatic Go
slices/maps/pointers-to-structs: the algorithms depend on the identity and
aliasing semantics they provide.

## 1. Layout

```
golang/
  go.mod              module kaleido
  PORTING.md          this file
  kurumi/*.go         package kurumi   (one file per Java file, snake_case name)
  cmd/lua/main.go     package main     (CLI entry, calls kurumi.MainLua)
  testdata/*.lua      smoke tests
```

Module path is `kaleido`; the single package is `kurumi`, rooted at
`golang/kurumi`. **Everything lives in one Go package**, so Java `public` /
`private` / `protected` is irrelevant: use the Java identifier verbatim, without
any visibility change. A lowercase Java identifier simply stays lowercase.

File naming: `LuaBaseLib.java` → `lua_base_lib.go`, `CLib.java` → `clib.go`,
`LuaZIO.java` → `lua_zio.go`, `LuaOSLib.java` → `lua_os_lib.go`,
`LuaIOLib.java` → `lua_io_lib.go`.

## 2. Classes

* A Java class that holds state becomes a Go struct: `public static class Foo`
  → `type Foo struct { ... }`.
* A Java class that is only a namespace for `static` members (`LuaObject`,
  `LuaState`, `LuaConf`, `LuaLimits`, `LuaAPI`, `LuaAuxLib`, `LuaDo`, `LuaGC`,
  `LuaMem`, `LuaVM`, `LuaCode`, `LuaDebug`, `LuaString`, `LuaTable`, `LuaFunc`,
  `LuaTM`, `LuaZIO`, `CLib`, `ClassType`, `Tools`, `LuaPrint`, `LuaOpCodes`,
  `LuaDump`, `LuaUndump`) **disappears**: its members become package-level
  declarations.
* Nested classes are hoisted to package level under their own simple name:
  `LuaObject.TValue` → `TValue`, `LuaObject.TString` → `TString`,
  `LuaState.lua_State` → `lua_State`, `LuaZIO.ZIO` → `ZIO`,
  `LuaConf.LuaException` → `LuaException`, `LuaAuxLib.luaL_Buffer` → `luaL_Buffer`,
  `LuaLex.LexState` → `LexState`, `LuaParser.FuncState` → `FuncState`, ...
  A nested class of a nested class keeps its own simple name (`LuaObject.UpVal._u`
  → `UpVal_u`, `LuaObject.UpVal._u._l` → `UpVal_u_l`).
* Java inheritance is emulated with **struct embedding**:
  `class GCObject extends GCheader` → `type GCObject struct { GCheader }`.
  Promoted fields keep working, so `obj.next`, `obj.tt`, `obj.marked` still work.
  When the Java code casts to a base class to reach the header (e.g.
  `getGch()`), the Go method returns `&x.GCheader`.
* `abstract`/`interface`: a Java `interface` becomes a Go `interface` **except**
  the callback types listed in §6, which become Go func types.
* Generic-free: the `ClassType` tagged-allocation machinery (`luaM_newvector_X`,
  `luaM_reallocvector_X`, `ClassType.TYPE_X`) is preserved one function per
  element type, exactly as in Java. `ClassType` stays a struct wrapping an `int`
  type tag with `Alloc()`, `GetUnmanagedSize()`, `GetTypeString()`, `CanIndex()`.

## 3. Methods and statics — the naming rule

* Instance method → Go method on a pointer receiver, **same name, same case**:
  `ptr.get(i)` → `ptr.get(i)`, `ci.next()` → `ci.next()`.
  Write `func (v *TValue) get(offset int) *TValue`.
* Static method `Class.name(args)` → package function named `name`
  (**drop the namespace class, keep the member name verbatim**):
  `LuaObject.setobj(L,a,b)` → `setobj(L, a, b)`,
  `LuaString.luaS_new(L,s)` → `luaS_new(L, s)`,
  `LuaConf.luai_numeq(a,b)` → `luai_numeq(a, b)`,
  `LuaLimits.cast_byte(i)` → `cast_byte(i)`.
* Because Go has no `static`, a helper that logically belongs to a hoisted value
  type is named `typeprefix_member` when the bare name would be ambiguous and
  when the Java code calls it through the type (see §4 for the exact list of
  these for the pointer-emulation types).
* **Go has no overloading.** When Java has two `name` methods differing only in
  parameter types, keep the most natural one as `name` and rename the others
  with a distinguishing suffix or an explicit `typeprefix_` prefix; record every
  such choice in a comment `// Go: renamed from <Class>.<name>(<params>)`.
  Watch specifically for: `cast_byte/cast_int/cast_num/lua_assert/check_exp/
  api_check` (Java-overloaded on `boolean`/`int`/`long`/`double`/`Object`) and
  `TValue.minus`, `TValue.plus`, `CharPtr.plus`, `Node.minus`, `CallInfo.minus`.
* **Before calling anything defined in another file, look up its actual Go
  signature** with the `grep` tool in `golang/kurumi/`. Never guess a name.
* Java varargs `Object... args` → `args ...interface{}`; call sites pass
  individual arguments.

## 4. The pointer-emulation types (already written — do not redefine)

`CharPtr`, `TValue`, `CallInfo`, `Node`, `Udata_uv`, ... exist in
`clib.go`, `lua_object.go`, `lua_state.go`. Their exact Go API is defined there.
Key accessors you will need from other files:

```go
c := charptr("foo")          // new *CharPtr from string
c := CharPtrToBytes(b)       // from []byte
c.get(i) byte ; c.set(i, b byte)
c.next() *CharPtr ; c.prev() *CharPtr ; c.add(n) ; c.sub(n)
c.index /* int */ ; c.chars /* []byte */
charptr_plus(c, n) *CharPtr       // = CharPtr.plus
charptr_minus(c, n) *CharPtr      // = CharPtr.minus
charptr_minus_ptr(a, b) int       // = CharPtr.minus(CharPtr,CharPtr)
charptr_isEqual(a, b *CharPtr) bool
charptr_isEqualChar(c *CharPtr, b byte) bool
c.toString() string               // = toString()

v := newTValue()                  // = new LuaObject.TValue()
v.tt /* int */ ; v.value.n / v.value.b / v.value.gc / v.value.p
tvalue_plus(v, n) *TValue         // = TValue.plus(value, offset)
tvalue_minus(v, n) *TValue        // = TValue.minus(value, offset)
tvalue_diff(a, b *TValue) int     // = TValue.minus(a, b)
tvalue_index(v) int               // = TValue.toInt(v)
tvalue_inc(ref []*TValue) *TValue // = TValue.inc(ref)
tvalue_dec(ref []*TValue) *TValue
tvalue_lt / tvalue_le / tvalue_gt / tvalue_ge (a, b *TValue) bool
ci := newCallInfo() ; callinfo_plus(ci, n) ; callinfo_minus(ci, n)
callinfo_diff(a, b *CallInfo) int ; callinfo_inc(ref []*CallInfo)
```

## 5. Values, references, arrays

| Java | Go |
|---|---|
| `int` | `int` |
| `long` | `int64` (used for `hash`, `Instruction`, `lu_mem`) |
| `double` | `float64` |
| `byte` | `byte` |
| `char` (inside char buffers) | `byte` |
| `boolean` | `bool` |
| `String` | `string` |
| `Object` | `interface{}` |
| `void` | (no return) |
| `T[]` where `T` is a class | `[]*T` (pointer elements — identity matters) |
| `int[]`, `double[]`, `byte[]`, `long[]` | `[]int`, `[]float64`, `[]byte`, `[]int64` |
| `char[]` | `[]byte` |

`char` becomes `byte` throughout: Lua strings are byte strings here. Character
literals `'a'` stay valid; compare with `byte` values (`c.get(0) == 'a'` works,
`c.get(0) == byte(x)` needs the cast).

**`out`/`ref` parameters** are emulated with single-element arrays in Java. Keep
that idiom exactly — do not convert to Go pointers:

```java
int[] size = new int[1];
```
```go
size := make([]int, 1)
```

`null` → `nil`, compared with `==`.

Java `a == b` on objects must become pointer comparison `a == b` (valid for
`*T`) or `charptr_isEqual`/`node_isEqual`-style helpers where the Java source
used `equals`. Use `strings.Compare`/`==` for `string`.

## 6. Callbacks

These Java interfaces become Go **func types** (they are only ever implemented
by single-method classes or anonymous classes):

```go
type lua_CFunction func(L *lua_State) int
type lua_Reader    func(L *lua_State, ud interface{}, sz []int) *CharPtr
type lua_Writer    func(L *lua_State, p *CharPtr, sz int, ud interface{}) int
type lua_Alloc     func(t *ClassType) interface{}
type lua_Hook      func(L *lua_State, ar *lua_Debug)
type Pfunc         func(L *lua_State, ud interface{})
```

A Java named class implementing one of these (`class Foo implements lua_CFunction
{ public int exec(lua_State L) {...} }`) becomes a **plain package function**
`func Foo(L *lua_State) int` used as `lua_CFunction(Foo)`. A Java anonymous
inner class becomes an inline Go function literal.

The `*_delegate` classes scattered through the Java sources
(`LuaMathLib.luai_numadd_delegate`, `f_luaopen_delegate`, `resume_delegate`, …)
exist only to carry a method into a delegate slot: **delete them** and pass the
target function directly (`luaD_rawrunprotected(L, f_luaopen, nil)`).

`LuaState.GCObjectRef` (an interface with `set`/`get`) stays an interface; the
classes `ArrayRef`, `OpenValRef`, `RootGCRef`, `NextRef`, `LG` stay structs.

## 7. Errors

Java signals Lua errors with `throw new LuaConf.LuaException(L, c)` from
`LuaConf.LUAI_THROW`, caught in `LuaDo.luaD_rawrunprotected`. The Go equivalent:

```go
panic(&LuaException{L: L, c: c})   // LUAI_THROW
defer func() { if r := recover(); r != nil { ... } }()   // the catch
```

`luaD_throw` sets `L.errorJmp.status` **before** panicking, so the recovered
status is correct. `luaD_rawrunprotected` must `recover()`, restore
`L.errorJmp = lj.previous`, and return `lj.status`. Panics of any other Go type
are also recovered there and reported as status `-1`, mirroring Java's
`catch (java.lang.Exception)`. Outer entry points (`lua_pcall`, `lua_call`,
main programs) must not let a panic escape to `main`.

`System.exit(CLib.EXIT_FAILURE)` in `luaD_throw` when there is no error-jump
buffer → `os.Exit(CLib.EXIT_FAILURE)`.

## 8. Idiosyncrasies to preserve verbatim

* `ClassType.Assert(cond, msg)` → `Assert(cond, msg)`; it must **panic** on a
  false condition (Java throws `RuntimeException`). Signature:
  `func Assert(cond bool, msg ...string)`.
* `LuaLimits.lua_assert(...)` is a no-op in the Java build; keep it a no-op
  `func lua_assert(c bool)` (add int-taking call sites as `c != 0`).
* `LuaConf.CATCH_EXCEPTIONS`, `LuaConf.LUAI_EXTRASPACE`, `DoString` flags etc.
  keep their values.
* Comments are provenance: keep the `// ** $Id: ...` headers and the original
  Java/C comments, then write the Go code. Do not delete explanatory comments.
* Integer division and `>>`/`&` bit tricks must stay on the same integer widths
  (`int` = 32-bit semantics assumed by the Java code; do not widen to `int64`
  unless the Java field is `long`).

## 9. Style

* Run `gofmt -w` on every file you write. Files must be gofmt-clean.
* No `import` cycles are possible (single package), but keep imports minimal and
  actually used.
* Every file starts with `package kurumi` followed by the imports, then the
  translated declarations in the same order as the Java source.
* Do not add `//nolint`, `_ = x` silence tricks, or unused helpers.

## 10. Verification

Go toolchain: `C:\Users\admin\gotool\go\bin\go.exe` (not on PATH).

```powershell
& 'C:\Users\admin\gotool\go\bin\go.exe' build .\kurumi
& 'C:\Users\admin\gotool\go\bin\go.exe' vet .\kurumi
& 'C:\Users\admin\gotool\go\bin\gofmt.exe' -l .\kurumi
```

`go build` will report `undefined:` errors for symbols owned by files that other
agents are still writing. Fix only the errors whose message points at **your**
file; leave the rest for integration.

## 11. Already ported — do not redefine

These files exist and are complete. Read them before writing your batch; use
their declarations, never re-declare them:

| file | contents |
|---|---|
| `lua.go` | `LUA_*` constants, `lua_CFunction`/`lua_Reader`/`lua_Writer`/`lua_Alloc`/`lua_Hook` func types, `lua_Debug`, `lua_open`, `lua_pop`, `lua_register`, `lua_getglobal`, … |
| `clib.go` | `CharPtr` + `charptr`, `charptrBytes`, `charptrOf`, `charptr_plus`, `charptr_minus`, `charptr_minus_ptr`, `charptr_isEqual`, `charptr_isEqualChar`, `charptr_lessThan`…, `strlen`, `strcpy`, `strcat`, `strchr`, `memcmp`, `memcpy`, `fopen`, `fread`, `fwrite`, `fputs`, `sprintf`, `fprintf`, `exit` constants, `EOF`, `stdout/stdin/stderr`, `isalpha`… (all take `int`), `tolower`, `toupper`, `cast_*` are in `lua_limits.go` |
| `lua_limits.go` | `MAX_SIZET`, `MAX_LUMEM`, `MAX_INT`, `MAXSTACK`, `MINSTRTABSIZE`, `LUA_MINBUFFER`, `lua_assert(interface{})` (no-op), generic `check_exp(c bool, e T) T`, `api_check`, `cast_byte/cast_int/cast_num(interface{})`, `lua_lock`, `lua_unlock`, `luai_threadyield` |
| `class_type.go` | `ClassType` + `newClassType(t)`, all `TYPE_*` tags, `Assert(cond bool, msg ...string)`, `IndexOfAny`, `IsPunctuation`, `log2`, `isNaN`, `ConvertToChar/Int32/Double/Single`, `GetBytes`, `GetUnmanagedSize`, `SizeOfInt/Long/Double`, `GetNumInts` |
| `lua_object.go` | `ArrayElement`, `CommonHeader`, `GCheader`, `Value`, `TValue` (+`newTValue`, `copyTValue`, `newTValueWith`), `tvalue_plus/minus/diff/lt/le/gt/ge/inc/dec/index`, `ttype`, `gcTType`, `ttis*`, `nvalue/bvalue/svalue/clvalue/hvalue/thvalue/gcvalue/pvalue/rawtsvalue/tsvalue/uvalue/rawuvalue`, `l_isfalse`, `setnilvalue/setnvalue/setpvalue/setbvalue/setsvalue/setuvalue/setthvalue/setclvalue/sethvalue/setptvalue/setobj`, `setobj2s/setobjs2s/setsvalue2s/sethvalue2s/setptvalue2s/setobjt2t/setobj2t/setobj2n/setsvalue2n`, `iscollectable`, `getstr`, `Udata_uv`, `Udata`+`newUdata`, `TString_tsv`, `TString`, `Proto`, `LocVar`, `UpVal`+`newUpVal`, `ClosureHeader`, `ClosureType`, `CClosure`+`newCClosure`, `LClosure`+`newLClosure`, `Closure`+`newClosure`, `iscfunction`, `isLfunction`, `TKey_nk`, `TKey`+`newTKey`/`copyTKey`/`newTKeyWith`, `Node`+`newNode`/`copyNode`/`newNodeWith`/`node_*`, `Table`+`newTable`, `twoto`, `sizenode`, `luaO_nilobject`, `ceillog2`, `luaO_int2fb/fb2int/log2/rawequalObj/str2d/pushvfstring/pushfstring/chunkid`, `luaO_nilobject_` |
| `lua_state.go` | `stringtable`, `CallInfo`+`newCallInfo`/`callinfo_*`, `curr_func`, `ci_func`, `f_isLua`, `isLua`, `global_State`+`newGlobalState`, `lua_State`+`newLuaState`, `G`, `G_set`, `GCObject` (+`getGch/getTs/getU/getCl/getH/getP/getUv/getTh`), `GCObjectPtr()` upcast helper on every collectable type, `GCObjectRef`, `ArrayRef`, `OpenValRef`, `RootGCRef`, `NextRef`, `rawgco2ts/gco2ts/rawgco2u/gco2u/gco2cl/gco2h/gco2p/gco2uv/ngcotouv/gco2th`, `obj2gco`, `state_size`, `tostate`, `LG`+`newLG`, `stack_init`, `freestack`, `f_luaopen`, `preinit_state`, `close_state`, `luaE_newthread`, `luaE_freethread`, `lua_newstate`, `lua_close` |
| `lua_tm.go` | `TMS` enum + `TM_*`, `getValue`, `TMSforValue`, `convertTMStoInt`, `gfasttm`, `fasttm`, `luaT_typenames`, `luaT_init`, `luaT_gettm`, `luaT_gettmbyobj` |
| `stream_proxy.go` | `StreamProxy`, `openStreamProxy`, `newStreamProxy`, `StreamProxyOpenStandard*`, `StreamProxyTmpfile`, `StreamProxyReadLine`, `StreamProxyWrite`, `StreamProxyErrorWrite`, `StreamProxyGetCurrentDirectory`, `StreamProxyDelete`, `StreamProxyMove`, `StreamProxyGetTempFileName` |
| `tools.go` | `sprintf_tools(format string, params ...interface{}) string`, `printf_tools`, `javaToString`, `toFloat`, `toInt64` |
| `lua_zio.go`* | `ZIO`, `Mbuffer`+`newMbuffer`, `EOZ`, `luaZ_*` |

`*` owned by batch B4.

## 12. Renames forced by Go

* `CallInfo.func` → **`func_`** (`func` is a Go keyword).
* `StreamProxy.type` → **`type_`**.
* Any other Java field named `type`, `func`, `range`, `map`, `select`, `chan`,
  `go`, `defer`, `interface`, `struct`, `package`, `import` → append `_`.
* `TValue.minus(a,b) int` → `tvalue_diff`; `TValue.minus(v, []TValue) int` →
  `tvalue_arrayIndex`; `Node.minus(a,b)` → `node_diff`;
  `CallInfo.minus(a,b)` → `callinfo_diff`;
  `CallInfo.minus(ci, []CallInfo)` → `callinfo_arrayIndex`.
* `ttype(CommonHeader)` → **`gcTType`** (`ttype` is reserved for `*TValue`).
* `luaM_reallocv_*` (array of pointers) vs `luaM_reallocvector_*` (ref slice):
  keep both names, matching the Java source exactly.
* Every Java upcast to `GCObject` is spelled **`x.GCObjectPtr()`** in Go, e.g.
  `setsvalue2s(L, L.top, luaS_new(L, s).GCObjectPtr())`.
* `new LuaObject.TValue()` → `newTValue()`; `new LuaObject.Table()` →
  `newTable()`; `new LuaState.lua_State()` → `newLuaState()`;
  `new LuaObject.Closure()` → `newClosure()`;
  `new LuaCode.InstructionPtr()` → `newInstructionPtr()`;
  `new LuaZIO.Mbuffer()` → `newMbuffer()`; `new LuaIOLib.FilePtr()` →
  `newFilePtr()`; `new LuaAuxLib.luaL_Buffer()` → `newLuaL_Buffer()`.

