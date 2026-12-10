package resources

import "testing"

func TestFilesEmbedAssets(t *testing.T) {
	paths := []string{TelemetryScript, KingPortrait}
	for _, file := range StepIcons {
		paths = append(paths, file)
	}

	for _, path := range paths {
		data, err := Files.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		if len(data) == 0 {
			t.Errorf("%s is empty", path)
		}
	}
}
