package signal

import (
	"fmt"
	"slices"
	"strings"
)

// Entry is a game object the telemetry reports. TextMatch says whether build
// order text may name it; a name that also appears in other phrases is left
// out so it only matches through the step icon.
type Entry struct {
	Kind      Kind
	ID        int
	Name      string
	TextMatch bool
}

// Catalog is the aggregate root for the objects the telemetry reports. Its
// entries keep their order, which is the order the telemetry writes them in.
type Catalog struct {
	entries []Entry
}

// NewCatalog validates entries and returns a catalog. Kinds must be known, IDs
// must be positive, and each kind and ID pair and each name must be unique.
func NewCatalog(entries []Entry) (Catalog, error) {
	kinds := map[Kind]bool{Technology: true, Building: true, Unit: true}
	seenID := make(map[Kind]map[int]bool)
	seenName := make(map[string]bool)

	for _, entry := range entries {
		if !kinds[entry.Kind] {
			return Catalog{}, fmt.Errorf("signal: unknown kind %q for %q", entry.Kind, entry.Name)
		}
		if entry.ID <= 0 || entry.Name == "" {
			return Catalog{}, fmt.Errorf("signal: entry %q needs a name and a positive ID", entry.Name)
		}
		if seenID[entry.Kind] == nil {
			seenID[entry.Kind] = make(map[int]bool)
		}
		if seenID[entry.Kind][entry.ID] {
			return Catalog{}, fmt.Errorf("signal: duplicate %s ID %d", entry.Kind, entry.ID)
		}
		seenID[entry.Kind][entry.ID] = true

		key := strings.ToLower(entry.Name)
		if seenName[key] {
			return Catalog{}, fmt.Errorf("signal: duplicate name %q", entry.Name)
		}
		seenName[key] = true
	}

	return Catalog{entries: slices.Clone(entries)}, nil
}

// Entries returns every entry in catalog order.
func (c Catalog) Entries() []Entry {
	return slices.Clone(c.entries)
}

// TextEntries returns the entries that build order text may name.
func (c Catalog) TextEntries() []Entry {
	var entries []Entry
	for _, entry := range c.entries {
		if entry.TextMatch {
			entries = append(entries, entry)
		}
	}
	return entries
}

// ByName returns the entry with name, ignoring case.
func (c Catalog) ByName(name string) (Entry, bool) {
	for _, entry := range c.entries {
		if strings.EqualFold(entry.Name, name) {
			return entry, true
		}
	}
	return Entry{}, false
}

// IDs returns the IDs of kind in catalog order. The telemetry reads them in
// this order.
func (c Catalog) IDs(kind Kind) []int {
	var ids []int
	for _, entry := range c.entries {
		if entry.Kind == kind {
			ids = append(ids, entry.ID)
		}
	}
	return ids
}

var defaultCatalog = mustCatalog([]Entry{
	{Technology, 14, "Horse Collar", true},
	{Technology, 22, "Loom", true},
	{Technology, 101, "Feudal Age", true},
	{Technology, 102, "Castle Age", true},
	{Technology, 103, "Imperial Age", true},
	{Technology, 199, "Fletching", true},
	{Technology, 200, "Bodkin Arrow", true},
	{Technology, 203, "Bow Saw", true},
	{Technology, 202, "Double-Bit Axe", true},
	{Technology, 435, "Bloodlines", true},
	{Technology, 213, "Wheelbarrow", true},

	{Building, 10, "Archery Range", true},
	{Building, 12, "Barracks", true},
	{Building, 18, "Blacksmith", true},
	{Building, 50, "Farm", true},
	{Building, 49, "Siege Workshop", true},
	{Building, 68, "Mill", true},
	{Building, 70, "House", true},
	{Building, 71, "Town Center", true},
	{Building, 72, "Palisade Wall", true},
	{Building, 79, "Watch Tower", true},
	{Building, 82, "Castle", false},
	{Building, 84, "Market", true},
	{Building, 86, "Stable", true},
	{Building, 30, "Monastery", true},
	{Building, 45, "Dock", true},
	{Building, 562, "Lumber Camp", true},
	{Building, 584, "Mining Camp", true},

	{Unit, 4, "Archer", true},
	{Unit, 39, "Cavalry Archer", true},
	{Unit, 24, "Crossbowman", true},
	{Unit, 5, "Hand Cannoneer", true},
	{Unit, 35, "Battering Ram", true},
	{Unit, 38, "Knight", true},
	{Unit, 75, "Man-at-Arms", true},
	{Unit, 74, "Militia", true},
	{Unit, 279, "Scorpion", true},
	{Unit, 448, "Scout Cavalry", true},
	{Unit, 7, "Skirmisher", true},
	{Unit, 93, "Spearman", true},
	{Unit, 1001, "Organ Gun", true},
})

// Default returns the catalog of objects the telemetry reports.
func Default() Catalog {
	return defaultCatalog
}

func mustCatalog(entries []Entry) Catalog {
	catalog, err := NewCatalog(entries)
	if err != nil {
		panic(err)
	}
	return catalog
}
