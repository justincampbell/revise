package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPatchBindingGroups_KeepFileNavigationDropLiveRepoKeys(t *testing.T) {
	var keys []string
	for _, g := range PatchBindingGroups() {
		for _, b := range g.Bindings {
			keys = append(keys, g.Name+":"+b.Key)
		}
	}
	all := strings.Join(keys, "|")
	for _, want := range []string{"General:n/N", "General:f", "File List:j/k, ↑/↓", "Diff View:Enter/c"} {
		assert.Contains(t, all, want)
	}
	for _, gone := range []string{"General:Tab/S-Tab", "General:r", "File List:s", "Diff View:+/-", "Diff View:w"} {
		assert.NotContains(t, keys, gone)
	}
}

func TestPadRight_ASCII(t *testing.T) {
	assert.Equal(t, "abc   ", padRight("abc", 6))
}

func TestPadRight_AlreadyLong(t *testing.T) {
	assert.Equal(t, "abcdefg", padRight("abcdefg", 4))
}

func TestPadRight_ExactLength(t *testing.T) {
	assert.Equal(t, "abcd", padRight("abcd", 4))
}

func TestPadRight_UnicodeArrow(t *testing.T) {
	// "← (h)" is 6 runes but more bytes; should pad to 14 runes
	got := padRight("← (h)", 14)
	assert.Equal(t, 14, len([]rune(got)))
}

func TestRenderHelp_ScrollIndicatorsAreSeparateLines(t *testing.T) {
	// At scroll=0, first visible content line should NOT be corrupted by an indicator
	result := renderHelp(60, 20, 0)
	lines := strings.Split(result, "\n")
	for _, line := range lines {
		// No line should contain both "↑" and "Keyboard Shortcuts"
		assert.False(t, strings.Contains(line, "↑") && strings.Contains(line, "Keyboard"),
			"scroll indicator should not be prepended to content line")
	}
}

func TestPluralize(t *testing.T) {
	assert.Equal(t, "0 comments", pluralize(0, "comment", "comments"))
	assert.Equal(t, "1 comment", pluralize(1, "comment", "comments"))
	assert.Equal(t, "2 comments", pluralize(2, "comment", "comments"))
	assert.Equal(t, "1 file", pluralize(1, "file", "files"))
	assert.Equal(t, "5 files", pluralize(5, "file", "files"))
}
