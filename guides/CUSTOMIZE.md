# Customize or fork the AsiaTZ project structure

Use this checklist when changing AsiaTZ project identity or reusing its package-and-website
architecture. Change source and configuration first, then regenerate `dist/pages`; generated Pages
files are never authoritative and must not be edited by hand.

## 1. Set the Go module path

Change the `module` directive in `go.mod`, then update `modulePath` in `site.config.json`, Go imports,
examples, and README commands. The site generator rejects drift between the two module paths.

## 2. Confirm the package name

The public package currently uses the root name `asiatz`. If it changes, update root package
declarations, import aliases, examples, tests, and `packageName` in `site.config.json`. Generation
fails when the configured and parsed package names differ.

## 3. Define the exported API

Keep or replace `ToUTC` and the named conversion helpers deliberately. Maintain exported GoDoc,
focused behavior tests, executable examples, input/error contracts, and README examples together.
Website tooling must remain outside the public package runtime.

## 4. Set repository identity

Edit `repository.owner` and `repository.name` in `site.config.json`. Repository URL, Pages path,
production URL, theme storage key, and service-worker cache prefix are derived and validated by Go.

## 5. Confirm Pages URLs

For this project repository, the stable base is `/asiatz/` and the production URL is
`https://chengchuu.github.io/asiatz/`. A user site or custom domain requires coordinated derivation,
canonical, sitemap, preview, validation, and workflow changes.

## 6. Update the description and page titles

Edit the shared top-level `description` and per-page titles in `site.config.json`, then align root
GoDoc, README, and visible website prose. Keep fixed-offset and no-date/no-DST limitations explicit.

## 7. Align examples

Update `examples/basic/main.go`, `example_test.go`, README snippets, and website examples together.
Every consumer snippet should compile through `go test ./...` or `go run ./examples/basic`.

## 8. Update website content

Edit `site/templates/home.tmpl`, `examples.tmpl`, and supporting CSS or JavaScript. Preserve stable
routes unless an intentional migration is planned. Every public page needs useful initial HTML, one
descriptive `h1`, accessible controls, and correct repository-subpath links.

## 9. Review theme identity

The storage key is derived from `repository.name`. Review the coordinated light and dark purple
palettes in `site.config.json` together. Keep preferences `system`, `light`, and `dark`; keep browser
`theme-color` synchronized with the resolved mode.

## 10. Review PWA identity

Update `displayName`, `pwa.shortName`, description, and colors in `site.config.json`. Generated
`start_url` and `scope` must remain equal to the derived Pages base path.

## 11. Review the service-worker cache

The cache prefix is derived from `repository.name`. Review precached routes after changing public
pages; cleanup must continue to target only this project's caches.

## 12. Replace icons

Replace the favicon, 192px and 512px application icons, padded maskable icon, and 1200x630 Open Graph
image under `site/assets/icons`. Keep configured filenames, dimensions, manifest declarations,
Apple-touch metadata, and social metadata aligned.

## 13. Review GitHub Actions and Go version

Keep `goVersion` in `site.config.json`, the `go` directive in `go.mod`, and `GO_VERSION` in both
workflows aligned. Retain package checks before Pages upload and only required deployment permissions.

## 14. Review license and notices

Keep `LICENSE`, `site.config.json`, README, footer wording, copyright, and retained Bootstrap notices
consistent.

## 15. Regenerate API documentation

The API page comes from exported root-package Go source. After API changes, build the site and inspect
`dist/pages/api/index.html`; do not hand-author declarations in the template.

## 16. Find stale identity

Search for obsolete module paths, package names, repository URLs, page bases, icon names, theme keys,
and cache prefixes. The artifact validator also rejects unresolved generic template markers.

## Final verification

```bash
gofmt -w .
go mod tidy
go test ./...
go test -race ./...
go vet ./...
go build ./...
go list ./...
go list ./... | xargs -n 1 go doc
go run ./examples/basic
go run ./cmd/sitegen build
go run ./cmd/sitegen validate
```

Then preview the generated home, examples, and API routes below `/asiatz/`. Confirm direct refresh,
offline fallback, install metadata, theme switching, mobile navigation, canonical URLs, and links.
