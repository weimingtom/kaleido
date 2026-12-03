package kaleido

// Java's Program is the demo entry point that picks one of the two drivers.
//
// Go: renamed from Program.main(String[]). Go reserves `main' for package main,
// and the actual CLI entry points live in cmd/lua and cmd/luac, so this is a
// plain function that returns the process exit code instead of terminating.
func Program(args []string) int {
	//args = new String[] {"test/bisect.lua"};
	//args = new String[] {"test/cf.lua"};
	//args = new String[] {"test/echo.lua"};
	//args = new String[] {"test/env.lua"};
	//args = new String[] {"test/factorial.lua"};
	//args = new String[] {"test/fib.lua"};
	//args = new String[] {"test/fibfor.lua"};
	//args = new String[] {"test/globals.lua"}; // not tested
	//args = new String[] {"test/hello.lua"};
	//args = new String[] {"test/life.lua"};
	//args = new String[] {"test/luac.lua"}; // not tested
	//args = new String[] {"test/printf.lua"}; // error
	//args = new String[] {"test/readonly.lua"};
	//args = new String[] {"test/sieve.lua"}; // java not pass
	//args = new String[] {"test/sort.lua"};
	//args = new String[] {"test/table.lua"}; // not tested
	//args = new String[] {"test/trace-calls.lua"}; // not tested
	//args = new String[] {"test/trace-globals.lua"};
	//args = new String[] {"test/xd.lua"}; //not tested
	if false {
		return SmainLuac("luac", args)
	}
	return SmainLua("lua", args)
}
