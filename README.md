# Lanes

A realtime collaborative Kanban board built on [Laravel Go](https://github.com/laravel/go).
Cards move between lanes and everyone on the board sees it happen.
It ships as **one file**: `./lanes up` starts the web server, the WebSocket
server, a queue worker and the scheduler, with the frontend built in.

![Ada's board with Bob's live cursor, coloured labels and the activity feed](.github/images/board.png)

## What it does

| Feature | Built with |
|---|---|
| Boards, columns and cards with drag and drop, as owner, editor or viewer | Models, validation, `auth.Ability`, Inertia v3 + React 19 |
| Live updates in every open tab, "who's here" avatars and live cursors | Broadcast events, Inertia live props, presence channels (Reverb) |
| Invite people by email; they sign up through the link and land on the board | Mail, signed URLs, a durable **workflow** that waits up to 7 days for an answer |
| Boards nobody touches for 30 days archive themselves (restore any time) | A workflow per board that sleeps until it's time to check again |
| A daily email of what other people changed on your boards | The scheduler and queued mail |
| Export a board as JSON and CSV, with download links that expire | A queued job, private storage, signed URLs |
| Coloured card labels, rolled out to one board in four, switchable per board | Feature flags |
| A JSON API with reference docs at `/docs`, generated from the code | [lgo-openapi](https://github.com/Nermin314/lgo-openapi) |

<img src=".github/images/invite.png" width="560" alt="The page an invite email links to: Join “Launch plan”, with an Accept button">

Changes save first and show up for everyone else straight away. A card edited
from a stale copy is refused instead of overwriting someone else's change.
A live update never moves a card out from under someone who's dragging it.

## Run it from one file

```sh
npm ci && npm run build
go build -o lanes .
./lanes up
```

Copy `lanes` to any Linux machine (`GOOS=linux GOARCH=arm64` works too) and run
`./lanes up` in an empty directory. On first start it unpacks the frontend into
`public/`, creates `storage/`, writes `.env` with new secrets, and migrates an
SQLite database. Then it runs four processes from the same binary and restarts
any that exit:

```
[up] running serve, queue:work, schedule:work, reverb:start (Ctrl+C stops everything)
[serve] Server running at `http://127.0.0.1:8000`.
[reverb:start] Reverb running at `ws://127.0.0.1:8080`.
```

It's one file and one command, but not one process: Laravel Go runs each of
these as its own command, and `up` supervises them. Ctrl+C or SIGTERM stops all
four.

### Configuration

Edit `.env` next to the binary. The settings that matter most:

| Setting | Default | Notes |
|---|---|---|
| `APP_URL` | `http://localhost:8000` | In production the app only answers on this host, and links in emails use it |
| `DATABASE_URL` | `sqlite:storage/database.sqlite?_pragma=synchronous(normal)` | Or `postgres://user:pass@host/db`. `synchronous(normal)` with SQLite's WAL mode is much faster for writes; a power cut can lose the last few writes, but never corrupts the file |
| `SERVER_HOST`, `SERVER_PORT` | `127.0.0.1`, `8000` | |
| `REVERB_HOST`, `REVERB_PORT`, `REVERB_SCHEME` | `localhost`, `8080`, `http` | Where browsers connect for live updates. Behind HTTPS, point these at your public hostname |
| `MAIL_MAILER` | `log` | Emails are written to the log until you set `resend` or `ses` |

Behind a reverse proxy on the same machine (Caddy, nginx, `tailscale serve`),
the app trusts its `X-Forwarded-*` headers, so links stay `https`.

## API

![The generated API reference at /docs](.github/images/docs.png)

Get a token with your email and password, then send it as a bearer token:

```sh
curl -X POST localhost:8000/api/tokens -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"…","name":"my script"}'
curl localhost:8000/api/boards -H "Authorization: Bearer brd_…"
```

The reference at `/docs` is generated from the handlers' code and doc comments
by [lgo-openapi](https://github.com/Nermin314/lgo-openapi), with no annotations.
After changing the API, regenerate it with `go generate ./docs`.

Exports are asynchronous: `POST /api/boards/{board}/exports` answers `202` with a
`Location` to poll, and once the export is ready the response lists a download
link for each file. The links work for an hour, without a token.

## Benchmarks

`bench/run.sh` builds the binary, starts `./lanes up` in a fresh directory,
signs up a user, and runs [k6](https://k6.io) (in Docker) against three
endpoints, each for 20 seconds with 20 virtual users:

| Endpoint | req/s | median | p95 | p99 | errors |
|---|---:|---:|---:|---:|---:|
| `GET /api/boards/{board}` (50 cards) | 1,730 | 9.3 ms | 27.8 ms | 41.2 ms | 0% |
| `POST /api/boards/{board}/cards` | 1,083 | 14.7 ms | 38.0 ms | 75.4 ms | 0% |
| `PATCH /api/boards/{board}/cards/{card}/position` | 1,251 | 13.3 ms | 32.0 ms | 65.1 ms | 0% |

| | |
|---|---|
| Binary (linux/amd64, stripped) | 48.7 MB |
| Cold Go build (empty cache) | 65 s |
| Processes | 5 (`up` + web, queue, scheduler, Reverb) |
| Memory (RSS of all processes), idle → under load | 136 MB → 160 MB |

SQLite, on a small 4-CPU, 2 GB virtual machine that was also running k6, so treat
the numbers as a floor. With Postgres in Docker on the same machine it does
1,067 / 580 / 506 req/s (p95 27 / 46 / 93 ms): every query is now a network
round trip, and Postgres competes for the same four CPUs. Every write also records an activity line and
broadcasts to Reverb. Run it yourself with `bench/run.sh` (or
`bench/run.sh postgres`, which starts Postgres in Docker); it needs Docker, Go
and Node.

## Develop

```sh
cp .env.example .env && go run . key:generate && go run . migrate
npm run dev                 # auto-reloading server + queue worker + Vite
go run . reverb:start       # in another terminal, for live updates
```

For live updates, set these in `.env`: `BROADCAST_CONNECTION=reverb`,
`REVERB_APP_ID=board`, `REVERB_APP_KEY=devkey`, `REVERB_APP_SECRET=devsecret`.

Checks (CI runs the same):

```sh
go vet ./... && go test ./...
npm run types:check && npm run check && npm run build
```

Where things are: `handlers/` (one package per resource), `kanban/` (card logic
shared by the pages and the API), `workflows/` (invites, idle archive), `jobs/`
(digest; exports live in `boardexport/`), `features/` (flags), `selfhost/`
(`./lanes up`), `resources/js/` (React pages), `tests/feature/` (HTTP tests).

## License

MIT
