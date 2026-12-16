package main

import "github.com/dig1talGhost/goasis/termenv"

var (
	mainTitle = "󰣇 archutil"
	version   = "dev"
)

func main() {
	// Detect and validate environment
	termenv.DetectOS()
	termenv.ClearScreen()

	// Version flag
	getVersion()

	// Greeter + init TUI
	greeter()
	ini()
}
