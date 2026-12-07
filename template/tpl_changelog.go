package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// changelog: release notes. The version rolls to the new one, then a card
// of what changed, each item tagged and checked off on a beat, then how
// to update. The product (Acme) is a stand-in: put yours in.

func init() {
	templates["changelog"] = Template{Duration: CL.update[1], Stage: (*vid).changelogStage}
}

var CL = struct{ version, notes, update span }{
	version: span{0, 3.5},
	notes:   span{3.5, 10.0},
	update:  span{10.0, 13.5},
}

func (v *vid) changelogStage() {
	v.scene(0, CL.version, v.clVersion)
	v.scene(1, CL.notes, v.clNotes)
	v.scene(2, CL.update, v.clUpdate)
}

// The version, its last digit rolling from the old to the new.
func (v *vid) clVersion() {
	a := CL.version[0]
	const size = 330.0
	roll := a + 1.4
	v.line(a+0.1, headBox(margin, 330), func() { ui.Text("Acme").Style(display(110, fg(0))) })
	ui.Row().Style(headBox(margin, 470), s.Justify(justify()), v.dyn(func(t float64) s.Attr {
		return s.Pose(s.Transform{Scale: f32(1 + kick(t, roll+0.1)*0.03)})
	})).Children(func() {
		ui.Text("2.").Style(display(size, hi(0)), v.dyn(func(t float64) s.Attr { return slam(t, a+0.4, size) }))
		// A column of digits in a window one digit high.
		ui.Box().Style(s.Height(f32(size*1.02)), s.ClipInset(s.Inset{Top: 0.001, Bottom: 0.001, Left: -40, Right: -40}), v.dyn(func(t float64) s.Attr {
			return slam(t, a+0.4, size)
		})).Children(func() {
			ui.Column().Style(v.dyn(func(t float64) s.Attr {
				return s.Pose(s.Transform{Y: f32(-size * 1.02 * outExpo(prog(t, roll, roll+0.6)))})
			})).Children(func() {
				for _, d := range []string{"3", "4"} {
					ui.Text(d).Style(display(size, hi(0)), s.Height(f32(size*1.02)))
				}
			})
		})
	})
	v.line(roll+0.6, headBox(margin, 860), func() { ui.Text("is out.").Style(display(110, fg(0))) })
}

func (v *vid) clNotes() {
	a := CL.notes[0]
	v.kicker("2.4", "WHAT'S NEW", a+0.2, ifC(th.Plates, th.OnPlate, accent(1)))
	items := []struct{ tag, text string }{
		{"NEW", "Dark mode everywhere"},
		{"NEW", "Offline sync"},
		{"FASTER", "Search, 3× quicker"},
		{"FIXED", "A crash on launch"},
	}
	tagColor := []s.Color{accent(0), accent(0), accent(2), accent(3)}
	card := ifC(th.Plates, th.OnPlate, th.Ink.Alpha(0.06))
	ink := ifC(th.Plates, accent(1), th.Ink)
	ui.Column().Style(abs(margin, 230), s.Width(W-2*margin), s.Padding(20, 44), s.Radius(f32(ifF(th.Plates, 0, 32))), s.Background(card),
		v.dyn(func(t float64) s.Attr {
			p := outExpo(prog(t, a+0.3, a+1.1))
			return s.Of(s.Opacity(f32(clamp(p*2))), s.Pose(s.Transform{Y: f32((1 - p) * 120), Scale: f32(lerp(0.95, 1, p))}))
		})).Children(func() {
		for i, it := range items {
			at := a + 1.0 + 0.25*float64(i)  // the row comes in
			done := a + 2.5 + 0.5*float64(i) // and is checked off, on a beat
			ui.Row().Style(s.Height(220), s.Gap(26), s.Align(s.Center), v.dyn(func(t float64) s.Attr {
				p := outExpo(prog(t, at, at+0.5))
				return s.Of(s.Opacity(on(t >= at)), s.X(f32((1-p)*-50)))
			})).Children(func() {
				ui.Text(it.tag).Style(mono(24, 700, ifC(th.Plates, th.OnPlate, th.Bg)), s.Background(tagColor[i]), s.Padding(8, 14), s.Radius(8), s.Width(150), s.TextAlign(s.Center))
				ui.Text(it.text).Style(text(48, 650, ink))
				ui.Spacer()
				// A spinner until it is done, then a check that lands.
				ui.Box().Style(s.Width(56), s.Height(56)).Children(func() {
					spin := ui.Box().Style(full, v.dyn(func(t float64) s.Attr { return s.Opacity(on(t < done)) }))
					ui.Watch(func() float64 { return min(v.t(), done) }, func(_, _ float64) { spin.Repaint() })
					spin.Draw(func(p *ui.Painter, r ui.Rect) {
						p.StrokePath(arcPath(r.X+28, r.Y+28, 22, v.f.Seconds()*400, 0.7), 6, ink.Alpha(0.5))
					})
					ui.Text("✓").Style(full, s.TextAlign(s.Center), text(52, 800, tagColor[i]), v.dyn(func(t float64) s.Attr { return slam(t, done, 52) }))
				})
			})
			if i < len(items)-1 {
				ui.Box().Style(s.Height(1.5), s.Background(ink.Alpha(0.12)))
			}
		}
	})
}

func (v *vid) clUpdate() {
	a := CL.update[0]
	v.head([]string{"Update", "today."}, a+0.2, 180, fg(2), hi(2), 1, 380)
	v.line(a+0.9, headBox(margin, 820), func() {
		pill("brew upgrade acme", 40, ifC(th.Plates, th.OnPlate, th.Ink), accent(0), ifC(th.Plates, accent(2), th.Bg))
	})
	v.line(a+1.2, headBox(margin, 960), func() { ui.Text("acme.dev/changelog").Style(mono(32, 600, muteOf(2))) })
}
