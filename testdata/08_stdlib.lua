-- standard library: math, os, type, tonumber/tostring
print(math.abs(-3), math.floor(3.7), math.ceil(3.2))
print(math.max(1, 5, 3), math.min(1, 5, 3))
print(math.sqrt(16), math.pow(2, 8))
print(math.huge, math.pi > 3.14)
print(math.fmod(7, 3))
print(math.modf(3.7))

print(type(1), type("s"), type(true), type(nil), type({}), type(print))
print(tonumber("42"), tonumber("0x10"), tonumber("3.5"), tonumber("zz"))
print(tostring(42), tostring(3.5), tostring(true), tostring(nil))

print(os.time() > 0)
print(type(os.clock()))
print(os.getenv("PATH") ~= nil)
print(tonumber(os.date("%Y")) >= 2020)
print(os.date("%d/%m/%Y") ~= "")

-- os.time / os.date / os.difftime with an explicit timestamp
local t0 = os.time({year = 2020, month = 6, day = 15, hour = 13, min = 45, sec = 30})
print("ostime", t0 > 0)
local tt = os.date("*t", t0)
print("osdatetab", tt.year, tt.month, tt.day, tt.hour, tt.min, tt.sec)
print("osdatefmt", os.date("%Y-%m-%d %H:%M:%S", t0))
print("osdateutc", os.date("!%Y-%m-%d %H:%M:%S", 0))
print("osdifftime", os.difftime(t0, 0) > 0)

print(next({}), next({10}))
print(rawequal("a", "a"), rawget({5}, 1), rawset({}, 1, 2)[1])
print(unpack({1, 2, 3}))
print(collectgarbage("count") > 0)
