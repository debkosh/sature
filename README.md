# sature

**Simple nature:** soothing backgrounds of hills, sea and sky, drawn by code.

![Six landscapes, each in light by day and in dark by night](docs/landscapes.jpg)

![Three abstract scenes, in light and in dark](docs/abstract.jpg)

- **A scene is a small file,** in an SVG-like format. A new scene is a new file, not new code.
  [SPEC.md](SPEC.md) describes the format.
- **Every part has its own colour:** the sky, the land, the sun and the moon. The shades come from
  [gulal](https://github.com/debkosh/gulal), so one file draws in light and in dark, and stays in
  order whatever colours are picked.
- **The sun and moon follow the time,** and the moon is in its real phase. No location is asked
  for.
- **Ready-made sets** of colours, soft and strong, and as many more as you ask for.

| Landscapes | Abstract |
|---|---|
| Ranges, Hills, Forest, Meadow, Dunes, Sea | Aura, Contours, Shapes |

## Use

```go
import "github.com/debkosh/sature"

scene := sature.Named("dunes")
view := sature.Page(1440, 900)     // a picture that fills a page of this size
sky := sature.SkyAt(time.Now())    // where the sun and moon are

pixels, err := scene.Draw(sature.Look{}, view, dark, sky) // RGBA, 4 bytes a pixel

// A colour for each part, in the order of scene.Colours: sky, dunes, sun, moon.
own := sature.Look{Colours: []string{"#5b7fb0", "#c98a5a", "#e0524a", "#9fc3d8"}}

// Or a ready-made one.
set := sature.Sets(0)[0].Look(scene)
```

A picture is drawn once and doesn't move by itself: draw it again when the time has moved on.

To draw one to a file:

```
go run github.com/debkosh/sature/cmd/sature@latest -scene dunes -dark -o dunes.png
```

## Where it comes from

The scenes, their format and the way they are drawn come from
[dlauncher](https://github.com/debkosh/dlauncher), an Android launcher, whose wallpapers they are.
Here the land and the moon have colours of their own, starting as the ones they share there. The
tests hold every scene to dlauncher's own picture of it, within 1 of 255 on every channel.

MIT, see [LICENSE](LICENSE).
