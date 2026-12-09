package ocr

import (
	"os"
	"strings"
	"testing"
)

func TestRecognizeFile(t *testing.T) {
	text, err := RecognizeFile("../../../testdata/chatmessage.png")
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "chat") || !strings.Contains(lower, "start") {
		t.Fatalf("text = %q", text)
	}
}

func TestRecognizeImage(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/chatmessage.png")
	if err != nil {
		t.Fatal(err)
	}
	text, err := RecognizeImage(data)
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "chat") || !strings.Contains(lower, "start") {
		t.Fatalf("text = %q", text)
	}
}
