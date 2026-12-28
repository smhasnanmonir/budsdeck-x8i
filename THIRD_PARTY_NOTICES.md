# Third-party notices

BudsDeck's own source code and original artwork are licensed under the
[MIT + No Capture License 1.1 (MITNC-1.1)](LICENSE). Bundled third-party
components keep their own licenses:

| Component | Location | License |
|---|---|---|
| winrt-go | `third_party/winrt-go/` | MIT, Copyright (c) 2022 SALTO SYSTEMS, S.L. See `third_party/winrt-go/LICENSE`. |
| Inter Variable | `internal/ui/theme/fonts/InterVariable.ttf` | SIL Open Font License 1.1. See `internal/ui/theme/fonts/OFL.txt` and `internal/ui/theme/fonts/README.md`. |

Go module dependencies (`github.com/egoist/mygo`, `github.com/go-ole/go-ole`,
`golang.org/x/sys` and their transitive dependencies) are not vendored in
source form and remain under their respective licenses, as recorded in
`go.sum` and each module's repository.

The MITNC-1.1 license text in `LICENSE` is used under the terms of the
[MITNC project](https://github.com/the-shop/mitnc); its copyright line names
BudsDeck contributors as the licensor of this project's work.
