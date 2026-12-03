@del /Q /S *.exe
@go build -o lua.exe ./cmd/lua
@lua.exe
::go run cmd/lua/main.go
