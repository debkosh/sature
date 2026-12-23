# Drawing: a scene as plain steps (draft)

`Scene.Describe` gives a scene as JSON that any 2D library can draw: Android's Canvas, a browser's,
Skia. Lengths are in hundredths of the page's height, `u`; the page is `wide` across and 100 high.
Colours are final. Each step is drawn over the ones before it. A fade is `from` one strength `to` another.

| `do` | What to draw |
|---|---|
| `wash` | the whole page, a gradient from top to bottom through `stops` |
| `glow` | light at `x`, `y`: `color` at `alpha` × exp(-(d/r)²), to 3 `r` |
| `dots` | circles in `color`, each `[x, y, r, alpha]` |
| `shape` | a closed shape of `points` in `color` |
| `land` | below the line of `points` to the foot, a level gradient: `stops` between heights `from` and `to`, the last colour below |
| `crest` | below the line, a gradient that follows it: `stops` over `r` down from the line. Fill it, then again a little lower in the next colour, and so on |
| `shade` | black above the line, `alpha` × (1-d/r)² at a distance `d` |
| `patch` | a grid of `colors`, `cols` across and `cell` apart, blended smoothly between: a small picture scaled up. Colour (0, 0) is at the page's corner |
| `curtain` | upright strips, `strip` wide, each `[x, foot, alpha]` in `color`: `stops` are strengths, their `at` in `r` up from the foot |
| `mirror` | below `y`, what is drawn so far, upside down: strips `strip` high, each `[y, the height it shows, sideways shift]`; then `color` over it from `alpha` at the top to `to` at the foot; then `lines`, glints of `[x0, y, x1, alpha]`, `strip` high, in `color` |

Last, grain over it all: noise of `grain` levels of 255 either way, which also hides steps in the
gradients.
