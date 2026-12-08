# Shaders pack for Rune

Shaders that play while a workspace loads, that reveal it once it has opened,
taking over from the screen that was there before, and that light up the tabs
of workspaces and programs while they work. Installing the pack configures
your instance of Rune to play the sonar shader while a workspace loads, the
warp shader when it opens, and the glow over working tabs.

Every shader below lists the settings it takes under `uniforms`. The pack's
[`config.yaml`](config.yaml) lists every shader for each animation too,
commented out with all of its settings, ready to copy.

## Loading shaders

A loading shader plays over the screen while a workspace loads. When the
workspace has loaded, the reveal takes over from wherever it got to.

### Sonar

![Ripples spread across the screen until a shockwave reveals the workspace](previews/sonar.gif)

The screen settles into a still, dim pond. Every second or so a drop falls at
its center and sends a ripple across it, bending the text and splitting its
colors as it passes, while light glints on the crests. When the workspace has
loaded, the shockwave reveal bursts out from the same point as one last, big
drop: the two share their glow and lens, so they play as one effect. Sonar
hands over to the other reveals too.

- Path: `$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/sonar.kage`
- Suggested duration: `30s`. The ripples stop once the duration has passed,
  and Rune shows a load for 30s at most.
- Uniforms:
  - `Edge`, the color of the light on the ripples and of the drops. Unset,
    your theme's foreground, as is the glow of shockwave.

## Reveal shaders

A reveal plays once the workspace has opened, uncovering it from the screen it
takes over.

### Warp

![The screen jumps to lightspeed and drops out at the workspace](previews/warp.gif)

The screen rushes towards you and fades into the black of space as the stars
stretch into white streaks. A white flash marks the jump to lightspeed, and
the workspace drops out of hyperspace as the streaks die away.

- Path: `$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/warp.kage`
- Suggested duration: `1200ms`
- Uniforms:
  - `Edge`, the color of the faint halo round the streaks, whose cores stay
    white. Unset, a cold white.

### Shockwave

![A ring bursts from the center and leaves the workspace behind it](previews/shockwave.gif)

A ring bursts from the center of the screen and races to its corners. Its
front bends the text like a lens and splits its colors, and the workspace
lies behind it.

- Path: `$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/shockwave.kage`
- Suggested duration: `1200ms`
- Uniforms:
  - `Edge`, the color of the glow on the wavefront. Unset, your theme's
    foreground.

### Curl

![The screen peels off like a page to show the workspace](previews/curl.gif)

The screen lifts from its bottom-right corner and rolls away to the top left
like a page, showing its back and casting a shadow on the workspace beneath.

- Path: `$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/curl.kage`
- Suggested duration: `1100ms`
- Uniforms:
  - `Paper`, the color of the back of the page. Unset, your theme's
    background lightened towards its foreground.

### CRT

![The screen switches off like an old tube, and the workspace switches on](previews/crt.gif)

The screen switches off like an old tube: it bulges, squeezes into a bright
line and then a dot, and goes dark. The workspace switches back on from a dot
to a line to the whole screen, its scanlines and color fringes fading as the
tube warms up.

- Path: `$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/crt.kage`
- Suggested duration: `900ms`
- Uniforms:
  - `Edge`, the color of the beam as the tube switches off and on. Unset, a
    cold white.

## Working tab shaders

A working tab shader plays over a tab while its workspace or program works,
such as a terminal running a command, a loop at a time, over and over.

### Glow

![A working tab glows in the tab bar](previews/glow-tab.png)

The tab's face lights up evenly, and the light spills past its edges as a
halo, as far on every side, that fades out quickly. It breathes once a loop.
The glow takes the color of the tab's face, so it follows your theme.

- Path: `$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/glow-tab.kage`
- Suggested loop: `2400ms`
- Suggested outset: `1`, the cells of room the glow has past each side of
  the tab. Keep it at least as large as `Reach`.
- Uniforms:
  - `Tint`, the color of the glow, such as `purple` or `"#7c5cff"`. Unset,
    it's the color of the tab's face, so a working tab out of focus glows
    as faintly as its face.
  - `Strength`, how bright the glow is. Unset, `1`.
  - `Reach`, how far the halo reaches past the face, in rows. Unset, `0.5`.
  - `Radius`, how round the corners of the face are, in rows. Unset, `0.3`.

## Install

The shaders need the Rune GUI, in a version that takes Kage shaders in the
`animations.loading_workspace`, `animations.open_workspace`,
`animations.active_content_tab` and `animations.active_workspace_tab`
settings. In a terminal, Rune plays its default animations in their place. In
the Rune console, run:

```text
pkg install github.com/unstablebuild/rune-shaders-pack
```

Then restart Rune: it loads the shaders when it starts.

