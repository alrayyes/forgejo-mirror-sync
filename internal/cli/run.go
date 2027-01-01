package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/alrayyes/forgejo-mirror-sync/internal/confirm"
	"github.com/alrayyes/forgejo-mirror-sync/internal/forgejo"
	"github.com/alrayyes/forgejo-mirror-sync/internal/ghsource"
	"github.com/alrayyes/forgejo-mirror-sync/internal/plan"
	"github.com/alrayyes/forgejo-mirror-sync/internal/runner"
)

// commands is every way Run shells out: gh through Run, tea through Capture.
type commands interface {
	runner.Runner
	forgejo.Runner
}

// Run does the actual work: list both sides, compute the plan, print it,
// confirm, then act. r is injectable so tests never shell out for real.
func Run(ctx context.Context, out, errOut io.Writer, in io.Reader, r commands, opts Options) error {
	githubRepos, err := (ghsource.Lister{Runner: r}).PublicRepos(ctx, opts.GitHubOwner)
	if err != nil {
		return fmt.Errorf("listing GitHub repos: %w", err)
	}

	forgejoClient := forgejo.Client{Runner: r}
	forgejoRepos, err := forgejoClient.Repos(ctx, opts.ForgejoOwner)
	if err != nil {
		return fmt.Errorf("listing Forgejo repos: %w", err)
	}

	result := plan.Compute(toPlanGitHub(githubRepos), toPlanForgejo(forgejoRepos))
	printSummary(out, result, opts.Verbose)

	if len(result.ToCreate) == 0 && len(result.ToArchiveFix) == 0 {
		_, _ = fmt.Fprintln(out, "Nothing to do.")

		return nil
	}

	if opts.DryRun {
		_, _ = fmt.Fprintln(out, "Dry run: no changes made.")

		return nil
	}

	if !opts.Yes {
		if !opts.Interactive {
			return errNoTerminal
		}

		prompt := fmt.Sprintf("Create %d mirror(s) and fix %d archived flag(s)?", len(result.ToCreate), len(result.ToArchiveFix))
		ok, err := confirm.Ask(errOut, in, prompt)
		if err != nil {
			return fmt.Errorf("reading confirmation: %w", err)
		}
		if !ok {
			_, _ = fmt.Fprintln(out, "Aborted: no changes made.")

			return nil
		}
	}

	return apply(ctx, out, errOut, forgejoClient, opts, result)
}

func apply(ctx context.Context, out, errOut io.Writer, client forgejo.Client, opts Options, result plan.Result) error {
	var failures int

	for _, c := range result.ToCreate {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("stopping before the next write: %w", err)
		}
		if opts.Verbose {
			_, _ = fmt.Fprintf(errOut, "  running: tea api -X POST /repos/migrate (repo_owner=%s repo_name=%s)\n", opts.ForgejoOwner, c.Name)
		}
		if err := client.CreateMirror(ctx, opts.ForgejoOwner, c.Name, c.CloneURL); err != nil {
			_, _ = fmt.Fprintf(errOut, "  failed to create mirror for %s: %v\n", c.Name, err)
			failures++

			continue
		}
		_, _ = fmt.Fprintf(out, "  created mirror: %s\n", c.Name)
	}

	for _, f := range result.ToArchiveFix {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("stopping before the next write: %w", err)
		}
		if opts.Verbose {
			_, _ = fmt.Fprintf(errOut, "  running: tea api -X PATCH /repos/%s/%s (archived=%v)\n", opts.ForgejoOwner, f.Name, f.WantArchived)
		}
		if err := client.SetArchived(ctx, opts.ForgejoOwner, f.Name, f.WantArchived); err != nil {
			_, _ = fmt.Fprintf(errOut, "  failed to set archived=%v for %s: %v\n", f.WantArchived, f.Name, err)
			failures++

			continue
		}
		_, _ = fmt.Fprintf(out, "  archived=%v: %s\n", f.WantArchived, f.Name)
	}

	if failures > 0 {
		return fmt.Errorf("%w: %d", errActionsFailed, failures)
	}

	return nil
}

func printSummary(out io.Writer, result plan.Result, verbose bool) {
	_, _ = fmt.Fprintf(out, "%d to create, %d archived-flag fix(es), %d already in sync, %d skipped\n",
		len(result.ToCreate), len(result.ToArchiveFix), len(result.InSync), len(result.Skipped))

	for _, c := range result.ToCreate {
		_, _ = fmt.Fprintf(out, "  create: %s\n", c.Name)
	}
	for _, f := range result.ToArchiveFix {
		_, _ = fmt.Fprintf(out, "  fix archived=%v: %s\n", f.WantArchived, f.Name)
	}

	if !verbose {
		return
	}
	for _, s := range result.Skipped {
		_, _ = fmt.Fprintf(out, "  skip %s: %s\n", s.Name, s.Reason)
	}
	for _, n := range result.InSync {
		_, _ = fmt.Fprintf(out, "  in sync: %s\n", n)
	}
}

func toPlanGitHub(repos []ghsource.Repo) []plan.GitHubRepo {
	out := make([]plan.GitHubRepo, len(repos))
	for i, r := range repos {
		out[i] = plan.GitHubRepo{Name: r.Name, CloneURL: r.CloneURL, Archived: r.Archived}
	}

	return out
}

func toPlanForgejo(repos []forgejo.Repo) []plan.ForgejoRepo {
	out := make([]plan.ForgejoRepo, len(repos))
	for i, r := range repos {
		out[i] = plan.ForgejoRepo{Name: r.Name, IsMirror: r.IsMirror, Archived: r.Archived}
	}

	return out
}
