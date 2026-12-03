-- functions, closures, varargs, recursion, multiple returns
local function add(x, y) return x + y end
print("add", add(2, 3))

local function counter()
  local n = 0
  return function()
    n = n + 1
    return n
  end
end
local c = counter()
print("counter", c(), c(), c())

local function varg(...)
  return select('#', ...), ...
end
print("varg", varg(1, 2, 3))

local function mr()
  return 1, 2, 3
end
local x, y, z = mr()
print("mr", x, y, z)

local function fact(n)
  if n <= 1 then return 1 end
  return n * fact(n - 1)
end
print("fact", fact(10))

local function fib(n)
  if n < 2 then return n end
  return fib(n - 1) + fib(n - 2)
end
print("fib", fib(20))

-- tail call
local function loop(n, acc)
  if n == 0 then return acc end
  return loop(n - 1, acc + n)
end
print("tail", loop(1000, 0))

-- higher order
local function map(f, t)
  local r = {}
  for i = 1, #t do r[i] = f(t[i]) end
  return r
end
local d = map(function(v) return v * 2 end, {1, 2, 3})
print("map", d[1], d[2], d[3])
