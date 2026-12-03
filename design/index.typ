// Builds the design as one PDF: scripts/compile-pdf.sh
// The chapter order comes from index.md, so this file does not change when
// chapters are added. The script passes mode=dark for the dark build,
// cover=yes when design/cover_image.png exists and the book metadata from git.
#import "@preview/cmarker:0.1.10"
#import "@preview/mmdr:0.2.2": mermaid-svg

#let serif = ("Source Serif 4", "Source Serif Pro", "Liberation Serif", "DejaVu Serif", "Georgia", "Times New Roman")
#let sans = ("Inter", "Noto Sans", "Source Sans 3", "IBM Plex Sans", "Helvetica Neue", "Arial", "Liberation Sans", "DejaVu Sans")
#let mono = ("JetBrains Mono", "DejaVu Sans Mono", "Liberation Mono", "Courier New")
#let grotesk = ("Schibsted Grotesk", "Inter", "Noto Sans", "Liberation Sans", "DejaVu Sans")

// The build script chooses the mode. Direct compilation stays light.
#let dark = sys.inputs.at("mode", default: "light") == "dark"
#let cover = sys.inputs.at("cover", default: "") == "yes"
#let part-image = sys.inputs.at("part-image", default: "") == "yes"
#let version = sys.inputs.at("version", default: "unknown")
#let date = sys.inputs.at("date", default: "")
#let status = sys.inputs.at("status", default: "draft")

// Five palette colours per edition. Every other shade is mixed in oklab.
#let base = if dark { rgb("#1b1c1c") } else { rgb("#f7f8f7") }
#let surface = if dark { rgb("#252626") } else { rgb("#ebecea") }
#let accent = if dark { rgb("#8fb4a1") } else { rgb("#4a6a5c") }
#let ink = if dark { rgb("#dcdfdf") } else { rgb("#1c1d1c") }
#let muted = if dark { rgb("#989a9a") } else { rgb("#5a5b5a") }
#let faint = color.mix((ink, 45%), (base, 55%), space: oklab)
#let rule-colour = color.mix((accent, 22%), (base, 78%), space: oklab)
#let cover-mark = color.mix((accent, 10%), (base, 90%), space: oklab)
#let page-fill = base
#let part-title-ink = if dark { ink } else { ink.transparentize(25%) }
#let link-colour = accent
#let part-fade = if dark { 5% } else { 10% }

// Syntax colours stay readable on both page backgrounds.
#let keyword-colour = if dark { rgb("#c792ea") } else { rgb("#7b3f98") }
#let string-colour = if dark { rgb("#a5d6a7") } else { rgb("#2e7d32") }
#let number-colour = if dark { rgb("#ffcc80") } else { rgb("#b26a00") }
#let comment-colour = if dark { rgb("#9aa0a6") } else { rgb("#6b7280") }

// A theme in tmTheme form gives raw blocks readable colours in both modes.
#let code-theme = bytes(
  "<?xml version='1.0' encoding='UTF-8'?>" +
  "<plist version='1.0'><dict><key>settings</key><array>" +
  "<dict><key>settings</key><dict><key>foreground</key><string>" + ink.to-hex() + "</string></dict></dict>" +
  "<dict><key>scope</key><string>comment</string><key>settings</key><dict><key>foreground</key><string>" + comment-colour.to-hex() + "</string></dict></dict>" +
  "<dict><key>scope</key><string>string,quoted</string><key>settings</key><dict><key>foreground</key><string>" + string-colour.to-hex() + "</string></dict></dict>" +
  "<dict><key>scope</key><string>constant.numeric</string><key>settings</key><dict><key>foreground</key><string>" + number-colour.to-hex() + "</string></dict></dict>" +
  "<dict><key>scope</key><string>keyword,storage.type,storage.modifier</string><key>settings</key><dict><key>foreground</key><string>" + keyword-colour.to-hex() + "</string></dict></dict>" +
  "</array></dict></plist>"
)

// Remove a leading YAML frontmatter block.
#let strip-frontmatter(s) = {
  if s.starts-with("---\n") or s.starts-with("---\r\n") {
    let parts = s.split(regex("\r?\n---\r?\n"))
    parts.slice(1).join("\n---\n")
  } else { s }
}

// Normalise a relative path such as vision/../delivery/phases.md.
#let normalise(p) = {
  let out = ()
  for s in p.split("/") {
    if s == "" or s == "." { continue }
    if s == ".." { if out.len() > 0 { let _ = out.pop() } } else { out.push(s) }
  }
  out.join("/")
}

#let dir-of(p) = {
  let i = p.split("/")
  if i.len() < 2 { "" } else { i.slice(0, i.len() - 1).join("/") }
}

