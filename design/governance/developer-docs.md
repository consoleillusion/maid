---
style: ears
summary: >
  How design/ is organised into parts and chapters, how chapters are written,
  and which writing standards maid validates. Defines the frontmatter, write
  rules and style registry that every chapter must follow.
links: [content-style]
---

# Developer documentation
<!--raw-typst #label("developer-docs") -->

This chapter defines the design book format and the writing styles that maid validates.

## Structure
<!--raw-typst #label("developer-docs:structure") -->

`design/` contains parts. A part is a folder. A part contains chapters. A chapter is one Markdown file. A chapter contains sections. A section is a level-2 or level-3 heading and its content.

```text
design/
  index.md                  design title and the files in reading order
  index.typ                 builds the light and dark PDFs from index.md
  cover_image.png           optional image on the title page
  part_image.png            optional image behind each part divider
  fonts/                    bundled display serif, grotesk and mono fonts, with licences
  vision/
    <chapter-name>.md
  requirements/
    <chapter-name>.md
  architecture/
    <chapter-name>.md
  security/
    <chapter-name>.md
  engineering/
    <chapter-name>.md
  delivery/
    <chapter-name>.md
  operations/
    <chapter-name>.md
  brand/
    <chapter-name>.md
  governance/
    <chapter-name>.md
```

Part and chapter names are lowercase words joined by hyphens. They do not contain position numbers. The order of the parts and chapters is the order in `index.md`.

`index.md` holds only information that no other file holds: the design title and the reading order. It has no frontmatter. Styles, summaries and links stay in the frontmatter of each chapter. Chapter names come from file names and titles from level-1 headings. The part comes from the folder name.

Each project chooses its own parts.

A chapter covers one area of the project. A chapter can be 1 to 20 pages. An agent normally reads sections, not whole chapters.

## Requirements
<!--raw-typst #label("developer-docs:requirements") -->

### Chapter location
<!--raw-typst #label("developer-docs:chapter-location") -->

The design store shall contain each chapter as exactly one Markdown file at `design/<part>/<chapter>.md`, where the part and chapter names are lowercase, hyphenated and do not start with a digit.

### Frontmatter
<!--raw-typst #label("developer-docs:frontmatter") -->

Each chapter shall start with YAML frontmatter that contains the fields `style`, `summary` and `links`.

### Chapter identity
<!--raw-typst #label("developer-docs:chapter-identity") -->

The name of a chapter shall come from its file name, and its title shall come from its level-1 heading.

### Part identity
<!--raw-typst #label("developer-docs:part-identity") -->

The part of a chapter shall come from the name of its folder.

### Summary length
<!--raw-typst #label("developer-docs:summary-length") -->

The `summary` field shall contain at most 60 words.

### Declared style
<!--raw-typst #label("developer-docs:declared-style") -->

Each chapter shall declare exactly one style in the `style` field, and the value shall match a style in the style registry.

### Embedded styles
<!--raw-typst #label("developer-docs:embedded-styles") -->

Where a chapter contains a fenced code block with a language tag that is a registered style, maid shall validate that block against that style instead of the chapter style.

### Addressable sections
<!--raw-typst #label("developer-docs:addressable-sections") -->

The design store shall make each level-2 and level-3 heading addressable as `<chapter>#<heading slug>`.

### Write rule
<!--raw-typst #label("developer-docs:write-rule") -->

maid shall accept a direct write to a chapter from any agent.

### Version check
<!--raw-typst #label("developer-docs:version-check") -->

When maid receives a write to a section, maid shall reject the write if the section changed after the version that the writer read.

### Unknown information
<!--raw-typst #label("developer-docs:unknown-information") -->

If a writer does not have the information for a required section, then the writer shall ask the user.

### Record the answer
<!--raw-typst #label("developer-docs:record-the-answer") -->

When the answer arrives, the writer shall record it in that section. maid shall not create a separate register of questions.

### Reading order
<!--raw-typst #label("developer-docs:reading-order") -->

The file `design/index.md` shall contain the design title as a level-1 heading and a bulleted list of file paths, relative to `design/`, in reading order.

### Links
<!--raw-typst #label("developer-docs:links") -->

