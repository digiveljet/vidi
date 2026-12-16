---
name: Vidi
description: A private film index on one night ground, soft Mac-like controls and 1px hairlines, with full-colour posters as the only colour.
colors:
  ink: "#eeeef1"
  ink-bright: "#ffffff"
  night-ground: "#0a0b0e"
  night-raised: "#121318"
  night-panel: "#16171c"
  night-control: "#212329"
  night-control-hover: "#2b2d34"
  night-line: "rgb(255 255 255 / .08)"
  night-line-strong: "rgb(255 255 255 / .16)"
  ink-muted: "#a4a6ae"
  ink-quiet: "#868891"
  paper: "#e7e7e8"
  paper-raised: "#dfdfe1"
  paper-panel: "#f3f3f4"
  paper-control: "#dadadd"
  paper-control-hover: "#cfcfd3"
  paper-line: "rgb(25 25 27 / .1)"
  paper-line-strong: "rgb(25 25 27 / .18)"
  paper-ink: "#19191b"
  paper-ink-deep: "#000000"
  paper-ink-muted: "#55555c"
  paper-ink-quiet: "#64646b"
  poster-scrim: "rgb(16 17 21 / .84)"
  poster-tag-ink: "#c9cad0"
  dialog-backdrop: "rgb(5 6 8 / .7)"
typography:
  display:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "4rem"
    fontWeight: 660
    lineHeight: 0.96
    letterSpacing: "-0.035em"
    fontVariation: "'wdth' 100"
  headline:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "3.5rem"
    fontWeight: 660
    lineHeight: 0.98
    letterSpacing: "-0.035em"
    fontVariation: "'wdth' 100"
  title:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "1.375rem"
    fontWeight: 620
    lineHeight: 1.1
    letterSpacing: "-0.02em"
    fontVariation: "'wdth' 112"
  title-sm:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.35
    letterSpacing: "-0.005em"
    fontVariation: "'wdth' 105"
  body-lg:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 400
    lineHeight: 1.6
  body:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.6
  control:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 520
    lineHeight: 1.2
  label:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.4
  tag:
    fontFamily: "Archivo, system-ui, -apple-system, sans-serif"
    fontSize: "0.6875rem"
    fontWeight: 520
    lineHeight: 1.2
  data:
    fontFamily: "ui-monospace, SF Mono, Menlo, Consolas, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.4
    fontFeature: "'tnum' 1"
rounded:
  poster: "6px"
  sm: "8px"
  md: "9px"
  segmented: "11px"
  row: "12px"
  fab: "16px"
  panel: "18px"
  pill: "999px"
spacing:
  hair: "6px"
  sm: "12px"
  md: "20px"
  lg: "36px"
  xl: "56px"
  page-end: "88px"
  gutter-desktop: "48px"
  gutter-mobile: "20px"
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.night-ground}"
    typography: "{typography.control}"
    rounded: "{rounded.md}"
    padding: "8px 18px"
    height: "44px"
  button-primary-hover:
    backgroundColor: "{colors.ink-bright}"
  button-secondary:
    backgroundColor: "{colors.night-control}"
    textColor: "{colors.ink}"
    typography: "{typography.control}"
    rounded: "{rounded.md}"
    padding: "8px 18px"
    height: "44px"
  button-secondary-hover:
    backgroundColor: "{colors.night-control-hover}"
  button-sm:
    backgroundColor: "{colors.night-control}"
    textColor: "{colors.ink}"
    typography: "{typography.control}"
    rounded: "{rounded.sm}"
    padding: "6px 14px"
    height: "36px"
  button-text:
    backgroundColor: "transparent"
    textColor: "{colors.ink-muted}"
    typography: "{typography.control}"
    height: "36px"
  button-icon:
    backgroundColor: "transparent"
    textColor: "{colors.ink-muted}"
    rounded: "{rounded.md}"
    size: "40px"
  input-field:
    backgroundColor: "{colors.night-control}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "12px 14px"
    height: "44px"
  input-search:
    backgroundColor: "{colors.night-control}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "0 12px 0 36px"
    height: "38px"
  chip-filter:
    backgroundColor: "transparent"
    textColor: "{colors.ink-muted}"
    typography: "{typography.control}"
    rounded: "{rounded.pill}"
    padding: "0 14px"
    height: "34px"
  chip-filter-active:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.night-ground}"
  tag-poster:
    backgroundColor: "{colors.poster-scrim}"
    textColor: "{colors.poster-tag-ink}"
    typography: "{typography.tag}"
    rounded: "{rounded.pill}"
    padding: "4px 9px"
  segmented:
    backgroundColor: "{colors.night-control}"
    rounded: "{rounded.segmented}"
    padding: "3px"
  segment-active:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.night-ground}"
    rounded: "{rounded.sm}"
    height: "38px"
  nav-link:
    backgroundColor: "transparent"
    textColor: "{colors.ink-muted}"
    rounded: "{rounded.sm}"
    padding: "0 12px"
    height: "36px"
  nav-link-active:
    backgroundColor: "{colors.night-control}"
    textColor: "{colors.ink}"
  panel:
    backgroundColor: "{colors.night-panel}"
    rounded: "{rounded.panel}"
    padding: "28px"
  poster:
    backgroundColor: "{colors.night-raised}"
    rounded: "{rounded.poster}"
  dialog:
    backgroundColor: "{colors.night-panel}"
    rounded: "{rounded.panel}"
