---
name: mygo-render
description: Render videos and images (launch videos, feature intros, social clips, release notes, stats, posters, link-preview images) as Go programs with MyGo's render plugin, drawn on the GPU and encoded by the system's encoder. Starts from a project with seven templates (intro, kinetic type, product UI with real widgets, stats, changelog, CLI session, 3D cards) and four styles (bold, keynote, editorial, terminal), a live preview window, contact-sheet stills and parallel rendering on every core. Use when asked to make a video or image with MyGo, or with Go instead of Remotion.
---

# Render videos and images with MyGo

A video is a Go program: a `render.Composition` whose `View` builds
elements of MyGo's `ui` once, with bindings that follow the frame. The
plugin draws each frame on the GPU (Metal, Direct3D 11, Vulkan, or the CPU)
and encodes it with the system's encoder. No browser and no JavaScript.

Needs Go 1.27+ and ffmpeg (to join segments and add music). The template
pins `github.com/egoist/mygo v1.0.0-beta.4`. To use a local checkout, add
`replace github.com/egoist/mygo => /path/to/mygo` to its `go.mod`.

## Workflow

1. Copy `template/` (next to this file) into a new folder, then `go build -o bin/video .`.
2. Choose a template (the structure) and a style (the look). For example,
   `bin/video -template stats -style editorial -preview` plays it in a window
   with a scrubber. Any template takes any style.
3. Start from the template closest to the request (`tpl_<name>.go`), delete
   the other `tpl_*.go` files, and write your content into it: its scene
   table, its scenes, and `poster()` (in `poster.go`) for the image.
4. Check before rendering. Render stills across every scene and every cut
   and look at them as a contact sheet:
   ```sh
   bin/video -blur 0 -stills 30,105,150,290 -o out/s
   ffmpeg -y -loglevel error -pattern_type glob -i 'out/s/*.png' -vf "scale=270:-1,tile=6x3" out/sheet.jpg
   ```
   Show the user the preview window (`-preview`) when they ask to see the
   video before it renders.
5. Render with `bin/video -o out/video.mp4 [-music track.mp3]`. It runs on every core
   (segments in child processes, joined without re-encoding) with 5-sample
   motion blur. 20 s takes ~3 s on an M-series Mac. Then check the file itself:
   `ffprobe -count_frames …`, or a sheet made with `-vf fps=1,scale=180:-1,tile=8x4`.
6. Render the image with `bin/video -poster out/poster.png` (1200×630). Change
   the size in `renderPoster`.

## Templates (`tpl_*.go`)

| Template | Structure | Fits |
|---|---|---|
| `intro` | titled scenes: a headline, code, a list, a command | feature intros, tutorials |
| `kinetic` | one huge word per beat, inverted flashes, letters staggering, a zoom through a word | hooks, teasers, manifestos |
| `product` | an app window of real MyGo widgets driven by a pointer, with callouts naming them | product demos, UI features |
| `stats` | a counter that counts up, growing bars, a ratio that slams in, a ring that fills | benchmarks, milestones |
| `changelog` | the version rolls, a card of changes checked off on the beat, how to update | release notes |
| `cli` | a terminal: commands typed, output streaming, a progress line | CLI tools, dev workflows |
| `cards` | feature cards on a 3D ring that turns per beat, then fans out | feature tours, collections |

Templates that quote numbers or output use real ones: the render docs'
benchmarks in `stats`, and this template's own render in `cli`. Replace
them with real runs of your own. `changelog` uses a stand-in product (Acme).

## Styles (`styles.go`)

| Style | Look | Type | Cuts |
|---|---|---|---|
| `bold` | full-bleed flat plates in five colors, dark text, no shadows or glows | Geist 800, tight | the next plate slams in from a side |
| `keynote` | black stage, one accent per scene, centered | Geist 650 | blur, scale and fade across the boundary |
| `editorial` | warm paper, colored accent lines | New York 600 (macOS serif), Geist body | slide-and-uncover wipe |
| `terminal` | phosphor on black, everything mono | Geist Mono 700 | hard cuts on the beat |

