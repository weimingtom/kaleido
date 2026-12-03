-- basic syntax, arithmetic, comparison, logic
print("hello", 1, 2.5, true, nil)

local a, b = 10, 3
print(a + b, a - b, a * b, a % b, a ^ 2)
print(a == b, a ~= b, a < b, a <= b, a > b, a >= b)
print(-a, not a, a and b, a or b, nil or "dflt", false and 1)

-- numeric coercion, floor division is absent in 5.1
print(7 / 2, 7 % 3, -7 % 3, 2 ^ 10)

local s = 0
for i = 1, 100 do
  s = s + i
end
print("sum", s)

local t = {}
for i = 1, 10 do
  t[i] = i * i
end
local ts = 0
for k, v in ipairs(t) do
  ts = ts + v
end
print("squares", ts)

-- while / repeat
local n = 0
while n < 5 do n = n + 1 end
repeat n = n - 1 until n == 0
print("n", n)