---

# Design System: Vidi

## Overview

**Creative North Star: "The Night Shelf"**

Vidi is a personal film index set on Shrink's night ground: one near-black field with a handful of tonal steps above it, soft Mac-like controls, and 1px hairlines in place of ruled ink. It reads as a quiet private tool, not a streaming storefront. The interface stays monochrome, so the posters, stills and trailers supply all the colour and the cinematic feel.

Density is calm. A 64px header, a display-size page title, one rounded Watch next panel, a filter band, then a poster grid with generous gaps. Structure comes from tone and hairlines, not boxes and rules. Controls are soft rectangles (8–9px) and pills. Machine facts (counts, ratings, range values, episode numbers) switch to the system monospace so they read as data. Light mode swaps the night for Shrink's pale paper and keeps every structural rule. The theme follows the system by default, and the user can pin Light or Dark (Auto / Light / Dark).

Measured values stay plain: rating ranges are a 1px rail with round hairline-ringed knobs, and series progress is a thin 4px rounded bar. This replaces the earlier Stash/Links world of square controls, hard ink rules and IBM Plex Mono labels. None of that carries forward.

**Key Characteristics:**
- One night ground (or one paper ground) with tonal steps: raised, panel, control, control-hover.
- 1px hairlines drawn as inset box-shadows on surfaces, 1px borders only for section dividers.
- Pure monochrome. The ink colour is the primary. There is no accent hue, and posters are the only colour.
- Archivo variable: display titles at normal width with tight tracking, section headings and the wordmark set wide (112%).
- System monospace only for machine facts.
- A corner ladder: 6px posters, 8px small controls, 9px buttons and fields, 12px rows, 18px panels, pills for tags and filters.
- Plain measures: 1px range rails with round knobs, a 4px rounded progress bar. No slashed ends.

## Colors

A monochrome night (or paper) ladder where the ink itself is the primary, and full-colour artwork is the only chroma on screen.

### Primary
- **Night Ink** (`ink`): Body text, headings, and the fill of every "on" state: the primary button, active filter pills, the active segment, checked episode, unread count and text selection. Hover on the primary button goes to **Pure White** (`ink-bright`). In light mode the same role is **Paper Ink** (`paper-ink`), hovering to **Deep Black** (`paper-ink-deep`).

