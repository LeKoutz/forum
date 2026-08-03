package main

import (
	"forum/cmd/mockgen"
	forum "forum/src/server"
	"os"
)

func main() {
	mockgen.Run()
	forum.Main(os.Args)
}
