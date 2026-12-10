package session

import (
	"strings"
	"testing"

	"github.com/co0p/aoe2-trainer/internal/domain/buildorder"
)

func TestSelectOrderShowsSignatureAuthorAndSource(t *testing.T) {
	orders := []*buildorder.BuildOrder{
		{ID: "a", Name: "Scout Rush", Author: "Sitaux", SourceURL: "https://aoebuddy.com/build-orders/a"},
		{ID: "b", Name: "Armenian Spear", Author: "Hera", Signature: true, SourceURL: "https://aoebuddy.com/build-orders/b"},
	}

	var out strings.Builder
	order, err := SelectOrder(strings.NewReader("2\n"), &out, orders)
	if err != nil {
		t.Fatal(err)
	}
	if order.ID != "b" {
		t.Errorf("selected %q, want b", order.ID)
	}

	got := out.String()
	for _, want := range []string{
		"★ Armenian Spear",
		"by Sitaux",
		"Scout Rush",
		"Source: https://aoebuddy.com/build-orders/b",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "★ Scout Rush") {
		t.Errorf("standard order shows a star:\n%s", got)
	}
}
