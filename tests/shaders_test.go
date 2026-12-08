package shaders_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ReadPixels needs a running graphics backend, which the offscreen mode of
// Rune's Ebitengine fork provides without opening a window.
type testGame struct {
	run  func() int
	code int
}

func (g *testGame) Update() error {
	g.code = g.run()
	return ebiten.Termination
}

func (*testGame) Draw(*ebiten.Image) {}

func (*testGame) Layout(int, int) (int, int) { return 64, 64 }

func TestMain(m *testing.M) {
	ebiten.SetOffscreen(64, 64, 1)
	g := &testGame{run: m.Run, code: 1}
	if err := ebiten.RunGame(g); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(g.code)
}

func shaderNames(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob("../shaders/*.kage")
	if err != nil || len(paths) == 0 {
		t.Fatalf("shader files: %v, %v", paths, err)
	}
	names := make([]string, len(paths))
	for i, path := range paths {
		names[i] = strings.TrimSuffix(filepath.Base(path), ".kage")
	}
	return names
}

// kind is what a shader plays over.
type kind int

const (
	// reveal uncovers the workspace once it has opened, from the screen
	// it takes over.
	reveal kind = iota
	// loading plays over the screen while a workspace loads.
	loading
	// tab plays over a working tab and the room round it in the tab bar.
	tab
)

// kinds holds the kind of every shader that is not a reveal.
var kinds = map[string]kind{"sonar": loading, "glow-tab": tab}

func shadersOfKind(t *testing.T, k kind) []string {
	t.Helper()
	var names []string
	for _, name := range shaderNames(t) {
		if kinds[name] == k {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		t.Fatalf("no shaders of kind %d", k)
	}
	return names
}

func loadShader(t *testing.T, name string) *ebiten.Shader {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("..", "shaders", name+".kage"))
	if err != nil {
		t.Fatal(err)
	}
	shader, err := ebiten.NewShader(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(shader.Dispose)
	return shader
}

func TestPackCompiles(t *testing.T) {
	for _, name := range shaderNames(t) {
		t.Run(name, func(t *testing.T) {
			loadShader(t, name)
		})
	}
}

// Rune rejects a shader that declares one of its uniforms with another type.
var builtinUniforms = map[string]string{
	"Progress": "float", "Frame": "float", "Total": "float",
	"Resolution": "vec2", "CellSize": "vec2",
	"Background": "vec4", "Foreground": "vec4", "Tab": "vec4",
}

func TestDeclarations(t *testing.T) {
	for _, name := range shaderNames(t) {
		t.Run(name, func(t *testing.T) {
			source, file := parseShader(t, name)
			if !strings.HasPrefix(string(source), "//kage:unit pixels\n") {
				t.Error("missing //kage:unit pixels: positions would not be in window pixels")
			}
			for _, u := range uniforms(file) {
				want, builtin := builtinUniforms[u.name]
				if builtin && u.typ != want {
					t.Errorf("uniform %s is %s, Rune sets it as a %s", u.name, u.typ, want)
				}
			}
		})
	}
}

func parseShader(t *testing.T, name string) ([]byte, *ast.File) {
	t.Helper()
	path := filepath.Join("..", "shaders", name+".kage")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		t.Fatal(err)
	}
	return source, file
}

type uniform struct{ name, typ string }

// uniforms returns the uniforms file declares, in order.
func uniforms(file *ast.File) []uniform {
	var out []uniform
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			value := spec.(*ast.ValueSpec)
			typ, _ := value.Type.(*ast.Ident)
			for _, id := range value.Names {
				u := uniform{name: id.Name}
				if typ != nil {
					u.typ = typ.Name
				}
				out = append(out, u)
			}
		}
	}
	return out
}

func packPath(name string) string {
	return "$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/" + name + ".kage"
}

