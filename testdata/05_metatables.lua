-- metatables and metamethods
local mt = {}
mt.__index = function(t, k) return "missing:" .. k end
mt.__add = function(a, b) return "added" end
mt.__tostring = function(t) return "OBJ" end
mt.__eq = function(a, b) return true end
mt.__lt = function(a, b) return true end
mt.__le = function(a, b) return true end
mt.__len = function(t) return 99 end
mt.__call = function(self, x) return "called:" .. tostring(x) end

local o = setmetatable({}, mt)
print(o.unknown)
local o2 = setmetatable({}, mt)
print(o + o2)
print(tostring(o))
print(o == o2, o < o2, o <= o2)
print(o(1))

-- __index table chain
local base = {greet = function() return "hi" end}
local derived = setmetatable({}, {__index = base})
print(derived.greet())

-- __newindex
local log = {}
local proxy = setmetatable({}, {__newindex = function(t, k, v) log[#log + 1] = k end})
proxy.foo = 1
print("log", log[1])

-- __concat
local cc = setmetatable({}, {__concat = function(a, b) return "cat" end})
print(cc .. "x")

-- __unm, __div, __mod, __pow
local m2 = setmetatable({}, {
  __unm = function() return "unm" end,
  __div = function() return "div" end,
  __mod = function() return "mod" end,
  __pow = function() return "pow" end,
})
print(-m2, m2 / 1, m2 % 1, m2 ^ 1)

-- __metatable protection
local p = setmetatable({}, {__metatable = "locked"})
print(getmetatable(p))
