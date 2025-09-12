package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func healthView() tview.Primitive {
	health := tview.NewGrid().
		SetRows(0, 0).
		SetColumns(0, 1).
		SetBorder(true).SetBorderColor(tcell.ColorRed).
		SetTitle("Health").SetTitleAlign(tview.AlignCenter).SetTitleColor(tcell.ColorRed)

	return health
}

func displaySheet(app *tview.Application) *tview.Grid {
	newPrimitive := func(text string) tview.Primitive {
		return tview.NewTextView().
			SetTextAlign(tview.AlignCenter).
			SetText(text)
	}
	name := newPrimitive("Basic Details")
	ability := newPrimitive("Ability Scores")
	health := healthView()

	sheet := tview.NewGrid().SetRows(3, 0, 3).
		SetColumns(30, 10, 30, 0, 30).
		// SetBorders(true).
		AddItem(name, 0, 0, 1, 4, 0, 0, false).
		AddItem(ability, 1, 0, 1, 2, 0, 0, false).
		AddItem(health, 0, 4, 1, 1, 0, 0, false)

	app.SetRoot(sheet, true)
	return sheet
}
