# Design System

The visual rules for this project, in one place. Every screen, component and style follows this file.

- Single source of values: `src/ui/tokens.css`. This file explains; that one decides.
- Inspiration: Moon Design System (Figma Community). The structure is borrowed from it (color roles, radii, shadows, type scale). The values below are this project's own.

## 1. The design in one line

Light grey page, white surfaces without borders, near-black text, one brand color, and a soft tint of it (12%) for whatever is active or selected.

Three rules that decide almost everything:

1. Values come from tokens, never inline. No hex in components, no `style={{ color }}`, no hand-written shadows.
2. One brand color. Components use the role (`--brand`), never a literal color.
3. Base component before ad-hoc classes. If it exists in `src/ui/`, use it.

## 2. How it works

```
src/ui/tokens.css     CSS variables: colors per theme, radii, shadows, type
        |
components            read the variables (directly, or through Tailwind theme colors)
```

To change the look, change a variable in `tokens.css`. No component needs to change.

## 3. Color

### Roles

Use the role when the intent is structural (page, surface, text). The value changes with the theme.

| Variable       | Used for                     | Light        | Dark         |
| -------------- | ---------------------------- | ------------ | ------------ |
| `--bg`         | page background              | `#f5f5f5`    | `#111214`    |
| `--surface`    | card, panel, calculator body | `#ffffff`    | `#1b1c1f`    |
| `--line`       | border and divider           | `#e2e2e2`    | `#2e3034`    |
| `--text`       | headings and body text       | `#121315`    | `#ecedee`    |
| `--text-soft`  | secondary text, icons        | `#595d62`    | `#a3a6ab`    |
| `--brand`      | primary button (equals key)  | `#3448f0`    | `#5b6cff`    |
| `--brand-text` | link, active item            | `#3448f0`    | `#aab3ff`    |
| `--brand-soft` | active or selected item      | brand at 12% | brand at 12% |
| `--hover`      | hover background             | text at 5%   | text at 5%   |

### State colors

| Variable    | Meaning                   | Value     |
| ----------- | ------------------------- | --------- |
| `--success` | success                   | `#2e7d32` |
| `--warning` | warning                   | `#ffb319` |
| `--danger`  | error, destructive action | `#d33030` |
| `--info`    | information               | `#3448f0` |

State label: tinted background (the color at 12%) with the full color as text. Check contrast before using a state color for small text.

## 4. Radii

| Token           | Size  | Where                   |
| --------------- | ----- | ----------------------- |
| `--radius-sm`   | 4 px  | small tag               |
| `--radius`      | 6 px  | tag                     |
| `--radius-md`   | 8 px  | button, input, key      |
| `--radius-lg`   | 12 px | large control           |
| `--radius-xl`   | 16 px | card, panel             |
| `--radius-2xl`  | 20 px | calculator body, dialog |
| `--radius-full` | pill  | round badge             |

An inner corner is smaller than the outer one: a key with `--radius-md` inside a body with `--radius-2xl`.

## 5. Shadows

At rest there is almost no shadow. What floats gets a 1 px hairline and a short drop.

| Token            | Where                                 |
| ---------------- | ------------------------------------- |
| `--shadow-line`  | surface at rest (replaces the border) |
| `--shadow-sm`    | the active part of a control          |
| `--shadow-md`    | tooltip                               |
| `--shadow-lg`    | floating panel                        |
| `--shadow-focus` | focus halo (4 px, brand at 12%)       |

A surface at rest uses only `--shadow-line`. Never a border plus a shadow on the same card.

## 6. Type

- DM Sans everywhere (Google Fonts, open license). No second font.
- Weights: 400 text, 500 labels, 600 buttons and keys, 700 headings.
- Heading: bold with tight letter spacing. Default text: 14 px.
- Numbers use `font-variant-numeric: tabular-nums`, so digits do not shift as they change. This matters most on the calculator display.

## 7. Space

A 4 px scale. Key padding: 12 px vertical. Card padding: 16 to 24 px. Gap between keys: 8 px. Gap between blocks: 16 or 24 px.

## 8. Base components

They live in `src/ui/`. Use them before building the equivalent by hand.

| Component | Design                                                                                                                                                                 |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Button`  | `--radius-md`, weight 600. Variants: primary (brand), neutral (surface with a hairline), ghost (lights up with `--brand-soft`), danger. Shrinks slightly when pressed. |
| `Key`     | a `Button` sized for the keypad. Digits are neutral, operators are ghost, equals is primary, clear is danger.                                                          |
| `Display` | right-aligned, tabular numbers, large size. Shows the current expression above the value in `--text-soft`. Shrinks the font before it overflows.                       |
| `Card`    | `--radius-xl`, `--surface`, `--shadow-line`, no border.                                                                                                                |
| `Alert`   | error message from the API. Tinted danger background, full danger text, `role="alert"`.                                                                                |

## 9. Motion

- Transition only the properties that change, never `transition: all`. Ease-out for enter and exit.
- Short durations: 100 to 160 ms on a key press, up to 250 ms on anything that appears.
- Pressable elements: `transform: scale(0.97)` on `:active`.
- Nothing grows from `scale(0)`: enter from `scale(0.95)` with opacity.
- What the user does a hundred times (typing digits) does not animate the result.
- Respect `prefers-reduced-motion`.

## 10. States and accessibility

- Focus is always visible: `:focus-visible` with the focus halo. Never remove an outline without replacing it.
- Text must be readable on its background in both themes. Minimum contrast 4.5:1 for normal text.
- Every key is a real `<button>` with an accessible name (`aria-label="divide"` for `÷`).
- The display announces results with `aria-live="polite"`. Errors use `role="alert"`.
- Keyboard: digits, operators, Enter for equals, Backspace to delete, Escape to clear.
- Touch targets are at least 44 px.
- Loading: while the API answers, keys are disabled and the display shows a subtle pending state.

## 11. Layout

- Mobile first. The calculator is a single column with a maximum width of 360 px, centered.
- At 360 px wide it fills the screen with 16 px side padding.
- Keypad is a 4-column CSS grid.

## 12. Dark theme

Light first. Dark comes from the same variables, redefined under `@media (prefers-color-scheme: dark)`. Components never write theme-specific colors.

- Keep contrast: brand as text uses `--brand-text`, which is lighter in dark.
- The hairline shadow reads a variable: black at low opacity in light, white at low opacity in dark.

## 13. What not to do

- Inline hex, `style={{ color }}`, hand-written shadow or radius in pixels.
- Border on a card that already has `--shadow-line`.
- A second font, or a second brand color.
- Color as the only signal of an error: always pair it with text.
- `transition: all`.
