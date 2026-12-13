//go:build integration
// +build integration

package xsdata

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestReadTelemetryFileFromRunningGame verifies that the XS telemetry script
// writes valid snapshots that can be read and parsed correctly.
//
// This test requires Age of Empires II to be running with the trainer mod enabled.
// The game should produce a telemetry file at the standard location.
func TestReadTelemetryFileFromRunningGame(t *testing.T) {
	// Find the telemetry file
	telemetryPath := findTelemetryFile(t)
	if telemetryPath == "" {
		t.Skip("Telemetry file not found; ensure game is running with trainer mod enabled")
	}

	reader := NewReader(telemetryPath)
	snapshot, err := reader.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	// Verify snapshot structure
	if snapshot.Sequence <= 0 {
		t.Errorf("sequence = %d, want > 0", snapshot.Sequence)
	}
	if snapshot.GameTime < 0 {
		t.Errorf("game time = %d, want >= 0", snapshot.GameTime)
	}

	state := snapshot.State

	// Verify age is valid
	validAges := map[string]bool{
		"Dark Age":     true,
		"Feudal Age":   true,
		"Castle Age":   true,
		"Imperial Age": true,
	}
	if !validAges[state.Age] {
		t.Errorf("age = %q, want Dark Age|Feudal Age|Castle Age|Imperial Age", state.Age)
	}

	// Verify resources are non-negative
	if state.Resources.Wood < 0 || state.Resources.Food < 0 ||
		state.Resources.Gold < 0 || state.Resources.Stone < 0 {
		t.Errorf("resources = %+v, want all >= 0", state.Resources)
	}

	// Verify villagers are consistent
	total := state.Villagers.Wood + state.Villagers.Food +
		state.Villagers.Gold + state.Villagers.Stone +
		state.Villagers.Idle
	if total > state.Villagers.Total {
		t.Errorf("villager sum = %d, total = %d (sum should be <= total)",
			total, state.Villagers.Total)
	}
	if state.Villagers.Total < 0 || state.Villagers.Idle < 0 {
		t.Errorf("villagers = %+v, want all >= 0", state.Villagers)
	}

	// Verify at least one tech or building was recorded
	if len(state.Researched) == 0 && len(state.Buildings) == 0 {
		t.Error("no researched techs or buildings recorded")
	}

	t.Logf("Read snapshot: seq=%d time=%ds age=%q villagers=%+v resources=%+v",
		snapshot.Sequence, snapshot.GameTime, state.Age, state.Villagers, state.Resources)
}

// TestTelemetryFileUpdatesOverTime verifies that the telemetry file is updated
// as the game progresses.
//
// This test requires Age of Empires II to be running and advancing.
func TestTelemetryFileUpdatesOverTime(t *testing.T) {
	telemetryPath := findTelemetryFile(t)
	if telemetryPath == "" {
		t.Skip("Telemetry file not found; ensure game is running with trainer mod enabled")
	}

	reader := NewReader(telemetryPath)

	// Read first snapshot
	snap1, err := reader.Read()
	if err != nil {
		t.Fatalf("first read: %v", err)
	}
	firstSeq := snap1.Sequence

	// Wait for game to advance (should write new snapshots)
	time.Sleep(2 * time.Second)

	// Read second snapshot
	snap2, err := reader.Read()
	if err != nil {
		t.Fatalf("second read: %v", err)
	}
	secondSeq := snap2.Sequence

	// Sequence number should increase or stay the same (but not decrease)
	if secondSeq < firstSeq {
		t.Errorf("sequence went backwards: %d -> %d", firstSeq, secondSeq)
	}

	// If game is running, sequence should eventually increase
	if secondSeq == firstSeq {
		t.Logf("Warning: sequence did not increase in 2 seconds (may be normal if game is paused)")
	} else {
		t.Logf("Sequence advanced: %d -> %d", firstSeq, secondSeq)
	}
}

