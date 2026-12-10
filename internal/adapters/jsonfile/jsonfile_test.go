package jsonfile

import (
	"testing"
	"testing/fstest"
)

func TestLoadFSReadsBuildOrdersInNameOrder(t *testing.T) {
	fsys := fstest.MapFS{
		"b.json":    {Data: []byte(`{"id":"b","name":"Second","steps":[]}`)},
		"a.json":    {Data: []byte(`{"id":"a","name":"First","steps":[]}`)},
		"notes.txt": {Data: []byte(`ignored`)},
	}

	orders, err := LoadFS(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 2 {
		t.Fatalf("orders = %d", len(orders))
	}
	if orders[0].ID != "a" || orders[1].ID != "b" {
		t.Errorf("order ids = %q, %q", orders[0].ID, orders[1].ID)
	}
	if orders[0].Name != "First" || orders[1].Name != "Second" {
		t.Errorf("order names = %q, %q", orders[0].Name, orders[1].Name)
	}
}

func TestLoadFSKeepsSignatureAndAuthor(t *testing.T) {
	fsys := fstest.MapFS{
		"a.json": {Data: []byte(`{"id":"a","name":"First","author":"Sitaux","signature":true,"steps":[]}`)},
	}

	orders, err := LoadFS(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	if !orders[0].Signature || orders[0].Author != "Sitaux" {
		t.Errorf("order = %+v, want signature and author", orders[0])
	}
}
