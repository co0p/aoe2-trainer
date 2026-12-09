package chat

import "testing"

func TestIsStart(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"aoe2-trainer start", true},
		{"Chat: aoe2-trainer start", true},
		{"AOE2-TRAINER START", true},
		{"aoe2 trainer start", true},
		{"aoe2trainerstart", true},
		{"  aoe2-trainer   start  ", true},
		{"Chat: aoez-traimer start", true},
		{"aoe2 trainer star", true},
		{"aoe2-trainer", false},
		{"robert start", false},
		{"start", false},
		{"Chat:", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsStart(tt.text); got != tt.want {
			t.Errorf("IsStart(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

func TestIsStop(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"aoe2-trainer stop", true},
		{"Chat: aoe2-trainer stop", true},
		{"AOE2-TRAINER STOP", true},
		{"aoe2 trainer stop", true},
		{"aoe2trainerstop", true},
		{"  aoe2-trainer   stop  ", true},
		{"Chat: aoez-traimer stop", true},
		{"aoe2 trainer sto", true},
		{"aoe2-trainer", false},
		{"robert stop", false},
		{"stop", false},
		{"Chat:", false},
		{"", false},
		{"aoe2-trainer start", false},
	}
	for _, tt := range tests {
		if got := IsStop(tt.text); got != tt.want {
			t.Errorf("IsStop(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}

	if IsStart("aoe2-trainer stop") {
		t.Error("IsStart matched the stop command")
	}
}
