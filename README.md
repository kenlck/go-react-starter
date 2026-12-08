# Go + React starter

A local, read-only Projects example. A single Go executable serves the Vite build and a Huma JSON API at the same origin. PostgreSQL stores the projects. The example has no authentication and binds to loopback by default.

## Local development

Install Go 1.25.5 or compatible newer Go, Node.js 22.12+ with npm (tested on Node 24), GNU Make, Bash and Docker with Compose v2. Run from the repository root:

```sh
make setup
make dev
```

Open http://127.0.0.1:5173/projects. Vite reloads React and proxies relative /api requests to Gin on port 3000. Air rebuilds Go on source edits. Ctrl+C stops both watchers. Compose keeps PostgreSQL running with a named volume. Use `docker compose stop db` to stop it and retain records.

The development command starts PostgreSQL and explicitly invokes Goose before starting the watchers. With it running, try the API from another terminal:

```sh
docker compose exec db psql -U starter -d starter -c "INSERT INTO projects (name) VALUES ('Website refresh');"
curl http://127.0.0.1:3000/api/projects
```

A fresh database yields `{"projects":[]}`. Reload the screen after inserting a row. The API orders projects by ID. A failed read displays a retry button.

## Contract and checks

```sh
make generate
./scripts/check-generated.sh
make test
make build
```

The schema command constructs the same Huma routes used by the server without opening a database connection. Hey API reads openapi.json and writes the SDK and TanStack Query helpers under web/src/generated. Commit both outputs with related API changes. The check compares two consecutive generations with the starting files. Tests exercise HTTP routing, missing assets and database errors, then type-check the frontend.

## Run the built executable

```sh
make db
make migrate
export DATABASE_URL='postgres://starter:starter@127.0.0.1:54329/starter?sslmode=disable'
go run ./cmd/migrate status
GIN_MODE=release ./bin/starter
```

Open http://127.0.0.1:3000/projects. The binary includes the frontend and can be moved or run from another directory. Runtime requires PostgreSQL and the connection string. Set LISTEN_ADDR to override the default 127.0.0.1:3000. The server never runs migrations. Apply new SQL migrations with `go run ./cmd/migrate up` from the source checkout. The checked-in Compose credentials are for local development.

The schema is available at /api/openapi.json. Only GET /api/projects exposes project data. Writes, ownership and authentication are outside this milestone.

## License

[MIT](LICENSE)

## Optional login and permissions

In Codex, ask “Use $scaffold-auth to add sign-in and restrict the Projects list to admins.” Describe the access rule your project needs. The [repository skill](.agents/skills/scaffold-auth/SKILL.md) guides implementation on demand. For a working implementation, see the [login and permissions example](https://github.com/kenlck/go-react-starter/tree/examples/auth-permissions).
