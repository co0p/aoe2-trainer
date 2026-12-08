// Package buildorder defines the build order model shared by all apps.
package buildorder

import (
	"encoding/json"
	"os"
)

// BuildOrder is the extracted representation of a build order.
type BuildOrder struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SourceURL string `json:"sourceUrl"`
	Author    string `json:"author,omitempty"`
	GuideURL  string `json:"guideUrl,omitempty"`
	Summary   string `json:"summary,omitempty"`
	Target    Target `json:"target"`
	Steps     []Step `json:"steps"`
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

// WriteFile writes a build order as indented JSON.
func WriteFile(path string, order *BuildOrder) error {
	data, err := json.MarshalIndent(order, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
