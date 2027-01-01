// Command forgejo-mirror-sync finds a GitHub account's public, non-fork
// repos that have no Forgejo pull mirror yet, creates one for each, and
// fixes any archived-state mismatch on mirrors that already exist. GitHub
// is always the source of truth; nothing here ever writes back to it.
//
// It shells out to gh and tea for everything — see internal/runner's
// package doc for why: neither of those credentials is ever something this
// program itself handles.
//
// Configuration layers flags over environment variables
// (FORGEJO_MIRROR_SYNC_*) over an XDG config file over built-in defaults —
// see internal/config's package doc for the file's shape, and `init`
// in internal/cli for how one gets written.
package main

import (
	"context"
	"os"

	"github.com/alrayyes/forgejo-mirror-sync/internal/cli"
)

// version is stamped in at build time by goreleaser, from the tag.
var version = "dev"

func main() {
	ctx, stop := cli.SignalContext()
	// A second signal kills outright, in case something ignores the first.
	context.AfterFunc(ctx, stop)

	err := cli.Execute(ctx, cli.NewRootCmd(version))
	stop()

	if err != nil {
		os.Exit(1)
	}
}
