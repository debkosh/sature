# Scene files

A scene is a small file in an SVG-like format: its colours, its options, and its elements, drawn
in order. A new scene is a new file in `scenes/`, not new code.

```xml
<scene name="Ranges" order="1">
  <colour slot="c0" label="Sky" value="#5b6f9a"/>
  <colour slot="c2" label="Ranges" value="#5b6f9a"/>
  <colour slot="c1" label="Sun" value="#e8b06a"/>
  <colour slot="c3" label="Moon" value="#e8b06a"/>
  <option id="ridges" label="Ranges" min="3" max="6" value="4"/>

  <sky top="c0 -3" bottom="c0 +2.5 from sky.top" horizon="55"/>
  <stars when="night dark" count="40" fill="c3 +9 from sky" bottom="45"/>
  <sun r="3.4" fill="c1 +3 from sky" glow="0.5" low="50" high="16"/>
  <moon r="2.8" fill="c3 +9 from sky" glow="0.3" low="50" high="18"/>
  <ridge repeat="ridges" y="58 .. 86" amp="5 .. 3" fill="c2 -2 .. -5 from sky" haze="0.5"/>
</scene>
```

On `<scene>`: `name`; `order`, its place in a list; `grain`, the film grain's strength, 1.6
unless given, which is enough to keep gradients from banding.

## Place

`x` is in percent of the picture's width and `y` in percent of its height. Sizes are in u, one
percent of the height, so a sun stays round at any shape.

## Colours

`<colour slot="c0" label="Sky" value="#5b6f9a"/>` is a part of the picture whose colour a person
can choose: what they see it called, and the colour it starts as. There are up to ten slots, `c0`
to `c9`. Parts are independent: one never changes with another, even when they start the same.

Only the hue and strength of a slot's colour are used. How light each tone is comes from the
element, through [gulal](https://github.com/debkosh/gulal)'s `shade`, so one file draws the light
and the dark scheme, and land stays in order whatever colour it is given. In an element:

| Written | Is |
|---|---|
| `c0 -2` | two steps darker than the page: white in light, `#1c1d20` in dark |
| `c1 +3` | three steps lighter |
| `c0 -2 from sky` | two steps darker than the element named `sky` |
| `c2 away 3` | three steps away from the page: darker in light, lighter in dark |
| `#3f6b4a -2` | a fixed colour, shaded the same way |
| `mix(a, b, t)` | two colours mixed, `t` from 0 to 1 |
| `page` | the page itself |

`sky` is the colour at the sky's horizon and `sky.top` the one at its top. Any other element with
an `id` and a `fill` can be named too, by those after it.

A sun or moon whose colour a person has changed doesn't follow its `fill`: the scenes make them
some steps lighter than the sky, which in light is white whatever the colour. It is drawn in the
colour itself, bright, and only as much darker as it needs to stand out from the sky behind it.

A `mesh` whose own colour a person has changed is twice as strong in light, where it is close to
white.

## Numbers

A number; an option's id; `a .. b`, going from one to the other across an element's repeats; or
`rand(a, b)`, from the scene's fixed seed, the same every time.

## Options

`<option id="ridges" label="Ranges" min="3" max="6" value="4"/>`, or named values with
`choices="Few:7, Some:11, Many:16"`: a number the elements can use. The Go drawing uses each at its
`value`.

## On every element

- `when`: drawn only `day`, `night`, `light` or `dark`, or while an option is over 0. Several
  words must all hold: `night dark`.
- `repeat`: drawn that many times, one over another, `a .. b` going from the first to the last.

## Elements

| Element | Attributes |
|---|---|
| `sky` | a vertical gradient: `top`, `bottom`, and `horizon`, the height it ends at |
| `sun`, `moon` | `r`, `fill`, `glow`; `low` where they rise and set, `high` at the middle of the way; `from` and `to`, across. A moon's `earthshine` is how much its unlit part shows |
| `stars` | `count`, `fill`, `top`, `bottom`; more of them higher up |
| `glow` | a soft light: `x`, `y`, `r`, `fill`, `strength` |
| `ridge` | everything below a line of noise at `y`: `amp` its height, `scale` the width of a feature, `octaves`, `gain`, `peaks="true"` for sharp ones; a `swell` of length `len`; `haze` towards `hazeTo` (the sky) over `depth`, following the crest, or level from `mist` below `y`; `shadow` and `shadowLen` on what lies behind; `trees`, `pine` or `round`, with `treeSize` and `cover` |
| `circle`, `half` | `cx`, `cy`, `r`; a half's flat side faces `angle` |
| `ellipse`, `rect` | `cx`, `cy`, `rx`, `ry`; `x`, `y`, `width`, `height`, and `rx` for its corners |
| `mesh` | `blob`s of `x`, `y`, `r`, `fill`, `strength`, melting into each other over `fill`, bent by `warp` |
| `contours` | a map's level lines: `levels`, `width`, `scale`, `fill`, `opacity` |

The four shapes also take `opacity` and `soft`, a soft edge.

| `water` | what is above `y`, mirrored: `fill` and `tint`, `ripple`, `glint` |
| `aurora` | curtains of light |
| `trunks`, `palms` | trees standing by themselves |
| `move` | what moves over the picture, below |

A `ridge` can also follow points, `line="x,y x,y"` about `at`, `join="straight"` for sharp ones;
carry `snow`; or be heaped cloud, `puffs`.

A value `a | b` is `a` on a wide page and `b` on a phone's.

## What moves

`<move shape="cloud" y="34" size="13" seconds="90" fill="c0 +5 from sky"/>` is never in the still
picture: `Scene.Play` gives it as a small picture and its way, for a program to slide over it.
`shape` is `cloud`, `mist`, `sail`, `canoe`, `birds`, `hawk`, `snow`, `leaves`, `fireflies`, `stars` or
`lights`. `seconds` is once across, round, down or bright and dim again; `start` how far along it is
at first; `y` and `size` are in percent; `count`, `top` and `bottom` for the small ones.

## The sun and moon

From the clock and the date alone; nobody's location is asked for.

- **The sun** rises at the left and sets at the right, highest at noon. Sunrise and sunset are the
  date's at a latitude of 25°, with noon at 12:00, or 13:00 in summer time.
- **The moon** crosses the sky from sunset to sunrise, so it is never up with the sun. That is
  simpler than the real moon's path.
- **Its phase is real,** counted in months of 29.530588853 days from the new moon of 2000-01-06
  18:14 UTC. It is lit on the right while it grows and on the left while it wanes.
