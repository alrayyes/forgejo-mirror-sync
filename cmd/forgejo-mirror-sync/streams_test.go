package main_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	main "github.com/alrayyes/forgejo-mirror-sync/cmd/forgejo-mirror-sync"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Piped output has to hold the plan and its results, and nothing else.
func TestRun_KeepsDiagnosticsOffStdout(t *testing.T) {
	t.Parallel()

	var out, errOut bytes.Buffer
	r := &scriptedRunner{
		ghOutput:     []byte(`[{"name": "will-fail", "isArchived": false, "isFork": false}]`),
		forgejoPages: [][]byte{[]byte(`[]`)},
		failCreate:   map[string]bool{"will-fail": true},
	}

	err := main.Run(context.Background(), &out, &errOut, strings.NewReader("y\n"), r, main.Options{
		GitHubOwner: "me", ForgejoOwner: "me", Interactive: true, Verbose: true,
	})

	require.Error(t, err)
	assert.Contains(t, out.String(), "create: will-fail")
	for _, diagnostic := range []string{"[y/N]", "running:", "failed to create mirror for will-fail"} {
		assert.Contains(t, errOut.String(), diagnostic)
		assert.NotContains(t, out.String(), diagnostic)
	}
}
