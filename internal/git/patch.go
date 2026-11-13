package git

import "strings"

// ParsePatch parses a patch from anywhere: git's own format, or a plain
// unified diff (diff -u, an agent's hand-made patch) with only ---/+++
// headers, which gets the diff --git lines Parse keys files on.
func ParsePatch(raw string) *Diff {
	if strings.Contains(raw, "\ndiff --git ") || strings.HasPrefix(raw, "diff --git ") {
		return Parse(raw)
	}
	lines := strings.Split(raw, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		if i+1 < len(lines) && strings.HasPrefix(lines[i], "--- ") && strings.HasPrefix(lines[i+1], "+++ ") {
			oldPath, newPath := patchPath(lines[i][4:]), patchPath(lines[i+1][4:])
			path := newPath
			if newPath == "" {
				path = oldPath
			}
			out = append(out, "diff --git a/"+path+" b/"+path)
			switch {
			case oldPath == "":
				out = append(out, "new file mode 100644")
			case newPath == "":
				out = append(out, "deleted file mode 100644")
			}
		}
		out = append(out, lines[i])
	}
	return Parse(strings.Join(out, "\n"))
}

// patchPath is a ---/+++ header's path without its a/ or b/ prefix or the
// timestamp diff -u appends, or "" for /dev/null.
func patchPath(s string) string {
	if i := strings.IndexByte(s, '\t'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if s == "/dev/null" {
		return ""
	}
	for _, p := range []string{"a/", "b/"} {
		if strings.HasPrefix(s, p) {
			return s[len(p):]
		}
	}
	return s
}

// LooksLikePatch is whether raw opens with a diff: a diff --git line, or a
// ---/+++ pair followed by a hunk, after any blank lines.
func LooksLikePatch(raw string) bool {
	lines := strings.Split(strings.TrimLeft(raw, "\n"), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "diff --git ") {
		return true
	}
	return len(lines) >= 3 && strings.HasPrefix(lines[0], "--- ") && strings.HasPrefix(lines[1], "+++ ") && strings.HasPrefix(lines[2], "@@")
}
