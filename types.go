package main

type Class struct {
	Name		  string
	Subclass      string
	HP            int
	HitDie        string
	Proficiencies []string
	Equipment     []string
	Features      []string
	Spells        []string
}

type Subclass struct {
	Name	 string
	Features []string
	Spells   []string
}