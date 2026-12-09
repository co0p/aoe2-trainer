// Package buildorder defines the build order domain model.
package buildorder

import "time"

// BuildOrder is the extracted representation of a build order.
type BuildOrder struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	SourceURL   string    `json:"sourceUrl"`
	ExtractedAt time.Time `json:"extractedAt"`
	Author      string    `json:"author,omitempty"`
	GuideURL    string    `json:"guideUrl,omitempty"`
	Summary     string    `json:"summary,omitempty"`
	Target      Target    `json:"target"`
	Steps       []Step    `json:"steps"`
}

// Target holds the headline timings of a build order.
type Target struct {
	Population int    `json:"population,omitempty"`
	Villagers  int    `json:"villagers,omitempty"`
	FeudalTime string `json:"feudalTime,omitempty"`
}

// Step is a single action in a build order.
type Step struct {
	Number        int            `json:"number"`
	Age           string         `json:"age"`
	Text          string         `json:"text"`
	Icon          string         `json:"icon,omitempty"`
	Villagers     *int           `json:"villagers,omitempty"`
	VillagerSplit *VillagerSplit `json:"villagerSplit,omitempty"`
	Moves         []Move         `json:"moves,omitempty"`
}

// VillagerSplit is the villager count assigned to each resource at a step.
type VillagerSplit struct {
	Wood  int `json:"wood"`
	Food  int `json:"food"`
	Gold  int `json:"gold"`
	Stone int `json:"stone"`
}

// Move is a villager reassignment between resources.
type Move struct {
	Amount int    `json:"amount"`
	From   string `json:"from,omitempty"`
	To     string `json:"to"`
}
