package main

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// stats: numbers that move. A counter that counts up, bars that grow
// with their values, a ratio that slams in, a ring that fills. The data
// is the render plugin's own, from its docs (a dashboard of 24 cards at
// 1920×1080 on an Apple M5): put yours in, and say where it comes from.

func init() {
	templates["stats"] = Template{Duration: ST.ring[1], Stage: (*vid).statsStage}
}

var ST = struct{ count, bars, ring span }{
	count: span{0, 4.5},
	bars:  span{4.5, 9.5},
	ring:  span{9.5, 14.0},
}

const source = "24 cards at 1920×1080 · Apple M5 · MyGo's render docs"

func (v *vid) statsStage() {
	v.scene(0, ST.count, v.statCount)
	v.scene(1, ST.bars, v.statBars)
	v.scene(2, ST.ring, v.statRing)
}

// number is a figure counting up from 0 to n between a and b.
func number(n float64, decimals int, t, a, b float64) string {
	return fmt.Sprintf("%.*f", decimals, n*outExpo(prog(t, a, b)))
}

func (v *vid) footnote(i int, at float64) {
	v.line(at, headBox(margin, 1220), func() { ui.Text(source).Style(mono(24, 500, muteOf(i))) })
}

func (v *vid) statCount() {
	a := ST.count[0]
	v.kicker("01", "SPEED", a+0.2, ifC(th.Plates, th.OnPlate, accent(0)))
	ui.Column().Style(headBox(margin, 330), s.Gap(10)).Children(func() {
		ui.Text(func() string { return number(242, 0, v.t(), a+0.5, a+2.2) }).
			Style(display(400, hi(0)), s.FontFeatures("tnum"), v.dyn(func(t float64) s.Attr { return slam(t, a+0.5, 400) }))
		v.line(a+1.0, s.Of(), func() { ui.Text("frames a second").Style(display(84, fg(0))) })
		v.line(a+1.3, s.Of(), func() { ui.Text("drawn on the GPU, encoded in hardware").Style(text(40, 500, muteOf(0))) })
	})
	v.footnote(0, a+1.6)
}

func (v *vid) statBars() {
	a := ST.bars[0]
	v.kicker("02", "CPU A FRAME", a+0.2, ifC(th.Plates, th.OnPlate, accent(1)))
	v.head([]string{"Less CPU", "a frame."}, a+0.3, 140, fg(1), hi(1), 1, 200)
	bars := []struct {
		name string
		ms   float64
	}{{"GPU renderer", 1.7}, {"CPU renderer", 34}}
	const full = W - 2*margin
	for i, b := range bars {
		at := a + 1.0 + 0.4*float64(i)
		y := 560 + float64(i)*190
		ui.Row().Style(abs(margin, y), s.Width(full), s.Align(s.End)).Children(func() {
			ui.Text(b.name).Style(text(40, 650, fg(1)))
			ui.Spacer()
			ui.Text(func() string { return number(b.ms, 1, v.t(), at, at+1.0) + " ms" }).Style(text(40, 650, fg(1)), s.FontFeatures("tnum"))
		})
		ui.Box().Style(abs(margin, y+64), s.Height(70), s.Background(ifC(i == 0, hi(1), fg(1).Alpha(0.25))), v.dyn(func(t float64) s.Attr {
			return s.Width(f32(math.Max(8, full*b.ms/34*outExpo(prog(t, at, at+1.0)))))
		}))
	}
	ui.Row().Style(abs(margin, 960), s.Gap(24), s.Align(s.End)).Children(func() {
		ui.Text("20×").Style(display(190, hi(1)), s.Origin(0, 0.5), v.dyn(func(t float64) s.Attr { return slam(t, a+2.4, 190) }))
		v.line(a+2.7, s.MarginBottom(36), func() { ui.Text("less").Style(display(80, fg(1))) })
	})
	v.footnote(1, a+1.6)
}

func (v *vid) statRing() {
	a := ST.ring[0]
	v.kicker("03", "LOAD", a+0.2, ifC(th.Plates, th.OnPlate, accent(2)))
	const size, stroke = 640.0, 56.0
	fill := func(t float64) float64 { return 0.4 * outExpo(prog(t, a+0.6, a+2.2)) }
	ring := ui.Box().Style(abs((W-size)/2, 250), s.Width(size), s.Height(size))
	ui.Watch(func() float64 { return fill(v.t()) }, func(_, _ float64) { ring.Repaint() })
	ring.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-stroke)/2
		arc := func(k float64) *ui.Path { return arcPath(cx, cy, rad, -90, k) }
		p.StrokePath(arc(0.9999), stroke, fg(2).Alpha(0.14))
		if k := fill(v.f.Seconds()); k > 0.002 {
			p.StrokePath(arc(k), stroke, hi(2))
		}
	})
	ui.Column().Style(abs(0, 250), s.Width(W), s.Height(size), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(func() string { return number(0.4, 1, v.t(), a+0.6, a+2.2) }).Style(display(210, fg(2)), s.FontFeatures("tnum"))
		ui.Text("of a core").Style(text(44, 600, muteOf(2)))
	})
	v.line(a+2.4, headBox(margin, 960), func() {
		ui.Text("1.7 ms of CPU a frame,").Style(display(70, fg(2)))
		ui.Text("building included.").Style(display(70, hi(2)))
	})
	v.footnote(2, a+2.6)
}
