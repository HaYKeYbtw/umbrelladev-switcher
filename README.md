<p align="center">
  <img alt="UMBRELLADEV" src="/other/img/umbrella/Banner.png">
</p>

<p align="center">
  <img alt="Downloads" src="https://img.shields.io/github/downloads/haykeybtw/umbrelladev-switcher/total?logo=GitHub&style=flat-square&color=860f22">
  <img alt="Latest release" src="https://img.shields.io/github/v/release/haykeybtw/umbrelladev-switcher?style=flat-square&color=860f22">
  <img alt="Last commit" src="https://img.shields.io/github/last-commit/haykeybtw/umbrelladev-switcher?logo=GitHub&style=flat-square&color=860f22">
  <img alt="License" src="https://img.shields.io/badge/license-GPL--3.0-860f22?style=flat-square">
</p>

<p align="center">
  <a href="https://github.com/haykeybtw/umbrelladev-switcher/releases/latest"><img alt="Download" src="/other/img/umbrella/Download.png" height="56"></a>
</p>

**A fast account switcher for Steam, Battle.net, Epic Games, Riot, Ubisoft Connect, EA and more, in the Umbrella look.**

It swaps the files and registry values that point to the last logged-in account while the platform is closed. No passwords are needed or stored for that.

**Note:** Not made for cheating. It only changes accounts. Use it as you see fit and at your own responsibility.

## Features

- **Umbrella look**: dark panels, accent stripe, square checkboxes, compact dropdowns, plus a full theme system
- **Title bar with tabs**: Home, one tab per platform with its launcher icon, and Settings
- **Search in every tab**: a small search button that slides out when clicked
- **Accent colour picker** with saturation box, hue strip and an **RGB cycle** mode
- **Steam Guard**: codes, trade and market confirmations, maFile import and export, and import of a whole Steam Desktop Authenticator `maFiles` folder at once
- **Streamer mode**, **tray switching** and desktop shortcuts for quick switching

## Screenshots

> Design previews of the UMBRELLADEV look. The app itself can differ in details.

<h4>Home</h4>
<img alt="Home with all platforms" src="/other/img/umbrella/home.png" width="773">

<h4>Steam accounts</h4>
<img alt="Steam account switcher" src="/other/img/umbrella/steam.png" width="773">

<h4>Settings and accent colour</h4>
<img alt="Settings" src="/other/img/umbrella/settings.png" width="773">

<h4>Steam Guard, context menu and notifications</h4>
<img alt="Steam Guard code and context menu" src="/other/img/umbrella/steam-guard.png" width="773">

## Installation

1. Download the installer from the [latest release](https://github.com/haykeybtw/umbrelladev-switcher/releases/latest).
2. Run it. The app starts when the install is done.

For a portable copy, download the `.exe` from the release and run it directly.

## Steam Guard

The optional Steam Guard feature keeps authenticator secrets in an encrypted vault and talks to Steam's mobile endpoints for codes and confirmations. Read the [Steam Guard guide](docs/steam-guard.md) before turning it on.

To bring over accounts from Steam Desktop Authenticator: **Steam Guard → Import → SDA folder…** and pick SDA's `maFiles` folder. Encrypted SDA folders ask for the SDA password.

## Building from source

Needs Go 1.27.3+, Node.js 24, pnpm 11.0.8 and Wails CLI 3.1.0.

```sh
cd frontend && pnpm install && cd ..
wails3 dev                    # run with live reload
wails3 task windows:build     # release build
```

Releases are built by GitHub Actions from a `vX.Y.Z` tag. See [RELEASING.md](RELEASING.md).

## Platforms

Albion Online, Battle.net, Discord (+ PTB & Canary), Epic Games, EA app, Escape from Tarkov, GeForce Now, GOG Galaxy, Genshin Impact, Honkai: Star Rail, Magic Arena, OBS Studio, Oculus, PS Remote Play, Riot Games (Valorant, League), Rockstar, Steam, Ubisoft Connect and more. How each one is switched is defined in [Platforms.json](Platforms.json).

## License

[GNU GPL v3.0](LICENSE). See also [NOTICE](NOTICE), the [Privacy Policy](PRIVACY) and the [Disclaimer](DISCLAIMER.md).
