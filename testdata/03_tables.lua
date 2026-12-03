-- tables, length, concat, insert/remove, sort
local t = {1, 2, 3}
print("#t", #t)
t[#t + 1] = 4
print("#t+1", #t, t[4])

table.insert(t, 1, 0)
print("insert", #t, t[1], t[2], t[5])
table.remove(t, 1)
print("remove", #t, t[1])

local s = table.concat({"a", "b", "c"}, "-")
print("concat", s)

local u = {5, 3, 9, 1, 7}
table.sort(u)
print("sorted", u[1], u[2], u[3], u[4], u[5])
table.sort(u, function(a, b) return a > b end)
print("revsorted", u[1], u[2], u[3], u[4], u[5])

-- hash part
local h = {name = "lua", version = 5.1}
print("hash", h.name, h["version"], h.missing)

-- nested
local n = {a = {b = {c = 42}}}
print("nested", n.a.b.c)

-- table.maxn
print("maxn", table.maxn({1, 2, nil, 4}))

-- unpack
print("unpack", unpack({10, 20, 30}))
