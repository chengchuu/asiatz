# AGENTS.md

Guidance for automated coding agents working in `asiatz`.

## Scope and package contract

AsiaTZ is a dependency-free Go package for converting fixed-offset Asian local clock times and
complete local date-times to UTC. The public package is the module-root `asiatz` package in
`doc.go` and `asiatz.go`; the module path is owned by `go.mod` and mirrored in `site.config.json`
for website generation.

The named location helpers are part of the existing public API. Preserve their signatures and fixed
offsets unless an intentional compatibility change is explicitly requested. `ToUTC` accepts numeric
offsets that resolve to whole minutes, converts strict `HH:mm`, and returns `HH:mm` without calendar
information. `ToUTCDateTime` and the named date-time helpers use the same fixed offsets, convert
strict `YYYY-MM-DD HH:mm:ss`, and preserve date rollover. Neither API family applies daylight-saving
transitions, historical offset changes, or IANA time-zone rules.

The package runtime uses only the Go standard library. Website code must not be imported by the
public Go package. Website changes must not silently alter the public Go package contract. A public
API or behavior change requires aligned GoDoc comments, behavior tests, executable examples, README
usage, homepage usage, and regenerated API documentation.

## Project structure

- `doc.go`, `asiatz.go`: public package documentation and implementation.
- `asiatz_test.go`, `example_test.go`: behavior and executable documentation tests.
- `examples/basic`: runnable consumer-style example.
- `cmd/sitegen`: Go CLI for Pages build, validation, and production-like preview.
- `site.config.json`: editable website/project identity, page titles, icon names, and theme palette.
- `internal/site/config.go`: strict JSON loading, typed configuration, derived URLs/keys, and
  validation; it is build tooling, never public API.
- `internal/site`: API extraction, metadata, SEO/PWA generation, final-artifact validation, preview
  server, and deterministic tests.
- `site/templates`: crawlable homepage, examples, API, navigation, and shared layout sources.
- `site/assets/js`: shared theme, mobile navigation, copy, and PWA registration behavior.
- `site/assets/css`: small Bootstrap-variable-based styling.
- `site/assets/vendor`: website-only Bootstrap 5.3.8 assets.
- `site/assets/icons`: source favicon, PWA, maskable, Apple-touch, and Open Graph artwork.
- `dist/pages`: canonical generated Pages artifact; ignored by Git and generated in CI.
- `.github/workflows/ci.yml`: package and final-site quality gates.
- `.github/workflows/pages.yml`: validated Pages artifact upload and deployment.
- `guides/CUSTOMIZE.md`: ordered identity and project-structure customization checklist.

## Stable website contract

The final artifact must retain `index.html`, `examples/index.html`, and `api/index.html`, deployed
below `/asiatz/`. GitHub Pages paths must remain repository-subpath-aware. The API page must be
generated from actual exported root-package declarations; never document `internal` packages as
consumer API.

All public pages share `navigation.tmpl`, `layout.tmpl`, Bootstrap initialization, `theme.js`, and
`site.js`. The examples page renders the checked-in command and example tests directly from Go
source; do not replace it with browser-side simulation or remote code execution. New public pages
must include crawlable HTML and accurate self-canonical metadata.

SEO metadata, JSON-LD, `robots.txt`, and `sitemap.xml` are generated from `SiteConfig`. PWA manifest,
icons, service-worker configuration, and precache routes are generated in Go. PWA caches and theme
storage keys must remain specific to `asiatz`. The service worker handles only same-origin GET
requests in the configured scope, uses network-first HTML, cache-first static assets, bounded runtime
caching, and prefix-limited cleanup.

## Commands and generated files

Run from the repository root:

```bash
gofmt -w .
go mod tidy
go test ./...
go test -race ./...
go vet ./...
go build ./...
go run ./examples/basic
go run ./cmd/sitegen build
go run ./cmd/sitegen validate
go run ./cmd/sitegen preview
```

`preview` rebuilds and validates before serving `http://127.0.0.1:4173/asiatz/`; use it for
production-like PWA testing. Ordinary file viewing does not register a worker.

Generated Pages output must not be edited by hand. Update Go configuration/generators, site source,
or package GoDoc, then rebuild. CI generates `dist/pages`; do not commit it.

## Change discipline

Keep package examples, README, tests, and API documentation aligned. Add deterministic tests for new
conversion behavior, derivation, metadata, route, scope, or validation logic. Keep checks independent
of external network services. Preserve accessible focus, semantic landmarks, initial content, one
`h1` per page, and accurate metadata. Follow `guides/CUSTOMIZE.md` when changing identity so module,
repository, Pages, theme, PWA, icon, workflow, and documentation values move together.

Do not add runtime dependencies without a documented consumer benefit. Do not add Node.js merely
for site generation; Bootstrap is vendored website input. Do not publish releases or tags unless
explicitly requested.