func TestConfigAndReadmeOfferEveryShader(t *testing.T) {
	config, err := os.ReadFile("../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range shaderNames(t) {
		path := packPath(name)
		if !strings.Contains(string(config), path) {
			t.Errorf("config.yaml does not list %s", path)
		}
		if !strings.Contains(string(readme), path) {
			t.Errorf("README.md does not list %s", path)
		}
	}
	// The shader each animation plays, by the key under animations.
	active := map[string]string{}
	section := ""
	for _, line := range strings.Split(string(config), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if key, ok := strings.CutPrefix(line, "  "); ok && !strings.HasPrefix(key, " ") && strings.HasSuffix(key, ":") {
			section = strings.TrimSuffix(key, ":")
		}
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "shader:"); ok {
			active[section] = strings.TrimSpace(value)
		}
	}
	sections := map[string]kind{
		"loading_workspace": loading, "open_workspace": reveal,
		"active_content_tab": tab, "active_workspace_tab": tab,
	}
	for section, k := range sections {
		file, ok := strings.CutPrefix(active[section], "$RUNE_DATADIR/lib/$RUNE_PKG_ID/shaders/")
		if !ok || !strings.HasSuffix(file, ".kage") {
			t.Errorf("%s plays %q, which is not a shader of the pack", section, active[section])
			continue
		}
		if _, err := os.Stat(filepath.Join("..", "shaders", file)); err != nil {
			t.Errorf("%s: %v", section, err)
		}
		if name := strings.TrimSuffix(file, ".kage"); kinds[name] != k {
			t.Errorf("%s plays %s, which is made for another animation", section, name)
		}
	}
}

// Every uniform a shader takes beyond those Rune sets shows, commented out,
// in the shader's entry of config.yaml, and in its section of the README.
func TestConfigAndReadmeDocumentEveryUniform(t *testing.T) {
	config, err := os.ReadFile("../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(config), "\n")
	for _, name := range shaderNames(t) {
		t.Run(name, func(t *testing.T) {
			// The shader's entry runs from the commented line that names it
			// to the next blank line.
			start := slices.IndexFunc(lines, func(l string) bool {
				return strings.HasPrefix(strings.TrimSpace(l), "# shader: "+packPath(name))
			})
			if start < 0 {
				t.Fatalf("config.yaml has no commented entry with shader: %s", packPath(name))
			}
			end := start + slices.Index(lines[start:], "")
			if end < start {
				end = len(lines)
			}
			entry := strings.Join(lines[start:end], "\n")

			// The shader's section of the README runs from the heading
			// before the line that names it to the next heading.
			at := strings.Index(string(readme), "`"+packPath(name)+"`")
			if at < 0 {
				t.Fatalf("README.md does not name %s", packPath(name))
			}
			from := strings.LastIndex(string(readme[:at]), "\n#")
			to := strings.Index(string(readme[at:]), "\n#")
			if to < 0 {
				to = len(readme) - at
			}
			section := string(readme[from : at+to])

			_, file := parseShader(t, name)
			for _, u := range uniforms(file) {
				if _, builtin := builtinUniforms[u.name]; builtin {
					continue
				}
				if !regexp.MustCompile(`(?m)^\s*#\s+` + u.name + `: \S`).MatchString(entry) {
					t.Errorf("config.yaml's entry for %s does not set %s, commented out", name, u.name)
				}
				if !strings.Contains(section, "`"+u.name+"`") {
					t.Errorf("README.md's section on %s does not describe %s", name, u.name)
				}
			}
		})
	}
}

const width, height = 640, 400

var cellSize = []float32{8, 16}

// screen is a stand-in for a window at alpha: a background with blocks of
// text in its cells. Each seed has its own colors and text, so the screen a
// reveal takes over and the workspace differ at almost every pixel.
func screen(seed int, alpha byte) (*image.RGBA, [4]float32) {
	bg := [3]byte{byte(20 + 30*seed), byte(24 + 10*seed), byte(40 - 15*seed)}
	fg := [3]byte{byte(200 - 60*seed), byte(180 + 40*seed), byte(120 + 50*seed)}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			col, row := x/8, y/16
			inked := (col*7+row*13+seed*5)%11 < 6 && x%8 > 0 && y%16 > 3 && y%16 < 13
			c := bg
			if inked {
				c = fg
			}
			i := img.PixOffset(x, y)
			for k := 0; k < 3; k++ {
				img.Pix[i+k] = byte(int(c[k]) * int(alpha) / 255)
			}
			img.Pix[i+3] = alpha
		}
	}
	a := float32(alpha) / 255
	return img, [4]float32{float32(bg[0]) / 255 * a, float32(bg[1]) / 255 * a, float32(bg[2]) / 255 * a, a}
}

