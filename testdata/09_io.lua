-- io library
print(io.type(io.stdout))
io.write("written", "-", "by-io.write", "\n")

local fname = "testdata/_tmp_io.txt"
local f = assert(io.open(fname, "w"))
f:write("line1\n")
f:write("line2\n", 42, "\n")
f:close()

local g = assert(io.open(fname, "r"))
print(g:read("*l"))
print(g:read("*l"))
print(g:read("*l"))
print(g:read("*l"))
g:close()

local h = assert(io.open(fname, "r"))
print(h:read("*a"))
h:close()

-- lines iterator
local n = 0
for line in io.lines(fname) do
  n = n + 1
end
print("lines", n)

os.remove(fname)
print("io ok")
