# Design book rules

How a project's design document is written, organised and typeset. The document is a book:
Markdown chapters in `design/`, assembled by one Typst file into a PDF, built in a light and a
dark edition.

## What the book is for

- The book is the project's design document. Every important decision is recorded in it.
- When a decision is unclear, ask the owner, then record the answer in the book.
- The book and the project must agree. When one changes, the other changes with it.
- The book describes what exists today. It never tells the history of the project, never says
  what was removed, replaced or changed, and never mentions past implementations.
- Work that is decided but not yet done is marked as planned, in the text and in
  `design/TASKS.md`.

## Files

```text
design/
  index.typ              the only entrypoint and the only place with styling
  style.typ              fonts, the label style and the page footer, shared by every page
  TASKS.md               what is done and what is planned, as a checklist
  fonts/                 bundled fonts, with their licences
  <part>/<chapter>.md    one chapter per file, content only
  <name>.pdf             the dark edition
  <name>-light.pdf       the light edition
```

- Chapters are Markdown and hold content only: no styling, no layout.
- Each part is a folder; each chapter is one file in it.
- `index.typ` lists the parts and, under each, its chapter files in order. Typst cannot list a
  folder, so the order is written out.
- Fonts are bundled so the book never depends on what is installed.

## Structure

- **Parts.** The book is divided into a few parts. A part is a level-1 heading, numbered in
  roman numerals (I, II, III, IV). Only parts are numbered; no other heading is.
- **Chapters.** Each Markdown file is one chapter. Its `#` heading is the chapter title and
  becomes a level-2 heading in the book.
- **Sections.** A chapter's `##` headings are its sections (level 3). `###` and `####` go
  deeper (levels 4 and 5) and are used sparingly.
- Every chapter and section has a label so others can link to it. Put it on the line after the
  heading as a raw-Typst comment, named `chapter` or `chapter:section`:

  ```markdown
  # Chapter title
  <!--raw-typst <chapter> -->

  ## Section title
  <!--raw-typst <chapter:section> -->
  ```

  Link to it from any chapter as `[text](#chapter:section)`. A broken label fails the build.
- A glossary chapter defines every term the book uses.

## Order of pages

1. **Cover.** No footer. A large mark (a character, letter or symbol chosen for the project)
   in the top right, set very light (the accent mixed 10% into the page color), and the title
   at the foot, large, in the serif, in the accent.
2. **Inside cover.** No footer. A small label (the eyebrow, saying what kind of project it is),
   the subtitle in the serif, a two-line summary in muted text at 78% width, then at the foot
   a hairline rule and one small label: status · version · month and year.
3. **Contents.**
4. **The parts.** Each part opens on its own divider page, followed by its chapters, each
   starting on a new page.

## Contents

- Titled "Contents" in the serif at 23pt, with a hairline rule beneath.
- Lists parts and chapters, with each chapter's sections run on beneath it as one muted line,
  separated by small dots. No dot leaders.
- **Part line:** the roman numeral large (26pt) in the serif, in the accent at 40% opacity, in
  an 18mm column. The serif's capital I must have a horizontal head and foot. The top of the
  numeral is level with the top of the part title. The title is in the serif at 14pt; its page
  number is on the right, on the title's baseline. A part line always stays on the same page
  as its first chapter.
- **Chapter line:** the title at 9.6pt in the text color, indented to the title column, its
  page number on the right in the faint color. Its sections follow 1.6mm below, at 7.6pt in
  the muted color. A chapter never splits from its sections across pages, and there is 5mm
  before the next chapter, so each chapter reads as one group.
- Every entry links to its page. Link to an explicit page position (page, x, y), not a named
  destination, so every PDF viewer follows the link.

## Headings in the body

| Level | What | Style |
| --- | --- | --- |
| 1 | Part | Its own page: about 30% down, a small label "Part I", the title in the serif at 36pt, then a short accent rule (26pt long, 1.2pt thick). A page break before and after. |
| 2 | Chapter | Starts a new page. The serif at 23pt, then a full-width hairline rule in the rule color, 8mm of space below. |
| 3 | Section | The serif at 14.5pt, 9mm above and 4mm below, kept with what follows. |
| 4 | Subsection | The serif at 11.5pt, 7mm above and 3mm below, kept with what follows. |
| 5 | Minor | The serif at 10pt, 6mm above and 2.5mm below, kept with what follows. |

Headings are regular weight, never bold, and never in block capitals.

## Footer: the breadcrumbs

Every page after the inside cover has a footer. On the left: the running title, the current
part and the current chapter, lowercase, joined by " · " (for example
`<book title> · <part> · <chapter>`), as a small tracked label in the text color. On the right:
the page number in the muted color. The part and chapter are the ones in effect on that page,
found from the last headings before it.

## Page and type

- A4, margins 22mm left and right, 26mm top, 28mm bottom.
- Body text: a sans (Helvetica Neue, Arial, Liberation Sans) at 9.4pt, leading 0.78em,
  paragraph spacing 1.05em, ragged right, no hyphenation.
- Headings and display text: a serif, bundled in `design/fonts`.
- Code: a mono (JetBrains Mono, DejaVu Sans Mono, Liberation Mono).
- Labels (eyebrows, table heads, footer): 6.8pt, weight 500, tracking 0.14em. Nothing in the
  book is ever transformed to upper case.
- Strong text is weight 600.

## Light and dark

- Each edition has its own palette of five colors, chosen at build time with
  `--input mode=light` or `--input mode=dark`:

  | Role | Light | Dark |
  | --- | --- | --- |
  | base (page) | `#f7f8f7` | `#1b1c1c` |
  | surface (code fill) | `#ebecea` | `#252626` |
  | accent | `#4a6a5c` | `#8fb4a1` |
  | text | `#1c1d1c` | `#dcdfdf` |
  | muted text | `#5a5b5a` | `#989a9a` |

  These are a starting point; a project picks its own accent and keeps the page and surface
  close to neutral.
- Every other shade is mixed from those five in oklab: faint (text 45% into base), rule
  (accent 22% into base) and the cover mark (accent 10% into base).
- Both editions are always built together.

## Body elements

- **Links:** the accent color, underlined with a thin line in the accent at 45% opacity. Links
  in the contents are plain.
- **Inline code:** the mono at 0.86em on a rounded highlight of the surface color.
- **Code blocks:** the surface color, 3pt radius, 11pt by 10pt inset, the mono at 7.7pt. No
  syntax colors.
- **Tables:** no vertical lines; a 0.8pt rule in the text color under the head row and 0.5pt
  rules in the rule color under every other row. Body text 8.2pt, the first column at weight
  500, the head row as small tracked labels (6.6pt, weight 600) in the faint color.
- **Lists:** bullets and numbers in the faint color, tight spacing.
- **Block quotes:** a 1.2pt accent rule on the left, muted text.

## Writing style

- Plain declarative sentences in the present tense, describing what is.
- Sentence case for every heading and label.
- One spelling convention throughout.
- Each rule is stated once, in the chapter that owns it, and linked from elsewhere.

## Building

```sh
typst compile --root . --font-path design/fonts --input mode=dark  design/index.typ design/<name>.pdf
typst compile --root . --font-path design/fonts --input mode=light design/index.typ design/<name>-light.pdf
```

Wrap both commands in one script. Markdown is rendered with the cmarker package
(`@preview/cmarker`), with `h1-level: 2` so a chapter's `#` becomes a level-2 heading, and
automatic heading labels turned off so the explicit labels above are the only ones.