// draw runs shader over inputs, which it reads as imageSrc0 on, all the
// size of the first, with the uniforms Rune sets for a theme of background
// and, set over them, uniforms.
func draw(t *testing.T, shader *ebiten.Shader, background [4]float32, uniforms map[string]any, inputs ...*image.RGBA) *image.RGBA {
	t.Helper()
	w, h := inputs[0].Bounds().Dx(), inputs[0].Bounds().Dy()
	// Subimages catch a shader that reads its inputs at window positions
	// rather than at srcPos, and Ebitengine may also place them in an atlas.
	input := func(img *image.RGBA) *ebiten.Image {
		backing := ebiten.NewImage(w+12, h+16)
		t.Cleanup(backing.Dispose)
		sub := backing.SubImage(image.Rect(5, 7, w+5, h+7)).(*ebiten.Image)
		sub.WritePixels(img.Pix)
		return sub
	}
	dst := ebiten.NewImage(w, h)
	defer dst.Dispose()
	opts := &ebiten.DrawRectShaderOptions{
		Blend: ebiten.BlendCopy,
		Uniforms: map[string]any{
			"Resolution": []float32{float32(w), float32(h)},
			"CellSize":   cellSize,
			"Background": background[:],
			"Foreground": []float32{0.85, 0.85, 0.85, 1},
		},
	}
	for k, v := range uniforms {
		opts.Uniforms[k] = v
	}
	for i, img := range inputs {
		opts.Images[i] = input(img)
	}
	dst.DrawRectShader(w, h, shader, opts)
	got := image.NewRGBA(image.Rect(0, 0, w, h))
	dst.ReadPixels(got.Pix)
	return got
}

// render draws a reveal at progress from the screen of seed 1 to the
// workspace of seed 0, both at alpha, and returns the frame with both
// inputs.
func render(t *testing.T, shader *ebiten.Shader, progress float32, alpha byte) (got, workspace, old *image.RGBA) {
	t.Helper()
	workspace, background := screen(0, alpha)
	old, _ = screen(1, alpha)
	got = draw(t, shader, background, map[string]any{"Progress": progress}, workspace, old)
	return got, workspace, old
}

// Rune plays a loading shader at 30 frames a second, as long as the
// configuration's duration, which the pack sets to the 30s a load can show.
const loadingFPS, loadingSeconds = 30, 30

// renderLoading draws a loading shader second seconds into a load, over the
// screen of seed 1 at alpha, and returns the frame with the screen.
func renderLoading(t *testing.T, shader *ebiten.Shader, second float32, alpha byte) (got, scr *image.RGBA) {
	t.Helper()
	scr, background := screen(1, alpha)
	frame := float32(int(second * loadingFPS))
	total := float32(loadingFPS * loadingSeconds)
	got = draw(t, shader, background, map[string]any{
		"Frame": frame, "Total": total, "Progress": frame / total,
	}, scr)
	return got, scr
}

// The room a working tab shader plays over, as Rune gives it for a tab with
// the default outset of a cell: a tab bar two rows tall, with the tab's box
// a cell in from its sides. In the box lies the tab's face, a lighter box
// with a label on it and a shadow under it, a little in from the box's
// sides, as a theme's tab images draw it.
const tabWidth, tabHeight = 200, 32

var (
	tabBox  = image.Rect(8, 0, 192, 32)
	tabFace = image.Rect(12, 6, 188, 26)
)

