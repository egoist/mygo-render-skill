package main

import (
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// intro: titled scenes in turn, a headline, code, a list and a command.

func init() {
	templates["intro"] = Template{Duration: SC.outro[1], Stage: (*vid).introStage}
}

// The scene table, on a 120 BPM grid (beats every 0.5 s). Derive every
// time from it (SC.s1[0] + 0.6), never write a literal like 4.1.
var SC = struct{ intro, s1, s2, outro span }{
	intro: span{0, 3.5},
	s1:    span{3.5, 9.5},
	s2:    span{9.5, 15.0},
	outro: span{15.0, 19.5},
}

func (v *vid) introStage() {
	render.Layer().Style(s.Background(th.Bg))
	v.scene(0, SC.intro, v.introTitle)
	v.scene(1, SC.s1, v.compose)
	v.scene(2, SC.s2, v.renderScene)
	v.scene(3, SC.outro, v.introOutro)
}

func (v *vid) introTitle() {
	a := SC.intro[0]
	v.head([]string{"Videos,", "made in Go."}, a+0.2, 170, fg(0), hi(0), 1, 430)
	v.line(a+1.0, headBox(margin, 820), func() {
		ui.Text("with MyGo's render plugin").Style(text(48, 600, ifC(th.Plates, th.OnPlate.Alpha(0.6), th.Mute)))
	})
}

func (v *vid) compose() {
	a := SC.s1[0]
	v.kicker("01", "COMPOSE", a+0.2, ifC(th.Plates, th.OnPlate, accent(1)))
	v.head([]string{"A view is", "a frame."}, a+0.3, 150, fg(1), hi(1), 1, 200)
	v.code([]string{
		"comp := render.Composition{",
		"    Width: 1080, Height: 1350,",
		"    FPS: 30, Frames: 300,",
		"    View: func(f render.Frame) {",
		"        ui.Text(\"Hello\")",
		"    },",
		"}",
	}, a+1.1, 36, fg(1), margin, 600)
}

func (v *vid) renderScene() {
	a := SC.s2[0]
	v.kicker("02", "RENDER", a+0.2, ifC(th.Plates, th.OnPlate, accent(2)))
	v.head([]string{"Drawn on", "the GPU."}, a+0.3, 150, fg(2), hi(2), 1, 200)
	for i, l := range []string{"Metal · Direct3D 11 · Vulkan", "Motion blur, sound", "H.264, HEVC, ProRes, VP9, PNG"} {
		at := a + 1.2 + 0.35*float64(i)
		ui.Box().Style(abs(margin, 620+float64(i)*130), s.Width(W-2*margin), s.Height(2), s.Background(fg(2).Alpha(0.15)))
		ui.Text(l).Style(abs(margin, 650+float64(i)*130), text(52, 650, fg(2)), v.dyn(func(t float64) s.Attr { return slam(t, at, 52) }))
	}
}

func (v *vid) introOutro() {
	a := SC.outro[0]
	v.head([]string{"Render", "with MyGo."}, a+0.2, 170, fg(3), hi(3), 1, 400)
	v.line(a+0.9, headBox(margin, 820), func() {
		pill("go get github.com/egoist/mygo", 34, ifC(th.Plates, th.OnPlate, th.Ink), accent(0), ifC(th.Plates, accent(3), th.Bg))
	})
}
