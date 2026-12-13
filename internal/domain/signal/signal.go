// Package signal defines the game objects a build order step can wait for, and
// the catalog that says which of them the telemetry reports.
package signal

// Kind is the type of game object a signal refers to.
type Kind string

// The kinds of game object the telemetry reports.
const (
	Technology Kind = "technology"
	Building   Kind = "building"
	Unit       Kind = "unit"
)

// Signal is a requirement of a build order step: the game must report Count
// alive objects of ID. It is a value object and is compared by its fields.
type Signal struct {
	Kind  Kind   `json:"kind"`
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}
