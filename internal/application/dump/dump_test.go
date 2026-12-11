package dump

import (
	"bytes"
	"strings"
	"testing"
)

func TestDumpSnapshot(t *testing.T) {
	// Use the fixture from xsdata tests
	var out bytes.Buffer
	err := DumpSnapshot("../../adapters/xsdata/testdata/snapshot.xsdat", &out)
	if err != nil {
		t.Fatalf("DumpSnapshot: %v", err)
	}

	output := out.String()

	// Verify key fields are in the output
	checks := []string{
		"sequence:",
		"game time:",
		"age: Feudal Age",
		"resources:",
		"villagers:",
		"researched:",
		"building ",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("output missing %q:\n%s", check, output)
		}
	}
}
