package main

import (
	"math"
	"strings"
	"unicode"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The kit: type, code and scenes in the style in use (th).

// display is headline type.
func display(size float64, col s.Color) s.Attr {
	return s.Of(s.Font(th.Display), s.FontSize(f32(size)), s.FontWeight(s.Weight(th.DisplayWeight)), s.TextColor(col),
		s.NoWrap(true), s.LineHeight(1), s.LetterSpacing(f32(th.Tracking*size)))
}

// text is body type.
func text(size float64, weight int, col s.Color) s.Attr {
	return s.Of(s.Font(th.Text), s.FontSize(f32(size)), s.FontWeight(s.Weight(weight)), s.TextColor(col), s.NoWrap(true), s.LineHeight(1.2))
}

// mono is code type.
func mono(size float64, weight int, col s.Color) s.Attr {
	return s.Of(s.Font(th.Mono), s.FontSize(f32(size)), s.FontWeight(s.Weight(weight)), s.TextColor(col), s.NoWrap(true), s.LineHeight(1.5))
}

const margin = 72.0

// headBox places a headline: at the margin, or centered across the frame.
func headBox(x, y float64) s.Attr {
	if th.Center {
		return s.Of(abs(0, y), s.Width(s.Fill), s.Align(s.Center))
	}
	return abs(x, y)
}

// head is lines of headline rising out of their masks from `from` on;
// line accentLine is in col2.
func (v *vid) head(lines []string, from, size float64, col, col2 s.Color, accentLine int, y float64) {
	if th.HeadScale > 0 {
		size *= th.HeadScale
	}
	ui.Column().Style(headBox(margin, y)).Children(func() {
		for i, l := range lines {
			a := from + float64(i)*0.08
			c := col
			if i == accentLine {
				c = col2
			}
			ui.Box().Style(s.Height(f32(size*1.02)), s.ClipInset(s.Inset{Top: f32(-size * 0.2), Left: -80, Right: -80, Bottom: f32(-size * 0.26)})).Children(func() {
				ui.Text(l).Style(display(size, c), v.dyn(func(t float64) s.Attr {
					p := outExpo(prog(t, a, a+0.7))
					return s.Of(s.Pose(s.Transform{Y: f32((1 - p) * size * 1.1)}), s.Opacity(on(t >= a)))
				}))
			})
		}
	})
}

// line shows its children rising and sharpening at `at`.
func (v *vid) line(at float64, st s.Attr, body func()) {
	ui.Column().Style(st, v.dyn(func(t float64) s.Attr {
		p := outExpo(prog(t, at, at+0.6))
		return s.Of(s.Opacity(f32(clamp(p*2))), s.Pose(s.Transform{Y: f32((1 - p) * 26)}), s.Blur(f32((1-p)*6)))
	})).Children(body)
}

// slam lands an element hard at `at`: from large and blurred, with a small
// overshoot.
func slam(t, at, size float64) s.Attr {
	p := prog(t, at, at+0.3)
	return s.Of(s.Pose(s.Transform{Scale: f32(pw(p, []key{{0, 1.6}, {0.45, 0.96}, {0.7, 1.01}, {1, 1}}))}),
		s.Opacity(f32(float64(on(t >= at))*clamp(p*5))), s.Blur(f32(pw(p, []key{{0, 0.05}, {0.4, 0}})*size)))
}

// kicker is the scene's label: "01 — LABEL", at the top.
func (v *vid) kicker(n, label string, at float64, col s.Color) {
	ui.Row().Style(headBox(margin, 110), s.Gap(16), s.Align(s.Center), s.Justify(justify()), v.dyn(func(t float64) s.Attr {
		p := outExpo(prog(t, at, at+0.6))
		return s.Of(s.Opacity(f32(clamp(p*3))), s.X(f32((1-p)*-24)))
	})).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Text(n).Style(mono(28, 700, col))
			ui.Box().Style(s.Width(40), s.Height(2.5), s.Background(col))
			ui.Text(label).Style(mono(28, 700, col), s.LetterSpacing(4))
		})
	})
}

// code is a block of Go, a line every 0.06 s from `from` on.
func (v *vid) code(lines []string, from, size float64, col s.Color, x, y float64) {
	ui.Column().Style(abs(x, y)).Children(func() {
		for i, l := range lines {
			a := from + 0.06*float64(i)
			ui.Box().Style(s.Height(f32(size * 1.5))).Children(func() {
				ui.Spans(highlight(l, col)).Style(mono(size, 500, col), v.dyn(func(t float64) s.Attr {
					p := outExpo(prog(t, a, a+0.35))
					return s.Of(s.Opacity(on(t >= a)), s.X(f32((1-p)*-36)))
				})).PreserveSpaces()
			})
		}
	})
}

// typed is str as typed from a to b.
func typed(str string, t, a, b float64) string {
	r := []rune(str)
	return string(r[:int(math.Floor(clamp((t-a)/(b-a))*float64(len(r))))])
}

var goKeywords = map[string]bool{}

func init() {
	for _, w := range strings.Fields("package import func type struct interface return if else for range var const go defer nil err") {
		goKeywords[w] = true
	}
}

