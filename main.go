package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/rivo/tview"
)

var (
	fetch     string
	file_name string = "character_sheet.json"
	file_path string = "../saved/api/" + file_name + ".json"
)

func getAPIData(query string) (Class, error) {
	url := "https://www.dnd5eapi.co/api/2014/classes/" + query
	fmt.Println("Fetching data for query:", url)

	resp, err := http.Get(url)
	if err != nil {
		return Class{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Class{}, err
	}

	fmt.Println("Saving API to path:", file_name)
	file, err := os.Create("./saved/api/" + file_name + ".json")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	file.Write(body)

	return Class{}, nil
}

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

func init() {
	flag.StringVar(&fetch, "query", "", "endpoint of 5s API to fetch")
	flag.StringVar(&file_name, "file", "character_sheet.json", "file to save API data to")
}

func main() {
	flag.Parse()
	if fetch != "" {
		getAPIData(fetch)
	} else {
		app := tview.NewApplication()
		sheet := displaySheet(app)
		if err := app.SetRoot(sheet, true).Run(); err != nil {
			panic(err)
		}
	}
}
