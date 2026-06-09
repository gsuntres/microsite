 package main

import (
	"github.com/gsuntres/microsite/cmd"
)

func main() {
	app := cmd.NewApp()
	app.Run()
}