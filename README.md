# Session login and Projects permissions

This branch implements the [opt-in scaffolding skill](.agents/skills/scaffold-auth/SKILL.md) from the [read-only starter](https://github.com/kenlck/go-react-starter/tree/main). A member can sign in and view their session. An admin can also read Projects. PostgreSQL stores accounts, roles, projects, and sessions.

## Try both roles

Install Go 1.25.5+, Node.js 22.12+ with npm, Bash, GNU Make and Docker with Compose v2. From the repository root:

```sh
git switch examples/auth-permissions
make setup
make db
make migrate
export DATABASE_URL='postgres://starter:starter@127.0.0.1:54329/starter?sslmode=disable'
```

Run the following in Bash. Choose a different password of 12–72 bytes for each account. Only an operator with database access can enroll accounts or grant the admin role.

```bash
for role in member admin; do
  read -rsp "Choose a password for $role: " password
  echo
  printf '%s\n' "$password" | go run ./cmd/account -username "$role" -role "$role"
  unset password
done
docker compose exec db psql -U starter -d starter -c "INSERT INTO projects (name) VALUES ('Website refresh');"
make dev
```

Open http://127.0.0.1:5173/projects. Sign in as `member` to see the access denial. Sign out, then sign in as `admin` to see the sample row. Reload to check that your session persists. Vite proxies relative API requests to Go, and Air reloads the backend. Stop the watchers with Ctrl+C and stop the database with `docker compose stop db`.

## API and browser behavior

| Operation | Anonymous | Member | Admin |
| --- | --- | --- | --- |
| POST /api/login | Valid credentials issue a session | May sign in again | May sign in again |
| GET /api/session | 401 | Own username and role | Own username and role |
| GET /api/projects | 401 | 403 | 200 with project rows |
| POST /api/logout | 401 | Revoke session | Revoke session |

Unsafe requests must include an Origin matching APP_ORIGIN. Browsers supply the header. Use the exact local URL above when running Vite. The server enforces the role on every Projects request. The session cookie is host-only and HttpOnly. HTTPS enables Secure cookies. Plain HTTP development requires a loopback origin and listener. The Go executable never applies migrations on startup.

## Generate, verify and build

```sh
make generate
./scripts/check-generated.sh
make test
make build
python3 scripts/test-auth.py
```

The Python 3 integration test starts and removes a separate PostgreSQL container and exercises the compiled server. It checks enrollment, password failures, role enforcement, expiry, revocation and cookie settings.

OpenAPI generation uses the same Huma routes without opening a database. Hey API produces the React client and TanStack Query helpers. To serve the embedded app after building, stop the development watchers and use the database connection string exported above:

```sh
APP_ORIGIN=http://127.0.0.1:3000 GIN_MODE=release ./bin/starter
```

Open http://127.0.0.1:3000/projects. For a TLS reverse proxy, set APP_ORIGIN to its exact external HTTPS origin and restrict direct access to the backend. The example has no password recovery, MFA, login throttling or automated deletion of expired session records. Before an internet deployment, provide abuse controls, account lifecycle procedures, TLS and operational monitoring.

[MIT license](LICENSE)
