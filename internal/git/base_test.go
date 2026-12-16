package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stackedRepo returns a TestRepo with:
//   - main: initial commit with base.go
//   - feature: one commit adding feature.go
//   - stacked (checked out, branched from feature): one commit adding stacked.go
func stackedRepo(t *testing.T) *TestRepo {
	t.Helper()
	r := featureBranchRepo(t)
	r.CheckoutNewBranch("stacked")
	r.WriteFile("stacked.go", "package main\n\nfunc stacked() {}\n")
	r.Add("stacked.go")
	r.Commit("add stacked")
	return r
}

// withBase sets the base ref for the test and resets it afterwards.
func withBase(t *testing.T, ref string) {
	t.Helper()
	require.NoError(t, SetBase(ref))
	t.Cleanup(func() { _ = SetBase("") })
}

func TestSetBase_UnknownRef(t *testing.T) {
	_ = baseRepo(t)
	t.Cleanup(func() { _ = SetBase("") })
	assert.Error(t, SetBase("does-not-exist"))
	assert.Equal(t, "", Base(), "a rejected ref must not be kept")
}

func TestSetBase_EmptyClears(t *testing.T) {
	_ = stackedRepo(t)
	withBase(t, "feature")
	require.NoError(t, SetBase(""))
	assert.Equal(t, "", Base())
}

func TestBranchDiff_WithoutBase_ShowsWholeStack(t *testing.T) {
	_ = stackedRepo(t)
	diff, err := BranchDiff(DefaultContextLines)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"feature.go", "stacked.go"}, filePaths(diff))
}

func TestBranchDiff_WithBase_ShowsOnlyOwnChanges(t *testing.T) {
	r := stackedRepo(t)
	withBase(t, "feature")
	r.WriteFile("untracked.go", "package main\n")

	diff, err := BranchDiff(DefaultContextLines)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"stacked.go", "untracked.go"}, filePaths(diff))
}

func TestGetDiff_WithBase(t *testing.T) {
	_ = stackedRepo(t)
	withBase(t, "feature")

	diff, err := GetDiff()
	require.NoError(t, err)
	assert.Equal(t, []string{"stacked.go"}, filePaths(diff))
}

func TestBranchCommits_WithBase(t *testing.T) {
	_ = stackedRepo(t)
	withBase(t, "feature")

	commits, err := BranchCommits()
	require.NoError(t, err)
	require.Len(t, commits, 1)
	assert.Equal(t, "add stacked", commits[0].Subject)
}

func TestIsOnDefaultBranch_WithBase_Ahead(t *testing.T) {
	_ = stackedRepo(t)
	withBase(t, "feature")

	onDefault, err := IsOnDefaultBranch()
	require.NoError(t, err)
	assert.False(t, onDefault)
}

func TestIsOnDefaultBranch_WithBase_NoCommitsAhead(t *testing.T) {
	r := stackedRepo(t)
	withBase(t, "stacked")
	r.WriteFile("stacked.go", "package main\n\n// edited\n")

	onDefault, err := IsOnDefaultBranch()
	require.NoError(t, err)
	assert.True(t, onDefault, "no commits ahead of the base: show the working tree")

	// Branch mode still works and shows only the working tree.
	diff, err := BranchDiff(DefaultContextLines)
	require.NoError(t, err)
	assert.Equal(t, []string{"stacked.go"}, filePaths(diff))
}

func TestBranchDiffRange_WithBase(t *testing.T) {
	r := stackedRepo(t)
	r.WriteFile("stacked2.go", "package main\n")
	r.Add("stacked2.go")
	r.Commit("add stacked2")
	withBase(t, "feature")

	diff, ahead, err := BranchDiffRange(DefaultContextLines, false, 1, 0)
	require.NoError(t, err)
	assert.Equal(t, 2, ahead)
	assert.Equal(t, []string{"stacked2.go"}, filePaths(diff))
}
