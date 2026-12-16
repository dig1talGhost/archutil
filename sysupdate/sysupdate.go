package sysupdate

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/dig1talGhost/archutil/styles"
	"github.com/dig1talGhost/goasis/termenv"
)

func UpdateArch() {
	cmd := exec.Command("sudo", "pacman", "-Syu")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		fmt.Println(styles.ErrorStyle.Render("ERROR:"), "failed to run system upgrade")
		return
	}
}

func UserPrompt() {
	PromptTrue := termenv.Prompt(os.Stdin, "Perform full system upgrade now? [Yy/Nn]:")
	if !PromptTrue {
		fmt.Println(styles.ErrorStyle.Render("ERROR:"), "aborted by the user")
		return
	}

	UpdateArch()
}
