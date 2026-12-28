# Contact Center Staffing & Seats Calculator

Offline Erlang-C contact center staffing and seats calculator — available as a **Mobile App (PWA)**, **Android APK**, **Windows `.exe`**, **macOS `.app`**, **Linux binary**, and **standalone HTML file**.

## Live Mobile App (iPhone & Android)
Open on your phone (after GitHub Pages is enabled):
**https://aminelbarkouky.github.io/contact-center-staffing-calculator/**

- **iPhone / iPad (Safari):** Tap **Share (□↑) → Add to Home Screen**
- **Android (Chrome / Edge):** Tap **Install App** (or menu **⋮ → Install app**)

## Direct Downloads (v1.0.0)
Download from the [latest Release](https://github.com/AminElbarkouky/contact-center-staffing-calculator/releases/latest):

| Platform | Download |
|---|---|
| **Android (APK, 7.0+)** | `ContactCenterStaffingCalculator.apk` |
| **Windows (64-bit, GUI)** | `ContactCenterStaffingCalculator.exe` |
| **macOS (Apple Silicon M1–M4)** | `ContactCenterStaffingCalculator-mac-arm64.zip` |
| **macOS (Intel)** | `ContactCenterStaffingCalculator-mac-intel.zip` |
| **Linux (64-bit)** | `ContactCenterStaffingCalculator-linux` |
| **Standalone Offline HTML** | `contact-center-staffing-calculator.html` |
| **PWA Package (self-host)** | `contact-center-pwa.zip` |

## Features
- Daily call volumes & queue open-hours sliders (`Mon–Thu`, `Friday`, `Saturday`, `Sunday`)
- Agent shift hours (`Hₐ`), AHT (`sec`/`min` toggle), shrinkage (`S`), and **Target Service Level** (`90%` in `30s` default) as the primary Erlang-C driver
- **Occupancy** reported as an output across the summary strip, transposed Breakdown by Day Group table, and combined **Service Level & Occupancy** sensitivity chart
- Interactive **Weekly**, **Shrinkage**, and **SL & Occupancy** SVG charts with hover tooltips
- Auto-save inputs in `localStorage` + **Copy summary** (with native Android `ClipboardManager` support inside the APK)
- Dark-mode UI, 100% offline with zero external tracking or network requests

## First-Launch Notes
- **Android APK:** Self-signed release; allow installing unknown apps if prompted (on Play Protect: **More details → Install anyway**).
- **Windows `.exe`:** Unsigned binary; if SmartScreen appears, click **More info → Run anyway**.
- **macOS `.app`:** Unzip, then right-click → **Open** the first time (or run `xattr -dr com.apple.quarantine "Contact Center Staffing Calculator.app"`).

## Repository Layout
- `/` — Offline PWA (`index.html`, `manifest.webmanifest`, `sw.js`, `icons/`) served directly by GitHub Pages
- `desktop/` — Go desktop wrapper (`main.go`, `go.mod`) embedding the offline calculator
- `android/` — Lightweight native Android WebView wrapper (`AndroidManifest.xml`, `src/`, `res/`)
