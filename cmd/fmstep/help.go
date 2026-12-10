package main

// FM-STEP 0.10.0: HELP replaces the guided tour.
//
// The tour (0.7 era) asked for steps the app no longer has (SAMPLE used to be the track
// list) and could not be left. HELP is a few pages of quick reference that open over
// whatever is on screen and close with any button:
//
//   SHIFT + 16 LEVELS   open HELP (any time)
//   screen left / right, - / +, DATA push   page back / next
//   any other button    close (the button does nothing else)
//
// It opens once by itself on the first start (FMSTEP/user/help_v1_seen marks it seen).

import (
	"fmt"
	"os"
	"path/filepath"

	"fmstep/internal/controls"
	"fmstep/internal/gfx"
)

type helpState struct {
	on   bool
	page int
}

type helpPage struct {
	title string
	lines [][2]string // control, what it does ("" control: a plain line)
}

var helpPages = []helpPage{
	{"WELCOME TO FM-STEP", [][2]string{
		{"", "A GROOVEBOX FOR THE MPC SAMPLE."},
		{"TRACKS 1-8", "SYNTHS"},
		{"TRACKS 9-16", "SAMPLES: BANKS A-H"},
		{"PLAY", "THE STARTER GROOVES"},
		{"SHIFT + 16 LEVELS", "THIS HELP, ANY TIME"},
		{"SHIFT + STOP, STOP", "SAVE AND EXIT TO STOCK"},
		{"", "PAGES: SCREEN BUTTONS OR - / +"},
	}},
	{"PLAY THE SOUND", [][2]string{
		{"PADS", "PLAY THE SELECTED TRACK"},
		{"K1 K2 K3", "THE SETTINGS ON SCREEN"},
		{"SCREEN L / R", "PAGE DOWN / UP"},
		{"SCREEN MIDDLE", "THE OTHER FACE OF A VIEW"},
		{"SHIFT + DATA", "FINE-TUNE THE LAST KNOB"},
		{"SHIFT + PUSH", "RESET IT (TWICE: PAGE)"},
		{"- / +", "OCTAVE"},
		{"SHIFT + - / +", "UNDO / REDO"},
	}},
	{"SEQUENCE", [][2]string{
		{"SEQ", "TRACKS · AGAIN: STEP EDIT"},
		{"SAMPLE", "THE TRACK'S SOUND PAGES"},
		{"PADS (STEPS)", "STEP ON / OFF"},
		{"HOLD STEP + K", "NOTE · VELOCITY · LENGTH"},
		{"SEQ RECORD", "RECORD PADS AND KNOBS"},
		{"SHIFT + LOOP", "PATTERNS (A-H, 128)"},
		{"LOOP + PAD", "PATTERN LENGTH"},
		{"TAP TEMPO", "TAP · HOLD + DATA: BPM"},
	}},
	{"MIX AND PERFORM", [][2]string{
		{"KNOB FX", "MIXER · AGAIN: RACK"},
		{"PAD FX", "EFFECTS · FADER RIDES ONE"},
		{"HOLD PAD FX + PAD", "1-8 PICK · 9-16 ON / OFF"},
		{"SHIFT + KNOB FX", "ALL EFFECTS OFF"},
		{"MUTE", "MUTES AND SOLOS"},
		{"NOTE REPEAT + PADS", "ROLLS"},
		{"16 LEVELS", "THE VISUALIZER"},
	}},
	{"SAMPLES AND SAVING", [][2]string{
		{"SAMPLE SELECT", "SAMPLE LIBRARY"},
		{"CHOP", "PAD SHAPER · NEXT PAGE"},
		{"PAD BANK", "THE TRACK'S BANKS A-H"},
		{"SAMPLE RECORD", "MIXTAPE: RECORD THE JAM"},
		{"SHIFT + SAMPLE SEL", "SOUNDS"},
		{"SHIFT + PAD 16", "PROJECT: SAVE · SLOTS"},
		{"", "SAVED EVERY 30 S AND ON EXIT."},
		{"", "YOUR WAVS: FMSTEP/SAMPLES ON THE CARD"},
	}},
	{"LEAVING AND SAFETY", [][2]string{
		{"SHIFT + STOP, STOP", "SAVE, RESTART TO THE MENU"},
		{"SHIFT + STOP, PLAY", "SAVE AND POWER OFF"},
		{"STOP, STOP", "SILENCE AT ONCE"},
		{"", "IF IT FREEZES: HOLD POWER UNTIL OFF,"},
		{"", "TAKE THE CARD OUT, POWER ON."},
		{"", "NOTHING ON THE MPC IS CHANGED."},
		{"", "LOGS: FMSTEP/LOGS ON THE CARD"},
	}},
}

func (a *app) helpOpen(page int) {
	a.help = helpState{on: true, page: page}
	a.allNotesOff()
	a.log("HELP_OPEN page=%d", page+1)
	a.dirty = true
}

func (a *app) helpClose() {
	a.help.on = false
	if a.user != "" {
		os.WriteFile(filepath.Join(a.user, "help_v1_seen"), []byte("1\n"), 0644)
	}
	a.log("HELP_CLOSE")
	a.dirty = true
}

// helpButton: called first for every button. True = the press belongs to HELP.
func (a *app) helpButton(note byte, down bool) bool {
	if !a.help.on {
		if down && a.shift && note == controls.Btn16Levels && a.mode != modeConfirmExit {
			a.helpOpen(0)
			return true
		}
		return false
	}
	if note == controls.BtnShift { // SHIFT keeps working underneath, so SHIFT + 16 LEVELS does not close it at once
		a.shift = down
		return true
	}
	if !down {
		return true
	}
	n := len(helpPages)
	switch note {
	case controls.BtnScreenLeft, controls.BtnMinus:
		a.help.page = (a.help.page + n - 1) % n
	case controls.BtnScreenRight, controls.BtnPlus, controls.BtnDataPush:
		a.help.page = (a.help.page + 1) % n
	default:
		a.helpClose()
	}
	a.dirty = true
	return true
}

func (a *app) overlayHelp(c *gfx.Canvas) {
	pg := &helpPages[a.help.page]
	c.Clear(uBG)
	c.Text(12, 16, pg.title, gfx.Title, uText, gfx.Left|gfx.Mid)
	c.Text(308, 16, fmt.Sprintf("%d / %d", a.help.page+1, len(helpPages)), gfx.Label, uLime, gfx.Right|gfx.Mid)
	c.Rect(12, 29, 296, 1, uFaint, 1)
	y := 44.0
	for _, ln := range pg.lines {
		if ln[0] == "" {
			c.Text(12, y, ln[1], gfx.Small, uDim, gfx.Left|gfx.Mid)
		} else {
			c.Text(12, y, ln[0], gfx.Small, uLime, gfx.Left|gfx.Mid)
			c.Text(142, y, ln[1], gfx.Small, uText, gfx.Left|gfx.Mid)
		}
		y += 20
	}
	// page dots
	for i := range helpPages {
		col := uint32(uFaint)
		if i == a.help.page {
			col = uLime
		}
		c.Circle(160-float64(len(helpPages)-1)*6+float64(i)*12, 206, 2.5, col, 1)
	}
	c.RoundRect(8, 216, 304, 18, 9, uPanel, 1)
	c.Text(160, 225, "SCREEN L/R OR -/+: PAGES  ·  ANY OTHER BUTTON: CLOSE", gfx.Small, uDim, gfx.Center|gfx.Mid)
}