#let stem-of(p) = {
  let name = p.split("/").last()
  if name.ends-with(".md") { name.slice(0, name.len() - 3) } else { name }
}

// Read index.md: the title, then the files in reading order. A part starts
// at each new part folder; its name is the folder name.
#let index-src = strip-frontmatter(read("index.md"))
#let title = {
  let m = index-src.match(regex("(?m)^# +(.+?)\\s*$"))
  if m == none { "Design" } else { m.captures.at(0) }
}
#let part-name(dir) = {
  let w = dir.replace("-", " ")
  upper(w.first()) + w.slice(1)
}
#let book-parts = {
  let out = ()
  for line in index-src.split("\n") {
    let c = line.match(regex("^\\s*(?:[-*+]|\\d+[.)])\\s+(?:\\[.+?\\]\\((.+?\\.md)\\)|(\\S+\\.md))\\s*$"))
    if c == none { continue }
    let p = normalise(if c.captures.at(0) != none { c.captures.at(0) } else { c.captures.at(1) })
    let dir = dir-of(p)
    if out.len() == 0 or out.last().dir != dir {
      out.push((dir: dir, name: if dir == "" { none } else { part-name(dir) }, chapters: ()))
    }
    let last = out.pop()
    last.chapters.push(p)
    out.push(last)
  }
  out
}

#let chapter-title(path) = {
  let m = read(path).match(regex("(?m)^# +(.+?)\\s*$"))
  if m == none { path } else { m.captures.at(0) }
}

// The first paragraph of the vision chapter is the inside-cover summary.
#let vision-summary = {
  let has-vision = book-parts.any(part => part.chapters.any(path => path == "vision/vision.md"))
  if not has-vision { "" } else {
    let lines = strip-frontmatter(read("vision/vision.md")).split("\n")
    let out = ()
    let started = false
    for line in lines {
      let t = line.trim()
      if not started {
        if t == "" or t.starts-with("#") or t.starts-with("<!--") { continue }
        started = true
      }
      if started and (t == "" or t.starts-with("#") or t.starts-with("<!--")) { break }
      out.push(t)
    }
    out.join(" ")
  }
}

// Section titles and their explicit labels, for the contents.
#let chapter-sections(path) = {
  let lines = strip-frontmatter(read(path)).split("\n")
  let out = ()
  let fence = false
  let i = 0
  while i < lines.len() {
    let line = lines.at(i)
    if line.starts-with("```") { fence = not fence }
    if not fence and line.starts-with("## ") and not line.starts-with("### ") {
      let heading = line.slice(3).trim()
      let label-name = none
      let j = i + 1
      while j < lines.len() {
        let next = lines.at(j).trim()
        if next == "" { j += 1; continue }
        let m = next.match(regex("raw-typst #label\\(\"([^\"]+)\"\\)"))
        if m != none { label-name = m.captures.at(0) }
        break
      }
      out.push((title: heading, label: label-name))
    }
    i += 1
  }
  out
}

// Links to images next to the chapter keep working from any part folder.
#let chapter-image(dir) = (src, ..args) => {
  let p = if src.starts-with("/") { src } else { normalise(if dir == "" { src } else { dir + "/" + src }) }
  image(p, ..args)
}

// A small tracked label, used for eyebrows, breadcrumbs and table heads.
#let small-label(fill: muted, body) = text(size: 6.8pt, weight: 500, tracking: 0.14em, fill: fill, body)

#let source-date = if date == "" { "" } else { date }
#let book-meta = (status, version, source-date).filter(s => s != "").join(" · ")

#set document(title: title)
#set text(font: sans, size: 9.4pt, lang: "en", fill: ink, hyphenate: false)
#set par(justify: false, leading: 0.78em, spacing: 1.05em)
#set heading(numbering: none)
#show heading: set text(font: serif, weight: 400)
#let chapter-style = state("chapter-style", "")
#show heading.where(level: 1): it => text(36pt, fill: part-title-ink, it.body)
#show heading.where(level: 2): it => context {
  let style = chapter-style.get()
  block(width: 100%)[
    #text(23pt, it.body)
    #if style != "" {
      h(0.6em)
      small-label(fill: muted)[(#style)]
    }
  ]
  v(8mm)
  line(length: 100%, stroke: 0.5pt + rule-colour)
  v(4mm)
}
#show heading.where(level: 3): it => block(
  breakable: false,
  sticky: true,
  above: 9mm,
  below: 4mm,
  text(14.5pt, it.body),
)
#show heading.where(level: 4): it => block(
  breakable: false,
  sticky: true,
  above: 7mm,
  below: 3mm,
  text(11.5pt, it.body),
)
#show heading.where(level: 5): it => block(
  breakable: false,
  sticky: true,
  above: 6mm,
  below: 2.5mm,
  text(10pt, it.body),
)
#show strong: set text(weight: 600)
#show raw: set text(font: mono)
#set raw(theme: code-theme)