// tabBar returns the room of a working tab at alpha, and the background of
// the theme.
func tabBar(alpha byte) (*image.RGBA, [4]float32) {
	bar := [3]byte{33, 29, 43}
	shadow := [3]byte{20, 17, 28}
	face := [3]byte{135, 92, 255}
	label := [3]byte{250, 250, 255}
	img := image.NewRGBA(image.Rect(0, 0, tabWidth, tabHeight))
	for y := 0; y < tabHeight; y++ {
		for x := 0; x < tabWidth; x++ {
			c := bar
			switch {
			case image.Pt(x, y).In(tabFace):
				c = face
				if x >= 40 && x < 170 && y >= 11 && y < 21 && x%8 > 1 && (x/8)%3 != 2 {
					c = label
				}
			case x >= tabFace.Min.X && x < tabFace.Max.X && y >= tabFace.Max.Y && y < tabFace.Max.Y+4:
				c = shadow
			}
			i := img.PixOffset(x, y)
			for k := 0; k < 3; k++ {
				img.Pix[i+k] = byte(int(c[k]) * int(alpha) / 255)
			}
			img.Pix[i+3] = alpha
		}
	}
	a := float32(alpha) / 255
	return img, [4]float32{float32(bar[0]) / 255 * a, float32(bar[1]) / 255 * a, float32(bar[2]) / 255 * a, a}
}

// renderTab draws a working tab shader at progress through its loop over
// the room of a tab at alpha, and returns the frame with the room.
func renderTab(t *testing.T, shader *ebiten.Shader, progress float32, alpha byte) (got, room *image.RGBA) {
	t.Helper()
	room, background := tabBar(alpha)
	got = draw(t, shader, background, map[string]any{
		"Progress": progress,
		"Tab": []float32{
			float32(tabBox.Min.X), float32(tabBox.Min.Y), float32(tabBox.Max.X), float32(tabBox.Max.Y),
		},
	}, room)
	return got, room
}

type frame struct {
	at  string
	img *image.RGBA
}

// frames renders shader name at points through its run on windows at
// alpha: a reveal from start to end, a loading shader through the longest
// load, more often at its start, and a working tab shader through a loop.
func frames(t *testing.T, name string, shader *ebiten.Shader, alpha byte) []frame {
	t.Helper()
	var out []frame
	for step := 0; step <= 20; step++ {
		f := float32(step) / 20
		switch kinds[name] {
		case loading:
			second := f * f * loadingSeconds
			got, _ := renderLoading(t, shader, second, alpha)
			out = append(out, frame{fmt.Sprintf("%.2fs", second), got})
		case tab:
			got, _ := renderTab(t, shader, f, alpha)
			out = append(out, frame{fmt.Sprintf("progress %.2f", f), got})
		default:
			got, _, _ := render(t, shader, f, alpha)
			out = append(out, frame{fmt.Sprintf("progress %.2f", f), got})
		}
	}
	return out
}

// matching returns the share of pixels of got within a step of want in
// every channel, and the first pixel that is not.
func matching(got, want *image.RGBA) (float64, image.Point) {
	b := got.Bounds()
	same, first := 0, image.Point{-1, -1}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := got.PixOffset(x, y)
			ok := true
			for k := 0; k < 4; k++ {
				d := int(got.Pix[i+k]) - int(want.Pix[i+k])
				if d < -1 || d > 1 {
					ok = false
				}
			}
			if ok {
				same++
			} else if first.X < 0 {
				first = image.Point{x, y}
			}
		}
	}
	return float64(same) / float64(b.Dx()*b.Dy()), first
}

// Rune hands the window back to the workspace after the last frame, so any
// difference from it there shows as a jump. Progress stays just under 1, and
// a 500ms reveal at 60 frames a second ends at 29/30.
func TestLastFramesShowTheWorkspace(t *testing.T) {
	for _, name := range shadersOfKind(t, reveal) {
		shader := loadShader(t, name)
		for _, alpha := range []byte{255, 128} {
			for _, progress := range []float32{0.96, 0.99, 0.9999} {
				t.Run(fmt.Sprintf("%s/alpha%d/%.4f", name, alpha, progress), func(t *testing.T) {
					got, workspace, _ := render(t, shader, progress, alpha)
					if share, first := matching(got, workspace); share < 1 {
						t.Fatalf("%.2f%% of the frame differs from the workspace, first at %v: %v, want %v",
							100*(1-share), first, got.RGBAAt(first.X, first.Y), workspace.RGBAAt(first.X, first.Y))
					}
				})
			}
		}
	}
}

