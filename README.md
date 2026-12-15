<p align="center"><img src="assets/logo.jpg" width="360" alt="AUTOforEZ"></p>

# AUTOFOREZ

**RU** — Программа для Windows 10/11: находит каждое фото на отсканированном листе, выравнивает, срезает белую рамку
и сохраняет отдельными файлами. Работает офлайн. Разработчик: **ARTEZ WEB Custom**.

**EN** — Windows 10/11 app that finds every photo on a scanned sheet, straightens it, trims the white border and saves
each one as a separate file. Works offline. Developer: **ARTEZ WEB Custom**.

## Features / Возможности
- Auto-detect photos at any angle, colour or B/W, pale or dark / поиск фото под любым наклоном
- Splits photos lying ~1 mm apart / разделяет фото при зазоре от ~1 мм
- Trims the white border to the inner edge of the picture / обрезка по внутренней границе
- Frame editor: drag corners, add or delete frames / ручная правка рамок
- JPG, PNG, TIFF; batch processing; RU/EN; dark and light theme

Repository: https://github.com/riplymason-dev/AutoForEZ

## Build / Сборка
Install [Go](https://go.dev/dl/) 1.22+, then run `build.bat` (or `go build -ldflags "-H windowsgui -s -w" -o AUTOFOREZ-2.04.exe ./cmd/autoforez`; build.bat names the file with the current version).
A ready `AUTOFOREZ.exe` is built by GitHub Actions on every push (Actions → build → artifact; a new `Version` in code publishes a release automatically).

Console mode: `go build -o autoforez-cli.exe ./cmd/autoforez` then `autoforez-cli.exe -cli "C:\scans"`.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). License: MIT © 2026 ARTEZ WEB Custom.