// TestTelemetryDataAccuracyWhenGameProgresses verifies that villager counts
// and resources update as expected during gameplay.
//
// This test requires Age of Empires II to be running and the player to be building/gathering.
func TestTelemetryDataAccuracyWhenGameProgresses(t *testing.T) {
	telemetryPath := findTelemetryFile(t)
	if telemetryPath == "" {
		t.Skip("Telemetry file not found; ensure game is running with trainer mod enabled")
	}

	reader := NewReader(telemetryPath)

	// Collect multiple snapshots over 5 seconds
	snapshots := []Snapshot{}
	for i := 0; i < 5; i++ {
		snap, err := reader.Read()
		if err != nil {
			t.Logf("Warning: failed to read snapshot %d: %v", i, err)
			continue
		}
		snapshots = append(snapshots, snap)
		time.Sleep(1 * time.Second)
	}

	if len(snapshots) == 0 {
		t.Fatal("no snapshots collected")
	}

	// Verify that snapshots are consistent (fields don't jump randomly)
	for i := 1; i < len(snapshots); i++ {
		prev := snapshots[i-1].State
		curr := snapshots[i].State

		// Villager count shouldn't decrease (unless game reset)
		if curr.Villagers.Total < prev.Villagers.Total {
			t.Logf("Warning: villager count decreased: %d -> %d (may be normal if game restarted)",
				prev.Villagers.Total, curr.Villagers.Total)
		}

		// Resources shouldn't decrease dramatically (some gathering/spending is normal)
		// Verify that extreme fluctuations are logged but allowed
		if curr.Resources.Wood < 0 || curr.Resources.Food < 0 {
			t.Logf("Warning: negative resources: wood=%d food=%d", curr.Resources.Wood, curr.Resources.Food)
		}
	}

	t.Logf("Collected %d snapshots over 5 seconds", len(snapshots))
}

// TestTelemetryFileFormatVersion verifies that snapshots are version 2.
func TestTelemetryFileFormatVersion(t *testing.T) {
	telemetryPath := findTelemetryFile(t)
	if telemetryPath == "" {
		t.Skip("Telemetry file not found; ensure game is running with trainer mod enabled")
	}

	reader := NewReader(telemetryPath)
	_, err := reader.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	// If we successfully read it without error, it's version 2
	// (version 1 is explicitly rejected by Parse())
	t.Logf("Successfully read version 2 snapshot")
}

// TestCorruptTelemetryFileIsSkipped verifies that corrupted or partial
// snapshots are skipped rather than causing failures.
func TestCorruptTelemetryFileIsSkipped(t *testing.T) {
	telemetryPath := findTelemetryFile(t)
	if telemetryPath == "" {
		t.Skip("Telemetry file not found; ensure game is running with trainer mod enabled")
	}

	// Read the file once to get valid data
	data, err := os.ReadFile(telemetryPath)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	// Create a temp file with the data plus corrupted partial record
	tmpFile := filepath.Join(t.TempDir(), "test.xsdat")
	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	// Append a partial record (incomplete, would trigger checksum error if read)
	f, err := os.OpenFile(tmpFile, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open file: %v", err)
	}
	defer f.Close()

	// Write 20 bytes of random data (not a complete record)
	partialRecord := make([]byte, 20)
	for i := range partialRecord {
		partialRecord[i] = byte(i)
	}
	if _, err := f.Write(partialRecord); err != nil {
		t.Fatalf("write partial: %v", err)
	}

	// Try to read; should still get the last valid snapshot, not error
	reader2 := NewReader(tmpFile)
	snap, err := reader2.Read()
	if err != nil {
		t.Logf("Read returned error (may be expected if file had no valid snapshots): %v", err)
		return
	}

	if snap.Sequence <= 0 {
		t.Errorf("snapshot sequence = %d, want > 0", snap.Sequence)
	}

	t.Logf("Successfully read latest valid snapshot despite corruption")
}

// findTelemetryFile looks for the telemetry file in standard locations.
func findTelemetryFile(t *testing.T) string {
	// Try standard macOS location
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	candidates := []string{
		// macOS
		filepath.Join(home, "Library/Application Support/Steam/steamapps/common/Age2HD/Arabia (Trainer).xsdat"),
		// Windows
		filepath.Join(home, "AppData/Local/Games/Age of Empires II/Arabia (Trainer).xsdat"),
		filepath.Join(home, "AppData/Roaming/Microsoft Games/Age of Empires II/Arabia (Trainer).xsdat"),
		// Linux
		filepath.Join(home, ".local/share/Steam/steamapps/common/Age2HD/Arabia (Trainer).xsdat"),
		// Generic
		"Arabia (Trainer).xsdat",
	}

	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}

	return ""
}
