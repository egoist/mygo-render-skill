# mygo-render-skill

An agent skill for making videos and images in Go with
[MyGo](https://github.com/egoist/mygo)'s render plugin. You describe the
video, and your agent writes it as a Go program: views of MyGo's native UI,
drawn on the GPU and encoded by the system's encoder. No browser and no
JavaScript.

![The four preset styles](previews/styles.jpg)

## Install

```sh
npx skills add egoist/mygo-render-skill
```

Add `-g` to install it for every project, or `-a claude-code` (or another
agent) to choose the agent. Then ask your agent for a video or an image, for
example "make a 20 second intro video for this feature in the keynote style".

## What's in it

- `SKILL.md`: the workflow, the preset styles, the kit, and the rules of
  MyGo 1.0's render API that agents most often get wrong.
- `template/`: a working Go project the agent starts from:
  - `-preview` plays the video in a window with a scrubber;
  - `-stills 30,150,400` renders frames as PNGs for a contact sheet;
  - `-o out/video.mp4 [-music track.mp3]` renders on every core, with motion blur;
  - `-poster out/poster.png` renders a 1200×630 image;
  - `-style bold|keynote|editorial|terminal` chooses the look.

| Style | Look |
|---|---|
| `bold` | full-bleed flat color plates and heavy type; plates slam in |
| `keynote` | a black stage with centered type; soft blur-in fades |
| `editorial` | warm paper and serif headlines; slide-and-uncover wipes |
| `terminal` | phosphor on black, all mono; hard cuts on the beat |

![Posters in each style](previews/posters.jpg)

## Try the template yourself

```sh
cp -R template my-video && cd my-video
go build -o bin/video .
bin/video -style keynote -preview
bin/video -o out/video.mp4
```

It needs Go 1.27 or later, and ffmpeg to join the segments and add music.
On an M-series Mac, the 19.5 s sample renders in about 3 seconds.

## License

MIT. Geist and Geist Mono (in `template/fonts`) are under the SIL Open
Font License 1.1.
