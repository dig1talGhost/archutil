package main

import "github.com/nsymx/scoopbucket/termenv"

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
