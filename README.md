# Tidepool

Cloud account pool management system.

## Features

- Multi-IDE: Kiro, Qoder, Cursor, Windsurf, Warp
- Cloud account allocation with JWT
- Auto-rotation with daily limits
- HTTP/HTTPS proxy + SSE replay
- Embedded web admin UI
- Zero external deps (SQLite + single binary)

## Quick Start

```bash
go build -o bin/tidepool.exe ./cmd/tidepool
go build -o bin/tidepool-server.exe ./cmd/tidepool-server
./bin/tidepool-server  # :8080, admin/admin123
./bin/tidepool --login
```

## Tech Stack

Go 1.22+ | SQLite WAL | JWT HS256 | bcrypt | Alpine.js + Tailwind

## License

Private
