package main

import (
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ifC(c bool, a, b s.Color) s.Color {
	if c {
		return a
	}
	return b
}

// poster is a still image, 1200×630 as link previews take it: one frame
// of its own composition.
func poster(f render.Frame) {
	v := &vid{f: f}
	bg := th.Bg
	if th.Plates {
		bg = accent(0)
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).Children(func() {
		v.kicker("NEW", "RENDER PLUGIN", -1, ifC(th.Plates, th.OnPlate, accent(0)))
		v.head([]string{"Videos,", "made in Go."}, -1, 120, fg(0), hi(0), 1, 200)
		ui.Row().Style(headBox(margin, 520), s.Justify(justify())).Children(func() {
			ui.Text("github.com/egoist/mygo").Style(mono(30, 600, ifC(th.Plates, th.OnPlate.Alpha(0.6), th.Mute)))
		})
	})
}
