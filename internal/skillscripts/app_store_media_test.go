package skillscripts

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// stubSips answers like `sips -g pixelWidth -g pixelHeight -g hasAlpha <file>`
// from $STUB_DIR/<name>.sips, so the test runs without macOS.
const stubSips = `#!/bin/sh
for a in "$@"; do f=$a; done
cat "$STUB_DIR/$(basename "$f").sips" 2>/dev/null || exit 1
`

// stubFFprobe answers from $STUB_DIR/<name>.probe.
const stubFFprobe = `#!/bin/sh
for a in "$@"; do f=$a; done
cat "$STUB_DIR/$(basename "$f").probe" 2>/dev/null || exit 1
`

type media struct {
	t     *testing.T
	dir   string
	list  string
	tools string
}

func newMedia(t *testing.T, tools ...string) *media {
	t.Helper()
	root := t.TempDir()
	m := &media{t: t, dir: filepath.Join(root, "media"), list: filepath.Join(root, "media.txt"), tools: filepath.Join(root, "bin")}
	for _, d := range []string{m.dir, m.tools} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tool := range tools {
		body := map[string]string{"sips": stubSips, "ffprobe": stubFFprobe}[tool]
		write(t, filepath.Join(m.tools, tool), body, 0o755)
	}
	return m
}

func (m *media) image(path string, w, h int, alpha string) {
	m.t.Helper()
	format := "png"
	if strings.HasSuffix(path, ".jpg") {
		format = "jpeg"
	}
	m.imageAs(path, w, h, alpha, format)
}

func (m *media) imageAs(path string, w, h int, alpha, format string) {
	m.t.Helper()
	p := filepath.Join(m.dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		m.t.Fatal(err)
	}
	write(m.t, p, "img", 0o644)
	write(m.t, filepath.Join(m.tools, filepath.Base(p)+".sips"), p+"\n  pixelWidth: "+strconv.Itoa(w)+"\n  pixelHeight: "+strconv.Itoa(h)+"\n  hasAlpha: "+alpha+"\n  format: "+format+"\n", 0o644)
}

func (m *media) video(path, probe string) {
	m.t.Helper()
	p := filepath.Join(m.dir, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		m.t.Fatal(err)
	}
	write(m.t, p, "vid", 0o644)
	write(m.t, filepath.Join(m.tools, filepath.Base(p)+".probe"), probe, 0o644)
}

// check runs check-media.sh with only the stub tools, plus the system's
// basic commands, on PATH.
func (m *media) check(list string, keepPath bool) (int, string) {
	m.t.Helper()
	write(m.t, m.list, list, 0o644)
	script, err := filepath.Abs("../../bundles/mobile-testing/skills/app-store-media/scripts/check-media.sh")
	if err != nil {
		m.t.Fatal(err)
	}
	path := m.tools + string(os.PathListSeparator) + "/usr/bin:/bin"
	if keepPath {
		path = os.Getenv("PATH")
	}
	cmd := exec.Command("sh", script, m.dir, m.list)
	cmd.Env = append(os.Environ(), "PATH="+path, "STUB_DIR="+m.tools)
	out, _ := cmd.CombinedOutput()
	return cmd.ProcessState.ExitCode(), string(out)
}

const goodProbe = "codec_name=h264\nwidth=1080\nheight=1920\navg_frame_rate=30/1\nduration=20.5\n"

