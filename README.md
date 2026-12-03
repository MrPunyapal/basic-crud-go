# Laravel Go Basic CRUD

An educational companion to [Laravel Basic CRUD for PHP](https://github.com/MrPunyapal/basic-crud), built with the official [Laravel Go framework](https://laravel.com/go). It demonstrates the same post-management workflow using idiomatic Go and Laravel Go's native routing, model, validation, view, storage, session, and testing APIs.

## Features

- Server-rendered post CRUD with soft deletes, categories, tags, rich text, featured status, and publication dates.
- Title search, published-post filtering, allowlisted sorting, and 10-item pagination. Query filters carry through pagination and actions.
- Unique ASCII slugs, active-category checks, tag and date validation, CSRF protection, and localized validation feedback.
- Verified raster image uploads and public image URL import with bounded downloads, redirect and DNS/IP checks, random filenames, and safe replacement cleanup.
- Sanitized rich-text HTML and same-origin image delivery that only serves images attached to active posts.
- Bearer-authenticated JSON API at `/api/posts`, with list, create, show, update, and soft-delete routes.
- English, French, Arabic (RTL), Hindi, and Gujarati interface catalogs with a persistent locale preference.
- SQLite by default and a PostgreSQL driver for deployments and compatibility checks.

## Requirements

- Go 1.27 or newer, as required by the current Laravel Go release.
- Node.js 22.18 or newer (Node 24 recommended) and npm.
- Git.
- The official Laravel CLI is optional for application commands; install it using the [Laravel Go installation guide](https://laravel.com/go/docs/installation).

## Optional Auditor integration

Laravel Auditor for Go is opt-in and intended for development builds. Install the published module and enable the `auditor` build tag to register its commands. The default build omits the Auditor package and commands.

```sh
go get github.com/MrPunyapal/laravel-auditor/packages/go@v0.1.0
go run -tags auditor . list
go run -tags auditor . auditor:install codex
```

The Codex skill installs under `.agents/skills/laravel-auditor-go`. The integration lives in `bootstrap/auditor_enabled.go`; the default build uses `bootstrap/auditor_disabled.go`. Do not enable the `auditor` build tag in production.
## Setup

Clone the repository and install frontend packages:

```sh
git clone https://github.com/MrPunyapal/basic-crud-go.git
cd basic-crud-go
npm ci
```

Create the local environment file and key. SQLite is the default, and its database file is ignored by Git:

```sh
# PowerShell
Copy-Item .env.example .env
go run . key:generate
go run . migrate --force
go run . db:seed database
go run . db:seed demo
```

On Linux or macOS, replace `Copy-Item` with `cp .env.example .env`.

### Run locally

Use two terminals in the project directory. The official Laravel CLI runs Vite, and Laravel Go serves the application:

```sh
# Terminal 1
laravel dev
```

```sh
# Terminal 2
go run . serve
```

Open [http://127.0.0.1:8000/posts](http://127.0.0.1:8000/posts). For a production-style local run, build the assets with `npm run build` and start only `go run . serve`.

The configured health endpoint is `/up`. The public Vite assets are built into `public/build` and excluded from Git.

### PostgreSQL

SQLite is the easiest way to get started. To use PostgreSQL, set `DATABASE_URL` in `.env` to a PostgreSQL connection URL supported by Laravel Go, then run the same migration and seeding commands. The application registers both the official SQLite and PostgreSQL drivers. The local browser workflow is verified against SQLite; PostgreSQL compatibility is exercised in CI where configured.

## API

The API requires a bearer token. Create or rotate a local API user's token with:

```sh
go run . api:token api@example.test
```

The command prints the raw token once. The database stores only its SHA-256 digest. Send the value in an `Authorization: Bearer <token>` header. Example:

```sh
curl -H 'Authorization: Bearer YOUR_TOKEN' \
  -H 'Accept: application/json' \
  'http://127.0.0.1:8000/api/posts?search=Laravel&sortBy=title&direction=asc&page=1'
```

The list response follows Laravel's paginated resource shape: `data`, `links`, and `meta`. Create and update accept JSON or multipart form data. A local raster upload uses the `image` field; a public image URL can be supplied as `image` in JSON or `image_url` in the HTML form. API validation errors return 422, unauthenticated requests return 401, successful creation returns 201, and deletion returns 204.

## Development checks

```sh
go mod tidy
go mod verify
go vet ./...
go test ./...
go test -cover ./...
go build ./...
npm run check
npm run build
```

Run race detection on a supported platform with a C toolchain installed:

```sh
go test -race ./...
```

Run the dependency vulnerability scanner after installing it:

```sh
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

Browser tests use Playwright and Chromium:

```sh
npx playwright install chromium
npm run test:browser
```

To capture the PHP reference screens as well, start the PHP project locally and set `PHP_REFERENCE_URL` to its base URL before running the browser tests. Screenshots from the test run are written under `test-results/browser/screenshots`.

## Architecture and PHP-to-Go mapping

| Laravel PHP concept | Laravel Go implementation |
| --- | --- |
| Resource controller and route model binding | `routing.Router.Resource`, focused handlers, and `model.Builder.FromRoute` |
| Eloquent models and relationships | Struct models and generic `go.laravel.com/model` queries |
| Form Request validation | `web.Request.ValidateInto` with declarative validation rules |
| Blade views and components | `html/template` with embedded view files and small template components |
| Migrations, factories, and seeders | `database/migrations`, `database/factories`, and `database/seeders` |
| Public disk and image accessor | Laravel Go storage disk plus guarded same-origin image handler |
| Sanctum bearer authentication | `auth.Via` with an app-owned token resolver; token digests are stored in the user table |
| Laravel localization files | Embedded JSON catalogs with a locale cookie and document `lang`/`dir` attributes |

Handlers remain in `handlers/posts`; image validation, download policy, storage, and sanitization live in `uploads`. Filters stay as a small allowlisted parser. SQL uniqueness constraints back up request validation so concurrent creates cannot insert duplicate slugs.

## Framework notes and parity

See [docs/feature-parity.md](docs/feature-parity.md) for implementation and verification status, and [docs/framework-feedback.md](docs/framework-feedback.md) for framework coverage observations. The app uses a small locale catalog because the reviewed Laravel Go release does not include a translation catalog package. It uses `auth.Via` because the starter does not provide Sanctum-style personal access tokens.

Laravel Go is evolving; recheck the [official documentation](https://laravel.com/go/docs/installation) when upgrading. The local workflow is verified with SQLite and the official Laravel Go v0.1.0 framework. PostgreSQL and race detection depend on the CI runner's configured services and toolchain.
