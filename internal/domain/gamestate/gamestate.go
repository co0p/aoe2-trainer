// Package gamestate models the observed Age of Empires II game state.
package gamestate

// Resources is the amount of each resource in the stockpile.
type Resources struct {
	Wood  int
	Food  int
	Gold  int
	Stone int
}

// Villagers is the current villager assignment.
type Villagers struct {
	Wood  int
	Food  int
	Gold  int
	Stone int
	Total int
	Idle  int
}

// State is the observed game state.
type State struct {
	Resources Resources
	Villagers Villagers
	Age       string
	// Researched holds the technology IDs the game reports as done.
	Researched map[int]bool
	// Buildings counts the alive buildings of each tracked object ID.
	Buildings map[int]int
	// Units counts the alive military units of each tracked object ID.
	Units map[int]int
}