func TestCheckMediaPassesAMatchingSet(t *testing.T) {
	m := newMedia(t, "sips", "ffprobe")
	m.image("en-US/iphone/01.png", 1320, 2868, "no")
	m.video("en-US/iphone/preview.mp4", goodProbe)
	code, out := m.check("# comment\nen-US/iphone/01.png image 1320x2868\nen-US/iphone/preview.mp4 video 1080x1920 15-30 30 h264\n", false)
	if code != 0 || !strings.Contains(out, "PASS: 1 images and 1 videos") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

func TestCheckMediaRejectsEveryKindOfMismatch(t *testing.T) {
	m := newMedia(t, "sips", "ffprobe")
	m.image("small.png", 1290, 2796, "no")
	m.image("alpha.png", 1320, 2868, "yes")
	m.image("extra.png", 1320, 2868, "no")
	m.video("long.mp4", strings.Replace(goodProbe, "duration=20.5", "duration=31.2", 1))
	m.video("fps.mp4", strings.Replace(goodProbe, "30/1", "60/1", 1))
	m.video("codec.mp4", strings.Replace(goodProbe, "h264", "hevc", 1))
	m.video("unreadable.mp4", "")
	code, out := m.check(`small.png image 1320x2868
alpha.png image 1320x2868
missing.png image 1320x2868
long.mp4 video 1080x1920 15-30 30 h264
fps.mp4 video 1080x1920 15-30 30 h264
codec.mp4 video 1080x1920 15-30 30 h264
unreadable.mp4 video 1080x1920 15-30 30 h264
shot.gif image 10x10
`, false)
	for _, want := range []string{
		"small.png: is 1290x2796, want 1320x2868",
		"alpha.png: has an alpha channel",
		"missing.png: missing",
		"long.mp4: is 31.2 seconds long",
		"fps.mp4: frame rate is 60/1",
		"codec.mp4: codec is hevc",
		"unreadable.mp4: cannot check",
		"shot.gif: missing",
		"extra.png: not in the list",
		"FAIL:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}

// Without the tools, nothing may pass. On macOS /usr/bin/sips exists but
// cannot read the fake image, which must fail the same way.
func TestCheckMediaFailsWhenItCannotCheck(t *testing.T) {
	m := newMedia(t)
	m.image("01.png", 1320, 2868, "no")
	m.video("p.mp4", goodProbe)
	code, out := m.check("01.png image 1320x2868\np.mp4 video 1080x1920 15-30 30 h264\n", false)
	if code != 1 || !(strings.Contains(out, "sips is not installed") || strings.Contains(out, "sips could not read it")) || !strings.Contains(out, "ffprobe is not installed") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if code, out := m.check("# nothing\n", false); code != 1 || !strings.Contains(out, "not in the list") {
		t.Fatalf("an empty list with files present must fail: exit %d\n%s", code, out)
	}
}

// On macOS, check real PNGs with the real sips: an opaque image passes and
// one with transparency fails.
func TestCheckMediaWithRealSips(t *testing.T) {
	if _, err := exec.LookPath("sips"); err != nil {
		t.Skip("sips is macOS only")
	}
	m := newMedia(t)
	save := func(name string, img image.Image) {
		f, err := os.Create(filepath.Join(m.dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	opaque := image.NewRGBA(image.Rect(0, 0, 40, 30))
	clear := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 40; x++ {
			opaque.Set(x, y, color.RGBA{10, 20, 30, 255})
			clear.Set(x, y, color.NRGBA{10, 20, 30, 128})
		}
	}
	save("opaque.png", opaque)
	save("clear.png", clear)
	if code, out := m.check("opaque.png image 40x30\n", true); code != 1 || !strings.Contains(out, "clear.png: not in the list") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if code, out := m.check("opaque.png image 40x30\nclear.png image 40x30\n", true); code != 1 || !strings.Contains(out, "clear.png: has an alpha channel") || strings.Contains(out, "opaque.png:") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if code, out := m.check("opaque.png image 40x31\nclear.png image 40x30\n", true); !strings.Contains(out, "opaque.png: is 40x30, want 40x31") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	os.Remove(filepath.Join(m.dir, "clear.png"))
	if code, out := m.check("opaque.png image 40x30\n", true); code != 0 || !strings.HasPrefix(out, "PASS:") {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// Review findings: the format is read from the file, not its name; links,
// paths outside the folder and bad list lines fail; the frame rate is a maximum.
func TestCheckMediaRejectsDisguisesAndBadLists(t *testing.T) {
	m := newMedia(t, "sips", "ffprobe")
	m.imageAs("tiff.png", 1320, 2868, "no", "tiff")
	m.image("ok.jpg", 1320, 2868, "no")
	outside := filepath.Join(filepath.Dir(m.dir), "outside.png")
	write(t, outside, "img", 0o644)
	if err := os.Symlink(outside, filepath.Join(m.dir, "link.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(m.dir, "unlisted-link.png")); err != nil {
		t.Fatal(err)
	}
	m.video("25fps.mp4", strings.Replace(goodProbe, "30/1", "25/1", 1))
	m.video("zero.mp4", strings.Replace(goodProbe, "30/1", "0/1", 1))
	code, out := m.check(`tiff.png image 1320x2868
ok.jpg image 1320x2868
ok.jpg image 1320x2868
link.png image 1320x2868
../outside.png image 1320x2868
25fps.mp4 video 1080x1920 15-30 30 h264
zero.mp4 video 1080x1920 15-30 abc h264
bad.png image big
`, false)
	for _, want := range []string{
		"tiff.png: is tiff inside, not PNG or JPEG",
		"ok.jpg: is listed twice",
		"link.png: is a symbolic link",
		"unlisted-link.png: not in the list",
		"../outside.png: is outside the media folder",
		"zero.mp4: bad list line",
		"bad.png: bad list line",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "25fps.mp4:") || strings.Contains(out, "ok.jpg: is 1") {
		t.Errorf("25 fps is under the maximum and ok.jpg is fine:\n%s", out)
	}
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}
