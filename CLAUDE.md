# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

RodriTV is a TV channel aggregator: it ingests feeds from various sources and is meant to broadcast them as a unified IPTV playlist. So far there is the channel CRUD API, the first part of RodriTV Core, which publishes the `.m3u` list, and RodriTV Web to manage the channels (Go 1.27, PostgreSQL via pgx, standard library `net/http` routing).

Product documentation is in Spanish: `docs/main.md` (overview, components, glossary) and `docs/manual.md` (expected behavior, with stable `FEAT-XXXX` identifiers). It describes the target product, so parts of it are not implemented yet: the API does not yet purge `DELETED` channels on startup (FEAT-0004).

## Repository structure and design principles

This is a monorepo that follows [golang-standards/project-layout](https://github.com/golang-standards/project-layout).

- `cmd/<executable>/`: one folder per executable. All its initialization happens there: objects, external connections, servers, etc.
- `web/`: static files (`static/`) and server-side templates (`template/`) of RodriTV Web. `files.go` embeds them and `cmd/web` injects them into the handler. Never put such assets under `internal/`.
- `assets/`: embedded files other than web pages. `assets/video/` holds the notice videos that RodriTV Core broadcasts instead of a signal, already cut into MPEG-TS segments; `files.go` embeds them and `cmd/core` injects them into the broadcasts. `scripts/video/generate.sh` rebuilds them (macOS with ffmpeg).
- `build/<executable>/Dockerfile`: one Dockerfile per executable. The build context is the repository root.
- `internal/<module>/`: one folder per module, and each module corresponds to a concept of the product domain. Modules apply clean architecture and hexagonal (ports and adapters) patterns.
- `scripts/`: database definitions (`scripts/db/`) and install/uninstall scripts.

Code follows the SOLID principles.

`internal/health` (health check handler) and `internal/sqlc` (generated code) are technical packages, not domain modules.

## Commands

```sh
make init     # download modules, install mockgen, regenerate mocks
make mocks    # regenerate gomock mocks (go generate ./...)
make sql      # regenerate internal/sqlc from scripts/db (needs sqlc on PATH)

go build ./...
go vet ./...
go test ./...

# Tests are testify suites: -run picks the suite, -testify.m picks the method
go test ./internal/tvchannels -run TestService
go test ./internal/tvchannels -run TestHandler -testify.m TestAddChannelWithInvalidJson

DATABASE_URL=postgres://... go run ./cmd/api   # listens on :9290
API_URL=http://localhost:9290 go run ./cmd/core   # listens on :9291
API_URL=http://localhost:9290 CORE_URL=http://localhost:9291 go run ./cmd/web    # listens on :9292

make install    # build and start the docker-compose stack: db, api, core, web (asks for a DB password)
make uninstall  # remove the stack AND its data
```

The server pings PostgreSQL at startup and exits if it cannot connect. There is no migration runner: apply `scripts/db/migrations/` by hand (under docker-compose, PostgreSQL runs them only when its data folder is empty). `SERVER_PORT` is read into the config, but the port is hardcoded to 9290.

## Architecture

`cmd/api` is the composition root of the API. It keeps dependencies in package-level vars (`main.go`) and wires them with `init*` functions: pgx pool → `sqlc.Queries` → repository → service → handler. Routes are registered on the default mux in `routes.go`.

`internal/tvchannels` is a single package split into layers by filename prefix:

- `api.*`: HTTP handler, request/response contracts, and mapping of errors to `ApiError` responses.
- `domain.*`: `TvChannel` and `TvSignal` entities, validation, `Service`, and the typed errors.
- `infrastructure.*`: repository over the sqlc queries, plus conversion from DB `Record` to domain type.

Layers are connected by interfaces (ports) declared in `*.gateways.go` by the side that consumes them: the handler depends on `TvChannelServiceGateway` (`api.gateways.go`) and the service on `TvChannelStoreGateway` (`domain.gateways.go`). The domain does not depend on the API or infrastructure layers.

### Domain definitions

- **Channel** (`TvChannel`): an entry in the list the viewer sees. It has an ID, name, list position, status and signals.
- **Signal** (`TvSignal`): a streaming source of a channel, up to 5 per channel. Lower `Priority` values go first.
- **Status** (`TVChannelStatus`): `ACTIVE`, `PAUSED` or `DELETED`.
- **Deletion (FEAT-0004):** there are two kinds. Logical delete is a Replace (`PUT`) that sets the status to `DELETED`; this is what deleting from the Web means. Physical delete is `DELETE`, which removes the row.
- **Signal options:** `NeedBrowser` (the URL is a web page that contains the video), `NeedRefresh` with `RefreshRateSeconds` (authentication expires), `BufferEnabled` with `BufferSize` in seconds (unstable source).

Validation rules: name required; list position 0 or greater; valid status; at least one signal; each signal needs a URL and a priority of 1 or greater; refresh rate at least 5 when refresh is on; buffer size above 0 when buffering is on. The API does not reject repeated list positions or priorities (by design, the Web will control that).

Things that span several files:

- **Errors:** the type of an error decides the HTTP status. `FromError` maps `ValidationError` to 400, `MissingResourceError` to 404 and anything else to 500. Add new errors as typed constants in `domain.errors.go`. The service logs store errors and returns `ErrInternal`.
- **Signals:** `TvSignalSet` is a fixed `[5]TvSignal` array, and zero-valued slots mean "unused" (skipped by validation and responses). It is stored as one JSON column on `channels`, using the Go field names because `TvSignal` has no JSON tags. A signal is empty only if every field is zero, so one with just options set fails validation. The request/response contracts expose every signal field, as an anonymous struct that tests repeat literally, tags included. Signals beyond the fifth in a request are silently dropped (intended).
- **New channels:** the service assigns the ID (standard library `uuid`) and forces status `PAUSED`, ignoring what the client sent.

`internal/channellist` is Core's module for the published list, with the same layers. It reads the channels from the API over HTTP (it does not import `tvchannels` or touch the database) at startup, in the background, with up to 5 attempts 5 minutes apart. Each load saves the list to `$HOME/.cache/playlist.json` (written atomically, mode 0600 since it holds signal URLs), and both `/channels.m3u` and the broadcasts read only that file, so a previous run's list is served while the API fails. `POST /channels/reload` loads again on demand (FEAT-0017), answering 200 with `updated` false on failure; loads run one at a time, running broadcasts are not touched, and cross-origin browser requests are rejected. `/channels.m3u` answers 404 when there is no file or it is damaged. Under docker-compose the folder is mounted from `$RODRITV_HOME/core/cache`.

`internal/broadcast` is Core's module that relays channels (`/channels/{id}/index.m3u8` and its segments), one relay per channel, started on demand and stopped after an idle hour. How video is obtained is behind the `ExtractorGateway` port: the domain takes for each signal the first extractor that `Supports` it, fails over by priority when `Extract` returns (30 s wait once all fail), and the `Timeline` deduplicates, buffers and numbers whatever it delivers. While a channel is turning on, until its signal is ready (buffer included), the `Timeline` offers the "Buscando señal" `Notice` (FEAT-0016) in a loop, so its `.m3u8` answers at once; the signal then continues the numbering after a discontinuity and the notice never comes back during that broadcast. `HLSExtractor` is the only implementation (signals without `needBrowser`); register new ones in `cmd/core`. Source URLs carry credentials: never log them.

`internal/channeladmin` is the module of RodriTV Web, a Go BFF run by `cmd/web`, with the same layers. It reads and replaces channels through the API over HTTP and answers HTML fragments (`web/template/`) to HTMX; it also asks Core to regenerate the list (`CORE_URL`, FEAT-0017); `web/static/` holds the single page, vanilla JavaScript, CSS and a vendored htmx 2.0.8, all embedded in the binary. Since the `web/` folder takes that name, build the executable with `go build -o <path> ./cmd/web`. Changing a status replaces the whole channel, so every attribute must travel in `ChannelRecord`. Errors are HTML fragments retargeted to `#alerts`, so a failed save leaves the form as typed. The domain repeats the API validation rules and adds the ones only the Web controls (no repeated list positions or priorities). Form fields are named `signals.N.<field>`, kept consecutive by `app.js`. Deleting (a Replace with `DELETED`) and moving renumber the managed channels 1..N, one Replace per changed channel in ascending order; a failure can leave it half done, and the next move repairs it. There is no authentication: `cmd/web` rejects cross-origin changes and sets a CSP that forbids inline scripts and styles. Screens must work on phone and laptop, and signal URLs are never logged.

## Generated code

- `internal/sqlc/` comes from `scripts/db/queries/` and `scripts/db/migrations/` (config in `scripts/db/sqlc.yaml`). Edit the SQL, then run `make sql`.
- `internal/*/*.gateways_test.go` are mockgen output despite the `_test.go` names. Change the interface, then run `make mocks`.

Hand-written tests are in package `tvchannels_test` and use testify suites with these gomock mocks.
