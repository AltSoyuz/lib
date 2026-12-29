# The design system

The look and the habits every app shares: Apple's logic, Violet Bloom's colors, Claude's calm. The code is this
directory; the catalogue that shows all of it running is `design/` in lib (`npm install && npm run dev`).

## Three ideas

1. **Apple's logic.** A screen is a title, a list and what it opens. A phone has tabs and sheets, a desk a sidebar. A
   finger gets 44px, a pointer 36px. A native control is used as it comes.
2. **Violet Bloom's look.** Neutral greys, one violet, round corners. Violet says "you can act here" or "you are here",
   nothing else. On a wide screen the text is Plus Jakarta Sans; a phone keeps its system font.
3. **Claude's calm.** The content stands on the page. A surface is kept for what is filled in, a figure, a message and a
   sheet. When a border, a card or an icon can go without losing meaning, it goes.

## Choosing

| To | Use | Not |
|---|---|---|
| Do the one main thing of a screen | `.filled`, once | two filled buttons |
| Do a second thing | `.tinted` | a bordered button |
| Do anything else | a plain button | |
| Act from a title bar | `.glass.round`, `AddButton` | a filled icon |
| Remove or lock | `.destructive`, last, on its own | red for anything else |
| Show things that open | `.section > h2 + ul.list > li > a.cell.chevron` | a grid of cards |
| Show a name and its fact | `.cell` with `.content` and `.value` | a table |
| Show what waits, as numbers | `.tiles > li > .tile`, `.none` for a zero | a number in a paragraph |
| Show amounts over time | `Bars` | a chart library for twelve values |
| Switch between 2 to 4 views | `.segmented` | tabs drawn by the app |
| Filter, or more than 4 views | `.chip-row` | a second segmented |
| Fill in | a `.list` of `.cell.field` in one card | a box around each field |
| Create or edit without leaving | `Sheet`, one at a time | a page for three fields |
| Say something happened | `.banner`, where it happened | a toast that leaves |
| Show an empty page | `.empty-text`, and what will fill it | an illustration |
| Move between pages | `Sidebar` and `TabBar`, five tabs at most | a menu button |
| Choose the theme | `Appearance` | |

## Tokens

An app writes a token, never a color, a font or a radius of its own. The name says the use:

- **Column:** `--page-width`, for what an app fixes to the screen and lines up on the page.
- **Surfaces:** `--background`, `--card`, `--sheet`, `--sheet-card`, `--sidebar`, `--fill`, `--tint-soft`.
- **Text:** `--foreground`; `--muted-foreground` for what explains; `--tint` for what can be tapped; `--destructive`.
- **Marks:** `--primary` under white text, `--chart-1`, `--positive`, `--negative`. Color never carries the meaning alone: a
  legend, a sign or a word says it too.
- **Text sizes:** `--text-large-title` down to `--text-caption`. An amount takes `.num` or `.value`.
- **Corners:** `--radius` for a field, `--radius-lg` a card, `--radius-xl` a sheet, `--radius-pill` a button. A shape inside
  another has its radius less the gap between them.
- **Space:** `--space-1` to `--space-6`. Between two sections, the kit's margin.

An app with its own brand sets `--brand-300` (written), `--brand-400` (drawn) and `--brand-500` (under white text) for each
theme, and nothing else. `contrast.test.ts` holds the kit's values to WCAG AA; other values need the same check.

## Words

Say what happened, then what to do. A button is a verb. A note under a list (`.footer`) says what the labels cannot. No
"Oops", no exclamation mark.

## Before a screen ships

Look at it at 390px and 1440px, dark and light. Nothing is wider than the screen; Tab reaches everything and shows where it
is; the page reads with its styles in one color.

## Changing the system

Something enters at its second real use in an app, is shown in the catalogue, and passes `npm run check` and `npm test` in
`design/`. A look is tuned in one app, on an iPhone, before it comes here. What it replaces is removed in the same release.
