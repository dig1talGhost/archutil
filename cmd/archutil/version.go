package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/dig1talGhost/archutil/styles"
)

func getVersion() {
	versionFlag := flag.Bool("version", false, "print current version")
	flag.Parse()
	if *versionFlag {
		fmt.Println()
		fmt.Println(styles.CommonStyle.Render("", mainTitle, "-", strings.TrimSpace(version)))
		os.Exit(0)
	}
}
