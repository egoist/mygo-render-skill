package main

import (
	"math"

	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Easing and timing. Every style is a function of t, the frame's time in
// seconds: never ui animations or transitions.

func clamp(x float64) float64      { return math.Min(1, math.Max(0, x)) }
func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func prog(t, a, b float64) float64 { return clamp((t - a) / (b - a)) }
func outExpo(t float64) float64 {
	if t >= 1 {
		return 1
	}
	return 1 - math.Pow(2, -10*t)
}
func inOutCubic(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}
func on(c bool) float32 {
	if c {
		return 1
	}
	return 0
}

// kick is a decaying punch after at: scale by 1 + kick(t, at)*0.015.
func kick(t, at float64) float64 {
	if t < at {
		return 0
	}
	return math.Exp(-(t-at)*9) * math.Sin(math.Min(1, (t-at)*14)*math.Pi/2)
}

type key [2]float64

// pw is piecewise-linear keys.
func pw(p float64, keys []key) float64 {
	if p <= keys[0][0] {
		return keys[0][1]
	}
	for i := 1; i < len(keys); i++ {
		if p <= keys[i][0] {
			return lerp(keys[i-1][1], keys[i][1], (p-keys[i-1][0])/(keys[i][0]-keys[i-1][0]))
		}
	}
	return keys[len(keys)-1][1]
}

func f32(v float64) float32 { return float32(v) }

type span [2]float64

// vid is one build of the view: the frame its bindings read. A View runs
// once per render worker, so keep per-build state here, never in globals.
type vid struct{ f render.Frame }

func (v *vid) t() float64 { return v.f.Seconds() }

// dyn is attributes that follow the frame.
func (v *vid) dyn(fn func(t float64) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(v.t()) })
}

// during makes body's elements while a <= t < b.
func (v *vid) during(a, b float64, body func()) {
	ui.Show(func() bool { t := v.t(); return t >= a && t < b }, body)
}

// abs places a box at x, y of its parent.
func abs(x, y float64) s.Attr {
	return s.Of(s.Position(s.Absolute), s.Left(f32(x)), s.Top(f32(y)))
}

// full fills its parent, laid out apart.
var full = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill))

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
