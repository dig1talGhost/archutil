package main

import (
	"fmt"

	"charm.land/lipgloss/v2/tree"
	"github.com/dig1talGhost/archutil/styles"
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
