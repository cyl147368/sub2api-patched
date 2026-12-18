package service

import (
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