The install plays sonar while a workspace loads, warp when it opens, and the
glow over the tabs of programs and workspaces at work. If your config already
sets `animations.loading_workspace`, `animations.open_workspace`,
`animations.active_content_tab` or `animations.active_workspace_tab`, Rune
keeps your values, so set them yourself as shown below.

## Switch shaders

Set `shader` to the path of a shader above, under `loading_workspace` for a
loading shader and `open_workspace` for a reveal, and `duration` to its
suggested value, then restart Rune. `uniforms` sets the settings a shader
takes, and those you leave out take the value their description gives as
unset. Colors are names, such as `purple`, which follow your theme, or hex
values, such as `"#7aa2f7"`. To pair sonar with shockwave, which it was made
for, in a color of your own:

```yaml
animations:
  loading_workspace:
    shader: $RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/sonar.kage
    duration: 30s
    uniforms:
      Edge: "#7aa2f7"
  open_workspace:
    shader: $RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/shockwave.kage
    duration: 1200ms
    uniforms:
      Edge: "#7aa2f7"
```

```python
config["animations"]["loading_workspace"]["shader"] = "$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/sonar.kage"
config["animations"]["loading_workspace"]["duration"] = "30s"
config["animations"]["loading_workspace"]["uniforms"] = {"Edge": "#7aa2f7"}
config["animations"]["open_workspace"]["shader"] = "$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/shockwave.kage"
config["animations"]["open_workspace"]["duration"] = "1200ms"
config["animations"]["open_workspace"]["uniforms"] = {"Edge": "#7aa2f7"}
```

To play one of Rune's own reveals instead, set `shader` to its name, such as
`burn`, and `duration` to how long it should play, such as `800ms`. To turn
the reveal off, set `enabled` to `false`.

To fade the screen to gray while a workspace loads, as Rune does by default,
set the `shader` of `loading_workspace` to `grayFade` and its `duration` to
`1s`. Turning `loading_workspace` off with `enabled: false` turns the reveal
off as well, as the reveal takes over from it.

The glow plays under `active_content_tab`, over the tabs of programs, and
`active_workspace_tab`, over those of workspaces, each for as long as its
`loop`. To glow in one color on both:

```yaml
animations:
  active_content_tab:
    shader: $RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/glow-tab.kage
    loop: 2400ms
    uniforms:
      Tint: purple
  active_workspace_tab:
    shader: $RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/glow-tab.kage
    loop: 2400ms
    uniforms:
      Tint: purple
```

```python
for key in ["active_content_tab", "active_workspace_tab"]:
    config["animations"][key]["shader"] = "$RUNE_DATADIR/lib/github.com/unstablebuild/rune-shaders-pack/shaders/glow-tab.kage"
    config["animations"][key]["loop"] = "2400ms"
    config["animations"][key]["uniforms"] = {"Tint": "purple"}
```

To play one of Rune's own effects over working tabs instead, set `shader` to
its name, such as `pulse`.

## Write your own

The shaders are written in [Kage](https://ebitengine.org/en/documents/shader.html),
the shading language of Ebitengine, which draws Rune's window. See
[Kage shaders](https://docs.rune.build/appearance/animations#kage-shaders) in
Rune's Animations guide for the inputs and values Rune gives a shader.

A loading shader reads the screen from `imageSrc0`, as it changes. Rune plays
it at 30 frames a second, so `Frame / 30` is the seconds since the load
started, and holds its last frame once `duration` has passed. Rune captures
the frame showing when the workspace has loaded for the reveal to start from,
so any of its frames must work as the first frame of a reveal.

A reveal reads the workspace from `imageSrc0` and the screen it takes over
from `imageSrc1`, and its last frame must show the workspace as it is, since
Rune hands the window back to it when the shader ends.

A working tab shader reads the tab bar round the tab from `imageSrc0`, as it
is drawn, and the uniform `Tab` tells where the tab lies in it. Rune plays
the shader over the tab and the cells its `outset` adds, so whatever it draws
there must fade out before the edges of that room, where the bar ends or the
room of another working tab starts.

## Test

The test module uses Rune's Ebitengine fork to compile every shader and render
it offscreen on a real graphics backend. On opaque and translucent windows, it
checks that each reveal starts from the screen it takes over and ends on the
workspace, that each loading shader starts from the screen and keeps moving
through the longest load, that each working tab shader glows as brightly on
every side of the tab and fades out within its room, and that all their colors
stay premultiplied and no more transparent than the window. It also checks
that this README and `config.yaml` list every shader, and that the install
plays a loading shader while a workspace loads, a reveal when it opens and a
working tab shader over working tabs:

```sh
cd tests
go test -count=1 ./...
```

For GPU-rendered PNG frames to inspect, set `RUNE_SHADER_TEST_IMAGES` to an
output directory when running the tests. These are test images, not Rune
screen recordings.