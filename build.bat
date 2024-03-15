@del /Q /S *.exe
@go build -o lua.exe kaleido/standalone
@lua.exe
::go run kaleido/standalone
