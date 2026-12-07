package main

import s "github.com/egoist/mygo/style"

// A Style is a preset look: colors, type and how scenes cut. Pick one with
// -style, or add your own.
type Style struct {
	Bg, Ink, Mute s.Color
	// Accents color the scenes in turn: the accent line of a title, or the
	// whole plate when Plates is set.
	Accents []s.Color
	// Plates fills each scene with its accent, and sets text in OnPlate.
	Plates  bool
	OnPlate s.Color

	Display       string  // headline family
	DisplayWeight int     // 100 to 900
	Tracking      float64 // headline letter spacing, in ems
	Text, Mono    string  // body and code families
	Center        bool    // headlines centered rather than at the left margin
	HeadScale     float64 // headline sizes times this; 0 is 1 (mono runs wide)
	Cut           Cut
	// Code colors: keywords, strings, comments.
	Keyword, String, Comment s.Color
}

// Cut is how one scene gives way to the next.
type Cut int

const (
	Slam Cut = iota // the next plate slams in from a side, alternating
	Fade            // blur, scale and opacity across the boundary
	Wipe            // the old scene slides left, the new one is uncovered
	Hard            // a hard cut on the beat
)

// The five colors of MyGo's wordmark.
var bangs = []s.Color{s.RGB(99, 192, 232), s.RGB(240, 137, 164), s.RGB(114, 221, 122), s.RGB(240, 219, 110), s.RGB(165, 167, 230)}

var styles = map[string]Style{
	// bold: full-bleed flat plates, heavy tight type, plates slamming in.
	// No windows, glows, gradients, shadows or grain.
	"bold": {
		Bg: s.Hex("#0a0a0a"), Ink: s.Hex("#f5f5f2"), Mute: s.Hex("#a1a1a1"),
		Accents: bangs, Plates: true, OnPlate: s.Hex("#0a0a0a"),
		Display: "Geist", DisplayWeight: 800, Tracking: -0.055, Text: "Geist", Mono: "Geist Mono",
		Cut: Slam, Keyword: s.Hex("#0a0a0a"), String: s.Hex("#0a0a0a"), Comment: s.RGBA(10, 10, 10, 0.55),
	},
	// keynote: a black stage, big centered type, soft blur-in fades.
	"keynote": {
		Bg: s.Hex("#000000"), Ink: s.Hex("#f5f5f7"), Mute: s.Hex("#86868b"),
		Accents: []s.Color{s.Hex("#2997ff"), s.Hex("#bf5af2"), s.Hex("#ff9f0a"), s.Hex("#30d158")},
		Display: "Geist", DisplayWeight: 650, Tracking: -0.035, Text: "Geist", Mono: "Geist Mono", Center: true,
		Cut: Fade, Keyword: s.Hex("#ff7ab2"), String: s.Hex("#ff8170"), Comment: s.Hex("#6c7986"),
	},
	// editorial: warm paper, a serif display (New York, macOS's), thin rules,
	// calm wipes.
	"editorial": {
		Bg: s.Hex("#f3efe6"), Ink: s.Hex("#1b1a17"), Mute: s.Hex("#6f6a60"),
		Accents: []s.Color{s.Hex("#c2410c"), s.Hex("#1d4ed8"), s.Hex("#15803d"), s.Hex("#7c3aed")},
		Display: "New York", DisplayWeight: 600, Tracking: -0.025, Text: "Geist", Mono: "Geist Mono",
		Cut: Wipe, Keyword: s.Hex("#c2410c"), String: s.Hex("#15803d"), Comment: s.Hex("#8a8478"),
	},
	// terminal: phosphor on black, mono everything, hard cuts.
	"terminal": {
		Bg: s.Hex("#0b0f0c"), Ink: s.Hex("#d7e3d9"), Mute: s.Hex("#6b7d70"),
		Accents: []s.Color{s.Hex("#7ee787"), s.Hex("#79c0ff"), s.Hex("#ffa657"), s.Hex("#d2a8ff")},
		Display: "Geist Mono", DisplayWeight: 700, Tracking: -0.02, HeadScale: 0.8, Text: "Geist Mono", Mono: "Geist Mono",
		Cut: Hard, Keyword: s.Hex("#ff7b72"), String: s.Hex("#a5d6ff"), Comment: s.Hex("#6b7d70"),
	},
}

// th is the style in use, chosen before the composition is made.
var th = styles["bold"]

// accent is scene i's color.
func accent(i int) s.Color { return th.Accents[i%len(th.Accents)] }

// fg is the text color of scene i: dark on a plate, ink otherwise.
func fg(i int) s.Color {
	if th.Plates {
		return th.OnPlate
	}
	return th.Ink
}

// hi is the accent line's color in scene i.
func hi(i int) s.Color {
	if th.Plates {
		return th.OnPlate
	}
	return accent(i)
}
