# kaleido
[WIP] KopiLua (Kuuko / KuukoBack / Kurumi) golang port  
Kaleido is from the name of カレイドスター(https://en.wikipedia.org/wiki/Kaleido_Star)    

## History
* 2026/12/03 : update to 1.27.4, by DeepSeek V4.1 Flash
* 2024/03/15 : update to 1.22.1  
* 2017/10/09 : first commit  

## Working golang version  
* (x) go1.22.1.windows-amd64.msi  
* go1.27.4.windows-amd64.msi

# kaleido — Lua 5.1 VM, Go port

This directory is a Go port of the Java Lua 5.1 implementation in `../java/src/kurumi`.
The Java sources are themselves a C# → Java port of the PUC-Rio Lua 5.1 C reference
implementation ("Kurumi").

## Layout

```
go.mod              module kaleido (Go >= 1.23)
PORTING.md          the translation contract the port was produced under
kurumi/             the whole VM as ONE Go package
cmd/lua/main.go     the `lua` interpreter binary
cmd/luac/main.go    the `luac` compiler binary
testdata/           Lua smoke tests (NN_name.lua + NN_name.expected)
run_tests.ps1       build + run the smoke tests
```

## Build and run

The Go toolchain used for development is at `C:\Users\admin\gotool\go\bin\go.exe`
(not on `PATH`).

```powershell
$go = 'C:\Users\admin\gotool\go\bin\go.exe'
& $go build -o bin\lua.exe .\cmd\lua
& $go build -o bin\luac.exe .\cmd\luac
.\bin\lua.exe .\testdata\01_basic.lua
```

Or run the whole suite:

```powershell
pwsh -File .\run_tests.ps1
```

## Porting notes

The port is deliberately faithful rather than idiomatic: the Java code emulates C
pointers explicitly and those emulations are the algorithms, so they are kept.

* `kurumi.TValue` carries `values []*TValue` + `index int` to emulate `TValue *`
  and `StkId`. Arithmetic goes through `tvalue_plus` / `tvalue_minus` /
  `tvalue_diff`.
* `kurumi.CharPtr` carries `chars []byte` + `index int` to emulate `char *`.
* Every collectable object embeds `GCObject` as its **first** field, so the
  `getTs`/`getH`/`getCl`/... accessors are Go downcasts through
  `unsafe.Pointer`, exactly mirroring the Java casts (same addresses).
* Lua errors are Java `LuaException`s; in Go they are `panic(&LuaException{...})`
  recovered by `luaD_rawrunprotected`, with the status carried on the
  `lua_longjmp`. Panics of any other type are recovered there too and reported
  as status `-1`, mirroring Java's `catch (java.lang.Exception)`.
* All Java "namespace classes" (`LuaObject`, `LuaAPI`, `LuaGC`, …) are gone:
  their `static` members are package-level declarations with the class prefix
  dropped (`LuaGC.luaC_link` → `luaC_link`). See `PORTING.md` for the exact rules,
  the forced renames (`CallInfo.func_`, `StreamProxy.type_`) and the overload
  splits.
* Java `out`/`ref` parameters keep the single-element-slice idiom
  (`int[] size = new int[1]` → `make([]int, 1)`).

## Deliberate deviations from the Java code

These are latent defects in the Java sources that would have made the Go port
non-functional; each is marked with a comment at the call site.

| where | Java behaviour | Go behaviour |
|---|---|---|
| `stream_proxy.go` `Seek` | `SEEK_CUR` tested twice, `SEEK_SET` unhandled, so `io.seek` never worked | proper `fseek(3)` semantics |
| `stream_proxy.go` `openStreamProxy` | only `RandomAccessFile` modes (`r`/`rw`) were accepted, so `io.open(f, "w")` could not work | real `fopen(3)` mode strings |
| `stream_proxy.go` `isEof` | returned `true` for stdin | tracks EOF per stream |
| `stream_proxy.go` `ReadByte` | returned `0` at end of file | returns `EOF` (`-1`), as `fgetc(3)` does |
| `clib.go` `fputs` | wrote to stdout regardless of the stream argument | writes to the given stream |
| `clib.go` `sprintf` | `String.format` with Java verbs | `tools.go` implements the Java conversion subset on top of `fmt` (including C length modifiers such as `%ld`) |
| `lua_table_lib.go` `auxsort` | the `j` loop restarts from `i` instead of `j`, so `table.sort` mis-orders arrays longer than three elements | continues from `j`, as `ltablib.c` does |
| `lua_aux_lib.go` `luaL_opt` | tests `lua_isnoneornil` on the *default* and returns `1`/`0`, so `luaL_optnumber` (and `os.difftime`) fail | the C macro semantics, `lua_isnoneornil(L,n) ? d : f(L,n)` |
| `lua_os_lib.go` `os_date` | `"strftime not implemented yet"` (the C loop sits inside `#if false`), and the optional `time` argument is ignored | `strftime.go` implements the C conversions, and `os.date(fmt [, time])` formats the given timestamp (`!` for UTC) |
| `lua_os_lib.go` `os_time`/`os_difftime` | return .NET 100-ns ticks and divide by `10000000`, which is not Lua's unit | epoch seconds, as Lua documents; out-of-range date fields are normalised |
| `lua_dump.go` / `lua_undump.go` | `ClassType.ObjToBytes`/`bytesToObj`/`ToArray` are stubs returning `null`, so a chunk written by `luac -o` can never be loaded | `dump_codec.go` supplies a little-endian scalar codec, so `luac -o` output loads and runs |

`go vet` is clean and `gofmt -l kurumi` prints nothing.
