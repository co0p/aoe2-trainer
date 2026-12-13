package signal

import (
	"reflect"
	"testing"
)

func TestNewCatalogRejectsDuplicateID(t *testing.T) {
	_, err := NewCatalog([]Entry{
		{Kind: Building, ID: 86, Name: "Stable"},
		{Kind: Building, ID: 86, Name: "Stable Two"},
	})
	if err == nil {
		t.Fatal("expected an error for a duplicate kind and ID")
	}
}

func TestNewCatalogRejectsDuplicateName(t *testing.T) {
	_, err := NewCatalog([]Entry{
		{Kind: Building, ID: 86, Name: "Stable"},
		{Kind: Unit, ID: 1, Name: "stable"},
	})
	if err == nil {
		t.Fatal("expected an error for a duplicate name")
	}
}

func TestNewCatalogRejectsUnknownKind(t *testing.T) {
	_, err := NewCatalog([]Entry{{Kind: Kind("ship"), ID: 13, Name: "Fishing Ship"}})
	if err == nil {
		t.Fatal("expected an error for an unknown kind")
	}
}

func TestDefaultIDsKeepTelemetryOrder(t *testing.T) {
	catalog := Default()

	if got, want := catalog.IDs(Technology), []int{14, 22, 101, 102, 103, 199, 200, 203, 202, 435, 213}; !reflect.DeepEqual(got, want) {
		t.Errorf("technology IDs = %v, want %v", got, want)
	}
	if got, want := catalog.IDs(Building), []int{10, 12, 18, 50, 49, 68, 70, 71, 72, 79, 82, 84, 86, 30, 45, 562, 584}; !reflect.DeepEqual(got, want) {
		t.Errorf("building IDs = %v, want %v", got, want)
	}
	if got, want := catalog.IDs(Unit), []int{4, 39, 24, 5, 35, 38, 75, 74, 279, 448, 7, 93, 1001}; !reflect.DeepEqual(got, want) {
		t.Errorf("unit IDs = %v, want %v", got, want)
	}
}

func TestDefaultByNameIsCaseInsensitive(t *testing.T) {
	entry, ok := Default().ByName("town center")
	if !ok || entry.Kind != Building || entry.ID != 71 {
		t.Fatalf("ByName(town center) = %+v, %v; want Town Center building 71", entry, ok)
	}
}

func TestCastleIsTrackedButNotTextMatched(t *testing.T) {
	entry, ok := Default().ByName("Castle")
	if !ok || entry.ID != 82 {
		t.Fatalf("Castle = %+v, %v; want building 82", entry, ok)
	}
	for _, text := range Default().TextEntries() {
		if text.Name == "Castle" {
			t.Fatal("Castle is text matched, want it only matched by icon")
		}
	}
}
