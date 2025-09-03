package main

import (
	"github.com/rivo/tview"
)

// func mainMenu(app *tview.Application) *tview.List {
// 	list := tview.NewList().
// 		AddItem("Select one of the following...", "", 's', nil).
// 		AddItem("Create a new character sheet", "new", 'n', func() {
// 			createNewPlayer(app)
// 		}).
// 		AddItem("Load a existing character sheet", "load", 'l', func() {
// 			displaySheet(app)
// 		}).
// 		AddItem("Exit", "exit the application", 'q', func() {
// 			app.Stop()
// 		})

// 	return list
// }

func main() {
	app := tview.NewApplication()
	sheet := displaySheet(app)
	if err := app.SetRoot(sheet, true).Run(); err != nil {
		panic(err)
	}

	// list := mainMenu(app)
	// if err := app.SetRoot(list, true).Run(); err != nil {
	// 	panic(err)
	// }
}
