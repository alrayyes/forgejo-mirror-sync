# Contributing

## Getting set up

- **Go**, the version in `go.mod` or newer
  — for writing and building the code itself — the
  hooks below don't need it on your `PATH`.
- **Docker.** `gofmt`, `golangci-lint`, `go mod edit -fmt`,
  `go mod tidy -diff` and `go test` all run inside pinned images
  (`scripts/go-docker.sh`, `scripts/golangci-lint-docker.sh`) rather than
  whatever your host happens to have — a host `go`/`golangci-lint` pair
  can drift out of sync with each other, or with what `go.mod` declares,
  independently of anything in this repo. Also what
  `scripts/docker-build-check.sh` and hadolint both need, for the shipped
  image itself (see the README's Docker section).
- **[bun](https://bun.sh)** for the tooling that isn't Go — commitlint,
  Biome, markdownlint, and the [lefthook](https://lefthook.dev) that runs
  the git hooks. There's a `package.json`, but nothing here is JavaScript;
  it exists only so those tools resolve and stay pinned.
- **[Vale](https://vale.sh)** needs nothing installed: `scripts/vale.sh` runs
  it under docker from a
  [container image](https://github.com/alrayyes/vale) that carries both style
  packages. `.github/vale/Dockerfile` is the one place the image is pinned, and
  Dependabot bumps it there.

  `ltex-cli-plus` needs nothing installed either: `scripts/lint-mechanics.sh`
  runs it under docker, from the image pinned in `.github/ltex/Dockerfile`.

- **[`govulncheck`](https://go.dev/doc/tutorial/govulncheck)** needs nothing
  installed: CI runs it with
  `go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...`. No pre-push hook
  does: it would fail every push the day an advisory lands on `main`,
  whatever the push changed. Run it by hand when you want the full list.
- **[`goreleaser`](https://goreleaser.com)**, for `goreleaser check` — only
  validates `.goreleaser.yml`, never runs a real release locally.

One command installs the linters and the git hooks:

```sh
bun install
```

An uninstalled hook silently does nothing, which is worse than not having
one, so the `prepare` script runs `lefthook install` for you. You find out
at the pipeline otherwise, not at the commit.

## Everyday commands

Every one of these is what a hook or CI runs — see `lefthook.yml` and
`.github/workflows/*.yml` for exactly which.

`pre-commit` judges only the staged files, so it runs only tools that take a
file list, plus hadolint on the Dockerfile. Anything
that needs the whole tree or a build, such as `golangci-lint run ./...` and
the Docker build, runs in `pre-push` and CI.

A pull request that only touches documentation skips the code jobs in `ci`;
the `changes` job decides, and any path it doesn't know counts as code. A skipped
required check counts as a success, so nothing waits on it.

The secret scan runs in both hooks and CI through `scripts/gitleaks.sh`, from
the image pinned in `.github/gitleaks/Dockerfile`: the staged changes at commit,
the pushed commits no remote has yet at push.

The grammar and spelling check in `pre-push` is the exception: it checks only
the Markdown in your push, and all of it when `.ltex.json` or
`scripts/lint-mechanics.sh` changed, so a push with no prose never starts the
JVM. CI and `bun run lint:mechanics` check every document.

`internal/forgejo` has a contract test that drives the real `tea` against a
fake Forgejo. It skips when `tea` isn't on your `PATH`, which includes the
pinned Go image; CI installs the `Dockerfile`'s version and fails without it.

```sh
go build ./...              # host go — nothing to pin, doesn't need a matched version
go vet ./...

./scripts/go-docker.sh go test ./...
./scripts/go-docker.sh go test -race -coverprofile=coverage.out -coverpkg=./... ./... && go tool cover -func=coverage.out
./scripts/go-docker.sh go tool gotestsum --junitfile junit.xml -- -race -coverprofile=coverage.out -coverpkg=./... ./...  # what CI runs, for the JUnit report Codecov Test Analytics reads
./scripts/golangci-lint-docker.sh golangci-lint run ./...
./scripts/golangci-lint-docker.sh golangci-lint fmt ./...   # the fixer; `run` stays the check
./scripts/go-docker.sh go mod tidy -diff   # broader than `go mod edit -fmt`: catches a stale require too
go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...
goreleaser check
./scripts/docker-build-check.sh local-check   # proves the shipped image still builds
docker run --rm -i -v "$(pwd)/.hadolint.yaml:/.hadolint.yaml" \
  hadolint/hadolint@sha256:32dac94127fd60b7b7e3fbfc65e1383b9b5e25c9bfd7b8536de7a539fe68a12d < Dockerfile

bun run format:check       # biome format, add --write to fix
bun run lint:md
bun run lint:prose         # vale
bun run lint:mechanics     # ltex-cli-plus, every document
```

CI's `govulncheck` and `bun-audit` jobs differ from the local command in one
way: they fail a pull request only for vulnerabilities that pull request adds
over its base, while the local command lists everything. `bun audit` is the
on-demand check for the lock file. What is already on `main` is tracked by
`advisory-scan.yml`, which keeps one open `Dependency advisories` issue and
closes it when both audits are clean. Nothing is ignored.

## Dead code

[`deadcode`](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode) reports
functions no `main` can reach, including exported ones. Tests don't count as
callers. It's pinned as a tool in `go.mod` and is report-only: CI runs
`scripts/deadcode-report`, which prints what's new and passes either way. It
runs once for each of `linux` and `darwin`, and reports a function only if it's
dead in all of them.

```sh
scripts/deadcode-report        # what's new, report-only
scripts/test-deadcode-report   # the report's own cases
```

`.deadcode-allow` lists the findings to keep quiet about, one `<package>
<function>` per line. Rewrite it with `scripts/deadcode-report --list`,
redirected into the file.

## How it fits together

- `internal/plan` decides what to do — pure functions, no network, the
  package most worth reading first.
- `internal/ghsource` lists public GitHub repos, and `internal/forgejo`
  lists and mutates Forgejo repos. Both shell out to `gh`/`tea` through the
  `internal/runner.Runner` interface rather than talking HTTP directly, so
  neither package ever handles a token — the CLI already authenticated on
  the host does, and that's also what makes both packages testable with a
  fake `Runner` instead of a live network call. `tea api` exits 0 on an
  HTTP error, so `internal/forgejo` reads the status it prints with `-i`.
- `internal/confirm` is the interactive yes/no prompt, with the reader and
  writer injectable for tests.
- `internal/config` holds the settings' shape, defaults and validation,
  and `init`'s starter-file writer — no cobra, no viper, nothing about
  where a value came from. That layering (flags > env > file > defaults)
  lives in `cmd/forgejo-mirror-sync/main.go` itself, wired through viper.
- `cmd/forgejo-mirror-sync/main.go` wires every package listed here
  together and owns the cobra command tree.

## No PII in output

Nothing here ever prints a token, a full request or response body, or any
identity beyond a repo name/URL and its archived state — verbose mode logs
the command that ran (`tea api -X POST /repos/migrate …`) and the decision
behind it, never the response body, since a Forgejo repo object or an error
message is not a place to assume a credential can't leak from. Keep new
logging to that same shape.

## Commit messages

[Conventional Commits](https://www.conventionalcommits.org/):
`type(scope): description`, types `feat`/`fix`/`docs`/`style`/`refactor`/
`perf`/`test`/`build`/`ci`/`chore`/`revert`. Subject under 50 characters,
lowercase, no trailing full stop. commitlint enforces the shape at
commit-msg and again in CI; the length and case rules are tighter than what
it checks, so hold to them anyway.

`feat:`, `fix:` and `perf:` cut a release, so each has to change something that
ships: non-test code under `cmd/` or `internal/`, `go.mod`, `go.sum`, the
`Dockerfile` or `.goreleaser.yml`. `scripts/check-release-type.sh` refuses the
rest at commit-msg, in CI, and on the pull request title. For anything else use
`docs:`, `test:`, `ci:`, `build:` or `chore:`.

## Branching, review, and release

Every change goes through a pull request — nothing is pushed straight to
`main`, including the bootstrapping that built this repo. The default
branch is protected (`Settings → Branches`): a pull request and at least
zero required reviews (solo repo) are required before a merge, so this
isn't just discipline.

The pull request **title** has to be a valid Conventional Commit too —
`pr-title.yml` checks it. commitlint only ever reads commit objects, and a
squash merge defaults its commit message to the pull request title, so this
is the only check standing between a badly titled pull request and a bad
message on `main`.

Once a pull request's checks are green, squash-merge it and delete the
branch. [release-please](https://github.com/googleapis/release-please)
reads the Conventional Commits on `main` and keeps a release pull request
open with the next version and changelog entry; merging that one tags the
release, and [goreleaser](https://goreleaser.com) builds the binaries onto
it. Nobody picks a version by hand.
