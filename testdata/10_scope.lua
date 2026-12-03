-- scoping, upvalues, multiple assignment, generic for
local a = 1
do
  local a = 2
  print("inner", a)
end
print("outer", a)

local x, y = 1, 2
x, y = y, x
print("swap", x, y)

local function f()
  local t = {}
  for i = 1, 3 do
    t[i] = function() return i end
  end
  return t[1](), t[2](), t[3]()
end
print("loop", f())

-- shared upvalue
local function make()
  local v = 0
  local function get() return v end
  local function set(n) v = n end
  return get, set
end
local get, set = make()
set(42)
print("upvalue", get())

-- string concat
local s = "a" .. 1 .. "b" .. 2.5 .. "c"
print("concat", s)

-- numeric for with step, negative
local acc = {}
for i = 10, 1, -3 do acc[#acc + 1] = tostring(i) end
print("step", table.concat(acc, ","))

-- generic for with pairs (order-independent: sum keys count)
local tt = {a = 1, b = 2, c = 3}
local cnt = 0
for k, v in pairs(tt) do cnt = cnt + v end
print("pairs", cnt)

-- nested functions and shadowing
local out = "g"
local function lvl1()
  local out = "l1"
  local function lvl2()
    return out
  end
  return lvl2()
end
print("shadow", lvl1(), out)

-- vararg forwarding
local function pass(...)
  return ...
end
local function count(...)
  local n = select('#', ...)
  local args = {...}
  return n, #args, pass(...)
end
print("pass", count(7, 8, 9))
