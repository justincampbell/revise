package git

import "testing"

func TestParsePatchGitDiff(t *testing.T) {
	raw := "diff --git a/x.go b/x.go\nindex 1..2 100644\n--- a/x.go\n+++ b/x.go\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n"
	d := ParsePatch(raw)
	if len(d.Files) != 1 || d.Files[0].Path != "x.go" || len(d.Files[0].Hunks) != 1 {
		t.Fatalf("%+v", d.Files)
	}
}

func TestParsePatchPlainUnifiedDiff(t *testing.T) {
	raw := "--- a/one.go\t2026-11-13 09:00:00\n+++ b/one.go\t2026-11-13 09:01:00\n@@ -1 +1 @@\n-x\n+y\n" +
		"--- /dev/null\n+++ b/two.go\n@@ -0,0 +1 @@\n+new\n" +
		"--- old.txt\n+++ /dev/null\n@@ -1 +0,0 @@\n-gone\n"
	d := ParsePatch(raw)
	if len(d.Files) != 3 {
		t.Fatalf("files: %+v", d.Files)
	}
	want := []struct {
		path   string
		status FileStatus
	}{{"one.go", StatusModified}, {"two.go", StatusAdded}, {"old.txt", StatusDeleted}}
	for i, w := range want {
		f := d.Files[i]
		if f.Path != w.path || f.Status != w.status || len(f.Hunks) != 1 {
			t.Errorf("file %d: got %q %v with %d hunks, want %q %v", i, f.Path, f.Status, len(f.Hunks), w.path, w.status)
		}
	}
}

func TestLooksLikePatch(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"diff --git a/x b/x\n", true},
		{"\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n", true},
		{"package main\n\nfunc main() {}\n", false},
		{"--- a list item in markdown\nmore text\n", false},
	}
	for _, c := range cases {
		if got := LooksLikePatch(c.raw); got != c.want {
			t.Errorf("%q: got %v", c.raw, got)
		}
	}
}
