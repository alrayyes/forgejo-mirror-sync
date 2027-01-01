<!-- vale Vale.Terms = NO -->

# forgejo-mirror-sync

<!-- vale Vale.Terms = YES -->

[![CI](https://github.com/alrayyes/forgejo-mirror-sync/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/alrayyes/forgejo-mirror-sync/actions/workflows/ci.yml)
[![Codecov](https://codecov.io/gh/alrayyes/forgejo-mirror-sync/graph/badge.svg)](https://codecov.io/gh/alrayyes/forgejo-mirror-sync)
[![Go Reference](https://pkg.go.dev/badge/github.com/alrayyes/forgejo-mirror-sync.svg)](https://pkg.go.dev/github.com/alrayyes/forgejo-mirror-sync)
[![release](https://img.shields.io/github/v/release/alrayyes/forgejo-mirror-sync?sort=semver)](https://github.com/alrayyes/forgejo-mirror-sync/releases/latest)
[![Licence: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](LICENSE)

Finds `alrayyes`'s public, non-fork GitHub repos that have no pull mirror
under the `alrayyes` user namespace on git.higherlearning.eu yet, creates
one for each, and fixes any archived-state mismatch on mirrors that already
exist. GitHub is always the source of truth; nothing here ever writes back
to GitHub.

A manual, on-demand tool — run it when you think of it, not on a schedule.
It reuses whatever `gh` and `tea` are already authenticated as on the
machine it runs on; it never handles a credential itself.

## What it does, and doesn't do

- Skips forks — a fork isn't something you created, so mirroring it here
  would just duplicate someone else's repo under your own name.
- Skips a GitHub repo that's already archived and has no mirror yet — an
  archived repo is settled; not worth mirroring for the first time.
- Skips a name that already exists on Forgejo as a non-mirror repo (a
  `scaffold-*` template's GitHub-native sibling, say) — those are
  deliberately independent repos, not something to overwrite.
- Never touches a Forgejo repo that has no matching GitHub repo — it might
  be hand-created, or mirror something that's since gone private or been
  deleted.
- Only ever mutates two things on Forgejo: creating a new pull mirror, and
  flipping an existing mirror's `archived` flag to match GitHub.

## Requirements

- **The Go version in `go.mod`, or newer**, to `go install` it. The Docker
  image needs Docker and the two logins below instead.
- **[`gh`](https://cli.github.com)**, already authenticated as the account
  that owns the GitHub repos.
- **[`tea`](https://forgejo.org/docs/next/user/tea/)**, already
  authenticated against git.higherlearning.eu with write access to your
  own namespace there.

## Reports

Every push to `main` with a green pipeline publishes its reports:

- [Test results][tests] (JUnit XML)
- [Coverage][coverage] (HTML, built by `ReportGenerator`: a summary and a
  sortable table), with the [Cobertura XML][cobertura], and the
  [Go cover profile][profile]

[tests]: https://apis.ryankes.eu/forgejo-mirror-sync/reports/tests/unit.xml
[coverage]: https://apis.ryankes.eu/forgejo-mirror-sync/reports/coverage/
[cobertura]: https://apis.ryankes.eu/forgejo-mirror-sync/reports/coverage/coverage.xml
[profile]: https://apis.ryankes.eu/forgejo-mirror-sync/reports/coverage/coverage.out

## Installation

```sh
go install github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync@latest
```

Pin a specific release instead of `@latest` for a reproducible install —
`@v0.1.0`, say.

## Usage

```sh
./forgejo-mirror-sync
```

Without a flag it prints everything it's about to do — mirrors to create,
archived-state fixes — and asks for one confirmation before making any of
it happen.

```text
--github-owner string    GitHub account to read public repos from (default "alrayyes")
--forgejo-owner string   Forgejo namespace mirrors live under (default "alrayyes")
--dry-run                Print the plan and exit; never prompts, never writes
--yes, -y                Skip the confirmation prompt (for a later scripted run)
--verbose                Log why each repo was skipped and the exact API calls made
```

`--dry-run` and `--yes` both bypass the prompt; `--dry-run` additionally
guarantees nothing is written, `--yes` still writes.

The plan and its results go to stdout. Prompts, notices, errors and the
`--verbose` commands go to stderr, so a pipe only carries results.

Ctrl-C or `SIGTERM` cancels the run: the `gh` or `tea` call in flight is
stopped, no further write starts, and the exit code is non-zero. A write that
was already sent may still land, and a second signal kills outright.

## Configuration

Flags win over environment variables (`FORGEJO_MIRROR_SYNC_GITHUB_OWNER`,
`FORGEJO_MIRROR_SYNC_FORGEJO_OWNER`, and so on), which win over a config
file, which wins over the built-in defaults shown in the flags list. A config
file that's there but can't be read stops the run.

A value the tool can't read stops the run before anything is written: a
boolean must be `true` or `false` (`1`, `0`, `t` and `f` work too), and an owner
must be a plain username. So does a key in the config file that isn't a
setting, such as `dry-run` for `dry_run`, content in a second YAML document,
or one setting written twice in different cases.

```sh
forgejo-mirror-sync init
```

writes a starter config file, populated with today's defaults, to
`$XDG_CONFIG_HOME/forgejo-mirror-sync/config.yaml` (`~/.config/` if
`XDG_CONFIG_HOME` isn't set), on macOS too. A config already under
`~/Library/Application Support/` is still read on macOS when there's none in
`~/.config/`; with both, only the `~/.config/` one is used. The first time you
run the tool with no config file and no relevant environment variable set, it
offers to run `init` for you; say no (or run non-interactively with no `--yes`)
and it just continues on the built-in defaults for that one run.

## Docker

```sh
docker run --rm \
  --read-only --tmpfs /tmp --tmpfs /home/mirror-sync/.local \
  --cap-drop=ALL --security-opt=no-new-privileges \
  --memory=256m --cpus=1 \
  ghcr.io/alrayyes/forgejo-mirror-sync:latest --help
```

The image bundles its own `gh` and `tea` — mount your existing credentials
in to use it for real:

```sh
docker run --rm -it \
  --user "$(id -u):$(id -g)" \
  --read-only --tmpfs /tmp --tmpfs /home/mirror-sync/.local \
  --tmpfs /home/mirror-sync/.config \
  --cap-drop=ALL --security-opt=no-new-privileges \
  --memory=256m --cpus=1 \
  -v "$HOME/.config/gh:/home/mirror-sync/.config/gh:ro" \
  -v "$HOME/.config/tea:/home/mirror-sync/.config/tea:ro" \
  ghcr.io/alrayyes/forgejo-mirror-sync:latest
```

`--user` lets the container read your own `gh` and `tea` files, and `-it` gives
it a terminal to ask for confirmation on. A config file written inside the
container is gone when it exits.

**`linux/amd64` only for now** — the image bakes in a pinned `gh`/`tea`
binary pair for that one architecture; `arm64` is a real gap, not an
oversight.

## Go patch releases

A daily job opens a pull request when a Go patch release ships, moving
`go.mod` and the Go image pins. A new minor is moved by hand. The job needs the
`RELEASE_TOKEN` secret, and so do the release and the Dependabot auto-merge: a
merge made with the default token starts no workflow on `main`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the toolchain, the hooks, and
how a change gets reviewed and released.

## Licence

[GPL-3.0](LICENSE).
