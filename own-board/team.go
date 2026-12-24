//go:build !js

package main

import (
	"fmt"
	"slices"
)

// Person is someone issues can be assigned to. The team is fixed, and every
// name is made up.
type Person struct{ ID, Name, Initials, Color string }

// nobody is the ID of the Unassigned choice in filters and pickers. A card
// stores it as an empty assignee.
const nobody = "none"

// team is the people of the project, then Unassigned.
func team() []Person {
	return []Person{
		{"asha", "Asha Rao", "AR", "#6554c0"},
		{"ben", "Ben Okafor", "BO", "#00875a"},
		{"carla", "Carla Mendes", "CM", "#c25100"},
		{"dev", "Dev Patel", "DP", "#0065ff"},
		{"elin", "Elin Larsson", "EL", "#ae2a6a"},
		{nobody, "Unassigned", "–", "#dfe1e6"},
	}
}

// personOf returns who a card is assigned to. An ID that is not in the team
// counts as Unassigned; the card keeps it.
func personOf(id string) Person {
	people := team()
	if i := slices.IndexFunc(people, func(p Person) bool { return p.ID == id }); i >= 0 {
		return people[i]
	}
	return people[len(people)-1]
}

// avatar is the square with a person's initials.
func avatar(p Person) string {
	class := "who"
	if p.ID == nobody {
		class += " nobody"
	}
	return fmt.Sprintf(`<span class="%s" style="background:%s">%s</span>`, class, p.Color, p.Initials)
}