// highlight colors a line of Go: keywords, strings and comments.
func highlight(line string, col s.Color) []ui.Span {
	var out []ui.Span
	add := func(t string, c s.Color) {
		if t != "" {
			out = append(out, ui.Span{Text: t, Style: s.TextColor(c)})
		}
	}
	r := []rune(line)
	start := 0
	for i := 0; i < len(r); {
		switch c := r[i]; {
		case c == '/' && i+1 < len(r) && r[i+1] == '/':
			add(string(r[start:i]), col)
			add(string(r[i:]), th.Comment)
			return out
		case c == '"' || c == '`':
			add(string(r[start:i]), col)
			j := i + 1
			for j < len(r) && r[j] != c {
				j++
			}
			j = min(j+1, len(r))
			add(string(r[i:j]), th.String)
			i, start = j, j
		case unicode.IsLetter(c):
			j := i
			for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j])) {
				j++
			}
			if goKeywords[string(r[i:j])] {
				add(string(r[start:i]), col)
				add(string(r[i:j]), th.Keyword)
				start = j
			}
			i = j
		default:
			i++
		}
	}
	add(string(r[start:]), col)
	if len(out) == 0 {
		out = []ui.Span{{Text: " "}}
	}
	return out
}

// pill is a command in a pill: "$ go get …".
func pill(cmd string, size float64, bg, prompt, col s.Color) {
	ui.Row().Style(s.Gap(16), s.Align(s.Center), s.Padding(f32(size*0.6), f32(size)), s.Background(bg), s.Radius(f32(ifF(th.Plates, 0, size*0.5)))).Children(func() {
		ui.Text("$").Style(mono(size, 700, prompt))
		ui.Text(cmd).Style(mono(size, 600, col))
	})
}

func ifF(c bool, a, b float64) float64 {
	if c {
		return a
	}
	return b
}

// scene is scene i over r, cutting in and out as the style says.
func (v *vid) scene(i int, r span, body func()) {
	A, B := r[0], r[1]
	const D = 0.5
	lo, hi := A, B
	switch th.Cut {
	case Slam:
		hi = B + D // stays until the next plate has covered it
	case Fade, Wipe:
		lo, hi = A-D/2, B+D/2
	}
	var bg s.Attr = s.Background(th.Bg)
	if th.Plates {
		bg = s.Background(accent(i))
	} else if th.Cut == Fade {
		bg = s.Background(s.Transparent) // both show while they cross
	}
	v.during(lo, hi, func() {
		render.Layer().Style(s.ZIndex(10+i), bg, v.dyn(func(t float64) s.Attr {
			st := s.Of(s.Pose(s.Transform{}), s.Opacity(1), s.Blur(0), s.ClipInset(s.Inset{Top: 0.001}))
			switch th.Cut {
			case Slam:
				if p := outExpo(prog(t, A, A+0.38)); p < 1 && i > 0 {
					q := 1 - p
					switch i % 4 {
					case 1:
						st = s.Of(st, s.Pose(s.Transform{Y: f32(q * 160)}), s.ClipInset(s.Inset{Top: f32(q * (H - 160))}))
					case 2:
						st = s.Of(st, s.Pose(s.Transform{X: f32(q * 160)}), s.ClipInset(s.Inset{Left: f32(q * (W - 160)), Top: 0.001}))
					case 3:
						st = s.Of(st, s.Pose(s.Transform{X: f32(-q * 160)}), s.ClipInset(s.Inset{Right: f32(q * (W - 160)), Top: 0.001}))
					default:
						st = s.Of(st, s.Pose(s.Transform{Y: f32(-q * 160)}), s.ClipInset(s.Inset{Bottom: f32(q * (H - 160)), Left: 0.001}))
					}
				}
			case Fade:
				pin := prog(t, A-D/2, A+D/2)
				pout := prog(t, B-D/2, B+D/2)
				st = s.Of(st, s.Opacity(f32(clamp(pin*1.4)*(1-pout))), s.Blur(f32((1-pin)*14+pout*14)),
					s.Pose(s.Transform{Scale: f32(lerp(0.96, 1, outExpo(pin)) * lerp(1, 1.04, pout))}))
			case Wipe:
				pin := inOutCubic(prog(t, A-D/2, A+D/2))
				pout := inOutCubic(prog(t, B-D/2, B+D/2))
				tx := (1-pin)*240 - pout*240
				st = s.Of(st, s.Pose(s.Transform{X: f32(tx)}), s.Opacity(f32(1-pout*0.5)))
				if pin < 1 {
					st = s.Of(st, s.ClipInset(s.Inset{Left: f32((1-pin)*W - (1-pin)*240), Top: 0.001}))
				}
			}
			return st
		})).Children(body)
	})
}

// justify centers rows in centered styles.
func justify() s.Alignment {
	if th.Center {
		return s.Center
	}
	return s.Start
}

// arcPath is a round-capped arc around (cx, cy), from `from` degrees
// (0 is three o'clock) through the fraction k of a turn.
func arcPath(cx, cy, rad float32, from, k float64) *ui.Path {
	path := (&ui.Path{}).Cap(ui.RoundCap)
	n := int(math.Max(2, 160*k))
	for i := 0; i <= n; i++ {
		a := (from + 360*k*float64(i)/float64(n)) * math.Pi / 180
		x, y := cx+rad*f32(math.Cos(a)), cy+rad*f32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return path
}
