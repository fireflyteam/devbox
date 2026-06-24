# DevBox

A self-hosted, developer-oriented cloud storage and collaboration platform.

## Features (MVP)

- Dropbox-style sync across web, desktop, and mobile
- `.gitignore`-aware storage and sync
- Built-in Monaco code editor
- File and line-level comments / review flags
- Version history and restore
- Team workspaces with role-based access

## Tech Stack

- **Backend:** Go + Echo v5 + PostgreSQL + MinIO
- **Web:** Next.js 16 + React + TypeScript + Tailwind CSS + Monaco Editor
- **Desktop:** Wails v2
- **Mobile:** React Native with Expo

## Quick Start

```bash
cp .env.example .env
docker compose up --build
```

- Web app: http://localhost:3000
- API: http://localhost:8080
- MinIO Console: http://localhost:9001 (default: minioadmin / minioadmin)

## Development Commands

```bash
make up      # start services
make build   # rebuild and start
make down    # stop services
make logs    # follow logs
make test    # run backend tests
```

## Backend API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/auth/register` | Register a new user |
| POST | `/api/auth/login` | Sign in |
| GET | `/api/me` | Current user |
| GET | `/api/organizations` | List user organizations |
| GET | `/api/workspaces` | List workspaces |
| POST | `/api/workspaces` | Create workspace |
| GET | `/api/workspaces/:id/items` | List files/folders |
| POST | `/api/workspaces/:id/items` | Create folder |
| POST | `/api/workspaces/:id/upload` | Upload file |
| GET | `/api/items/:id/download` | Download file |
| GET | `/api/items/:id/versions` | List file versions |
| GET | `/api/items/:id/versions/:version_id/download` | Download specific version |
| POST | `/api/items/:id/versions/:version_id/restore` | Restore a version |
| GET | `/api/items/:id/manifest` | Get file chunk manifest |
| GET | `/api/chunks/:hash` | Download a chunk |
| POST | `/api/sync/diff` | Compute sync diff |
| GET | `/api/items/:id` | Get file metadata |
| GET | `/api/items/:id/content` | Get file content as text |
| PUT | `/api/items/:id/content` | Save file content |
| GET | `/api/items/:id/comments` | List comments |
| POST | `/api/items/:id/comments` | Add comment |
| PATCH | `/api/comments/:id` | Update comment |
| DELETE | `/api/comments/:id` | Delete comment |
| GET | `/api/events` | SSE real-time events |
| GET | `/api/ws` | WebSocket live rooms |
| GET | `/api/organizations/:id/members` | List organization members |
| POST | `/api/organizations/:id/members` | Invite member by email |
| DELETE | `/api/organizations/:id/members/:user_id` | Remove member |
| GET | `/api/items/:id/shares` | List share links |
| POST | `/api/items/:id/shares` | Create share link |
| DELETE | `/api/shares/:link_id` | Delete share link |
| GET | `/share/:token` | Access shared item |
| GET | `/share/:token/download` | Download shared file |

## Desktop Client

The desktop sync client is in `desktop/`. It requires **webkit2gtk-4.0** (Linux), **WebKit** (macOS), or **WebView2** (Windows) to build the GUI.

### Build the GUI

```bash
cd desktop
wails build
```

### Run the sync CLI (headless test harness)

```bash
cd desktop
go run ./cmd/sync -email=user@example.com -password=secret -workspace=uuid -folder=/path/to/sync
```

## Phase 1 Features

- Content-defined chunking (FastCDC) with content-addressable storage
- Desktop sync engine with `fsnotify` folder watching
- Bidirectional sync with conflict file creation
- Client-side `.gitignore` filtering
- File version history and restore in the web UI

## Phase 2 Features

- Monaco code editor with syntax highlighting
- Side-by-side diff viewer for file versions
- File/line-level comments with open/resolved status
- Real-time SSE events for file changes and comments

## Phase 3 Features

- RBAC: viewer / editor / admin / owner roles enforced on APIs
- Workspace member invitations by email
- Public share links for files and folders
- WebSocket rooms for live comments and presence
- React Native Expo mobile app (login, browse, view files, comments)

## Mobile App

```bash
cd mobile
npm run android   # or ios / web
```

## License

Apache-2.0