Each entry in the `links` field shall resolve to an existing chapter or section.

### Complete index
<!--raw-typst #label("developer-docs:complete-index") -->

maid shall report an error for each chapter in a part folder that `design/index.md` does not list, and for each entry in `design/index.md` whose file does not exist.

### New chapters in the index
<!--raw-typst #label("developer-docs:new-chapters-in-the-index") -->

When an agent creates a chapter, maid shall add the path of the chapter to `design/index.md` after the last path in the same part folder, or at the end of the list when no path is in that folder.

### PDF build
<!--raw-typst #label("developer-docs:pdf-build") -->

The PDF build script shall create one light-mode PDF and one dark-mode PDF from the design with Typst.

### Single build script
<!--raw-typst #label("developer-docs:single-build-script") -->

The repository PDF build script shall run the PDF build script that maid installs.

### One copy of build logic
<!--raw-typst #label("developer-docs:one-copy-of-build-logic") -->

The PDF build logic shall exist in exactly one shell script.

### PDF contents
<!--raw-typst #label("developer-docs:pdf-contents") -->

The file `design/index.typ` shall read the title and the reading order from `design/index.md`, start a part at each new part folder, label each part `Part <roman> <name>`, include each chapter with the cmarker package, use Inter for body text, Source Serif 4 for headings and display text, and Schibsted Grotesk for part labels and part numbers, and start with a title page that shows the title at the bottom left.

### Part divider
<!--raw-typst #label("developer-docs:part-divider") -->

The part divider shall center `Part <roman>` in 9pt muted Schibsted Grotesk on the same line as the lowercase part name in 26pt Schibsted Grotesk, with no separator and no accent rule.

### Part contents links
<!--raw-typst #label("developer-docs:part-contents-links") -->

When a user selects a part entry in the contents, the PDF shall open that part divider page.

### Contents colours
<!--raw-typst #label("developer-docs:contents-colours") -->

When the contents shows a title, the PDF shall use the text colour and not a link colour.

### Part title transparency
<!--raw-typst #label("developer-docs:part-title-transparency") -->

When the PDF is in light mode, the part name shall use the text colour with no transparency. When the PDF is in dark mode, the part name shall also use the text colour.

### Part divider label
<!--raw-typst #label("developer-docs:part-divider-label") -->

The part divider shall show the part number only in its small label, and the contents shall still name the part with its roman numeral.

### Part background
<!--raw-typst #label("developer-docs:part-background") -->

When `design/part_image.png` exists, each part divider page shall use it as a full-page background at 5% opacity in dark mode and 10% opacity in light mode, and otherwise shall use the page colour alone.

### Branding
<!--raw-typst #label("developer-docs:branding") -->

The PDF shall use the palette in `brand/visual-identity.md`. The design title shall be lowercase.

### Syntax highlighting
<!--raw-typst #label("developer-docs:syntax-highlighting") -->

The PDF shall colour keywords, strings, numbers and comments in code blocks. The colours shall be readable on both the light page background and the dark page background.

### Cover image
<!--raw-typst #label("developer-docs:cover-image") -->

When `design/cover_image.png` exists, the title page shall show that image centred at full page width behind the title; otherwise the title page shall leave the cover area blank.

### Cover image overflow
<!--raw-typst #label("developer-docs:cover-image-overflow") -->

When the cover image is taller than the page, the title page shall clip the bottom of the image at the page edge.

### Release asset
<!--raw-typst #label("developer-docs:release-asset") -->

When a release is published with a tag of the form `v<major>.<minor>.0`, the release workflow shall attach the dark-mode PDF to that release.

### Patch releases
<!--raw-typst #label("developer-docs:patch-releases") -->

When a release tag has a patch number other than zero, the release workflow shall not attach a PDF.

### Installed PDF assets
<!--raw-typst #label("developer-docs:installed-pdf-assets") -->

maid shall install the PDF template, the PDF build script, the release workflow and the generated-artefact attributes in every project that it installs.

### Generated PDFs
<!--raw-typst #label("developer-docs:generated-pdfs") -->

The file `.gitattributes` shall mark `*.pdf` as a generated artefact.

### Page breadcrumb
<!--raw-typst #label("developer-docs:page-breadcrumb") -->