// The first frame follows the loading animation, which leaves the screen as
// it was, so a reveal starts from it; a few pixels may already move.
func TestFirstFrameShowsTheScreenItTakesOver(t *testing.T) {
	for _, name := range shadersOfKind(t, reveal) {
		shader := loadShader(t, name)
		for _, alpha := range []byte{255, 128} {
			t.Run(fmt.Sprintf("%s/alpha%d", name, alpha), func(t *testing.T) {
				got, _, old := render(t, shader, 0, alpha)
				if share, first := matching(got, old); share < 0.9 {
					t.Fatalf("only %.2f%% of the first frame is the screen it takes over, first difference at %v",
						100*share, first)
				}
			})
		}
	}
}

// A loading shader starts over the screen as it shows, so it must not jump
// from it; a few pixels may already move.
func TestLoadingStartsFromTheScreen(t *testing.T) {
	for _, name := range shadersOfKind(t, loading) {
		shader := loadShader(t, name)
		for _, alpha := range []byte{255, 128} {
			t.Run(fmt.Sprintf("%s/alpha%d", name, alpha), func(t *testing.T) {
				got, scr := renderLoading(t, shader, 0, alpha)
				if share, first := matching(got, scr); share < 0.9 {
					t.Fatalf("only %.2f%% of the first frame is the screen, first difference at %v",
						100*share, first)
				}
			})
		}
	}
}

// Rune holds a loading shader's last frame once its duration has passed, so
// one that settled early would look stuck while a slow workspace loads.
func TestLoadingKeepsMovingThroughTheLongestLoad(t *testing.T) {
	for _, name := range shadersOfKind(t, loading) {
		shader := loadShader(t, name)
		for _, second := range []float32{5, 15, loadingSeconds - 1} {
			t.Run(fmt.Sprintf("%s/%.0fs", name, second), func(t *testing.T) {
				before, _ := renderLoading(t, shader, second, 255)
				after, _ := renderLoading(t, shader, second+0.5, 255)
				if share, _ := matching(after, before); share > 0.99 {
					t.Fatalf("half a second on, only %.2f%% of the frame has changed", 100*(1-share))
				}
			})
		}
	}
}

// light returns how much brighter got is than room at x, y, in each color.
func light(got, room *image.RGBA, x, y int) [3]int {
	i := got.PixOffset(x, y)
	var out [3]int
	for k := range out {
		out[k] = int(got.Pix[i+k]) - int(room.Pix[i+k])
	}
	return out
}

func brightest(c [3]int) int { return max(c[0], c[1], c[2]) }

// A glow centered on the tab lights the bar as brightly just past every
// side of its face, and as brightly all along each side.
func TestTabGlowIsEvenRoundTheFace(t *testing.T) {
	for _, name := range shadersOfKind(t, tab) {
		shader := loadShader(t, name)
		for _, progress := range []float32{0, 0.5} {
			t.Run(fmt.Sprintf("%s/progress%.1f", name, progress), func(t *testing.T) {
				got, room := renderTab(t, shader, progress, 255)
				// Pixels whose centers lie 2.5 pixels past the face.
				mid := (tabFace.Min.Y + tabFace.Max.Y) / 2
				probes := []struct {
					side string
					at   image.Point
				}{
					{"left", image.Pt(tabFace.Min.X-3, mid)},
					{"right", image.Pt(tabFace.Max.X+2, mid)},
					{"top", image.Pt(100, tabFace.Min.Y-3)},
					{"bottom", image.Pt(100, tabFace.Max.Y+2)},
					{"top, near the left", image.Pt(40, tabFace.Min.Y-3)},
					{"top, near the right", image.Pt(160, tabFace.Min.Y-3)},
				}
				want := light(got, room, probes[0].at.X, probes[0].at.Y)
				if brightest(want) < 40 {
					t.Fatalf("past the left of the face the glow adds only %v, too dim to see", want)
				}
				for _, p := range probes[1:] {
					l := light(got, room, p.at.X, p.at.Y)
					for k := range l {
						if d := l[k] - want[k]; d < -3 || d > 3 {
							t.Errorf("past the %s of the face the glow adds %v, past its left %v", p.side, l, want)
							break
						}
					}
				}
			})
		}
	}
}

