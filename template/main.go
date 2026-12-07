// A video (and a poster) made with MyGo's render plugin: views of package
// ui, drawn on the GPU and encoded by the system's encoder.
//
//	go build -o bin/video .
//	bin/video -preview                       # play it in a window, scrub it
//	bin/video -stills 30,120,300 -o out/s    # PNGs of frames, for a contact sheet
//	bin/video -o out/video.mp4               # the video, on every core
//	bin/video -poster out/poster.png         # the poster image
//	bin/video -style keynote -preview        # bold, keynote, editorial, terminal
//	bin/video -template stats -preview       # intro, kinetic, product, stats, changelog, cli, cards
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	blurSamples = 5
	passArgs    []string // flags the child processes get too
)

func frames() int { return int(math.Round(tp.Duration * FPS)) }

func composition() render.Composition {
	return render.Composition{
		Width: W, Height: H, FPS: FPS, Frames: frames(), Dark: true, Background: th.Bg,
		MotionBlur: render.MotionBlur{Samples: blurSamples},
		View: func(f render.Frame) {
			v := &vid{f: f}
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(v.stage)
		},
	}
}

func main() {
	out := flag.String("o", "out/video.mp4", "the video, or the directory of stills")
	style := flag.String("style", "bold", "bold, keynote, editorial or terminal")
	template := flag.String("template", "intro", "intro, kinetic, product, stats, changelog, cli or cards")
	preview := flag.Bool("preview", false, "play the video in a window")
	stills := flag.String("stills", "", "frames to draw as PNGs, comma separated")
	posterOut := flag.String("poster", "", "draw the poster into this PNG")
	jobs := flag.Int("j", runtime.NumCPU(), "processes rendering at once")
	seg := flag.String("seg", "", "(internal) render frames from:to into -o")
	music := flag.String("music", "", "an audio file laid under the video, faded in and out")
	flag.IntVar(&blurSamples, "blur", 5, "motion blur samples, 0 for none")
	flag.Parse()
	st, ok := styles[*style]
	if !ok {
		log.Fatalf("no style %q", *style)
	}
	th = st
	if len(templates) == 1 { // the others deleted: the one left
		for name := range templates {
			*template = name
		}
	}
	if tp, ok = templates[*template]; !ok {
		log.Fatalf("no template %q", *template)
	}
	passArgs = []string{"-style", *style, "-template", *template, "-blur", strconv.Itoa(blurSamples)}
	registerFonts()

	switch {
	case *preview:
		previewWindow()
	case *posterOut != "":
		renderPoster(*posterOut)
	case *seg != "":
		renderSegment(*seg, *out)
	case *stills != "":
		renderStills(*stills, *out, *jobs)
	default:
		renderVideo(*out, *jobs, *music)
	}
}

// registerFonts adds the files in fonts/ by family, and system fonts the
// styles use that are not found by name (macOS's New York). Installed
// families (SF Pro Display, PingFang SC) work by name without this.
func registerFonts() {
	for file, family := range map[string]string{
		"fonts/geist.ttf": "Geist", "fonts/geist-mono.ttf": "Geist Mono",
		"/System/Library/Fonts/NewYork.ttf": "New York",
	} {
		data, err := os.ReadFile(file)
		if err != nil {
			if strings.HasPrefix(file, "/System") {
				continue // not macOS: the style falls back
			}
			log.Fatal(err)
		}
		if err := ui.RegisterFont(data, family); err != nil {
			log.Fatal(err)
		}
	}
}

func previewWindow() {
	blurSamples = 0 // the player draws on the CPU as frames come due
	player, err := render.NewPlayer(composition())
	if err != nil {
		log.Fatal(err)
	}
	player.SetLoop(true)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Preview", Width: 600, Height: 820,
			Content: ui.View(func() { previewView(player) }),
		})
		player.Play()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}

func previewView(p *ui.VideoPlayer) {
	seek := ui.NewSignal(0.0)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(10), s.Background(s.Hex("#000000"))).Children(func() {
		ui.Video(p).Style(s.Grow(1), s.Width(s.Fill))
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Button(func() string {
				if p.IsPlaying() {
					return "Pause"
				}
				return "Play"
			}).Style(s.Width(72)).OnClick(func() {
				if p.Playing() {
					p.Pause()
				} else {
					p.Play()
				}
			})
			ui.Watch(func() float64 { return p.Position().Seconds() }, func(v, _ float64) { seek.Set(v) })
			ui.Watch(seek.Get, func(v, _ float64) {
				if math.Abs(v-p.Position().Seconds()) > 0.3 {
					p.Seek(time.Duration(v * float64(time.Second)))
				}
			})
			ui.Slider(seek, 0, ui.Untrack(func() float64 { return p.Duration().Seconds() })).Label("Position").Style(s.Grow(1))
			ui.Text(func() string { return fmt.Sprintf("%5.2f s", p.Position().Seconds()) }).Style(s.Width(80), s.TextColor(s.Hex("#a1a1a1")))
		})
	})
}

