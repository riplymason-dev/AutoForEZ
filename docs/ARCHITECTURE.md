# Architecture

```
cmd/autoforez        entry point: starts the server, opens the app window; -cli for batch mode
core/                image algorithm (no UI, no OS code)
  detect.go          segmentation, rectangle fitting, splitting of touching photos
  extract.go         public API: Detect, Extract, Load, Save, Preview; warp + border trimming
internal/server      local HTTP server (127.0.0.1, random port, secret token in the URL)
  web/               the UI: index.html, style.css, app.js (no dependencies, works offline)
internal/platform    Windows specifics: folder/file dialogs (PowerShell), Edge/Chrome --app window, Explorer
```

## How the window works
AUTOFOREZ starts an HTTP server on `127.0.0.1:<random port>` and opens Edge (or Chrome) in `--app` mode with a
private profile, so it looks like a normal desktop window. The page pings the server every 2 s; when the window is
closed the pings stop and the process exits. Every URL contains a random token and the `Host` header is checked,
so other websites cannot talk to the server.

## Algorithm (core)
1. Downscale the sheet to 2400 px, estimate the paper colour from the edges (robust when a photo touches the edge).
2. "Content" mask = pixels that differ from paper by more than `thresh`; open, fill holes.
3. Each connected component is fitted with a minimum-area rectangle, tightened by coverage.
4. Touching photos: search straight valleys in the mask profile (angles ±8°, 0.5° step) and split recursively.
5. Very pale photos without a content seed are found with a softer threshold.
6. Each rectangle is warped upright (bilinear), then uniform bands (paper, white border) are trimmed from every side.

Known limits: photos pressed together with no gap, or overlapping, cannot be separated; use the frame editor.

## Versioning
`2.xx` — see `internal/server/server.go` (`Version`).
