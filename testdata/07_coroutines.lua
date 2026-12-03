-- coroutines
local co = coroutine.create(function(a, b)
  print("start", a, b)
  local c = coroutine.yield(a + b)
  print("resumed", c)
  local d = coroutine.yield(c * 2)
  print("again", d)
  return "done"
end)

print("status", coroutine.status(co))
print("res1", coroutine.resume(co, 1, 2))
print("status", coroutine.status(co))
print("res2", coroutine.resume(co, 10))
print("res3", coroutine.resume(co, 20))
print("status", coroutine.status(co))
print("res4", coroutine.resume(co))

-- wrap
local f = coroutine.wrap(function(x)
  coroutine.yield(x + 1)
  return x + 2
end)
print("wrap", f(1), f(1))

-- producer/consumer
local function producer()
  return coroutine.create(function()
    for i = 1, 3 do coroutine.yield(i) end
  end)
end
local p = producer()
for i = 1, 3 do
  local _, v = coroutine.resume(p)
  print("got", v)
end