### Neutral
- **Night Ground** (`night-ground`): The page, header, sticky detail bar and Discover control band. Also the text colour on ink-filled controls.
- **Night Raised** (`night-raised`): The fill behind posters, stills and skeletons while artwork loads.
- **Night Panel** (`night-panel`): Rounded panels (Watch next, empty states), dialogs and the notification panel.
- **Night Control** (`night-control`): Secondary buttons, inputs, selects, segmented tracks, provider chips, the active nav link and tab.
- **Night Control Hover** (`night-control-hover`): Hover fill for secondary controls, selects and provider chips.
- **Night Hairline** (`night-line`): The inset 1px outline on panels and controls, section dividers, list row rules and the header's bottom edge.
- **Night Hairline Strong** (`night-line-strong`): Outlines on unselected pills and title toggles, episode checks and the range rail. Underline colour for text links. Focused-field outline.
- **Night Muted** (`ink-muted`): Secondary copy, inactive nav and controls, range values.
- **Night Quiet** (`ink-quiet`): Labels, counts, meta lines, placeholders, help text, the unseen part of the progress bar.
- **Paper ladder** (`paper`, `paper-raised`, `paper-panel`, `paper-control`, `paper-control-hover`, `paper-line`, `paper-line-strong`, `paper-ink-muted`, `paper-ink-quiet`): The light theme. Each step maps one to one onto the night step of the same role. Note that `paper-panel` is lighter than the paper ground, so panels lift toward white.
- **Poster Scrim** (`poster-scrim`) with **Poster Tag Ink** (`poster-tag-ink`): Tags, labels and round quick actions that sit on artwork. Blurred 6px where supported.
- **Dialog Backdrop** (`dialog-backdrop`): The dim behind modal windows.

### Named Rules
**The One Ink Rule.** There is no accent colour. "On" means filled with ink and the text set in the ground colour. Shrink's green was deliberately not adopted. Legacy variable names (`--gold`, `--green`, `--danger`) exist only as aliases that resolve to ink. Never use them for new work and never give them a hue again.

**The Night Tag Rule.** Anything drawn on top of a photograph (badges, status chips, poster labels, quick actions, the preview window) stays night-toned in both themes, because it sits on the image, not on the page.

**The Destructive Exception.** Delete is the only coloured control: a solid red pill (`#b4232c`, hover `#cc2a34`, white text and icon) at the end of the title action row. Red means "this removes something", never emphasis.

**The Text-Not-Tint Rule.** Status is never colour alone. Watched and rating tags invert to ink. Watching gets a stronger ring. Dropped is struck through. Every state also carries its word.

## Typography

**Display Font:** Archivo variable (self-hosted woff2, weight 100–900, width 62–125%, preloaded in `index.html`), falling back to system-ui / -apple-system
**Body Font:** Archivo at normal width
**Label/Mono Font:** System monospace (ui-monospace, SF Mono, Menlo, Consolas) with tabular figures

**Character:** One grotesque with a width axis does all the talking. Width carries the hierarchy: section headings are stretched wide, display titles stay at normal width with very tight tracking. The system mono is a measuring tool, not a voice.

### Hierarchy
- **Display** (660, 4rem → 3.25rem at 900px → 2.75rem at 640px, line-height 0.96, -0.035em): Page titles ("Library", "Discover").
- **Headline** (660, 3.5rem → 2.75rem → 2.25rem, 0.98): The title on a title's detail page.
- **Title** (620, 1.375rem, 1.1, -0.02em, width 112%): Section headings (Watch next, filters, Trailer, Episodes, Where to watch). The wordmark uses the same width at 1.125rem / 640.
- **Title Small** (600, 1rem, 1.35, width 105%): Poster card titles, Watch next titles, rating filter legends. Truncated to one line on cards.
- **Body Large** (400, 1.125rem, 1.6): Page lead and plot text, held to 36–40rem.
- **Body** (400, 1rem, 1.6): Default copy and meta lines (0.875rem, tabular figures).
- **Control** (520, 0.875–0.9375rem, 1.2): Button, pill, segment and select text.
- **Label** (400, 0.875rem, quiet ink): Filter group labels, field labels, credit terms. Sentence case, never uppercase.
- **Tag** (520, 0.6875rem): Poster badges and labels.
- **Data** (mono, 0.75–0.875rem, tabular figures): Counts, IMDb/RT scores, personal rating tag, range values, unread count, episode numbers and season counts.

### Named Rules
**The Machine Facts Rule.** Monospace appears only where a number is a measurement: counts, ratings, scores, range endpoints, episode and season numbers. Titles, labels, years in prose and copy stay in Archivo.

**The Width Ladder Rule.** Hierarchy is set with width as well as size: 112% for section headings and the wordmark, 105% for card and list titles, 100% for display titles and body. No other widths.

## Layout

One shared frame: content is `min(82rem, 100% − 6rem)` wide on desktop, `− 4rem` below 1100px, and a fixed 1.25rem gutter below 640px. The header, Discover control band and detail bar all use the same frame, so their edges line up.

