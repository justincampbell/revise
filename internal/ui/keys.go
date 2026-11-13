package ui

// Binding describes a keyboard shortcut for display in help.
type Binding struct {
	Key     string
	Desc    string
	GitOnly bool // true for bindings that only apply in git diff mode
	Live    bool // true for git-only bindings that also need a live repo, not a patch file
}

// BindingGroup is a named group of keyboard shortcuts.
type BindingGroup struct {
	Name     string
	Bindings []Binding
}

// allBindings is the single source of truth for all keyboard shortcuts.
// The help overlay and --help output are generated from this list.
var allBindings = []BindingGroup{
	{"General", []Binding{
		{Key: "← (h)", Desc: "Focus file list", GitOnly: true},
		{Key: "→ (l)", Desc: "Focus diff view", GitOnly: true},
		{Key: "n/N", Desc: "Next/prev file", GitOnly: true},
		{Key: "Tab/S-Tab", Desc: "Cycle diff mode", GitOnly: true, Live: true},
		{Key: "</>", Desc: "Move start of commit range (Branch mode)", GitOnly: true, Live: true},
		{Key: ",/.", Desc: "Move end of commit range (Branch mode)", GitOnly: true, Live: true},
		{Key: "f", Desc: "Toggle fullscreen diff", GitOnly: true},
		{Key: "Esc", Desc: "Back to file list", GitOnly: true},
		{Key: "r", Desc: "Force refresh diff", GitOnly: true, Live: true},
		{Key: "b", Desc: "Toggle brief panel (--brief)"},
		{Key: "B", Desc: "Read the full brief, scrollable (--brief)"},
		{Key: "?", Desc: "Toggle help"},
		{Key: "q", Desc: "Quit (--verdict: finish review)"},
		{Key: "Ctrl+C", Desc: "Quit immediately (no verdict)"},
	}},
	{"Finish Review (--verdict)", []Binding{
		{Key: "a", Desc: "Approve"},
		{Key: "r", Desc: "Request changes"},
		{Key: "q", Desc: "Quit without a verdict"},
		{Key: "Esc", Desc: "Keep reviewing"},
	}},
	{"File List", []Binding{
		{Key: "j/k, ↑/↓", Desc: "Navigate files", GitOnly: true},
		{Key: "Enter", Desc: "Select file and focus diff", GitOnly: true},
		{Key: "c", Desc: "Add/edit file comment", GitOnly: true},
		{Key: "d", Desc: "Delete file comment", GitOnly: true},
		{Key: "s", Desc: "Stage file", GitOnly: true, Live: true},
		{Key: "u", Desc: "Unstage file", GitOnly: true, Live: true},
		{Key: "D", Desc: "Discard file", GitOnly: true, Live: true},
	}},
	{"Diff View", []Binding{
		{Key: "←/→ (h/l)", Desc: "Scroll horizontally"},
		{Key: "j/k, ↑/↓", Desc: "Move cursor"},
		{Key: "}/{ (]/[)", Desc: "Next/prev blank line"},
		{Key: "+/-", Desc: "More/fewer context lines (by 3)", GitOnly: true, Live: true},
		{Key: "0", Desc: "Reset context to default", GitOnly: true, Live: true},
		{Key: "w", Desc: "Toggle hide whitespace", GitOnly: true, Live: true},
		{Key: "W", Desc: "Toggle soft line wrap"},
		{Key: "g/G", Desc: "Top/bottom"},
		{Key: "Fn+↓/↑", Desc: "Page down/up"},
		{Key: "Enter/c", Desc: "Add/edit comment on line"},
		{Key: "m", Desc: "Toggle mark on line"},
		{Key: "d", Desc: "Delete comment/mark on line"},
		{Key: "s/S", Desc: "Stage hunk/file", GitOnly: true, Live: true},
		{Key: "u/U", Desc: "Unstage hunk/file", GitOnly: true, Live: true},
		{Key: "D", Desc: "Discard hunk", GitOnly: true, Live: true},
	}},
	{"Search", []Binding{
		{Key: "/", Desc: "Search in diff"},
		{Key: "n/N", Desc: "Next/prev match"},
		{Key: "Esc", Desc: "Clear search"},
	}},
	{"Global", []Binding{
		{Key: "e", Desc: "Export comments to clipboard"},
		{Key: "E", Desc: "Open current file at cursor line in $VISUAL/$EDITOR"},
		{Key: "C", Desc: "Clear all comments"},
		{Key: "Ctrl+U", Desc: "Apply available update", GitOnly: true},
		{Key: "!", Desc: "Report issue on GitHub"},
	}},
	{"Comment Input", []Binding{
		{Key: "Enter", Desc: "Save comment"},
		{Key: "Esc", Desc: "Cancel"},
	}},
}

// BindingGroups returns all keyboard shortcut groups.
func BindingGroups() []BindingGroup {
	return allBindings
}

// FileReviewBindingGroups returns binding groups with git-only bindings filtered out.
func FileReviewBindingGroups() []BindingGroup {
	return bindingGroupsWhere(func(b Binding) bool { return !b.GitOnly })
}

// PatchBindingGroups returns binding groups without the ones that need a
// live repo, for reviewing a patch file.
func PatchBindingGroups() []BindingGroup {
	return bindingGroupsWhere(func(b Binding) bool { return !b.Live })
}

func bindingGroupsWhere(keep func(Binding) bool) []BindingGroup {
	var groups []BindingGroup
	for _, g := range allBindings {
		var bindings []Binding
		for _, b := range g.Bindings {
			if keep(b) {
				bindings = append(bindings, b)
			}
		}
		if len(bindings) > 0 {
			groups = append(groups, BindingGroup{Name: g.Name, Bindings: bindings})
		}
	}
	return groups
}
