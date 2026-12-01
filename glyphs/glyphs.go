package glyphs

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	_ "embed"

	"charm.land/huh/v2"
	"github.com/muesli/termenv"
	"github.com/rivo/uniseg"
)

//go:embed glyphs.json
var glyphsJSON []byte

type Glyph struct {
	Icon string `json:"icon"`
	Name string `json:"name"`
}

const iconWidth = 3

func Pager() {

	var glyphs []Glyph
	var selected Glyph

	_ = json.Unmarshal(glyphsJSON, &glyphs)
	glyphOptions := make([]huh.Option[Glyph], len(glyphs))

	for i, g := range glyphs {
		title := " " + g.Icon + strings.Repeat(" ", iconWidth-uniseg.StringWidth(g.Icon)) + g.Name
		glyphOptions[i] = huh.NewOption(title, g)
	}

	_ = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[Glyph]().
				Title("Glyphs").
				Description(" ").
				Options(glyphOptions...).
				Value(&selected).
				Height(20),
			huh.NewNote(),
		),
	).Run()

	termenv.Copy(selected.Icon)
	fmt.Println(selected.Icon)

	termenv.DefaultOutput().ClearScreen()
}
