# ADR 0001: Public GitHub migration

- Status: accepted
- Date: 2026-12-18

## Source and ownership

The canonical source is the private FI MUNI GitLab project `pv260/RedHat/2025/team-5/tictactoe`. The owner confirmed that all four contributors approved public migration. The existing MIT license is preserved without changes; no AGPL license is applied.

## Decisions

- Publish as `nod3zer0/go-tic-tac-toe` and update the Go module/import paths accordingly.
- Preserve the complete Git history and every author's attribution.
- Keep game behavior unchanged. Changes are limited to module metadata, publication documentation, architecture artwork, and CI migration.
- Replace the GitLab CI definition with GitHub Actions running race-enabled tests, linting, and a build.
- Use a real captured winning session and a static architecture diagram instead of fabricated UI imagery.
- Remove student identification numbers from recruiter-facing documentation while retaining author names and the license copyright.

## Verification

- `go test -race -coverprofile=coverage.out ./...` passed after the module-path migration; application-service coverage is 88.1%.
- `make lint` passed after updating the dependency-guard allow-list to the GitHub module path.
- `make build` produced `bin/tic-tac-toe` successfully.
- Replaying the documented input produced byte-identical output to `docs/example-session.txt`.
- The architecture SVG was rendered successfully during preparation of the Hugo reference image.