Each page of the PDF shall show a lowercase footer breadcrumb in the form `<design title> · <part name> · <chapter title>`. When the current chapter has no part, the breadcrumb shall omit the part name and its separator.

### Breadcrumb sources
<!--raw-typst #label("developer-docs:breadcrumb-sources") -->

The breadcrumb shall take the design title from `design/index.md`, the part name from the folder of the current chapter, and the chapter title from its level-1 heading.

### Contents breadcrumb
<!--raw-typst #label("developer-docs:contents-breadcrumb") -->

The contents page shall show a lowercase footer breadcrumb in the form `<design title> · contents`. The contents breadcrumb shall not include a part name.

### Chapter page breaks
<!--raw-typst #label("developer-docs:chapter-page-breaks") -->

The PDF shall start each chapter on a new page.

### Chapter title style
<!--raw-typst #label("developer-docs:chapter-title-style") -->

The PDF shall show the chapter style in brackets in small type at the end of each chapter title.

### Body text
<!--raw-typst #label("developer-docs:body-text") -->

The PDF shall set body text to 9.4pt with 0.78em leading, 1.05em paragraph spacing, ragged right and no hyphenation.

### List spacing
<!--raw-typst #label("developer-docs:list-spacing") -->

The PDF shall use paragraph leading as the spacing between items of a tight list.

### Chapter heading
<!--raw-typst #label("developer-docs:chapter-heading") -->

The PDF shall show each chapter title in a 23pt serif, with a full-width hairline rule 8mm below.

### Section heading
<!--raw-typst #label("developer-docs:section-heading") -->

The PDF shall show a section heading in a 14.5pt serif, with 9mm above and 4mm below, and keep it with the following text.

### Subsection heading
<!--raw-typst #label("developer-docs:subsection-heading") -->

The PDF shall show a subsection heading in an 11.5pt serif, with 7mm above and 3mm below, and keep it with the following text.

### Block spacing
<!--raw-typst #label("developer-docs:block-spacing") -->

The PDF shall separate code blocks and tables from surrounding text with at least 1em of space.

### Installed template
<!--raw-typst #label("developer-docs:installed-template") -->

maid shall create the same breadcrumb template in every project that it installs.

### Unnumbered headings
<!--raw-typst #label("developer-docs:unnumbered-headings") -->

The design store shall contain no chapter or section heading that starts with a position number; numbered lists are only for sequences such as steps, tasks and roadmap milestones.

### Index files
<!--raw-typst #label("developer-docs:index-files") -->

When maid creates a chapter, maid shall create `design/index.md` and `design/index.typ` if they do not exist, and shall commit them with the chapter.

### Index is not a chapter
<!--raw-typst #label("developer-docs:index-is-not-a-chapter") -->

The design store shall not load `design/index.md` as a chapter.

## Frontmatter reference
<!--raw-typst #label("developer-docs:frontmatter-reference") -->

| Field | Type | Meaning |
|---|---|---|
| `style` | string | A style from the style registry. |
| `summary` | string | At most 60 words. What the chapter covers and who needs it. |
| `links` | list | Names of related chapters and sections. |

## Registered styles
<!--raw-typst #label("developer-docs:registered-styles") -->

| Style | Standard | Use for | Card | Validator | v1 enforcement |
|---|---|---|---|---|---|
| `ste` | ASD-STE100 Simplified Technical English | descriptive prose, procedures | `brand/content-style.md#simplified-technical-english` | built-in: sentence length, voice, one instruction per sentence, glossary terms | error |
| `ears` | EARS (Easy Approach to Requirements Syntax) | requirements | `brand/content-style.md#ears-requirements` | built-in: pattern match on each requirement | error |
| `sbvr-se` | SBVR Structured English | vocabulary, business rules | `brand/content-style.md#sbvr-structured-english` | built-in: keyword and term check | error |
| `gherkin` | Gherkin | acceptance criteria, examples | `brand/content-style.md#gherkin` | Gherkin parser | error |
| `ace` | Attempto Controlled English | statements that need logical precision | `brand/content-style.md#attempto-controlled-english` | external: APE parser | advice until the adapter exists |

