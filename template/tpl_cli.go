package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cli: a terminal session. Commands typed with a caret, output streaming
// in, a progress line that counts, the result in the accent. The output is
// this template's own, from a real run: quote real runs of yours.

func init() {
	templates["cli"] = Template{Duration: 11.5, Stage: func(v *vid) { v.scene(0, span{0, 11.5}, v.cliStage) }}
}

var CLI = struct{ win, build, run, frames, done, caption float64 }{
	win: 0.7, build: 1.8, run: 3.0, frames: 3.9, done: 6.0, caption: 6.9,
}

func (v *vid) cliStage() {
	v.head([]string{"From go build", "to an MP4."}, 0.15, 120, fg(0), hi(0), 1, 140)
	const size = 32.0
	green := s.Hex("#7ee787")
	ink := s.Hex("#e6edf3")
	dim := s.Hex("#7d8590")
	prompt := func(cmd string, at float64) {
		ui.Row().Style(s.Height(f32(size*1.6)), s.Align(s.Center), v.dyn(func(t float64) s.Attr { return s.Opacity(on(t >= at-0.5)) })).Children(func() {
			ui.Text("❯ ").Style(mono(size, 700, accent(0))).PreserveSpaces()
			ui.Text(func() string { return typed(cmd, v.t(), at, at+0.45) }).Style(mono(size, 500, ink)).PreserveSpaces()
			ui.Box().Style(s.Width(f32(size*0.55)), s.Height(f32(size*1.2)), s.Background(ink), v.dyn(func(t float64) s.Attr {
				blink := int(t*2.5)%2 == 0
				return s.Opacity(on(t >= at-0.5 && t < at+0.9 && (blink || (t >= at && t < at+0.45))))
			}))
		})
	}
	out := func(at float64, body func()) {
		ui.Row().Style(s.Height(f32(size*1.6)), s.Align(s.Center), v.dyn(func(t float64) s.Attr {
			p := outExpo(prog(t, at, at+0.3))
			return s.Of(s.Opacity(on(t >= at)), s.Pose(s.Transform{Y: f32((1 - p) * 10)}))
		})).Children(body)
	}
	ui.Column().Style(abs(60, 480), s.Width(W-120), s.Height(640), s.Radius(24), s.Background(s.Hex("#0d1117")),
		s.BorderWidth(1.5), s.BorderColor(s.RGBA(255, 255, 255, 0.12)), s.Shadow(s.BoxShadow{Y: 40, Blur: 90, Color: s.RGBA(0, 0, 0, 0.5)}),
		v.dyn(func(t float64) s.Attr {
			p := outExpo(prog(t, CLI.win, CLI.win+1.0))
			return s.Of(s.Opacity(f32(clamp(p*2.5))), s.Pose(s.Transform{Y: f32((1 - p) * 200), Scale: f32(lerp(0.94, 1, p) * (1 + kick(t, CLI.done)*0.015))}))
		})).Children(func() {
		ui.Row().Style(s.Height(56), s.PaddingX(22), s.Gap(10), s.Align(s.Center)).Children(func() {
			for _, c := range []string{"#ff5f57", "#febc2e", "#28c840"} {
				ui.Box().Style(s.Width(15), s.Height(15), s.Radius(8), s.Background(s.Hex(c)))
			}
			ui.Spacer()
			ui.Text("~/my-video").Style(mono(22, 500, dim))
			ui.Spacer()
			ui.Box().Style(s.Width(60))
		})
		ui.Column().Style(s.Padding(20, 34)).Children(func() {
			prompt("go build -o bin/video .", CLI.build)
			prompt("bin/video -o out/video.mp4", CLI.run)
			out(CLI.frames, func() {
				ui.Text(func() string {
					n := int(585 * prog(v.t(), CLI.frames, CLI.done-0.2))
					return fmt.Sprintf("10 processes: %d/585 frames", n)
				}).Style(mono(size, 500, dim), s.FontFeatures("tnum"))
			})
			out(CLI.frames, func() {
				ui.Box().Style(s.Width(f32(W-120-68)), s.Height(10), s.Radius(5), s.Background(s.RGBA(255, 255, 255, 0.08))).Children(func() {
					ui.Box().Style(s.Height(10), s.Radius(5), s.Background(accent(0)), v.dyn(func(t float64) s.Attr {
						return s.Width(f32(float64(W-120-68) * prog(t, CLI.frames, CLI.done-0.2)))
					}))
				})
			})
			out(CLI.done, func() {
				ui.Text("~/my-video/out/video.mp4").Style(mono(size, 600, green))
				ui.Text(" in 2.33s").Style(mono(size, 500, ink)).PreserveSpaces()
			})
			prompt("", CLI.done+0.6)
		})
	})
	v.line(CLI.caption, headBox(margin, 1150), func() {
		ui.Text("19.5 s of video in 2.3 s,").Style(display(56, fg(0)))
		ui.Text("on 10 cores.").Style(display(56, hi(0)))
	})
}
