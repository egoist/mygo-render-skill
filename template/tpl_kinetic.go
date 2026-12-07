package main

import (
	"math"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// kinetic: kinetic type. One idea a beat, huge and centered, words
// slamming in, inverted flashes, letters staggering, a zoom through a
// word into the next plate. No layout beyond the words.

func init() {
	templates["kinetic"] = Template{Duration: 12.5, Stage: (*vid).kineticStage}
}

// cue shows body on its own plate during [a, b): inverted cues swap the
// plate and the text.
func (v *vid) cue(a, b float64, k int, inv bool, body func(col, quiet s.Color)) {
	bg, col := bgOf(k), fg(k)
	if inv {
		bg, col = hi(k), ifC(th.Plates, accent(k), th.Bg)
	}
	v.during(a, b, func() {
		render.Layer().Style(s.Background(bg)).Children(func() {
			ui.Column().Style(full, s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
				body(col, col.Alpha(0.55))
			})
		})
	})
}

// word slams in at `at`.
func (v *vid) word(w string, at, size float64, col s.Color) {
	ui.Text(w).Style(display(size, col), v.dyn(func(t float64) s.Attr { return slam(t, at, size) }))
}

// letters rise one by one from `at`.
func (v *vid) letters(w string, at, size float64, col s.Color) {
	ui.Row().Style(s.ClipInset(s.Inset{Top: f32(-size * 0.2), Bottom: f32(-size * 0.3), Left: -40, Right: -40})).Children(func() {
		for i, r := range []rune(w) {
			b := at + 0.04*float64(i)
			ui.Text(string(r)).Style(display(size, col), v.dyn(func(t float64) s.Attr {
				p := outExpo(prog(t, b, b+0.5))
				return s.Of(s.Pose(s.Transform{Y: f32((1 - p) * size)}), s.Opacity(on(t >= b)))
			}))
		}
	})
}

func (v *vid) kineticStage() {
	v.cue(0, 1.5, 0, false, func(col, quiet s.Color) {
		v.word("Make", 0.1, 200, col)
		v.word("videos", 0.5, 200, col)
	})
	v.cue(1.5, 2.5, 0, true, func(col, quiet s.Color) {
		v.word("in Go.", 1.5, 300, col)
	})
	v.cue(2.5, 4.0, 1, false, func(col, quiet s.Color) {
		v.word("No browser.", 2.5, 130, col)
		v.word("No JavaScript.", 3.0, 130, col)
		v.word("Just Go.", 3.5, 130, hi(1))
	})
	v.cue(4.0, 5.5, 2, false, func(col, quiet s.Color) {
		v.letters("Every", 4.0, 220, col)
		v.letters("frame", 4.5, 220, hi(2))
	})
	v.cue(5.5, 7.0, 2, true, func(col, quiet s.Color) {
		v.word("is a view", 5.5, 150, col)
		v.word("of native UI.", 6.0, 110, quiet)
	})
	// "GPU" grows until it is all there is, and the next plate cuts in.
	v.cue(7.0, 8.0, 3, false, func(col, quiet s.Color) {
		ui.Text("GPU").Style(display(260, hi(3)), v.dyn(func(t float64) s.Attr {
			p := prog(t, 7.4, 8.0)
			sc := math.Exp(math.Pow(p, 2.2) * math.Log(40))
			return s.Of(slam(t, 7.0, 260), s.Pose(s.Transform{Scale: f32(sc * pw(prog(t, 7.0, 7.3), []key{{0, 1.6}, {0.45, 0.96}, {1, 1}}))}))
		}))
	})
	v.cue(8.0, 9.5, 3, true, func(col, quiet s.Color) {
		v.word("Drawn", 8.0, 200, col)
		v.word("on the GPU.", 8.4, 140, col)
	})
	v.cue(9.5, 12.5, 0, false, func(col, quiet s.Color) {
		v.letters("MyGo", 9.6, 220, col)
		v.word("render plugin", 10.1, 90, hi(0))
		ui.Box().Style(s.Height(60))
		v.line(10.8, s.Of(), func() {
			pill("go get github.com/egoist/mygo", 34, ifC(th.Plates, th.OnPlate, th.Ink), accent(0), ifC(th.Plates, accent(0), th.Bg))
		})
	})
}