- **Header:** 64px sticky (58px on mobile) on the ground with a hairline bottom edge. Logo and wordmark, Library/Discover nav, search, notifications bell, settings. Below 900px, nav and search leave the header. On mobile, search drops into its own row under the header.
- **Page rhythm:** 3.5rem top / 5.5rem bottom padding (2.25rem / 6rem on mobile). The page intro sits 3rem above content, title left, count and primary action right, bottom-aligned.
- **Library order:** Watch next panel (all titles as small poster cards) → filter band (hairline top, filter pill groups, then the two rating ranges side by side) → poster grid.
- **Poster grids:** 6 columns → 5 at 1100px → 4 at 900px → 2 at 640px. Gaps are 2.25rem row / 1.25rem column (1.75rem / 0.875rem on mobile). "More like this" runs 6 → 5 → 4 → 3.
- **Detail page:** 18.5rem poster aside (sticky under the 64px bar) and a fluid main column with a 5rem gap. Below 900px the poster shrinks to an 11rem (8.5rem on mobile) column beside the scores.
- **Mobile:** Watch next stays a grid of small cards. Discover tabs and genres scroll sideways without page overflow. The primary Add title action moves to a fixed 56px ink button bottom-right, respecting the safe area.
- **Spacing rhythm:** 6px between sibling controls, then 0.75 / 1.25 / 2.25 / 3.5rem for row, block, section and page steps.

## Elevation & Depth

Pages are flat. Depth comes from tone: each surface is one step lighter than the one below it (ground → raised → panel → control), outlined by a 1px inset hairline. Real shadows are reserved for things that behave like windows above the page.

### Shadow Vocabulary
- **Hairline** (`box-shadow: inset 0 0 0 1px var(--line)`): The outline on every panel, control, input, chip and dialog. Posters and stills use the outer form `0 0 0 1px var(--line)`.
- **Window** (`0 2px 6px rgb(0 0 0 / .3), 0 30px 60px rgb(0 0 0 / .45)` dark; `0 2px 6px rgb(0 0 0 / .08), 0 24px 50px rgb(0 0 0 / .16)` light): Dialogs, the notification panel and the toast.
- **Lifted poster** (`0 0 0 1px var(--line), 0 2px 6px rgb(0 0 0 / .2), 0 26px 50px rgb(0 0 0 / .3)`): The single large poster on a detail page.
- **Floating control** (`inset 0 0 0 1px rgb(255 255 255 / .4), 0 6px 18px rgb(0 0 0 / .4)`): Round quick actions and the preview close button on artwork.
- **Fab** (`0 2px 6px rgb(0 0 0 / .3), 0 14px 30px rgb(0 0 0 / .35)`): The mobile Add title button.
- **Segment lift** (`0 1px 3px rgb(0 0 0 / .25)`): The active segment inside a segmented control.

### Named Rules
**The Hairline Rule.** Surfaces are outlined with a 1px inset box-shadow, never a border. Real 1px borders are only for horizontal dividers: the header edge, section tops, credit and episode rows.

**The Window Shadow Rule.** Only windows and things floating over artwork cast a shadow. Panels, cards and controls on the page stay flat.

## Shapes

Soft, small, consistent corners. No square controls, no large blob radii.

- **Posters, stills, provider logos:** 6px (logos 5–6px). Artwork is clipped to the corner, outlined by a hairline and never bordered.
- **Small controls:** 8px (nav links, tabs, filter toggle, selects, small buttons, icon buttons in the detail page, the active segment).
- **Buttons and fields:** 9px (primary/secondary buttons, inputs, search, provider chips, icon buttons, back button).
- **Segmented track:** 11px, so a 3px inset leaves the 8px segment concentric.
- **Rows and notices:** 12px (Watch next items, result rows, notices, toast, trailer frame).
- **Fab:** 16px.
- **Panels and windows:** 18px (Watch next, empty states, dialogs, the notification and preview windows). On mobile, dialogs become bottom sheets with only the top corners rounded.
- **Pills (999px):** filter pills, genre buttons, poster tags, status display, quick actions, episode checks, unread counts.

