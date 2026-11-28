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

| Item | Light mode | Dark mode |
|---|---|---|
| Page background | `#fafafa` | `#222222` |
| Text | `#000000` | `#eeeeee` |
| Code background | `#f5f5f5` | `#292929` |
| Link | `#1f4e8c` | `#8ab4f8` |
| Border | `luma(180)` | `#555555` |
| Muted text | `luma(90)` | `#aaaaaa` |

## Type

The sans font list starts with Inter. The mono font list starts with JetBrains Mono. Fallbacks cover Linux, macOS and Windows.

## Syntax highlighting

Code blocks use theme colours that are readable on both page backgrounds. The light theme uses dark keywords, strings and numbers. The dark theme uses light keywords, strings and numbers. Comments stay muted in both themes.

## Page layout

The PDF title page places the title at the bottom-left margin. When `design/cover_image.png` exists, the image fills the page width behind the title. The developer documentation chapter specifies the layout.
