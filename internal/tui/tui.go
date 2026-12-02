package tui

import (
	"fmt"
	"io"
	"os"

	"charm.land/huh/v2"
	"github.com/dig1talGhost/archutil/getarch"
	"github.com/dig1talGhost/archutil/ghosttp"
	"github.com/dig1talGhost/archutil/glyphs"
	"github.com/dig1talGhost/archutil/internal/logger"
	"github.com/dig1talGhost/archutil/internal/styles"
	"github.com/dig1talGhost/archutil/internal/terminal"
	"github.com/dig1talGhost/archutil/password_generator"
	"github.com/dig1talGhost/archutil/sysupdate"
)

func Menu() {

	fmt.Println()
	var choice string

	for {
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Main Menu").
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
			logger.Standard.Fatalf("Error running form: %v", err)
		}

		switch choice {
		case "opt1":
			sysupdate.UserPrompt()
		case "opt2":
			ghosttp.Serve()
		case "opt3":
			getarch.Latest()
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
			logger.Standard.Printf("failed to read menu input: %v", err)
		}

		terminal.ClearScreen()
	}
}
