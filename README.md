# Board

A realtime collaborative board built on [Laravel Go](https://github.com/laravel/go).
It's a work in progress.

## Run it from one file

```sh
npm ci && npm run build
go build -o board .
./board up          # unpacks assets, writes .env, migrates, then runs:
                    # web server :8000, queue worker, scheduler, Reverb :8080
```

Copy `board` to any Linux box (`GOOS=linux GOARCH=arm64` works too) and run
`./board up` in an empty directory. On first start it creates `public/`,
`storage/`, `.env` with new secrets, and an SQLite database. Ctrl+C or SIGTERM
stops all four processes.

## Develop

```sh
cp .env.example .env && go run . key:generate && go run . migrate
npm run dev         # air-reloaded server + queue worker + Vite
go test ./...
```

## API

Get a token with your account's email and password, then send it as a
bearer token. The reference is at `/docs`, generated from the code by
[lgo-openapi](https://github.com/Nermin314/lgo-openapi).

```sh
curl -X POST localhost:8000/api/tokens -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"…","name":"my script"}'
curl localhost:8000/api/boards -H "Authorization: Bearer brd_…"
```

Regenerate the reference after changing the API: `go generate ./docs`.
