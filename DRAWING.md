# Drawing: a scene as plain steps (draft 2)

`Scene.Describe` gives a scene as JSON that any 2D library can draw, such as Android's Canvas, a
browser's or Skia. **Every length is finished; every colour is a rule.** So one file serves each
hour, light and dark, every choice the scene offers, and any colours a person picks. A painter needs
gulal in its own language, and no noise, random numbers or Go.

`go run ./cmd/describe <folder>` writes every scene twice: `<scene>-wide.json`, a page 1.6 times as
wide as high, and `<scene>-phone.json`, a phone's three pages side by side, each 0.462. A number, list
or name left out is 0 or empty.

## The file

Lengths are in `u`, a hundredth of the page's height; x runs from the left edge, y down from the top.

| Field | |
|---|---|
| `format` | 1. A painter refuses one it doesn't know |
| `scene`, `name` | the scene's id, and what a person sees it called |
| `wide`, `pages` | how wide the picture is, and how many pages stand side by side in it |
| `grain` | levels of 255, for the whole picture (Grain) |
| `colours` | `slot`, `label` and starting `value` of each colour a person can change, in order |
| `options` | `id`, `label`, starting `value`, and the `values` it can have, with `labels` if they have names |
| `steps` | what to draw, each over the ones before |

A page of another shape shows the picture as high as itself and cut evenly at both sides, so take a
file at least as wide.

## A step

| Field | |
|---|---|
| `do` | what it draws (Steps) |
| `layer` | `back`, `sun`, `moon` or `front` (The sun and moon) |
| `when` | words that must all hold: `day` or `night`, the sun up or not; `light` or `dark`, the scheme; or an option's id, its value over 0. A step that doesn't hold isn't drawn and gives no name |
| `with` | an option and a value: only while the option has it |
| `colors` | its colours, as rules (Colours) |
| `name` | what later rules call its first colour. A `wash` gives two: its second colour is `name`, its first `name.top`. Work a wash's first colour out and name it before the second, whose rule may use it |

## Steps

| `do` | What to draw |
|---|---|
| `wash` | the whole page: from the first colour at the top to the second at `to` and below. At t = min(1, y / `to`) the colour is the two mixed in OKLab by t²(3 - 2t); 17 stops are enough |
| `glow` | light at `x`, `y`: at a distance d, `alpha` × exp(-(d/`r`)²), out to 3 `r` |
| `sun`, `moon` | see The sun and moon |
| `shapes` | `circles`, each `[x, y, r, alpha]`, then `shapes`, each a closed outline filled at `alpha`. All in the one colour |
| `lines` | each of `shapes` as an open line, `r` wide, at `alpha` |
| `land` | from the line `points` to the foot. With two colours, a level gradient between the heights `from` and `to`; the first colour above it, the second below. Mixed in plain sRGB by t²(3 - 2t); 9 stops are enough |
| `crest` | the same, but the gradient follows the line, over `r` down from it. Fill below the line, then again `band` lower in the next colour, and so on |
| `shade` | black above the line, `alpha` × (1 - d/`r`)² at a distance d; in bands of `band`. Fill each band once, at its own darkness: many faint fills over one another are rounded away in 8 bits, or add up to too much |
| `patch` | a grid of colours `cell` apart, `cols` to a row, blended evenly between: a small picture scaled up. Colour (0, 0) is centred on the page's corner, so the scaled picture starts half a cell outside it. A point's colour, in plain sRGB, is the sum of each colour after the first × its share, plus the first × what is left of 1. `shares` holds one string for each colour after the first: base64 of a byte a point, 255 for all |
| `curtain` | upright strips, `band` wide, each `[x, foot, alpha]`. `stops`, each `[at, strength]`, run up from the foot, `at` in `r`; below the foot it is under 0 |
| `mirror` | water, see below |

**`mirror`** clears what is below `y` and shows there what is above it, upside down, in strips `band`
high: each of `strips` is `[y, the height it shows, sideways shift]`, and at x it shows what is at x +
shift. A strip shows no higher than the page's top and no lower than `y`. Where its shift leaves a gap
at an end, the unshifted strip shows **in that gap alone**: drawn whole, under the shifted one, it
would show through as a double edge in a see-through layer. Round the shift to whole pixels too.
Then its colour over it all, from `alpha` at `y` to `to` at the foot. Then `lines`, glints of `[x0, y,
x1, alpha]`, `band` high, in its colour, fading out over 0.3 of their length at both ends.

At the edges: strips are rounded to whole pixels on both sides, so neighbours meet with no gap and no
overlap; if yours can overlap, clear each before you draw it. Lines reach a little past the page on both sides.

## Colours

A rule is one of these, as in a scene file:

- `c2 -3.5 from sky`: the colour in slot `c2`, shaded 3.5 steps darker than the colour named `sky`;
  `+` is lighter. With no `from`, from the page, which is `page` by name.
- `c1 away 3`: 3 steps from the page: darker in light, lighter in dark.
- `mix(rule, rule, 0.4)`: the first moved 0.4 of the way to the second, gulal's `mix`.
- a name: that colour. `#rrggbb` in a slot's place: that colour's hue and chroma.

With gulal: the env has the seed `dlauncher`, and the scheme. Its page is `#ffffff` in light, `#1c1d20`
in dark. A slot's colour is `scene(1, { picks: [its hex], soft: true })[0]`, or `radiant: true` in place
of `soft` where a person wants colours strong. A step count is `shade(n, { from, up })`.

Two rules for a colour a person picked, one that isn't the slot's `value`:

- **The sun or moon** keeps the picked hue and chroma but must show on the sky: in OKLab its lightness
  is 0.82, then down by 0.01 at a time, to 0.5 at the least, until it is 0.13 from the sky's colour at
  its height.
- **A `patch`'s first colour, in light:** its a and b in OKLab doubled, as a picked colour hardly
  shows so near white.

## The sun and moon

The steps `sun` and `moon` say how each crosses the sky. `at` is how far across it is, 0 rising to 1
setting; the sun is drawn only by day and the moon only by night:

    x = from + (to - from) × at
    y = low - (low - high) × sin(π × at)

- **The sun:** a glow (as `glow`) of `alpha`, its `r` 3 times the sun's, then a disc of `r`.
- **The moon:** with k = cos(2π × phase), 1 new to -1 full: a glow of `alpha` × (1 - k) / 2, the
  whole disc at `shine`, then the lit part. That lies between the half circle on the lit side, the
  right while phase < 0.5, and a half ellipse as high as the disc and k × `r` wide, towards the lit
  side where k is over 0 and away from it under 0.

**To move them without drawing the scene again,** draw each `layer` as a picture of its own: `back`,
opaque; the sun or moon, see-through; `front`, see-through. Do `mirror` in each, all but its tint
and glints, which only `front` has. The three stacked are the whole picture, and the reflection goes
where the sun goes, as it is in the sun's own picture. A layer's picture has to be drawn again only
when its height changes: along the arc `y` moves, and the reflection with it.

## Grain

Last, over the stacked layers: to a pixel's three channels alike add (a + b - 1) × `grain` levels of
255, a and b random from 0 to 1. It also hides steps in the gradients.

## Not in it yet

- What moves over a scene: clouds, birds and the like (`Scene.Play`).
- Pages much wider than 1.6 or narrower than 0.462 need files of their own.
