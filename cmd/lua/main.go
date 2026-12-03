package main

import (
	"os"

	"kaleido/kaleido"
)

func main() {
	os.Exit(kaleido.MainLua("lua", os.Args))
}