### Named Rules
**The Corner Ladder Rule.** Pick the corner from the ladder (6 / 8 / 9 / 11 / 12 / 16 / 18 / pill) by the element's role. Never invent an in-between radius.

## Components

### Buttons
Soft and direct, like macOS push buttons.
- **Shape:** Gently rounded (9px). 44px tall.
- **Primary:** Ink fill with ground-coloured text, 0.5rem × 1.125rem padding, weight 520. At most one per view ("Add title", "Add to library").
- **Hover / Focus:** Primary brightens to pure white (pure black on paper). Secondary steps to control-hover. Hover rules only apply under `(hover: hover)`. Press scales to 0.98 with an expo-out ease. Focus is the global 2px ink outline at 3px offset.
- **Secondary:** Control fill with a hairline inset and ink text.
- **Small:** 36px tall, 8px corner, 0.875rem text.
- **Text:** No fill. Muted text with a 1px strong-hairline underline at 4px offset that darkens to ink on hover ("Clear filters", save errors, credit names).
- **Icon:** 40px square, 9px corner, muted. Fills with control colour on hover. Active icon buttons keep the control fill.

### Chips
- **Filter pills and genre buttons:** Pill-shaped, transparent with a strong-hairline ring, muted text. Hovering raises the ring to muted ink. Active = ink fill, no ring.
- **Poster tags:** Night scrim pill with blurred backdrop, light tag ink, 0.6875rem. Watched and personal-rating tags invert to ink-on-night. The rating tag is mono.
- **Provider chips:** 36px, 9px corner, control fill with the provider logo (6px corner). Rental offers use the quiet variant (no fill, muted text).

### Cards / Containers
- **Poster card:** 2:3 poster with 6px corners, raised fill and hairline outline, no border. A bottom scrim gradient keeps tags legible. Hover lifts the image to 1.025 scale. The title (Title Small, one line) and meta sit below. Scores are mono. Round quick actions (40px, 36px on mobile) appear on hover or focus from 640px up and are always visible on touch.
- **Panels:** 18px corner, panel fill, hairline inset, about 1.75rem padding (1.25rem on mobile). Used for Watch next and empty states. Personal state on a title page is never a panel.
- **Lists inside panels:** Rows separated by 1px top hairlines (credits, scores, episodes), not boxed.

### Inputs / Fields
- **Style:** Control fill, no border, 9px corner, hairline inset, 44px tall (search 38px with a leading 15px icon). Placeholder in quiet ink.
- **Focus:** The inset hairline strengthens and the global 2px ink outline appears.
- **Selects:** Same fill with a custom chevron. Native options stay native.
- **Segmented control:** 3px-padded control track (11px corner) holding equal segments. The active segment is ink-filled with a faint lift. Used for Appearance (Auto / Light / Dark).

### Navigation
- **Header nav:** 36px links, 8px corner, muted text. Active = control fill with ink text, exposed with `aria-current`. Library and Discover share one header and only the active item changes.
- **Discover tabs:** Same shape as nav links, active adds the hairline inset. Below them is a pill genre strip separated by a hairline. Both scroll sideways on small screens.
- **Detail bar:** 64px sticky bar on the ground with a muted back button.

### Dialogs and windows
Windows over the ground, so they are the one place shadows appear. 18px corner, panel fill, hairline inset plus the window shadow, over the dialog backdrop. The 64px header row has a hairline bottom. Entry is an opacity fade with a short rise (8px, 0.985 scale, 0.3s expo-out). On mobile they become bottom sheets, and Add is full-bleed. The trailer preview window is always night, with a ground-to-transparent caption gradient over the video. Search-first flows autofocus, support Escape and arrow keys, and return focus to the invoking control on close.

### Watch next
The first decision surface on Library. It shows only when there is no search and the All view is active. One 18px panel holds every Watch next title as a small poster card (the library card at ~115px, ~96px on mobile) in an auto-fill grid. Cards keep the watched chip and round quick actions; marking one watched also removes it from the list.

