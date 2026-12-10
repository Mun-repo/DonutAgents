# Design

The rules the app and the site follow. Keep to them when you add something.

## Colour

| Name | Light | Dark | Use |
|---|---|---|---|
| Background | `#FDECEA` | `#171113` | The page |
| Paper | `#FFFFFF` | `#241B1E` | Cards, panels, fields |
| Ink | `#24161B` | `#F8EEF0` | Text, outlines of every drawing |
| Raspberry | `#BE0348` | `#FF5C93` | The mark, the main action, the current step |

Any other colour belongs to a category of agents. A category colour tints its area, its agents' shirts and their machines' accent, and nothing else.

## Type

The system face, as Apple ships it: SF Pro on macOS, Segoe UI Variable on Windows. Headlines are semibold with tight tracking; body text is regular. No uppercase labels, no second typeface.

## The mark

A donut with a bite and two sprinkles, in one flat colour, on no background, with no name beside it. It takes `currentColor`, so it can be raspberry, ink or white.

## Drawing

One pencil for everything: a 2.2 px ink outline, paper fill, one accent. Characters, hats, desks, machines and parcels are drawn in `web/js/art.js`. Each machine says what its agent does; it moves only while the agent works.

## Motion

- Screens change with a short rise and blur, never a slide across the page.
- One easing everywhere: `cubic-bezier(.2, .8, .2, 1)`.
- Movement on the floor means something: an agent walks because it delivers, a machine runs because its agent works.
- Everything stops when the system asks for reduced motion, or when you turn animations off.

## Words

Short sentences, sentence case, the user's side of the screen. A button says what it does. An empty state says what will appear there. Errors say what happened and what to do.
