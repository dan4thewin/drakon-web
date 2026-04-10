# drakon-web

A lightweight Go HTTP server that serves [DrakonHub Desktop](https://github.com/stepan-mitkin/drakonhub_desktop)'s
JavaScript/CSS/HTML as a web app accessible from any browser.

Diagrams are stored both in the browser's IndexedDB (for the app's native
operation) and on the server filesystem (for persistence and agent access).

## Prerequisites

- **Go 1.21+** — https://go.dev/dl/
- **mk** (Plan 9 make) — a simpler alternative to GNU make, used as the build system.
  Install the Go port: `go install github.com/dcjones/mk@latest`
- **Node.js** — only needed to run the JS test harness (`test_drakon_format.js`)

## Quick start

```bash
# Fetch DrakonHub Desktop static assets (one-time setup)
mk setup

go build -o drakon-web .

# Serve all .drakon files in a directory
./drakon-web -data ~/path/to/drakon-files

# Serve a single file (data dir = file's parent)
./drakon-web ~/path/to/diagram.drakon

# Open http://localhost:8340 in your browser
```

## Validation

The server validates `.drakon` files at three points:

- **On save** (`/api/save`): rejects invalid charts with `{ok:false, errors:[...]}`
  rather than writing bad JSON to disk
- **On load** (`/api/open`): warns in server log but still serves the file
  so the editor can be used for manual repair
- **CLI** (`-validate`): validates files without starting the server

```bash
# Validate one or more files
./drakon-web -validate *.drakon

# Exit code 0 = all valid, 1 = errors found
./drakon-web -validate ConserveD.drakon safebash.drakon
  OK: ConserveD.drakon
  OK: safebash.drakon
```

Validation rules are derived from `drakon_canvas.js` source analysis
(the editor's actual parsing/layout engine). See `DRAKON-FORMAT.md`
for the full specification.

## How it works

DrakonHub Desktop is an Electron app whose renderer is a self-contained
browser application.  The `standalone.js` module stores diagrams in
IndexedDB using filenames as keys.  This project:

1. **Serves the unmodified DrakonHub static assets** under `/static/`
   (and `/src/static/` for compatibility with `client_config.js` paths).

2. **`bridge.js`** runs before the app starts.  It fetches `.drakon`
   files from the server via `/api/list` + `/api/open`, writes them
   into IndexedDB, then dynamically loads `local.js` to boot the app.
   After the app is running, it intercepts IndexedDB writes and syncs
   changes back to the server via `/api/save`.

3. **REST API** for agent/programmatic access to diagrams on disk:

| Endpoint | Method | Description |
|---|---|---|
| `/api/list?dir=` | GET | List `.drakon` files in a directory |
| `/api/open?path=` | GET | Read a diagram file (validates on load) |
| `/api/save` | POST | Write diagram JSON to disk (validates before write) |
| `/api/export-png` | POST | Decode base64 PNG, write to disk |
| `/api/recent` | GET/POST | Read/write recent files list |
| `/api/settings` | GET/POST | Read/write user settings |
| `/api/create` | POST | Create a new minimal diagram |
| `/api/rename` | POST | Rename a diagram file |
| `/api/find?name=` | GET | Search for a diagram by name |

## Agent workflow

An AI agent can generate `.drakon` charts programmatically:

1. Read `DRAKON-FORMAT.md` for the file format specification
2. Use `template.drakon` as a starting point (has house styling)
3. Write `.drakon` JSON to disk
4. Run `./drakon-web -validate file.drakon` to check for errors
5. Open in browser to verify layout, export PNG if needed

The validation library (`internal/drakon`) catches the errors that would
crash the frontend — missing `two` on questions, loopbegin without
loopend, broken target references, etc.

## File layout

```
drakon-web/
├── main.go                 Entry point: server + validate CLI
├── internal/
│   ├── drakon/
│   │   ├── validate.go     .drakon format validation library
│   │   └── validate_test.go
│   └── server/
│       ├── server.go       HTTP server + REST API
│       └── server_test.go
├── bridge.js               Server ↔ IndexedDB sync
├── index.html              Modified from drakonhub.html
├── dw-start                Launch script (detached, with logging)
├── DRAKON-FORMAT.md        File format specification
├── test_drakon_format.js   JS test harness (43 tests)
├── *.drakon                Example charts
├── static/                 DrakonHub assets (fetched via mk setup, NOT in git)
│   ├── js/                 Application JavaScript
│   ├── libs/               Third-party libraries
│   ├── styles/             CSS
│   ├── fonts/              Web fonts
│   ├── images/             Icons
│   └── strings/            i18n translations
├── mkfile                  Plan 9 mk build system
└── go.mod
```

## Flags

```
Usage: drakon-web [flags] [file...]

Modes:
  drakon-web -data dir          Serve all .drakon files in dir
  drakon-web file.drakon        Serve file (data dir = file's parent)
  drakon-web -validate *.drakon Validate files and exit

Flags:
  -addr string    listen address (default ":8340")
  -data string    directory for .drakon files
  -validate       validate files and exit (no server)
```

All file operations are restricted to the `-data` directory.

## License

The DrakonHub Desktop assets (fetched by `mk setup`) are from
[drakonhub_desktop](https://github.com/stepan-mitkin/drakonhub_desktop)
by Stepan Mitkin and are not redistributed in this repository.
The Go server, bridge code, validation library, format specification,
and charts are AI-generated (Claude Opus 4.6 via Goose).