// Links use the accent colour and a thin underline; contents links stay plain.
#let book-link(dest, body) = link(dest, text(fill: link-colour, underline(stroke: link-colour.transparentize(55%), offset: 0.1em, body)))

// A tight list uses paragraph leading between items.
#set list(indent: 1.2em, body-indent: 0.6em, spacing: 0.78em, marker: text(fill: faint)[•])
#set enum(indent: 1.2em, body-indent: 0.6em, spacing: 0.78em, numbering: n => text(fill: faint, numbering("1.", n)))
#show quote.where(block: true): it => block(
  border: (left: 1.2pt + accent),
  inset: (left: 0.9em, y: 0.2em),
  above: 1em,
  below: 1em,
  text(fill: muted, it),
)

// Inline code sits on a rounded highlight of the surface colour.
#show raw.where(block: false): it => box(
  fill: surface,
  inset: (x: 0.28em, y: 0.08em),
  radius: 2pt,
  baseline: 0.15em,
  text(size: 0.86em, it),
)

// Tables have no vertical lines: a heavy rule under the head row and light
// rules under the other rows.
#set table(
  inset: (x: 8pt, y: 6pt),
  stroke: (x, y) => {
    if y == 0 { none }
    else if y == 1 { 0.8pt + ink }
    else if x == none { 0.5pt + rule-colour }
    else { none }
  },
)
#show table: set text(size: 8.2pt)
#show table.cell.where(x: 0): set text(weight: 500)
#show table.cell.where(y: 0): set text(size: 6.6pt, weight: 600, fill: faint)
#show table: it => block(above: 1em, below: 1em, it)

// Mermaid fences become diagrams; other code keeps the surface block.
#let diagram-fill(c) = if dark { c.darken(70%) } else { c.lighten(85%) }
#let diagram-theme = (
  background: page-fill.to-hex(),
  primary_color: diagram-fill(string-colour).to-hex(),
  primary_text_color: ink.to-hex(),
  primary_border_color: string-colour.to-hex(),
  line_color: link-colour.to-hex(),
  secondary_color: diagram-fill(number-colour).to-hex(),
  tertiary_color: diagram-fill(link-colour).to-hex(),
  edge_label_background: page-fill.to-hex(),
  cluster_background: diagram-fill(link-colour).to-hex(),
  cluster_border: link-colour.to-hex(),
  sequence_actor_fill: diagram-fill(link-colour).to-hex(),
  sequence_actor_border: link-colour.to-hex(),
  sequence_actor_line: link-colour.to-hex(),
  sequence_note_fill: diagram-fill(string-colour).to-hex(),
  sequence_note_border: string-colour.to-hex(),
  sequence_activation_fill: diagram-fill(number-colour).to-hex(),
  sequence_activation_border: number-colour.to-hex(),
  text_color: ink.to-hex(),
)
#let diagram(code) = image(bytes(mermaid-svg(code, theme: diagram-theme)), format: "svg", width: 100%)
#show raw.where(block: true): it => {
  if it.lang == "mermaid" {
    diagram(it.text)
  } else {
    block(
      above: 1em,
      below: 1em,
      fill: surface,
      inset: (x: 11pt, y: 10pt),
      radius: 3pt,
      width: 100%,
      text(size: 7.7pt, it),
    )
  }
}

