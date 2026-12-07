package main

import "testing"

func TestAlsaCardNameFallsBackToDevice(t *testing.T) {
	if got := alsaCardName("/dev/snd/notmidi"); got != "notmidi" {
		t.Fatalf("got %q", got)
	}
	if got := alsaCardName("/dev/snd/midiC99D0"); got != "midiC99D0" {
		t.Fatalf("missing card should fall back, got %q", got)
	}
}
