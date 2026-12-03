-- error handling: error, pcall, xpcall, assert
-- (messages are checked with match() so the test output does not depend on
--  absolute paths or object addresses)
print(pcall(function() return 1 + 1 end))

local ok, e = pcall(function() error("boom") end)
print("err-string", ok, type(e), e:match("boom") ~= nil, e:match("06_errors%.lua:%d+:") ~= nil)

local ok2, e2 = pcall(function() error({code = 42}) end)
print("err-table", ok2, type(e2), e2.code)

local ok3, e3 = pcall(function() local t = nil; return t.x end)
print("err-index", ok3, e3:match("attempt to index") ~= nil)

local ok4, e4 = pcall(error)
print("ok4", ok4, e4)

local ok5, e5 = xpcall(function() error("xp") end, function(m) return "handled:" .. m end)
print("xpcall", ok5, e5:match("^handled:") ~= nil, e5:match("xp$") ~= nil)

print(pcall(assert, false, "assert failed"))
print(pcall(assert, true, "fine"))

-- error with level 0: no position information
local function thrower() error("lvl", 0) end
print(pcall(thrower))

print(select("#", 1, 2, 3), select(2, "a", "b", "c"))

-- error object identity and rethrow through xpcall
local obj = {}
local ok6, e6 = pcall(function() error(obj) end)
print("identity", ok6, e6 == obj)

-- nested pcall (the message ends with the inner error; its file:line prefix is
-- machine dependent, so only the tail is checked)
local na, nb, nc = pcall(function() return pcall(function() error("inner") end) end)
print("nested", na, nb, nc:match("inner$") ~= nil)
