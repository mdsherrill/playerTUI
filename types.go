package main

import (
	"io"
	"net/http"
	"os"
)

type Class struct {
	Name          string
	Subclass      string
	HP            int
	HitDie        string
	Proficiencies []string
	Equipment     []string
	Features      []string
	Spells        []string
}

type Subclass struct {
	Name     string
	Features []string
	Spells   []string
}

func FetchClass(name string) (Class, error) {
	url := "https://www.dnd5eapi.co/api/classes/" + name
	resp, err := http.Get(url)
	if err != nil {
		return Class{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Class{}, err
	}

	file, err := os.Create("character_sheet.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	file.Write(body)

	return Class{}, nil
}
