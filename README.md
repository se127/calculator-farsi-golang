# ماشین حساب (Calculator Farsi)

A Windows Calculator–style desktop calculator with a Farsi, right-to-left interface. Built with Go (Wails v3) and a Vanilla TypeScript + Vite frontend, using the Vazirmatn font and Lucide icons.

## Features

- Standard calculator: `+`, `−`, `×`, `÷`, `%`, `1/x`, `x²`, `√x`, sign change, decimal, backspace, `CE`, `C`.
- Windows Standard-mode percent behavior (`200 + 10% = 220`, `200 × 10% = 20`).
- Arbitrary-precision decimal math via `shopspring/decimal`, shown to 16 significant digits.
- Persian digits, `٬` thousands separator, `٫` decimal separator, `−` minus sign.
- Memory: `MC`, `MR`, `M+`, `M−`, `MS`, plus a list of saved values.
- History and memory side panel (collapsible; the window widens when it opens).
- Light and dark themes.
- History, memory and theme are persisted between runs.
- Keyboard-first input, with both English and Persian digit keys.

## Keyboard shortcuts

| Key | Action |
| --- | --- |
| `0`–`9` (English or Persian digits) | Enter digit |
| `.` or `,` | Decimal separator |
| `+` `-` `*` `/` | Operators |
| `Enter` or `=` | Equals |
| `Backspace` | Delete last digit |
| `Delete` | Clear entry (`CE`) |
| `Esc` | Clear (`C`), or close the panel if it is open |
| `%` | Percent |
| `F9` | Change sign |
| `R` | Reciprocal (`1/x`) |
| `@` | Square root |
| `Ctrl+H` | Toggle history panel |
| `Ctrl+M` / `Ctrl+P` / `Ctrl+Q` / `Ctrl+R` / `Ctrl+L` | `MS` / `M+` / `M−` / `MR` / `MC` |
| `Ctrl+Shift+D` | Clear history |

## Requirements

- Go 1.26+ (built with Go 1.27)
- Wails v3 CLI (`wails3`)
- Bun (package manager and script runner)
- WebView2 runtime (preinstalled on Windows 10/11)

## Development

```powershell
wails3 dev        # run with hot reload
wails3 build      # build bin/calculator-farsi-golang.exe
go test ./...     # run calculator engine tests (run wails3 build once first so frontend/dist exists)
cd frontend; bunx tsc --noEmit   # type-check the frontend
```

Pushing to `main` is protected: contributors go through a pull request with at least one approving review and a passing `windows` CI check; repository admins are on the bypass list. The GitHub Actions workflow (`.github/workflows/build.yml`) builds the exe on every push and PR, uploads it as an artifact, and attaches it to a release when a `v*` tag is pushed.

## Architecture

- `calculator.go` — the calculator engine (state machine, operator precedence-free Windows Standard behavior, memory, history, percentage, errors).
- `format.go` — decimal formatting into Persian digits, grouping, separators and scientific notation.
- `service.go` — Wails-bound `CalculatorService` exposing `GetState` and `Press`; saves state to `%AppData%\calculator-farsi-golang\state.json`.
- `main.go` — Wails app and window setup; embeds the built frontend.
- `frontend/index.html`, `frontend/src/main.ts`, `frontend/src/style.css` — RTL UI that only renders the state returned by Go and forwards input commands.
- `frontend/src/main.ts` also handles keyboard shortcuts and resizing the window when the side panel opens.

The math is intentionally not implemented in JavaScript: the frontend sends commands such as `digit:7`, `op:+` or `equals`, and renders the `CalculatorState` returned by Go.

## Assets and licenses

- **Vazirmatn** font — SIL Open Font License 1.1; license text in `frontend/public/fonts/OFL.txt`.
- **Lucide** icons (https://lucide.dev) — ISC License. Every icon uses `stroke-width="1.5"` with round caps and joins, including the app icon (`build/appicon.png`).
- Persian compound words in the UI and docs use a normal space instead of a zero-width non-joiner.
