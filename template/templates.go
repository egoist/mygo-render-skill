package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The video: 4:5 for social feeds, 30 fps.
const (
	FPS = 30
	W   = 1080
	H   = 1350
)

// A Template is a video's structure: its scenes and how long it runs. Each
// is a file of its own (tpl_*.go); a style (styles.go) gives any of them its
// look. Keep the one you start from and delete the rest.
type Template struct {
	Duration float64
	Stage    func(v *vid)
}

var templates = map[string]Template{}

// tp is the template in use, chosen before the composition is made.
var tp Template

func (v *vid) stage() {
	drawBackground()
	tp.Stage(v)
}

// drawBackground is the frame's background.
func drawBackground() { ui.Box().Style(full, s.Background(th.Bg)) }

// bgOf is scene i's background: its accent plate, or the style's.
func bgOf(i int) s.Color {
	if th.Plates {
		return accent(i)
	}
	return th.Bg
}

// muteOf is quiet text on scene i.
func muteOf(i int) s.Color {
	if th.Plates {
		return th.OnPlate.Alpha(0.6)
	}
	return th.Mute
}