// The footer names the design, the current part (when there is one) and the
// current chapter, in lowercase.
#let breadcrumb(part, chapter) = context [
  #small-label[
    #lower(title)
    #if part != "" [#h(0.4em) · #h(0.4em) #lower(part)]
    #h(0.4em) · #h(0.4em) #lower(chapter)
    #h(1fr) #counter(page).display()
  ]
]
// Contents helpers link to an explicit page position, never a named destination.
#let toc-find(name) = query(label(name))
#let toc-link(name, body, fill: ink) = context {
  let found = toc-find(name)
  if found.len() == 0 { body } else {
    let pos = found.first().location().position()
    link((page: pos.page, x: pos.x, y: pos.y), body)
  }
}
#let toc-page(name) = context {
  let found = toc-find(name)
  if found.len() == 0 { "" } else { str(found.first().location().position().page) }
}
#let toc-part-row(part-index, part) = {
  let name = "toc-part-" + str(part-index)
  grid(
    columns: (18mm, 1fr),
    align: (left + top, left + top),
    text(font: grotesk, size: 26pt, fill: accent.transparentize(60%), numbering("I", part-index + 1)),
    grid(
      columns: (1fr, auto),
      align: (left + bottom, right + bottom),
      toc-link(name, text(font: grotesk, size: 14pt, fill: ink, part.name), fill: ink),
      toc-link(name, text(size: 9.6pt, fill: faint, toc-page(name)), fill: faint),
    ),
  )
}
#let toc-chapter-row(path) = {
  let name = "toc-chapter-" + path
  grid(
    columns: (18mm, 1fr, auto),
    align: (left + top, left + top, right + top),
    [],
    toc-link(name, text(size: 9.6pt, fill: ink, chapter-title(path)), fill: ink),
    toc-link(name, text(size: 9.6pt, fill: faint, toc-page(name)), fill: faint),
  )
}
#let toc-section-row(path) = {
  let sections = chapter-sections(path)
  if sections.len() > 0 {
    let fallback = "toc-chapter-" + path
    let run = sections.map(s => {
      let name = if s.label != none { s.label } else { fallback }
      toc-link(name, text(size: 7.6pt, fill: muted, s.title), fill: muted)
    })
    block(inset: (left: 18mm), above: 1.6mm, text(size: 7.6pt, fill: muted, run.join([ · ])))
  } else { [] }
}
#let toc-chapter-entry(path) = block(
  breakable: false,
  sticky: true,
  below: 5mm,
  toc-chapter-row(path) + toc-section-row(path),
)
#let toc-part-entry(part-index, part) = block(
  breakable: false,
  sticky: true,
  below: 3mm,
  toc-part-row(part-index, part) + v(2mm) + toc-chapter-entry(part.chapters.first()),
)

// Title page: the cover image fills the page width behind the title.
#page(margin: 0cm, fill: page-fill, numbering: none, footer: none)[
  #if cover [
    #place(top + center, image("./cover_image.png", width: 100%, height: auto))
  ]
  #place(top + right, dx: -2.3cm, dy: 2.5cm)[
    #text(font: serif, size: 54pt, fill: cover-mark, title.first())
  ]
  #place(bottom + left, dx: 2.3cm, dy: -2.5cm)[
    #v(0.6em)
    #text(36pt, font: serif, fill: ink, title)
  ]
]

// Inside cover: eyebrow, subtitle, summary and the version line.
#page(margin: (x: 2.3cm, y: 2.5cm), fill: page-fill, numbering: none, footer: none)[
  #small-label(fill: muted)[Design]
  #v(5mm)
  #text(font: serif, size: 34pt, fill: ink, title)
  #v(12mm)
  #block(width: 78%)[
    #text(size: 13pt, fill: muted, vision-summary)
  ]
  #v(1fr)
  #small-label(fill: muted)[#book-meta]
]

#set page(
  paper: "a4",
  margin: (x: 2.3cm, y: 2.5cm),
  fill: page-fill,
  numbering: "1",
  footer: context [
    #set align(left)
    #small-label[
      #lower(title) #h(0.4em) · #h(0.4em) #lower("Contents")
      #h(1fr) #counter(page).display()
    ]
  ],
)

// Contents: parts, chapters and each chapter's sections.
#text(23pt, font: serif, fill: ink)[Contents]
#v(2mm)
#line(length: 100%, stroke: 0.5pt + rule-colour)
#v(7mm)
#for (part-index, part) in book-parts.enumerate() {
  toc-part-entry(part-index, part)
  for path in part.chapters.slice(1) {
    toc-chapter-entry(path)
  }
}

#for (part-index, part) in book-parts.enumerate() {
  if part.name != none {
    page(
      numbering: none,
      footer: none,
      background: if part-image [
        #box(width: 100%, height: 100%)[
          #image("./part_image.png", width: 100%, height: 100%, fit: "cover")
          #place(top + left)[#rect(width: 100%, height: 100%, fill: page-fill.transparentize(part-fade))]
        ]
      ],
    )[
      #v(7cm)
      #metadata(part.name)#label("toc-part-" + str(part-index))
      #text(font: grotesk, size: 26pt, fill: accent.transparentize(60%))[
        Part #numbering("I", part-index + 1) · #lower(part.name)
      ]
      #v(5mm)
      #rect(width: 26pt, height: 1.2pt, fill: accent)
    ]
  }
  for (chapter-index, path) in part.chapters.enumerate() {
    if chapter-index > 0 { pagebreak() }
    let dir = dir-of(path)
    let part-label = if part.name != none { part.name } else { "" }
    set page(footer: breadcrumb(part-label, chapter-title(path)))
    let (meta, body) = cmarker.render-with-metadata(
      read(path),
      metadata-block: "frontmatter-yaml",
      h1-level: 2,
      raw-typst: true,
      prefix-label-uses: false,
      heading-labels: none,
      set-document-title: false,
      scope: (image: chapter-image(dir), link: book-link),
    )
    chapter-style.update(if "style" in meta { str(meta.style) } else { "" })
    [#metadata(path)#label("toc-chapter-" + path)]
    body
  }
}
