package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2/tree"
	"github.com/dig1talGhost/archutil/getarch"
	"github.com/dig1talGhost/archutil/ghosttp"
	"github.com/dig1talGhost/archutil/glyphs"
	"github.com/dig1talGhost/archutil/password_generator"
	"github.com/dig1talGhost/archutil/styles"
	"github.com/dig1talGhost/archutil/sysupdate"
	"github.com/nsymx/scoopbucket/termenv"
)

var (
	mainTitle = "󰣇 archutil"
	version   = "dev"
)

func greeter() {
	fmt.Println(styles.HeaderStyle.Render("", mainTitle, ""))
	t := tree.Root(styles.TreeRootStyle.Render("○ Version")).
		Child(
			tree.New().
				Root(styles.TreeChildStyle.Render(version)),
		)

	fmt.Println(t)
}

func ini() {
	fmt.Println()
	var choice string

	for {
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Description("Choose an option to execute, or exit the program.").
					Options(
						huh.NewOption("Run full system update", "opt1"),
						huh.NewOption("Initiate local HTTP server", "opt2"),
						huh.NewOption("Get latest archiso and sig", "opt3"),
						huh.NewOption("Glyphs menu", "opt4"),
						huh.NewOption("Password generator", "opt5"),
						huh.NewOption("Exit", "exit"),
					).
					Value(&choice),
			),
		)

		err := form.Run()
		if err != nil {
			termenv.StandardLogger.Fatalf("Error while rendering form: %v", err)
		}

		switch choice {
		case "opt1":
			sysupdate.UserPrompt()
		case "opt2":
			ghosttp.Serve()
		case "opt3":
			getarch.Start()
		case "opt4":
			glyphs.Pager()
		case "opt5":
			password_generator.Gen()
		case "exit":
			fmt.Println(styles.CommonStyle.Render("\nExiting..."))
			os.Exit(0)
		}

		fmt.Print("\nPress Enter to return to the menu...")
		if _, err := fmt.Scanln(); err != nil && err != io.EOF {
			termenv.StandardLogger.Printf("failed to read menu input: %v", err)
		}

		termenv.ClearScreen()
	}
}

func main() {
	termenv.DetectOS()
	termenv.ClearScreen()

	versionFlag := flag.Bool("version", false, "print current version")
	flag.Parse()
	if *versionFlag {
		fmt.Println()
		fmt.Println(styles.CommonStyle.Render("", mainTitle, "-", strings.TrimSpace(version)))
		os.Exit(0)
	}

	greeter()
	ini()
}
