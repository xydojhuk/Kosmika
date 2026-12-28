<div align="center">

# Kosmika

Cast horary charts and explore personal transit calendars offline.

**English** · [Русский](README.ru.md)

[![CI](https://img.shields.io/github/actions/workflow/status/xydojhuk/Kosmika/ci.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=CI)](https://github.com/xydojhuk/Kosmika/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](LICENSE)
[![Release](https://img.shields.io/github/v/release/xydojhuk/Kosmika?include_prereleases&style=for-the-badge&logo=github)](https://github.com/xydojhuk/Kosmika/releases)

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000?style=flat-square&logo=wails&logoColor=white)](https://wails.io/)
[![React](https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=black)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?style=flat-square&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-7-646CFF?style=flat-square&logo=vite&logoColor=white)](https://vite.dev/)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen?style=flat-square)](CONTRIBUTING.md)

</div>

---

## About

Kosmika is a desktop app for horary astrology and personal transits. Enter the date, time and city of a question to cast a horary chart and examine planetary positions, aspects, dignities and receptions.

**New in 0.2.0:** Create a birth profile to see when transiting planets form aspects to your natal chart over the course of a year. The calendar opens in a separate tab, so you can switch back to your horary chart without losing your place.

All calculations are performed by the app's own Go engine. Ephemeris data, time zones and the city database are bundled, so chart calculations and city search work offline once the required operating-system web runtime is installed. No account is needed.


### Creating a horary chart

<p align="center">
  <img src="docs/screenshots/create-horary-chart.gif"
       alt="Creating a horary chart" width="820" />
</p>

### Creating a personal transit calendar

<p align="center">
  <img src="docs/screenshots/create-transit-calendar.gif"
       alt="Creating a personal transit calendar" width="820" />
</p>

## Features

**Chart**
- Chart wheel with a degree scale, zodiac signs, planet glyphs and aspect lines
- Koch houses, chart angles (ASC, MC, DSC, IC), house rulers
- Retrograde state and speed for every body

**What is calculated**
- Sun and planets from Mercury to Neptune — VSOP87 theory
- Moon — Jean Meeus' lunar theory
- Pluto and Chiron — from orbital elements
- Lunar nodes, Black Moon Lilith, Part of Fortune and Part of Spirit
- Nutation, sidereal time, ΔT, leap seconds and IERS Earth rotation data

**Horary analysis**
- Aspects with orbs, applying and separating
- Perfection between significators
- Overview shows exact aspects between the seven traditional planets. Jupiter–Saturn spans six calendar months before and after the chart. Other pairs are limited to the faster planet’s current passage through its sign, in traditional order (Moon, Mercury, Venus, Sun, Mars, Jupiter, Saturn). For example, Moon–Jupiter follows the Moon, Mars–Saturn follows Mars. Times are local; angular distance at chart time is marked − for past and + for future.
- Essential dignities (Egyptian terms) and mutual receptions
- Derived houses

**Personal transit calendar**
- Save multiple birth profiles and set the calendar time zone independently of the birth time zone
- Browse a month or a full year in three modes: **All in period**, **Exact** and **Active now**
- See when each transit starts and ends, its exact passes and other aspects in orb on the same day
- Adjust orbs and filter by transiting planet, natal object or aspect. The transiting Moon is hidden by default
- Copy a selection, a month or a full year as brief or detailed text

**App**
- Store charts, profiles and calendars locally in SQLite. Previously saved horary charts are imported automatically
- Search over ~238,000 populated places with time zones
- Light native window built on [Wails](https://wails.io/), no Electron
- English and Russian interface

## Installation

Ready-made builds are on the [Releases](https://github.com/xydojhuk/Kosmika/releases) page.

On Windows, Microsoft Edge WebView2 Runtime is required. It is normally present on Windows 11 and many Windows 10 installations; if it is missing, Wails offers to download and install it from Microsoft, which requires an internet connection. On Linux, the application requires GTK 3 and WebKit2GTK 4.1 runtime libraries. The macOS app bundle in the initial release is not code-signed or notarized, so macOS may require you to approve it manually on first launch.

### Updates

Extract the ZIP into a writable directory. On macOS, move the entire `Kosmika.app` bundle. The first release (`v0.1.0`) does not include the updater and must be upgraded manually.

Open **Settings → Check for updates** to query GitHub Releases for the latest stable version and release notes. Save your work before choosing **Update now**. Downloads can be cancelled before verification. Kosmika verifies SHA-256, installs the update and restarts automatically. On Windows the installer requires Windows PowerShell.

### Build from source

You need [Go](https://go.dev/dl/) 1.26.0, [Node.js](https://nodejs.org/) 22 LTS and the [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
```

Install frontend dependencies and build the embedded UI:

```bash
cd frontend
npm ci
npm run build
cd ..
```

Run and build:

```bash
wails dev      # run in development mode
wails build    # the program appears in build/bin/
```

If something doesn't start, `wails doctor` shows what is missing on your system.

Engine and application checks (run after building the frontend):

```bash
go vet ./...
go test ./...
```

## Project structure

```
main.go, app.go     entry point and methods exposed to the interface
assets/             built-in data: cities, Earth rotation parameters
astro/              calculation engine
  ephemeris/          planets, Moon, nutation, nodes, Lilith
  houses/             houses and chart angles
  aspects/            aspects and perfection
  dignity/            dignities and rulers
  horary/             Moon's aspects, receptions
  transits/           natal positions and annual transit calculations
  timescale/ eop/     time scales and IERS data
  api/                layer between the engine and the interface
frontend/           React + TypeScript interface
internal/storage/   local SQLite storage for charts, profiles and calendars
docs/               screenshots and animated demos
```

## Contributing

Bug reports, ideas, translations and code are all welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for details and the [Code of Conduct](CODE_OF_CONDUCT.md) for house rules. To report a vulnerability, follow [SECURITY.md](SECURITY.md).

## License

The code is released under the [MIT](LICENSE) license. Built-in data has its own terms, listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Sources

- P. Bretagnon, G. Francou — VSOP87 theory
- Jean Meeus — *Astronomical Algorithms*
- IERS — nutation tables and Earth rotation parameters
