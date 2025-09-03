package main

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var (
	classes = []string{
		"Barbarian",
		"Bard",
		"Cleric",
		"Druid",
		"Fighter",
		"Monk",
		"Paladin",
		"Ranger",
		"Rogue",
		"Sorcerer",
		"Warlock",
		"Wizard",
	}
)

func createNewPlayer(app *tview.Application) {
	form := tview.NewForm().
		AddInputField("Name", "", 20, nil, nil).
		AddDropDown("Class", classes, 0, nil).
		AddInputField("Subclass", "", 20, nil, nil).
		AddInputField("HP", "", 20, nil, nil).
		AddInputField("Hit Die", "", 20, nil, nil)
	// AddButton("Create", func() {
	// 	app.SetRoot(mainMenu(app), true)
	// }).
	// AddButton("Cancel", func() {
	// 	app.SetRoot(mainMenu(app), true)
	// })

	form.SetBorder(true).SetTitle("Create New Character").SetTitleAlign(tview.AlignLeft).SetBorderColor(tcell.ColorTeal)
	app.SetRoot(form, true)
}

func exportClass() {
	fmt.Print("Exporting class...")
}