func renderPoster(path string) {
	img, err := render.Still(render.Composition{Width: 1200, Height: 630, FPS: FPS, Frames: 1, Dark: true, Background: th.Bg, View: poster}, 0, render.Options{})
	if err != nil {
		log.Fatal(err)
	}
	writePNG(path, img)
}

func writePNG(path string, img *image.RGBA) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

// renderSegment renders frames from:to into path, printing "done n" as
// each is written, for the parent to count.
func renderSegment(spec, path string) {
	a, b, _ := strings.Cut(spec, ":")
	from, _ := strconv.Atoi(a)
	to, _ := strconv.Atoi(b)
	err := render.Video(context.Background(), composition(), path, render.Options{
		From: from, To: to, Bitrate: 32_000_000, Workers: 1, ConstantFrameRate: true,
		Progress: func(p render.Progress) { fmt.Printf("done %d\n", p.Done) },
	})
	if err != nil {
		log.Fatal(err)
	}
}

// child runs this program again with args, sending each "done n" to done.
func child(args []string, done func(n int)) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, append(args, passArgs...)...)
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		if n, ok := strings.CutPrefix(sc.Text(), "done "); ok {
			v, _ := strconv.Atoi(n)
			done(v)
		}
	}
	return cmd.Wait()
}

// renderVideo renders on every core: the plugin draws one frame at a
// time, so the frames are split into 2×jobs segments, each rendered by a
// process of its own, then joined without encoding again and the music
// laid under them (ffmpeg).
func renderVideo(out string, jobs int, music string) {
	start := time.Now()
	n := frames()
	dir := filepath.Join(filepath.Dir(out), "segments")
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	segs := jobs * 2
	var bounds []int
	for i := 0; i <= segs; i++ {
		bounds = append(bounds, int(math.Round(float64(n)*float64(i)/float64(segs))))
	}
	var list []string
	for i := 0; i < segs; i++ {
		list = append(list, filepath.Join(dir, fmt.Sprintf("%03d.mp4", i)))
	}
	var total atomic.Int64
	var wg sync.WaitGroup
	sem := make(chan struct{}, jobs)
	errs := make(chan error, segs)
	// The last segments first: they build the most frames before they draw.
	for i := segs - 1; i >= 0; i-- {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			last := 0
			err := child([]string{"-seg", fmt.Sprintf("%d:%d", bounds[i], bounds[i+1]), "-o", list[i]}, func(d int) {
				total.Add(int64(d - last))
				last = d
			})
			if err != nil {
				errs <- fmt.Errorf("segment %d: %w", i, err)
			}
		}(i)
	}
	stop := make(chan struct{})
	go func() {
		tk := time.NewTicker(time.Second)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				d := total.Load()
				fmt.Printf("\r%d processes: %d/%d frames", jobs, d, n)
			}
		}
	}()
	wg.Wait()
	close(stop)
	fmt.Println()
	close(errs)
	for err := range errs {
		log.Fatal(err)
	}
	var sb strings.Builder
	for _, p := range list {
		abs, _ := filepath.Abs(p)
		fmt.Fprintf(&sb, "file '%s'\n", abs)
	}
	listFile := filepath.Join(dir, "list.txt")
	os.WriteFile(listFile, []byte(sb.String()), 0o644)
	silent := out
	if music != "" {
		silent = strings.TrimSuffix(out, filepath.Ext(out)) + "-silent.mp4"
	}
	run("ffmpeg", "-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", listFile, "-c", "copy", "-movflags", "+faststart", silent)
	if music != "" {
		run("ffmpeg", "-y", "-loglevel", "error", "-i", silent, "-i", music, "-map", "0:v", "-map", "1:a", "-c:v", "copy",
			"-c:a", "aac", "-b:a", "192k", "-af", fmt.Sprintf("afade=t=in:st=0:d=1,afade=t=out:st=%.3f:d=2", tp.Duration-2),
			"-t", fmt.Sprintf("%.3f", tp.Duration), "-movflags", "+faststart", out)
	}
	os.RemoveAll(dir)
	abs, _ := filepath.Abs(out)
	fmt.Printf("%s in %v\n", abs, time.Since(start).Round(time.Millisecond))
}

func run(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("%s: %v", name, err)
	}
}

// renderStills draws frames as PNGs, a child process each, jobs at once.
func renderStills(spec, dir string, jobs int) {
	os.MkdirAll(dir, 0o755)
	var want []int
	for _, x := range strings.Split(spec, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(x)); err == nil {
			want = append(want, n)
		}
	}
	if len(want) == 1 || jobs <= 1 {
		for _, n := range want {
			img, err := render.Still(composition(), n, render.Options{})
			if err != nil {
				log.Fatal(err)
			}
			writePNG(filepath.Join(dir, fmt.Sprintf("%04d.png", n)), img)
		}
		return
	}
	sort.Sort(sort.Reverse(sort.IntSlice(want)))
	var wg sync.WaitGroup
	sem := make(chan struct{}, jobs)
	for _, n := range want {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := child([]string{"-stills", strconv.Itoa(n), "-o", dir}, func(int) {}); err != nil {
				log.Printf("still %d: %v", n, err)
			}
		}(n)
	}
	wg.Wait()
}
