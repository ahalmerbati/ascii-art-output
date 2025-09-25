package main

import (
	"ascii-art-fs/functions"
	"os"
)

func main() {
	args := os.Args[1:]

	functions.HandleArgs(args)
}
