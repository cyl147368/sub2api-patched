//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateReleaseRepository(t *testing.T) {
	t.Setenv(updateRepositoryEnv, "")
	require.Equal(t, githubRepo, updateReleaseRepository())

	t.Setenv(updateRepositoryEnv, "cyl147368/sub2api-patched")
	require.Equal(t, "cyl147368/sub2api-patched", updateReleaseRepository())

	t.Setenv(updateRepositoryEnv, "not-a-repository")
	require.Equal(t, githubRepo, updateReleaseRepository())
}

// Verify the configured release channel is used for update checks, so a patched
// deployment does not silently switch back to upstream release assets.
func TestUpdateServiceCheckUpdateUsesConfiguredRepository(t *testing.T) {
	t.Setenv(updateRepositoryEnv, "cyl147368/sub2api-patched")
	client := &repositoryRecordingUpdateClient{updateServiceGitHubClientStub: updateServiceGitHubClientStub{release: &GitHubRelease{TagName: "v0.2.30", Name: "v0.2.30 patched"}}}
	svc := NewUpdateService(&updateServiceCacheStub{}, client, "0.2.30", "release")

	info, err := svc.CheckUpdate(context.Background(), true)
	require.NoError(t, err)
	require.False(t, info.HasUpdate)
	require.Equal(t, "cyl147368/sub2api-patched", client.latestRepo)
}

type repositoryRecordingUpdateClient struct {
	updateServiceGitHubClientStub
	latestRepo string
}

func (c *repositoryRecordingUpdateClient) FetchLatestRelease(_ context.Context, repo string) (*GitHubRelease, error) {
	c.latestRepo = repo
	return c.release, nil
}
