---
style: ste
summary: >
  The name, palette, typefaces and page layout that identify maid. These rules
  apply to the design PDF and to output that maid produces.
links: [developer-docs, coding-style]
---

# Visual identity

## Name

The name of the tool is `maid`. Write it in lowercase in text, file names and commands. Do not use `Maid` or `MAID` except when a quoted external system requires that spelling.

## Palette

| Role | Light | Dark |
|---|---|---|
| Base (page) | `#f7f8f7` | `#1b1c1c` |
| Surface (code fill) | `#ebecea` | `#252626` |
| Accent | `#4a6a5c` | `#8fb4a1` |
| Text | `#1c1d1c` | `#dcdfdf` |
| Muted text | `#5a5b5a` | `#989a9a` |

The palette has five colours. A project may choose its own accent and keep the page and surface close to neutral. Every other shade is mixed from these five in oklab. Faint is text mixed 45% into base. Rule is accent mixed 22% into base. Cover mark is accent mixed 10% into base.

## Type

Body text uses a sans-serif font. Headings and display text use a serif font. The design store bundles the display serif and the mono font under `design/fonts/`, with their licences. The sans font list starts with Inter. The mono font list starts with JetBrains Mono. Fallbacks cover Linux, macOS and Windows.

## Syntax highlighting

Code blocks use theme colours that are readable on both page backgrounds. The light theme uses dark keywords, strings and numbers. The dark theme uses light keywords, strings and numbers. Comments stay muted in both themes.

## Page layout

The PDF title page places the title at the bottom-left margin. The inside cover follows the title page. When `design/cover_image.png` exists, the image fills the page width behind the title. The developer documentation chapter specifies the layout.
