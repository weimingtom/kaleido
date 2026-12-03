# Java → Go 转换总结

已完成：`java/src/kurumi` 下的 42 个 Java 文件（21,621 行）已全部转换为 Go，输出在 `golang/` 目录，并且能真正编译、运行 Lua 程序。

## 成果结构

```
golang/
  go.mod              module kaleido
  README.md           概览 + 构建/运行 + 修复清单
  PORTING.md          转换规约（命名/类型映射/指针模拟/错误机制）
  kurumi/*.go         44 个文件，19,616 行，单一 package kurumi
  cmd/lua/main.go     lua 解释器
  cmd/luac/main.go    luac 编译器
  testdata/*.lua      11 个冒烟测试 + 基准输出
  run_tests.ps1       一键 gofmt/vet/build/测试
  bin/lua.exe bin/luac.exe
```

## 验证结果

- `gofmt -l` 无输出、`go vet ./...` 无告警、`go build ./...` 通过。
- 11/11 冒烟测试 PASS：基础语法/算术、函数/闭包/变参/尾递归、table 库与排序、string 库与 `string.format`、元表全部元方法、错误处理（pcall/xpcall/traceback）、协程（create/resume/yield/wrap）、标准库（math/os/type/转换）、io 文件读写与迭代、作用域/上值、内存与 GC 压力（2 万次分配、5000 元素表、3000 项哈希、闭包数组）。
- `luac -p`、`-l`、`-l -l`、`-v` 正常；`luac -o` 产出的二进制块可被 `lua` 加载并运行，输出与原脚本一致。
- CLI：`-v`、`-e`、`-`(stdin)、脚本参数与 `arg` 表、错误 traceback 均正常。

## 转换策略（关键点）

保持了原有 C 指针模拟，没有改成 Go 惯用法——因为那些模拟本身就是算法：`TValue{values,index}` 模拟 `TValue*`、`CharPtr{chars,index}` 模拟 `char*`、单元素切片模拟 `ref/out` 参数。Java 的"命名空间类"全部消失，成员变成包级声明（`LuaGC.luaC_link` → `luaC_link`）；对象数组用 `[]*T`；利用 `GCObject` 恒为结构体首字段，把 Java 的向下转型实现为 `unsafe.Pointer` 同址转换；Lua 错误用 `panic(&LuaException{...})` + `luaD_rawrunprotected` 的 `recover` 复现。

## 同时修掉的 Java 缺陷（每处均在代码中注明）

Java 源码本身运行不了/不完整，若逐字照搬 Go 版就是坏的，因此做了有据可查的修正：

- `luaD_precall` 中 `savedpc` 未保存到 `ci`（导致所有 Lua 函数调用失败）
- `newLG()` 未执行 `lua_State` 字段初始化（启动即空指针）
- `table.sort` 的 `auxsort` 从 `i` 而非 `j` 续扫（>3 元素排序错）
- `luaL_opt` 把 C 宏写反（`os.difftime` 必失败）
- `os.date` 的 strftime 未实现且忽略时间参数
- `os.time` 用 .NET 100ns tick 计数，非 Lua 的秒
- `fopen`/`Seek`/`isEof`/`ReadByte`/`fputs` 的流处理错误
- 二进制块 dump/undump 的序列化桩函数（`ObjToBytes`/`bytesToObj`/`ToArray` 返回 null）

## 保留的既有局限（与 Java 原版一致）

- 动态 C 库加载未启用（`package.loadlib` 返回 "dynamic libraries not enabled"）
- `os.execute` 未实现返回 0
- `os.setlocale` 为空实现
- `debug.gethook` 对 Java 里写反的 `instanceof` 判断保持原样

## 对照数据

| 项目 | Java | Go |
|---|---|---|
| 文件数 | 42 | 44（+2 个 cmd 入口） |
| 行数 | 21,621 | 19,616（kurumi 包） |
| 构建 | — | `go build ./...` 通过 |
| 静态检查 | — | gofmt / go vet 干净 |
| 冒烟测试 | 无 | 11/11 通过 |