### Person pages
`/person/<tmdb id>-<name>`. Every director, creator and cast name links here (title page, previews). Same detail bar as a title page; a 2:3 portrait beside a quiet uppercase kicker (Director / Actor), the name in the title style, born · place, then counts in mono (in your library, watched) and an IMDb link. The bio clamps at six lines with More. Below: **In your library** (poster cards with Watched and your rating; open the title page) and **Filmography** with Directed / Acting / Writing pills (known-for department first). Filmography cards carry In library, a TV tag only for series, and TMDB rating only with 20+ votes; tapping opens the shared title preview. Talk, news, reality and "Self" appearances are excluded.

### Title actions
Your own state for a title sits directly under its meta line as one row, never a panel: **Watched** toggle, **Watch next** toggle, a **Rate** chip (native select under a pill; shows the score in mono as `8/10`), a red **Delete** pill, then save feedback. On a series with tracked episodes, Watched is derived: it turns on only when every episode is seen, and toggling it marks all episodes seen or unseen after a confirm. Toggles are 40px pills (44px on mobile) with a strong-hairline ring; "on" is ink fill (The One Ink Rule). Notes appear below the plot as a quiet "Add a note" text action; once written, the note is shown inline as a borderless field with a 1px left rule that turns ink on focus, auto-growing, saved on blur.

### Measures
- **Rating ranges (IMDb 0–10, RT 0–100%):** A 1px strong-hairline rail, the selected span in ink, and two round 16px knobs with a 1px ink ring on the ground colour, each with a 44px hit area. Hover and press fill the knob with control colour; focus adds a ground-gap ink ring. Values sit above in mono. Values preview while dragging, and filtering applies once on release. Arrow keys and Home/End work. Returning both ends to the full scale includes unrated titles again, and the help text says so.
- **Series progress:** A 4px rounded bar in hairline colour above the episode list, the watched share in ink (scaleX animates over 0.6s).

### Availability
"Where to watch" lists Finnish offers in two groups: "Stream / borrow" (subscription, ad-supported, free, library-card) in filled provider chips and "Rent" in quiet chips. Other countries sit behind an "Available via VPN" toggle. A quiet source line names TMDB's Watch Providers feed (JustWatch) and its feed timestamp, and notes that catalogs can lag. Verified stale offers are excluded narrowly, by title, country and provider.

## Do's and Don'ts

### Do:
- **Do** draw every surface outline as `inset 0 0 0 1px` hairline and reserve 1px borders for horizontal dividers.
- **Do** mark "on" states by filling with ink and setting the text in the ground colour (The One Ink Rule).
- **Do** take corners from the ladder: 6px artwork, 8px small controls, 9px buttons and fields, 12px rows, 18px panels, pills for tags, filters and checks.
- **Do** set section headings at width 112% and display titles at 100% with -0.035em tracking.
- **Do** use system monospace with tabular figures for counts, ratings, scores and range values, and nothing else.
- **Do** draw ranges as a 1px rail with round ringed knobs and progress as a thin rounded bar.
- **Do** keep tags and controls that sit on artwork night-toned in both themes.
- **Do** keep hover styling inside `@media (hover: hover)`, give touch controls at least 44px of hit area, and use the 2px ink focus outline at 3px offset.
- **Do** keep motion short and stateful (0.12–0.3s, expo-out `cubic-bezier(.16, 1, .3, 1)`), and collapse it under `prefers-reduced-motion`.
- **Do** keep Auto / Light / Dark, apply the theme before first paint, and map every night step to its paper twin.
- **Do** pair every status with text, not colour alone.

### Don't:
- **Don't** introduce an accent hue, including Shrink's green. Posters and trailers are the only colour.
- **Don't** bring back the Stash world: no square controls, hard ink rules, IBM Plex Mono labels or warm off-white paper.
- **Don't** draw ranges or progress as thick bars, pill meters or slashed construction ticks.
- **Don't** put shadows on page-level panels, cards or controls. Shadows belong to windows and things floating over artwork.
- **Don't** use gradients except the poster legibility shade, the upload hover shade and the trailer caption fade.
- **Don't** use text glyphs as icons (★, ✓, ×). Icons are inline SVG.
- **Don't** use uppercase eyebrow labels or kickers above headings.
- **Don't** use the legacy `--gold`, `--green` or `--danger` aliases in new styles. Use `--text`, `--muted` and `--quiet`.
- **Don't** nest interactive controls. Poster and title are links, and quick actions are sibling buttons.