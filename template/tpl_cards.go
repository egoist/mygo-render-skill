package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cards: a carousel in 3D. Feature cards stand on a ring that turns one
// card a beat, nearest in front, then fan out flat into a hand.

func init() {
	templates["cards"] = Template{Duration: 11.5, Stage: func(v *vid) { v.scene(0, span{0, 11.5}, v.cardsStage) }}
}

var cardItems = []struct{ title, line string }{
	{"Motion blur", "Samples spread over the shutter"},
	{"Sound", "Music and effects, mixed in"},
	{"Every GPU", "Metal, Direct3D 11, Vulkan"},
	{"Real widgets", "The views your app has"},
	{"Any format", "H.264, HEVC, ProRes, VP9"},
}

// The turns, one card each, then the fan.
var cardTurns = []float64{2.0, 3.5, 5.0, 6.5}

const cardFan = 8.0

func (v *vid) cardsStage() {
	v.head([]string{"Every feature,", "one plugin."}, 0.15, 110, fg(0), hi(0), 1, 120)
	const cw, ch, radius = 500.0, 620.0, 480.0
	n := len(cardItems)
	light := float64(th.Bg.R)+float64(th.Bg.G)+float64(th.Bg.B) > 3*128
	face := ifC(light, s.Hex("#ffffff"), s.Hex("#18181b"))
	for i, c := range cardItems {
		col := accent(i)
		ink := th.Ink
		if th.Plates {
			face, ink, col = th.OnPlate, accent(i+1), accent(i+1)
		}
		ui.Column().Style(abs((W-cw)/2, 430), s.Width(cw), s.Height(ch), s.Radius(36), s.Background(face), s.Padding(44), s.Gap(14),
			s.BorderWidth(1.5), s.BorderColor(ink.Alpha(0.1)), s.Shadow(s.BoxShadow{Y: 30, Blur: 70, Color: s.RGBA(0, 0, 0, 0.35)}),
			v.dyn(func(t float64) s.Attr {
				turn := 0.0
				for _, at := range cardTurns {
					turn += outExpo(prog(t, at, at+0.8))
				}
				// On the ring: angle 0 is in front.
				a := (float64(i) - turn) * 2 * math.Pi / float64(n)
				depth := (math.Cos(a) + 1) / 2
				x, z, ry := radius*math.Sin(a), radius*(math.Cos(a)-1), a*180/math.Pi
				// In the fan: a hand of cards, flat.
				f := inOutCubic(prog(t, cardFan, cardFan+1.0))
				k := float64(i) - float64(n-1)/2
				x = lerp(x, k*150, f)
				z = lerp(z, -260+math.Abs(k)*-40, f)
				ry = lerp(math.Remainder(ry, 360), 0, f)
				rot := lerp(0, k*7, f)
				y := lerp(0, math.Abs(k)*28, f)
				in := outExpo(prog(t, 0.6+0.08*float64(i), 1.6+0.08*float64(i)))
				return s.Of(
					s.BackfaceHidden(true),
					s.ZIndex(int(math.Round(lerp(depth*100, float64(i), f)))),
					s.Opacity(f32(clamp(in*2))),
					s.Pose(s.Transform{X: f32(x), Y: f32(y + (1-in)*400), Z: f32(z), RotateY: f32(ry), Rotate: f32(rot), Perspective: 1800}),
				)
			})).Children(func() {
			ui.Text("0" + itoa(i+1)).Style(mono(34, 700, ifC(th.Plates, ink, col)))
			ui.Spacer()
			ui.Text(c.title).Style(display(76, ink), s.Wrap(true), s.NoWrap(false))
			ui.Text(c.line).Style(text(32, 500, ink.Alpha(0.6)), s.Wrap(true), s.NoWrap(false))
		})
	}
	v.line(cardFan+1.2, headBox(margin, 1200), func() {
		pill("go get github.com/egoist/mygo", 32, ifC(th.Plates, th.OnPlate, th.Ink), accent(0), ifC(th.Plates, accent(0), th.Bg))
	})
}
