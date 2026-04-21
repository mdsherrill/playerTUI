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

func abilityScores() tview.Primitive {
	scores := []string{"Strength", "Dexterity", "Constitution", "Intelligence", "Wisdom", "Charisma"}

	list := tview.NewFrame(tview.NewList())
	for _, score := range scores {
		list.AddText(score, false, tview.AlignLeft, tcell.ColorBlue)
	}

	// ability := tview.NewBox().
	// 	// SetBorder(true).SetBorderColor(tcell.ColorGreen).
	// 	// SetTitle("Ability Scores").SetTitleAlign(tview.AlignCenter).
	// 	// SetRows(0, 0, 0, 0, 0, 0).
	// 	// SetColumns(0).
	// 	// SetTitleColor(tcell.ColorGreen).
	// 	AddItem(scores, 0, false)

	return list
}

func displaySheet(app *tview.Application) *tview.Flex {
	// Call to create cells
	newPrimitive := func(text string) tview.Primitive {
		return tview.NewTextView().
			SetTextAlign(tview.AlignCenter).
			SetText(text)
	}
	name := newPrimitive("Basic Details")
	ability := abilityScores()
	health := healthView()

	sheet := tview.NewFlex().
		// SetBorders(true).
		AddItem(name, 0, 0, false).
		AddItem(ability, 0, 0, true).
		AddItem(health, 0, 0, false)

	// sheet := tview.NewGrid().SetRows(3, 0, 3).
	// 	SetColumns(30, 10, 30, 0, 30).
	// 	// SetBorders(true).
	// 	AddItem(name, 0, 0, 1, 4, 0, 0, false).
	// 	AddItem(ability, 1, 0, 1, 2, 0, 0, false).
	// 	AddItem(health, 0, 4, 1, 1, 0, 0, false)

	app.SetRoot(sheet, true)
	return sheet
}