Formalized English is not registered. maid has no validator that it can run for it. ACE stays registered with advice-only enforcement. The APE adapter is planned after v1.

## Requirements: styles
<!--raw-typst #label("developer-docs:requirements-styles") -->

### Registered styles only
<!--raw-typst #label("developer-docs:registered-styles-only") -->

maid shall reject a chapter whose `style` value is not a registered style.

### Style card
<!--raw-typst #label("developer-docs:style-card") -->

Each registered style shall have a style card that states the rules, gives correct and incorrect examples, and fits in 1500 tokens.

### Validator contract
<!--raw-typst #label("developer-docs:validator-contract") -->

Each validator shall take a Markdown file or a code block as input and shall return a list of findings, where each finding has a location, a rule, a severity and a message.

### Enforcement levels
<!--raw-typst #label("developer-docs:enforcement-levels") -->

Each registered style shall have an enforcement level of `error` or `advice`, and only findings from styles at level `error` shall fail a gate or a docs work item.

### Card in context packet
<!--raw-typst #label("developer-docs:card-in-context-packet") -->

When a context packet includes a section, maid shall include the style card of the chapter style and of each embedded style in that section.

### Scope of a validator
<!--raw-typst #label("developer-docs:scope-of-a-validator") -->

A validator shall check only the content that its style governs: the chapter body for the chapter style, and fenced blocks for embedded styles. Frontmatter, tables and code blocks of other languages are excluded.

### New styles
<!--raw-typst #label("developer-docs:new-styles") -->

When a user adds a style, maid shall require a style card and an enforcement level, and shall set the enforcement level to `advice` until a validator is configured.

## Validator rules for EARS requirements
<!--raw-typst #label("developer-docs:validator-rules-for-ears-requirements") -->

An EARS requirement is the first paragraph after a requirement heading. The `<system>` is a named component or `maid`.

| Pattern | Template |
|---|---|
| Ubiquitous | The `<system>` shall `<response>`. |
| Event-driven | When `<trigger>`, the `<system>` shall `<response>`. |
| State-driven | While `<state>`, the `<system>` shall `<response>`. |
| Unwanted behaviour | If `<condition>`, then the `<system>` shall `<response>`. |
| Optional feature | Where `<feature>`, the `<system>` shall `<response>`. |
| Complex | A combination of the keywords above, in the order Where, While, When or If. |

## Requirements: design book rendering
<!--raw-typst #label("developer-docs:requirements-design-book-rendering") -->

### Minor heading
<!--raw-typst #label("developer-docs:minor-heading") -->

The PDF shall show a minor heading in a 10pt serif, with 6mm above and 2.5mm below, and keep it with the following text.

### Heading weight
<!--raw-typst #label("developer-docs:heading-weight") -->

The PDF shall set every heading in regular weight and shall not transform headings to upper case.

### Inside cover
<!--raw-typst #label("developer-docs:inside-cover") -->

The PDF shall place an inside cover after the title page and before the contents. The inside cover shall show `Design` as the eyebrow, the design title as the subtitle, the first paragraph of `design/vision/vision.md` as the two-line summary, and `status · version · DD/MM/YYYY` where version comes from `git describe --tags --always`, date comes from the source commit date, and status is `release` when the version is an exact tag and `draft` otherwise.

### Bundled fonts
<!--raw-typst #label("developer-docs:bundled-fonts") -->

The design store shall contain the fonts Inter, Schibsted Grotesk, JetBrains Mono and Source Serif 4 under `design/fonts/`, with a licence file for each, and the PDF build shall load them from there.

### Chapter and section labels
<!--raw-typst #label("developer-docs:chapter-and-section-labels") -->

The design store shall place an explicit raw-Typst label on the line after each chapter and section heading, in the form `<!--raw-typst <chapter> -->` or `<!--raw-typst <chapter>:<section> -->`.

### Internal link syntax
<!--raw-typst #label("developer-docs:internal-link-syntax") -->

A link to another chapter or section shall use `#<chapter>` or `#<chapter>:<section>`.

### Broken label
<!--raw-typst #label("developer-docs:broken-label") -->

If a link names a label that does not exist, then the PDF build shall fail.

