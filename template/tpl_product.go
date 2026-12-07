package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// product: an app window of real MyGo widgets (a switch, a slider, a
// progress bar, buttons), driven by a pointer that moves on arcs and
// clicks, with a callout naming each widget as it is used. The widgets
// take signals, which follow the frame.

func init() {
	templates["product"] = Template{Duration: 12.5, Stage: func(v *vid) { v.scene(0, span{0, 12.5}, v.productStage) }}
}

// The product's beats.
var PR = struct{ win, toSwitch, click1, toSlider, drag0, drag1, toButton, click2, done, toast float64 }{
	win: 0.7, toSwitch: 2.3, click1: 3.0, toSlider: 3.6, drag0: 4.2, drag1: 5.2, toButton: 5.9, click2: 6.6, done: 8.6, toast: 8.8,
}

func (v *vid) productStage() {
	v.head([]string{"Real widgets,", "in every frame."}, 0.15, 110, fg(0), hi(0), 1, 150)

	on := ui.NewSignal(false)
	level := ui.NewSignal(0.3)
	ui.Watch(func() bool { return v.t() >= PR.click1 }, func(x, _ bool) { on.Set(x) })
	ui.Watch(func() float64 {
		return 0.3 + 0.55*inOutCubic(prog(v.t(), PR.drag0, PR.drag1))
	}, func(x, _ float64) { level.Set(x) })
	progress := func() float64 { return inOutCubic(prog(v.t(), PR.click2+0.1, PR.done)) }

	var sw, slider, button ui.Element
	label := text(17, 500, s.Hex("#f5f5f7"))
	quiet := text(14, 500, s.Hex("#98989d"))
	// The window, laid out at a desktop's size (480 wide) and shown at
	// winScale, as a Retina screen shows it: widgets keep their real
	// proportions. It rises in tilted, then holds still for the pointer.
	const winW, winScale = 480.0, 1.8
	ui.Column().Style(abs((W-winW)/2, 470), s.Width(winW), s.Radius(14), s.Background(s.Hex("#1c1c1e")),
		s.BorderWidth(1.5), s.BorderColor(s.RGBA(255, 255, 255, 0.1)),
		s.Shadow(s.BoxShadow{Y: 40, Blur: 90, Color: s.RGBA(0, 0, 0, 0.55)}),
		v.dyn(func(t float64) s.Attr {
			p := outExpo(prog(t, PR.win, PR.win+1.2))
			return s.Of(s.Opacity(f32(clamp(p*2.5))), s.Pose(s.Transform{
				Y: f32((1 - p) * 300), RotateX: f32((1 - p) * 24), Perspective: 1400, OriginY: s.Frac(0),
				Scale: f32(winScale * lerp(0.9, 1, p) * (1 + kick(t, PR.click1)*0.01 + kick(t, PR.click2)*0.012)),
			}))
		})).Children(func() {
		ui.Row().Style(s.Height(34), s.PaddingX(13), s.Gap(7), s.Align(s.Center)).Children(func() {
			for _, c := range []string{"#ff5f57", "#febc2e", "#28c840"} {
				ui.Box().Style(s.Width(11), s.Height(11), s.Radius(6), s.Background(s.Hex(c)))
			}
			ui.Spacer()
			ui.Text("Export").Style(text(13, 600, s.Hex("#98989d")))
			ui.Spacer()
			ui.Box().Style(s.Width(40))
		})
		ui.Column().Style(s.Padding(18, 24, 22, 24), s.Gap(20)).Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text("Motion blur").Style(label)
					ui.Text("Five samples a frame").Style(quiet)
				})
				ui.Spacer()
				sw = ui.Switch(on, "").Label("Motion blur")
			})
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Row().Children(func() {
					ui.Text("Quality").Style(label)
					ui.Spacer()
					ui.Text(func() string { return itoa(int(math.Round(level.Get()*100))) + "%" }).Style(label)
				})
				slider = ui.Slider(level, 0, 1).Label("Quality")
			})
			ui.ProgressBar(progress)
			ui.Row().Style(s.Gap(10), s.Justify(s.End)).Children(func() {
				ui.Button("Cancel")
				button = ui.PrimaryButton(func() string {
					if v.t() >= PR.done {
						return "Done"
					}
					return "Render"
				})
			})
		})
	})

	// The toast, when the render is done.
	ui.Row().Style(abs(0, 1180), s.Width(W), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(14), s.Align(s.Center), s.Padding(18, 30), s.Radius(999), s.Background(s.Hex("#2c2c2e")),
			s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.5)}), v.dyn(func(t float64) s.Attr {
				p := outExpo(prog(t, PR.toast, PR.toast+0.6))
				return s.Of(s.Opacity(f32(clamp(p*2))), s.Pose(s.Transform{Y: f32((1 - p) * 60)}))
			})).Children(func() {
			ui.Text("✓").Style(text(30, 700, s.Hex("#30d158")))
			ui.Text("Saved video.mp4").Style(text(30, 600, s.Hex("#f5f5f7")))
		})
	})

	// Where the pointer aims: the targets as they show (Bounds is the
	// last frame's, which holds still once the window has landed).
	center := func(el ui.Element) (float64, float64) {
		r := el.Bounds()
		return float64(r.X + r.W/2), float64(r.Y + r.H/2)
	}
	thumb := func() (float64, float64) {
		r := slider.Bounds()
		return float64(r.X) + 16 + (float64(r.W)-32)*level.Peek(), float64(r.Y + r.H/2)
	}
	pointer := func(t float64) (x, y float64, down bool) {
		x, y = 1000, 1400
		sx, sy := center(sw)
		tx, ty := thumb()
		bx, by := center(button)
		arc := func(x0, y0, x1, y1, a, b float64) (float64, float64) {
			p := inOutCubic(prog(t, a, b))
			return lerp(x0, x1, p), lerp(y0, y1, p) - math.Sin(p*math.Pi)*70
		}
		switch {
		case t < PR.toSlider:
			x, y = arc(1000, 1400, sx, sy, PR.toSwitch, PR.click1-0.1)
		case t < PR.toButton:
			x, y = arc(sx, sy, tx, ty, PR.toSlider, PR.drag0-0.1)
			if t >= PR.drag0-0.1 {
				x, y = tx, ty
			}
		default:
			x, y = arc(tx, ty, bx, by, PR.toButton, PR.click2-0.1)
		}
		down = (t >= PR.click1 && t < PR.click1+0.15) || (t >= PR.drag0 && t < PR.drag1+0.1) || (t >= PR.click2 && t < PR.click2+0.15)
		return
	}

	// Callouts naming the widgets, as they are used.
	callout := func(name string, at float64, where func() (float64, float64)) {
		ui.Text(name).Style(mono(26, 700, ifC(th.Plates, th.OnPlate, th.Bg)), s.Background(ifC(th.Plates, accent(1), accent(0))), s.Padding(8, 16), s.Radius(10),
			v.dyn(func(t float64) s.Attr {
				x, y := where()
				p := outExpo(prog(t, at, at+0.4))
				return s.Of(abs(x, y), s.Opacity(f32(clamp(p*2))), s.Pose(s.Transform{Y: f32((1 - p) * 20)}))
			}))
	}
	callout("ui.Switch", PR.click1+0.15, func() (float64, float64) { r := sw.Bounds(); return float64(r.X) - 120, float64(r.Y) - 64 })
	callout("ui.Slider", PR.drag0+0.2, func() (float64, float64) { r := slider.Bounds(); return float64(r.X + r.W - 160), float64(r.Y) + 36 })
	callout("ui.ProgressBar", PR.click2+0.3, func() (float64, float64) { r := button.Bounds(); return float64(r.X) - 330, float64(r.Y) + 90 })

	// The ripple of each click, and the pointer over all.
	for _, at := range []float64{PR.click1, PR.drag0, PR.click2} {
		ui.Box().Style(s.Width(110), s.Height(110), s.Radius(55), s.BorderWidth(4), s.BorderColor(accent(0)), v.dyn(func(t float64) s.Attr {
			p := prog(t, at, at+0.5)
			x, y, _ := pointer(at)
			return s.Of(abs(x-55, y-55), s.Opacity(f32(ifF(p > 0 && p < 1, 1-p, 0))), s.Pose(s.Transform{Scale: f32(lerp(0.3, 1.4, outExpo(p)))}))
		}))
	}
	arrow := ui.MustParsePath("M5.5 2.5v16.2l4.1-3.9 2.7 6.2 2.9-1.3-2.7-6.1h5.6z")
	ui.Box().Style(s.Width(52), s.Height(52), v.dyn(func(t float64) s.Attr {
		x, y, down := pointer(t)
		sc := 1.0
		if down {
			sc = 0.86
		}
		return s.Of(abs(x-6, y-3), s.Opacity(f32(prog(t, PR.toSwitch-0.2, PR.toSwitch+0.1))), s.Pose(s.Transform{Scale: f32(sc), OriginX: s.Frac(0.12), OriginY: s.Frac(0.06)}))
	})).Draw(func(p *ui.Painter, r ui.Rect) {
		m := ui.Matrix{A: r.W / 24, D: r.H / 24, X: r.X, Y: r.Y}
		p.Transform(m, func() {
			p.FillPath(arrow, s.Hex("#111111"))
			p.StrokePath(arrow, 1.4, s.Hex("#ffffff"))
		})
	})
}
