# Inter Variable

`InterVariable.ttf` is the variable TrueType build of **Inter** (v4.1, by Rasmus Andersson), downloaded from the official `rsms/inter` repository (`docs/font-files/InterVariable.ttf`).

- Family name registered with MyGo: `Inter Variable` (`internal/ui/theme/fonts.go`)
- Axis used: the continuous `wght` axis (100–900); BudsDeck uses 400 and 420–680 as specified in `typography.md`
- License: SIL Open Font License 1.1 — see `OFL.txt`

`typography.md` names the `@fontsource-variable/inter` WOFF2 build. MyGo's `ui.RegisterFont` takes TrueType/OpenType bytes, not WOFF2, so the official variable TTF of the same family and axis is embedded instead; every weight, tracking and tabular-numeral rule in the handoff applies unchanged.
