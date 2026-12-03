-- allocation / GC / stack stress
local acc = 0
for i = 1, 20000 do
  local t = {i, i + 1, i + 2}
  acc = acc + t[1]
  local s = string.rep("x", 20)
end
print("alloc", acc)

collectgarbage("collect")
local big = {}
for i = 1, 5000 do big[i] = i end
print("big", #big, big[5000])

local str = ""
for i = 1, 200 do str = str .. "a" end
print("concat", #str)

local function down(n)
  if n == 0 then return 0 end
  return 1 + down(n - 1)
end
print("deep", down(190))

-- many distinct strings (string table growth)
local names = {}
for i = 1, 2000 do names[i] = "key_" .. i end
local m = {}
for i = 1, 2000 do m[names[i]] = i end
print("strtab", m.key_1, m.key_2000)

-- table with many hash entries then resize
local h = {}
for i = 1, 3000 do h["k" .. i] = i end
local sum = 0
for k, v in pairs(h) do sum = sum + v end
print("hashsum", sum)

-- closures over loop variables, collected
local fns = {}
for i = 1, 100 do fns[i] = function() return i * 2 end end
print("closures", fns[1](), fns[100]())

collectgarbage("collect")
print("ok")
