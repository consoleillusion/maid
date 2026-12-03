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
  index.md               the design title and the chapters in reading order
  index.typ              the only entrypoint and the only place with styling
  fonts/                 bundled fonts, with their licences
  <part>/<chapter>.md    one chapter per file, content only
scripts/
  compile-pdf.sh         builds the light and dark PDFs
<slug>-light.pdf         the light edition, in the project root
<slug>-dark.pdf          the dark edition, in the project root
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

1. **Cover.** No footer. A large mark (the first letter of the title, in upper case) in the top
   right, set very light (the accent mixed 10% into the page color), the title at the foot,
   large, in the serif, and a small label at the foot right: status · version · date.
2. **Contents.**
3. **The parts.** Each part opens on its own divider page, followed by its chapters, each
   starting on a new page.

## Contents

- Titled "Contents" in Schibsted Grotesk at 23pt, with a hairline rule in the text color
  beneath.
- Lists the parts, chapters and sections as an indented tree. Every entry uses Schibsted
  Grotesk at 9.6pt in the text color; nothing on the contents list uses an accent, muted or
  faint color.
- **Part line:** `Part <roman> · <part name>` at weight 700, at the left margin, with its page
  number on the right. A part line always stays on the same page as its first chapter.
- **Chapter line:** indented one step below the part line, with its page number on the right.
- **Section line:** one line per section, indented one step below its chapter, with no page
  number. A chapter never splits from its sections across pages, and there is 2.5mm before
  the next chapter, so each chapter reads as one group.
- Every entry links to its page. Link to an explicit page position (page, x, y), not a named
  destination, so every PDF viewer follows the link.

## Headings in the body

| Level | What | Style |
| --- | --- | --- |
| 1 | Part | Its own page, with no footer. The part number (`Part I`) in 9pt muted Schibsted Grotesk on the same line as the lowercase part name in 26pt Schibsted Grotesk, centered vertically. A page break before and after. |
| 2 | Chapter | Starts a new page. Schibsted Grotesk at 23pt, a full-width hairline rule in the rule color 8mm below, and 4mm of space below the rule. |
| 3 | Section | Schibsted Grotesk at 14.5pt, 9mm above and 4mm below, kept with what follows. |
| 4 | Subsection | Schibsted Grotesk at 11.5pt, 7mm above and 3mm below, kept with what follows. |
| 5 | Minor | Schibsted Grotesk at 10pt, 6mm above and 2.5mm below, kept with what follows. |

Headings are regular weight, never bold, and never in block capitals.

## Footer: the breadcrumbs

Every contents and chapter page has a footer. A part divider has no footer. On the left: the
running title, the current part and the current chapter, lowercase, joined by " · " (for
example `<book title> · <part> · <chapter>`), as a small tracked label in Schibsted Grotesk in
the text color. On the right: the page number in the muted color. The part and chapter are the
ones in effect on that page, found from the last headings before it.

## Page and type

- A4, margins 2.3cm left and right, 2.5cm top and bottom.
- Body text: Inter at 9.4pt, leading 0.78em, paragraph spacing 1.05em, ragged right, no
  hyphenation.
- Headings, the contents and the breadcrumbs: Schibsted Grotesk, bundled in `design/fonts`.
- Part labels and part numbers: Schibsted Grotesk, bundled in `design/fonts`.
- Cover title and cover mark: Source Serif 4, bundled in `design/fonts`.
- Code: JetBrains Mono, bundled in `design/fonts`.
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
- **Code blocks:** the surface color, 3pt radius, 11pt by 10pt inset, the mono at 7.7pt.
  Keywords, strings, numbers and comments use readable theme colors for the edition.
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

Run `scripts/compile-pdf.sh`. It builds both editions with `--root . --font-path design/fonts`,
derives `version`, `date` and `status` from git, and writes `<slug>-light.pdf` and
`<slug>-dark.pdf` in the project root. `--dark-only` builds only the dark edition.

The two commands it runs are:

```sh
typst compile --root . --font-path design/fonts \
  --input version="$(git describe --tags --always)" --input date="<DD/MM/YYYY>" \
  --input status="<release|draft>" design/index.typ "<slug>-light.pdf"
typst compile --root . --font-path design/fonts --input mode=dark \
  --input version="$(git describe --tags --always)" --input date="<DD/MM/YYYY>" \
  --input status="<release|draft>" design/index.typ "<slug>-dark.pdf"
```

Markdown is rendered with the cmarker package
(`@preview/cmarker`), with `h1-level: 2` so a chapter's `#` becomes a level-2 heading, and
automatic heading labels turned off so the explicit labels above are the only ones.
