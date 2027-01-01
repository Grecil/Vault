---
name: Vault
colors:
  page: "#FFF0DC"
  grain: "#ECD3B3"
  line: "#8A7A64"
  ink: "#07080F"
  muted: "#5F5445"
  danger: "#B01F15"
  blue: "#1F4BFF"
typography:
  display:
    fontFamily: Departure Mono
    fontSize: clamp(66px, 12vw, 132px)
    lineHeight: 0.9
  logo:
    fontFamily: Departure Mono
    fontSize: 22px
  title:
    fontFamily: Commit Mono Variable
    fontSize: 16px
    fontWeight: 600
    lineHeight: 1.4
  body:
    fontFamily: Commit Mono Variable
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
  meta:
    fontFamily: Commit Mono Variable
    fontSize: 13px
    fontWeight: 400
    lineHeight: 1.5
rounded:
  none: 0px
spacing:
  sm: 8px
  md: 16px
  lg: 32px
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.page}"
    rounded: "{rounded.none}"
    padding: 16px
---

## Overview

File storage and sharing, made by a developer for developers. Minimal, exact, geometric. The memorable element is a set of flat pixel textures in one blue. The start page shows them as a 3 × 3 grid that fills in steps of 25%.

## Colors

Blue is stored data and nothing else: textures only, never text, buttons or links. Everything else is ink on page. Danger is for error text and permanent deletion only.

Dark theme: page #07080F, grain #30333F, line #756E66, ink #FFF0DC, muted #B5A999, danger #FF6F63, blue #3D63FF.

## Logo

A pixel V on a 16 × 16 grid: the left arm solid, the right arm a checker, as if lit from the left. Shown at multiples of 16px, 32px in the header.

## Textures

The page has a grain: one 2px pixel in every 16px square. Fields and outline buttons are only a line, so the grain runs through them. What covers the page keeps the page color and swaps the grain for a zigzag: one line of 2px pixels in the grain color, 16px wide, repeated every 8px, close enough to read as a richer shade. Nothing crosses. There is no separate surface color. Fields and outline buttons on the zigzag are filled with the page and its grain, the rows of dots centered so they clear the text. A row under the pointer, with its menu open or selected is a plain tint across its full width, the grain color at 50%. Every menu, folder suggestions included, uses the same items: the highlighted one is ink with page-colored text, the current one semibold. The calendar follows the same rule and outlines the chosen day. No native dropdowns or date pickers. The storage band is plain page color, without the grain. Its free space is cut out up to the border, so the page shows through and no dots go missing. Never lay one texture over another.

Two sets of stripes, combined. Images solid, videos grid, audio columns, documents lines, archives checker, other dots. A texture means one kind of file everywhere. One pixel is 4px, 2px in the legend, 8px on the start and share pages. Always next to a text label or a file name.

## Typography

Commit Mono for everything, weights 400 and 600. Departure Mono only for the word Vault, at multiples of 11px, its pixel grid. Inputs are 16px on phones.

## Layout

One column, 64rem wide at most, with 16px side margins on phones and 32px above. Everything starts on the same left edge. Rows are 56px high and separated by space only. Below 40rem the size and date move under the name.

## Elevation & Depth

No blurred shadows. Menus, dialogs, sign-in, notifications and the upload panel are raised: 1px ink border and an 8px shadow of checker pixels. The zigzag fills the inside evenly. The page behind a dialog is shaded.

## Shapes

Square corners everywhere.

## Motion

Dialogs and menus appear at once. Progress moves with the data and toasts slide in. Nothing else moves.

## Voice & Content Strategy

Sentence case. Labels only, no taglines, hints or descriptions. Words: file, folder, link, trash. Actions: Upload, Download, Share, Rename or move, Delete, Restore, Delete forever.

## Do's and Don'ts

- Never fill a large area with a texture except on the start page and in the link preview image.
- Never draw pictures with textures. They are flat fields.
- Never add explanatory text to a screen. Fix the label instead.
- Never use cards, gradients or decorative icons.