### Contents title
<!--raw-typst #label("developer-docs:contents-title") -->

The PDF shall title the contents `Contents` in a 23pt serif with a hairline rule beneath, and the first contents entry shall start on the same page as the title.

### Contents part numeral
<!--raw-typst #label("developer-docs:contents-part-numeral") -->

The contents shall show each part numeral in a 26pt Schibsted Grotesk in the accent colour at 40% opacity, in an 18mm column.

### Contents part title
<!--raw-typst #label("developer-docs:contents-part-title") -->

The contents shall show each part title in a 14pt Schibsted Grotesk in the text colour, with its page number on the title's baseline.

### Contents chapter line
<!--raw-typst #label("developer-docs:contents-chapter-line") -->

The contents shall show each chapter title at 9.6pt in the text colour, indented to the title column, with its page number on the right in the faint colour.

### Contents section line
<!--raw-typst #label("developer-docs:contents-section-line") -->

The contents shall show each chapter's sections as one run-on line 1.6mm below the chapter title, at 7.6pt in the muted colour, separated by small dots.

### No dot leaders
<!--raw-typst #label("developer-docs:no-dot-leaders") -->

The contents shall not use dot leaders.

### Contents pagination
<!--raw-typst #label("developer-docs:contents-pagination") -->

The contents shall keep a part line on the same page as its first chapter, keep a chapter line with its section line, and leave 5mm before the next chapter.

### Contents link targets
<!--raw-typst #label("developer-docs:contents-link-targets") -->

Each contents entry shall link to an explicit `(page, x, y)` position and shall not link to a named destination.

### Part numeral I
<!--raw-typst #label("developer-docs:part-numeral-i") -->

The part numeral's capital I shall have a horizontal head and foot, and its top shall be level with the top of the part title.

### Small labels
<!--raw-typst #label("developer-docs:small-labels") -->

The PDF shall set labels at 6.8pt, weight 500 and 0.14em tracking, except table head rows.

### Strong text
<!--raw-typst #label("developer-docs:strong-text") -->

The PDF shall set strong text at weight 600.

### Palette derivation
<!--raw-typst #label("developer-docs:palette-derivation") -->

The PDF shall mix the faint, rule and cover-mark shades from the five palette colours in oklab, as `brand/visual-identity.md` specifies.

### Link style
<!--raw-typst #label("developer-docs:link-style") -->

The PDF shall show links in the accent colour with a thin underline in the accent at 45% opacity, and contents links plain.

### Inline code
<!--raw-typst #label("developer-docs:inline-code") -->

The PDF shall show inline code in the mono font at 0.86em on a rounded highlight of the surface colour.

### Code blocks
<!--raw-typst #label("developer-docs:code-blocks") -->

The PDF shall show code blocks on the surface colour with a 3pt radius, 11pt by 10pt inset and the mono at 7.7pt.

### Table rules
<!--raw-typst #label("developer-docs:table-rules") -->

The PDF shall draw tables without vertical lines, with a 0.8pt rule in the text colour under the head row and 0.5pt rules in the rule colour under every other row.

### Table type
<!--raw-typst #label("developer-docs:table-type") -->

The PDF shall set table body text at 8.2pt, the first column at weight 500 and the head row at 6.6pt weight 600 in the faint colour.

### List markers
<!--raw-typst #label("developer-docs:list-markers") -->

The PDF shall show list markers in the faint colour with tight spacing.

### Block quotes
<!--raw-typst #label("developer-docs:block-quotes") -->

The PDF shall show a block quote with a 1.2pt accent rule on the left and muted text.

### Current state
<!--raw-typst #label("developer-docs:current-state") -->

The design book shall describe the current state of the project and shall not describe history, removed behaviour or past implementations.

## Requirements: book metadata
<!--raw-typst #label("developer-docs:requirements-book-metadata") -->

### Book metadata source
<!--raw-typst #label("developer-docs:book-metadata-source") -->

The PDF build shall derive book metadata from the design store and git state. The PDF build shall not require user-defined book metadata fields.

### Cover mark
<!--raw-typst #label("developer-docs:cover-mark") -->

The PDF shall show the first letter of the design title, in upper case, in the top right of the title page in the cover-mark shade.