// The halo starts at the edges of the face and fades out quickly, well
// within the cell of room the tab has on each side, so the edges of its
// room never cut it.
func TestTabGlowFadesOutWithinItsRoom(t *testing.T) {
	for _, name := range shadersOfKind(t, tab) {
		shader := loadShader(t, name)
		for _, alpha := range []byte{255, 128} {
			t.Run(fmt.Sprintf("%s/alpha%d", name, alpha), func(t *testing.T) {
				mid := (tabFace.Min.Y + tabFace.Max.Y) / 2
				for step := 0; step <= 20; step++ {
					progress := float32(step) / 20
					got, room := renderTab(t, shader, progress, alpha)
					var fall []int
					for _, x := range []int{tabFace.Min.X - 1, tabFace.Min.X - 4, tabFace.Min.X - 7} {
						fall = append(fall, brightest(light(got, room, x, mid)))
					}
					if fall[0] <= fall[1] || fall[1] <= fall[2] {
						t.Fatalf("progress %.2f: away from the face the glow adds %v, which does not fade", progress, fall)
					}
					for y := 0; y < tabHeight; y++ {
						for _, x := range []int{0, tabWidth - 1} {
							if l := light(got, room, x, y); brightest(l) > 1 {
								t.Fatalf("progress %.2f: the glow adds %v at %d,%d, the edge of its room", progress, l, x, y)
							}
						}
					}
				}
			})
		}
	}
}

func TestOutputIsPremultiplied(t *testing.T) {
	for _, name := range shaderNames(t) {
		shader := loadShader(t, name)
		for _, alpha := range []byte{255, 128} {
			t.Run(fmt.Sprintf("%s/alpha%d", name, alpha), func(t *testing.T) {
				for _, f := range frames(t, name, shader, alpha) {
					got := f.img
					w := got.Bounds().Dx()
					for i := 0; i < len(got.Pix); i += 4 {
						a := int(got.Pix[i+3]) + 1
						if int(got.Pix[i]) > a || int(got.Pix[i+1]) > a || int(got.Pix[i+2]) > a {
							p := i / 4
							t.Fatalf("%s: pixel %d,%d is %v, brighter than its alpha",
								f.at, p%w, p/w, got.Pix[i:i+4])
						}
					}
				}
			})
		}
	}
}

// Shading must darken the screen rather than thin it out: with both inputs
// at the window's alpha, a lower alpha would show what is behind a
// translucent window through the effect. Light, such as a glow, may raise it.
func TestOutputIsNoMoreTransparentThanTheWindow(t *testing.T) {
	for _, name := range shaderNames(t) {
		shader := loadShader(t, name)
		for _, alpha := range []byte{255, 128} {
			t.Run(fmt.Sprintf("%s/alpha%d", name, alpha), func(t *testing.T) {
				for _, f := range frames(t, name, shader, alpha) {
					got := f.img
					w := got.Bounds().Dx()
					for i := 3; i < len(got.Pix); i += 4 {
						if int(got.Pix[i]) < int(alpha)-1 {
							p := i / 4
							t.Fatalf("%s: pixel %d,%d has alpha %d, want at least %d",
								f.at, p%w, p/w, got.Pix[i], alpha)
						}
					}
				}
			})
		}
	}
}

// Optional real GPU snapshots for visual review; not README previews.
func TestRenderSnapshots(t *testing.T) {
	dir := os.Getenv("RUNE_SHADER_TEST_IMAGES")
	if dir == "" {
		t.Skip("set RUNE_SHADER_TEST_IMAGES to save GPU-rendered PNG frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range shaderNames(t) {
		shader := loadShader(t, name)
		for step, f := range frames(t, name, shader, 255) {
			path := filepath.Join(dir, fmt.Sprintf("%s-%02d.png", name, step))
			file, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, f.img)
			closeErr := file.Close()
			if err != nil || closeErr != nil {
				t.Fatalf("save snapshot: %v, %v", err, closeErr)
			}
		}
	}
}
