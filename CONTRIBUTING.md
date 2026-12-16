# Contributing to Vidi

Thanks for your interest! Vidi is a small personal project, so issues and pull
requests are reviewed as time allows.

## Getting set up

Follow [Development](README.md#%EF%B8%8F-development) in the README. In short:

```bash
TMDB_READ_TOKEN=... OMDB_API_KEY=... go run ./backend   # API on :8794
cd frontend && bun install && bun run dev       # UI on :5173
```

## Before you open a pull request

```bash
gofmt -l .            # should print nothing
go vet ./...
go test ./...
cd frontend && bun run test && bun run build
```

CI runs the same checks, plus a Docker build.

There is no release step for you to do. Once a change is merged and CI passes
on `main`, it is tagged with the next year.month.N version and published on
the Releases page automatically.

- Keep pull requests focused on one change, and explain the why in the description.
- Add or update tests when you change behaviour, especially anything in `backend/sso.go`
  or `backend/machine_tokens.go`.
- UI changes: include a screenshot, and check both the light and dark themes and
  a phone-sized viewport. [DESIGN.md](DESIGN.md) describes the visual system and
  [PRODUCT.md](PRODUCT.md) the product principles.

## Good first contributions

- Make the Finland-specific defaults configurable (see
  [A note on region](README.md#-a-note-on-region)): the nightly refresh timezone,
  the default streaming country and the *New on Finnish streaming* feed.
- Translations, and accessibility fixes.

## Security issues

Please don't open a public issue. See [SECURITY.md](SECURITY.md).
