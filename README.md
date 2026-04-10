# drakon-web

A lightweight Go HTTP server that serves [DrakonHub Desktop](https://github.com/stepan-mitkin/drakonhub_desktop)'s
JavaScript/CSS/HTML as a web app accessible from any browser.

Diagrams are stored both in the browser's IndexedDB (for the app's native
operation) and on the server filesystem (for persistence and agent access).

## Quick start

```bash
go build -o drakon-web .
./dw-start -data ~/path/to/drakon-files
# Open http://localhost:8340 in your browser
```

Or manually:

```bash
./drakon-web -addr :8340 -data ~/path/to/drakon-files
```

## How it works

DrakonHub Desktop is an Electron app whose renderer is a self-contained
browser application.  The `standalone.js` module stores diagrams in
IndexedDB using filenames as keys.  This project:

1. **Serves the unmodified DrakonHub static assets** under `/static/`
   (and `/src/static/` for compatibility with `client_config.js` paths).

2. **`bridge.js`** runs before the app starts.  It fetches `.drakon`
   files from the server via `/api/list` + `/api/open`, writes them
   into IndexedDB, then dynamically loads `local.js` to boot the app.
   After the app is running, it listens on the `BroadcastChannel` for
   save events and syncs changes back to the server via `/api/save`.

3. **REST API** for agent/programmatic access to diagrams on disk:

| Endpoint | Method | Description |
|---|---|---|
| `/api/list?dir=` | GET | List `.drakon` files in a directory |
| `/api/open?path=` | GET | Read a diagram file |
| `/api/save` | POST | Write diagram JSON to disk |
| `/api/export-png` | POST | Decode base64 PNG, write to disk |
| `/api/recent` | GET/POST | Read/write recent files list |
| `/api/settings` | GET/POST | Read/write user settings |
| `/api/create` | POST | Create a new minimal diagram |
| `/api/rename` | POST | Rename a diagram file |
| `/api/find?name=` | GET | Search for a diagram by name |

## File layout

```
drakon-web/
├── main.go        Go HTTP server (~330 lines)
├── bridge.js      Server ↔ IndexedDB sync (~160 lines)
├── index.html     Modified from drakonhub.html
├── dw-start       Launch script (detached, with logging)
├── static/        Unmodified DrakonHub assets (DO NOT EDIT)
│   ├── js/        Application JavaScript
│   ├── libs/      Third-party libraries
│   ├── styles/    CSS
│   ├── fonts/     Web fonts
│   ├── images/    Icons
│   └── strings/   i18n translations
└── go.mod
```

## Flags

- `-addr :8340` — listen address (default `:8340`)
- `-data .` — directory for `.drakon` files (default `.`)

All file operations are restricted to the `-data` directory.

## License

The DrakonHub Desktop assets in `static/` are from
[drakonhub_desktop](https://github.com/stepan-mitkin/drakonhub_desktop)
by Stepan Mitkin.  The Go server and bridge code are AI-generated.
