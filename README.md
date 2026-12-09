# Laravel Go Starter

This project

- provides a full-stack starter application built with [Laravel for Go](https://laravel.com/go/docs) and an [Inertia](https://inertiajs.com/) + React + TypeScript + Tailwind CSS frontend,
- provides user roles with permissions (`users`, `user_roles` and the join table `user_user_roles`),
- provides German and English translations of the frontend with a language switcher (default locale `de`),
- and is the base for further features, which will be listed here.

## Usage of the CLI commands

Run `go run . <command>` (or `laravel <command>` if the [Laravel CLI](https://laravel.com/go/docs/installation) is installed, or `./app <command>` with the built binary).
Use the `--help` option for more details and `list` to see all available commands.

Scheduled tasks are defined in `commands/schedule.go`, so only `./app schedule:run` must be called every minute by the system cron.

### Administration

- `go run . migrate` runs the pending migrations, `go run . migrate:status` lists them, `go run . migrate:fresh` drops all tables and runs every migration again.
- `go run . db:seed` seeds the database.
- `go run . key:generate` generates the application key.
- `go run . route:list` lists the registered routes.
- `go run . cache:clear` clears the application cache.
- `go run . down` / `go run . up` puts the application into / out of maintenance mode.

### Queue and scheduler

- `go run . queue:work` processes jobs on the queue.
- `go run . queue:failed` lists failed jobs, `go run . queue:retry` retries them.
- `go run . schedule:list` lists the scheduled tasks, `go run . schedule:run` runs the due ones.

### Translations

- `go run . lang:sync` (alias `translate`) synchronizes the language files in `resources/js/lang` with the texts used in the frontend (`t('...')` and `i18nKey`): it adds missing texts (to `en.json` with the text itself, to the other languages with an empty value) and removes texts that are no longer used.
  With `--check` it only lists the differences and fails if there are any, without changing the files (used by the CI pipeline).

## Development

### Requirements

To get started, you need to install the following software:

- [Go](https://go.dev/) 1.27 or newer,
- a relational database such as [MariaDB](https://mariadb.org/) / [MySQL](https://www.mysql.com/),
- npm included in [Node.js](https://nodejs.org/en) (`^22.18.0`, `^24.11.0` or `>=26.0.0`) to manage CSS and JavaScript dependencies and run the build,
- [golangci-lint](https://golangci-lint.run/) 2.x for the Go code style check.

### Used technologies

- [Laravel for Go](https://laravel.com/go/docs) framework (`go.laravel.com`)
- [Inertia](https://inertiajs.com/) to build the frontend with React without a separate API
- [React](https://react.dev/) with [TypeScript](https://www.typescriptlang.org/) for the pages in `resources/js/pages`
- [Tailwind CSS](https://tailwindcss.com/) for styling
- [i18next](https://www.i18next.com/) with [react-i18next](https://react.i18next.com/) for translations
- [vgpu](https://www.npmjs.com/package/vgpu) for the WebGPU (WGSL) background of the welcome page

### How to develop

To setup/update your development environment:

- Run `go mod download` to install the dependencies for Go.
- Run `npm install` to install the dependencies for CSS and JavaScript.
- Create/update the `.env` configuration if necessary (see [Configuration](#configuration) below) and run `go run . key:generate` for a new installation.
- Run `go run . migrate` to migrate the database to the latest version.
- Use `npm run dev` to start the development server. It runs the Go server and the queue worker with [Air](https://github.com/air-verse/air) (live reload, cp. `.air.toml`) and the Vite dev server in parallel.
- Run `go test ./...` to execute all tests (filter by name, e.g. `go test ./tests/feature -run LangSync`). Tests use in-memory drivers for cache, session and queue (cp. `tests/tests.go`) and a separate test database named after `DATABASE_URL`.

For development, we use

- [Air](https://github.com/air-verse/air) for live reloading the Go server and the queue worker
- [golangci-lint](https://golangci-lint.run/) for the Go code style check (with gofmt, gofumpt, goimports and golines as formatters)
- [go vet](https://pkg.go.dev/cmd/vet) for static analysis of the Go code
- the Go [`testing`](https://pkg.go.dev/testing) package with Laravel's `laraveltest` for feature tests
- [TypeScript](https://www.typescriptlang.org/) (`tsc`) for type checking the frontend
- [Vite+](https://viteplus.dev/guide) with the [Laravel plugin](https://github.com/laravel/vite-plugin) for compiling assets, linting and formatting the frontend

### Code Style

Run the following before every commit:

- `golangci-lint run` to check the Go code, `golangci-lint run --fix` to fix violations (cp. `.golangci.yml`).
- `go vet ./...` to check the Go code for suspicious constructs.
- `npm run check` to check the frontend code, `npm run check:fix` to fix violations (cp. `lint` and `fmt` in `vite.config.ts`).
- `npm run types:check` to check the TypeScript types.

Rules:

- Go code MUST pass `golangci-lint` with all linters enabled except those disabled in `.golangci.yml` (each with a reason).
- Go code MUST be formatted with gofumpt and goimports, lines SHOULD NOT exceed 150 characters.
- Go code SHOULD follow [Effective Go](https://go.dev/doc/effective_go) and the conventions in `AGENTS.md` (lean resource handlers, no speculative abstractions).
- TypeScript code MUST pass `vp check` without warnings, lines SHOULD NOT exceed 120 characters.

Any texts in the code MUST be in English. Texts shown to users MUST be wrapped in `t('...')` with the English text itself as the key (e.g. `t('This is an error')`), English is the fallback for all other languages.
Use `go run . lang:sync` to update the language files and fill in the empty translations.

- Keys MUST be literal strings, so `lang:sync` can find them (no `` t(`status.${x}`) ``, write out each text instead).
- Placeholders use the i18next syntax: `t('Hello {{name}}', { name })`.
- Changing an English text changes its key, so its translations have to be done again.

### CI pipeline

The GitHub Actions workflow `.github/workflows/ci.yml` runs on every push to `main`, on tags `v*` and on pull requests. A new push to the same branch cancels the running pipeline.

1. **docker image**: builds the toolchain image from `docker_ci/Dockerfile` (Go, Node.js, golangci-lint) and pushes it to the GitHub Container Registry as `ghcr.io/<owner>/<repo>-build:<branch>`. All other jobs run in this image.
2. **build**: `go build` and `npm run build`.
3. **verify** (in parallel):
   - **code style**: `golangci-lint run`, `go vet ./...`, `npm run types:check` and `npm run check`,
   - **tests**: `go test -race ./...` against a MySQL service container,
   - **translations**: `go run . lang:sync --check` fails if the language files don't match the texts used in the code.

To block merging when the pipeline fails, require the status checks of these jobs for `main` in the repository settings (Settings → Rules or Branches).

### How to deploy

Using Docker:

- Build the image from the repository root with `docker build -f docker_deploy/Dockerfile -t app .` (it builds the assets, the binary and an Ubuntu runtime image).
- The container listens on port `7000` over plain HTTP. Put a reverse proxy (e.g. Traefik, nginx, Caddy) in front of it that terminates HTTPS and forwards to the container.
- Pass the configuration as environment variables, at least `APP_KEY`, `APP_URL=https://...` (only requests for its host are answered), `DATABASE_URL` and `TRUSTED_PROXIES` (the proxy's network, so the app sees the visitor's IP and that HTTPS was used).
- Run `docker run --rm --env-file .env app migrate --force` before starting the new version.
- Run the same image with `queue:work` as command for the queue worker, and `schedule:run` every minute (or one container with `schedule:work`).
- Mount a volume at `/app/storage` if local uploads or file logs must survive a redeploy.

Manually:

- Checkout the latest tag in Git.
- Run `npm ci` and `npm run build` to build production files (or `npm run build:ssr` for server-side rendering with `INERTIA_SSR=true`).
- Run `go build -o app .` to build the binary (set `GOOS` and `GOARCH` when building for another system, e.g. `GOOS=linux GOARCH=amd64`). The views are embedded into the binary.
- Upload the binary together with `public/` and `storage/` (and `bootstrap/ssr/` when using SSR) to the production system.
- Create/update the `.env` configuration if necessary (see [Configuration](#configuration) below), generate a separate key with `./app key:generate --show`.
- Run `./app migrate --force` to migrate the database to the latest version.
- Start `./app` (the server) and `./app queue:work` (the queue worker) under a process manager such as systemd. After replacing the binary, restart the server and run `./app queue:restart`.
- Set up a cronjob running `./app schedule:run` every minute.

See the [deployment guide](https://laravel.com/go/docs/deployment) for details.

## Configuration

Configuration options are available using `.env` (cp. sample file `.env.example`).

To establish the database connection, set the following variable:

- `DATABASE_URL`, e.g. `mysql://user:password@127.0.0.1:3306/database` for MySQL or `mariadb://...` for MariaDB (the application registers the MySQL driver in `bootstrap/app.go`).

Other important variables:

- `APP_URL` is the URL of the installation, `APP_KEY` the application key, `APP_ENV` and `APP_DEBUG` the environment (`APP_DEBUG` MUST be `false` in production).
- `SERVER_HOST` and `SERVER_PORT` define where the server listens (default `127.0.0.1:8000`, the Docker image uses `0.0.0.0:7000`). The server only speaks HTTP; HTTPS is terminated by a reverse proxy.
- `TRUSTED_PROXIES` lists the reverse proxies (comma-separated IPs or networks, or `*`) whose `X-Forwarded-*` headers are trusted, so generated URLs use `https://` and `r.IP()` is the visitor's address.
- `SESSION_DRIVER`, `CACHE_STORE` and `QUEUE_CONNECTION` select the backends for sessions, cache and queue (default `database`).
- `MAIL_MAILER` and the corresponding `MAIL_*` variables configure sending e-mails.
- `INERTIA_SSR=true` enables server-side rendering.

## License

This project is open-sourced software licensed under the [MIT license](LICENSE).
