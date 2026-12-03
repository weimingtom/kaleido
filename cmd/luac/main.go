package main

import (
	"os"

	"kaleido/kaleido"
)

func main() {
	os.Exit(kaleido.MainLuac("luac", os.Args))
}
