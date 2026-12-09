//go:build integration

package main

import (
	"testing"
	"time"

	"github.com/co0p/aoe2-trainer/internal/adapters/ocr"
	"github.com/co0p/aoe2-trainer/internal/adapters/screencapture"
	"github.com/co0p/aoe2-trainer/internal/application/chat"
)

// TestGameChatStartCommand reads the live game window. Start Age of Empires II,
// type "aoe2-trainer start" in the in-game chat, and switch to the game while
// the test waits.
func TestGameChatStartCommand(t *testing.T) {
	const wait = 60 * time.Second

	t.Logf("switch to Age of Empires II and type %q in chat within %s", chat.StartCommand, wait)

	deadline := time.Now().Add(wait)
	lastText := ""
	var lastErr error
	for {
		window, err := screencapture.FindGame()
		if err == nil && window.OnScreen {
			frame, err := window.Capture()
			if err != nil {
				lastErr = err
			} else {
				text, err := ocr.RecognizeImage(frame)
				switch {
				case err != nil:
					lastErr = err
				case chat.IsStart(text):
					return
				default:
					lastText = text
				}
			}
		}

		if time.Now().After(deadline) {
			t.Fatalf("start command not found within %s; last OCR text: %q, last error: %v", wait, lastText, lastErr)
		}
		time.Sleep(time.Second)
	}
}
