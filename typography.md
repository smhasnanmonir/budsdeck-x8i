# Font Specification — Handoff Report

## 1. Typeface


| Property            | Value                                                                                                                    |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| Primary font        | **Inter Variable**                                                                                                       |
| Font type           | Self-hosted variable WOFF2 (`@fontsource-variable/inter`, v6.0.0)                                                        |
| CSS family name     | `"Inter Variable"`                                                                                                       |
| Full fallback stack | `"Inter Variable", "Inter", "Segoe UI Variable Text", "Segoe UI", system-ui, -apple-system, sans-serif`                  |
| Styles available    | Normal only — no italics                                                                                                 |
| Weight axis         | `100–900` continuous variable axis                                                                                       |
| Optical sizing      | Enabled (`font-optical-sizing: auto`)                                                                                    |
| Subsets bundled     | Latin, Latin Extended, Cyrillic, Cyrillic Extended, Greek, Greek Extended, Vietnamese, Extra                             |
| Rendering           | Antialiased / grayscale smoothing, `optimizeLegibility`                                                                  |
| Single-font rule    | All UI text, buttons, inputs, selects and headings use Inter Variable. There is no secondary display, mono or body font. |
| Base text           | `15px`, line-height `1.4`, default weight `400` (inherited)                                                              |
| UI size range       | Controls/labels `10–15.5px`; headings `15–20px`; display/hero uses fluid `clamp()` sizes around `24–43px`                |


## 2. Weights used in the interface

- **Range used:** `420–680`
- **Distinct weights:** 16
- **Explicit weight declarations:** 92
- **Default plain-text weight:** 400 (inherited, not declared)


| Weight | Uses | Role                                                                                                 |
| ------ | ---- | ---------------------------------------------------------------------------------------------------- |
| 420    | 1    | Lightest accent — summary arrow / approximation mark                                                 |
| 480    | 1    | Source value in the summary headline                                                                 |
| 500    | 11   | Form inputs, dropdown triggers, secondary labels, output path, option values                         |
| 520    | 5    | Dropdown option rows, preset cards, stat strip, ruler ticks, format list                             |
| 540    | 1    | Inactive tabs                                                                                        |
| 550    | 3    | Mini action buttons, inline GIF selects                                                              |
| 560    | 17   | **Most-used weight** — main buttons, secondary CTAs, tabs, inputs, time labels, chips, progress text |
| 570    | 2    | Format-picker trigger and select                                                                     |
| 580    | 3    | Ghost/set buttons, editor option chips                                                               |
| 600    | 14   | Active/selected options, tool and transport buttons, field labels, summary headline, strong labels   |
| 620    | 7    | Strong action copy, add button, toggle labels, tool copy                                             |
| 630    | 2    | Dropzone title, banner title                                                                         |
| 640    | 5    | Primary export CTA, editor number inputs, file names, preview header                                 |
| 650    | 15   | Uppercase micro-labels, active tab, primary CTA, hero headline, eyebrow, badges, percentages         |
| 660    | 4    | Editor screen title, panel headings, stat strong values, timeline title                              |
| 680    | 1    | Heaviest weight — engine/status pill                                                                 |


**Frequency ranking:** 560 → 650 → 600 → 500 → 620 → 640 / 520 → 660 → 550 / 580 → 570 / 630 → 420 / 480 / 540 / 680.

## 3. Weight hierarchy


| Tier                    | Weights | Usage                                                       |
| ----------------------- | ------- | ----------------------------------------------------------- |
| Default body            | 400     | Plain text and unstyled content                             |
| Light emphasis          | 420–500 | Secondary values, inputs, metadata, lightweight labels      |
| Controls                | 520–560 | Dropdown options, buttons, tabs, inputs, chips              |
| Active / section labels | 570–600 | Selected states, tool buttons, field labels, section titles |
| Strong emphasis         | 620–660 | Headings, strong copy, primary CTAs, titles                 |
| Badge maximum           | 680     | Dense status pills only                                     |


## 4. Typography rules for consistency

- Stay within **420–680**; do **not** use browser-default `700+` bold or weights below 420.
- Use the variable weight axis directly for subtle distinctions: `560` for standard buttons, `600` for active/tool states, `650` for uppercase labels and primary actions, `660` for screen/section titles.
- Use **600–650** for emphasis in headings and **620–640** for strong inline copy.
- Uppercase micro-labels use weight **650**, small sizes (`10–11.5px`) and positive tracking (`+0.06em` to `+0.095em`).
- Headings and product titles use **650–660** with negative tracking (approximately `-0.015em` to `-0.045em`).
- Do not use italic or oblique styling; no italic font is loaded.
- Use **tabular numerals** (`font-variant-numeric: tabular-nums`) for timers, percentages, sizes, durations, counts and any changing numeric value.
- All newly added controls should inherit the existing font family; never introduce another font family.

 