A style is a `Style` value: colors, `Accents` (one per scene), `Plates`,
fonts, `Tracking`, `HeadScale` (for faces that run wide), `Center` and `Cut`. To add one, add an entry to `styles`.
Keep every style flat and calm. Grain and noise look like dirt to viewers,
so leave them out. In a template, color text with `fg(i)`, `hi(i)` and
`muteOf(i)`, and put content on `v.scene`, so that every style colors it
correctly (on `bold`'s plates the text is dark).

## Writing scenes (`kit.go`)

- `v.scene(i, SC.x, body)`: scene `i` during its span, with the style's cut,
  background and accent (`accent(i)`, `fg(i)`, `hi(i)`).
- `v.head(lines, at, size, col, col2, accentLine, y)`: headline lines rising out of masks.
- `v.kicker("01", "LABEL", at, col)`, `v.line(at, place, body)` (rise and
  sharpen), `slam(t, at, size)` (land hard), `v.code(lines, at, size, col, x, y)`
  (highlighted Go), `pill(cmd, …)`, `typed(str, t, a, b)`.
- Place elements with `abs(x, y)` in a 1080×1350 frame (4:5 for social
  feeds; change `W`, `H`, `FPS` in `templates.go`).
- Real widgets (`ui.Switch`, `ui.Slider`, buttons) are sized for a desktop.
  Lay out their window at a desktop size and scale it up with its pose, as
  `product` does (×1.8). Drive them with signals set from the frame
  (`ui.Watch(func() bool { return v.t() >= at }, …)`), and aim a pointer at
  `el.Bounds()`.

## Rules of the 1.0 API (most mistakes come from these)

- `View` runs once (once per render worker), not once per frame. Everything
  that moves is a binding reading the frame: `v.dyn(func(t float64) s.Attr {…})`
  (an `s.Dynamic` reading `f.Seconds()`), `ui.Text(func() string {…})`, and
  `v.during(a, b, body)` (a `ui.Show`) for elements that come and go. Keep
  per-build state on `vid`, never in globals.
- Every style is a pure function of `t`. Never use `ui.Animate`, transitions
  or `time.Now`. Ease with `outExpo`, `inOutCubic` and `pw` keys.
- Time everything from the scene table on a 120 BPM grid (0.5 s beats), for
  example `SC.s1[0] + 0.6`, never a literal like `4.1`. Hold text long enough
  to read: a finished state for 2 s or more, a payoff for about 4 s, and
  about 1.5 s per command typed.
- `s.Pose(s.Transform{…})` moves, then turns, then scales, whatever order the
  fields are written in. `Scale: 0` means 1, so use `0.0001` to vanish.
  `OriginX` and `OriginY` take `s.Frac`. `Perspective` (~2400) gives 3D tilts.
- `s.ClipInset(s.Inset{…})` with every field zero means "not set". Give one
  side `0.001` for a full clip.
- `Element.Draw` callbacks are not tracked. Pair them with
  `ui.Watch(func() float64 { return v.t() }, func(_, _ float64) { el.Repaint() })`.
- `LayoutBounds()` is the element's window box before poses, from the
  previous frame. Use it to aim a zoom at an element.
- Speed: a clip under a 3D perspective, or a mask on something that moves,
  costs a full-frame CPU mask every frame. Round the corners instead, and
  mask a parent that stands still.
- Fonts: `ui.RegisterFont` takes TTF/OTF (convert woff2 with fontTools).
  Installed families work by name. Register macOS's hidden system faces
  (New York) from their file, as `registerFonts` does. For Chinese, set CJK
  runs in `PingFang SC` with zero tracking (split the runs by script) and
  leave code and tool output untranslated.

## Content

Keep it truthful: run the real commands for any output the video quotes,
and use real API names. Use mockups rather than screen captures when a
capture would show someone's personal data. Give each transition a cut
motivated by its content, and cover the product's headline features.

API reference: MyGo's `docs/plugins/render.md`, `docs/ui/transforms.md`,
`docs/ui/text.md` and `examples/render` in github.com/egoist/mygo.
