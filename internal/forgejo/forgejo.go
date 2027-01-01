// Package forgejo lists and mutates repos on git.higherlearning.eu by
// shelling out to tea, which already holds whatever credential it needs —
// this package never sees a token, and every write body it sends carries
// nothing beyond a repo name, clone URL, and archived flag.
package forgejo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const pageSize = 50

// Repo is an existing Forgejo repo. IsMirror distinguishes a live pull
// mirror from a deliberately independent repo that happens to share a name.
type Repo struct {
	Name     string
	IsMirror bool
	Archived bool
}

// Runner runs a command and returns what it wrote to stdout and stderr.
type Runner interface {
	Capture(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)
}

// Client lists and mutates repos under a Forgejo user namespace.
type Client struct {
	Runner Runner
}

var (
	errRejected   = errors.New("forgejo rejected the request")
	errNoStatus   = errors.New("tea reported no HTTP status")
	errNotApplied = errors.New("forgejo answered without making the change")
)

type teaRepo struct {
	Name     string `json:"name"`
	Mirror   bool   `json:"mirror"`
	Archived bool   `json:"archived"`
}

// Repos returns every repo under owner's user namespace, paginating until a
// page comes back short of pageSize.
func (c Client) Repos(ctx context.Context, owner string) ([]Repo, error) {
	var all []Repo
	for page := 1; ; page++ {
		path := fmt.Sprintf("/users/%s/repos?limit=%d&page=%d", owner, pageSize, page)
		out, err := c.api(ctx, http.StatusOK, path)
		if err != nil {
			return nil, fmt.Errorf("listing Forgejo repos for %s: %w", owner, err)
		}

		var raw []teaRepo
		if err := json.Unmarshal(out, &raw); err != nil {
			return nil, fmt.Errorf("parsing tea api repos response: %w", err)
		}
		for _, r := range raw {
			all = append(all, Repo{Name: r.Name, IsMirror: r.Mirror, Archived: r.Archived})
		}

		if len(raw) < pageSize {
			break
		}
	}

	return all, nil
}

// CreateMirror creates a new Forgejo pull mirror of cloneURL under
// owner/name, syncing every 8 hours — the same shape documented in
// skills/repo-creation for mirroring a GitHub repo onto Forgejo.
func (c Client) CreateMirror(ctx context.Context, owner, name, cloneURL string) error {
	body, err := json.Marshal(map[string]any{
		"clone_addr":      cloneURL,
		"repo_name":       name,
		"repo_owner":      owner,
		"mirror":          true,
		"private":         false,
		"mirror_interval": "8h0m0s",
	})
	if err != nil {
		return fmt.Errorf("encoding migrate request for %s: %w", name, err)
	}

	if _, err := c.api(ctx, http.StatusCreated, "-X", "POST", "/repos/migrate", "-d", string(body)); err != nil {
		return fmt.Errorf("creating mirror for %s: %w", name, err)
	}

	return nil
}

// SetArchived sets owner/name's archived flag.
func (c Client) SetArchived(ctx context.Context, owner, name string, archived bool) error {
	body, err := json.Marshal(map[string]any{"archived": archived})
	if err != nil {
		return fmt.Errorf("encoding archive request for %s: %w", name, err)
	}

	path := fmt.Sprintf("/repos/%s/%s", owner, name)
	out, err := c.api(ctx, http.StatusOK, "-X", "PATCH", path, "-d", string(body))
	if err != nil {
		return fmt.Errorf("setting archived=%v for %s: %w", archived, name, err)
	}

	// tea follows a 301 or 302 with a GET, which answers 200 having written
	// nothing, so the reply has to show the change.
	var repo teaRepo
	if err := json.Unmarshal(out, &repo); err != nil || repo.Archived != archived {
		return fmt.Errorf("setting archived=%v for %s: %w", archived, name, errNotApplied)
	}

	return nil
}

// api runs `tea api` and fails on any answer but want. tea exits 0 whatever
// Forgejo says, so the status it prints with -i is the only sign of a refusal.
// No status at all is a failure too, rather than a guess that it worked.
func (c Client) api(ctx context.Context, want int, args ...string) ([]byte, error) {
	out, headers, err := c.Runner.Capture(ctx, "tea", append([]string{"api", "-i"}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("running tea api: %w", err)
	}

	status, ok := httpStatus(string(headers))
	if !ok {
		return nil, errNoStatus
	}

	if status != want {
		var reply struct {
			Message string `json:"message"`
		}
		// A body that isn't JSON (a proxy's error page) leaves the status alone
		// to explain it, without echoing the page.
		if json.Unmarshal(out, &reply) != nil || reply.Message == "" {
			return nil, fmt.Errorf("%w: HTTP %d", errRejected, status)
		}

		return nil, fmt.Errorf("%w: HTTP %d: %s", errRejected, status, reply.Message)
	}

	return out, nil
}

// httpStatus reads the code off the status line among tea's stderr output.
func httpStatus(headers string) (int, bool) {
	for line := range strings.Lines(headers) {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[0], "HTTP/") {
			continue
		}

		code, err := strconv.Atoi(fields[1])

		return code, err == nil
	}

	return 0, false
}
