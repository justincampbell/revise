# revise

A terminal UI for reviewing local git changes and sending feedback to [Claude Code](https://docs.anthropic.com/en/docs/claude-code).

<!-- TODO: Add demo video/gif -->

`revise` gives you a split-pane interface for browsing git diffs in the terminal — file list on the left, diff on the right. Add inline comments, stage or discard individual hunks, and cycle between branch, staged, and unstaged views. It's designed for reviewing your own changes before committing or sharing them with an AI assistant.

## Installation

### Homebrew

```sh
brew install justincampbell/tap/revise
```

### Go

```sh
go install github.com/justincampbell/revise@latest
```

### Binary releases

Download a prebuilt binary from the [GitHub Releases](https://github.com/justincampbell/revise/releases) page.

## Usage

Run from within a git repository:

```sh
revise
```

- On a **feature branch**, revise shows all changes compared to the merge base (as if opening a PR).
- On the **default branch**, it shows staged, unstaged, and untracked changes.

For a branch stacked on another feature branch, pass `--base <ref>` (or set `REVISE_BASE`) to compare against that branch instead of the default branch, so only this branch's own changes show:

```sh
revise --base origin/feature-b   # same range as git diff origin/feature-b...HEAD
```

`revise diff --base <ref>` does the same for the plain-text diff.

### Diff Modes

Cycle through modes with `Tab` / `Shift+Tab`:

| Mode | What it shows |
|------|--------------|
| **Branch** | Committed + staged + unstaged + untracked (broadest; default on feature branches) |
| **Staged** | Staged + unstaged + untracked |
| **Unstaged** | Unstaged + untracked only (narrowest) |

In **Branch** mode, filter the committed range to the last *N* commits with `<` / `>` instead of reviewing everything since the merge-base. `<` steps back in time (the most recent commit first, then one further back with each press); `>` steps forward (from the full branch it drops the oldest commit first, then continues toward the most recent). Both cycle back to the full branch at the ends.

`,` / `.` move the *end* of the range the same way: `,` drops the newest commit and `.` brings it back. To review a single commit, press `<` to select just the latest commit, then `,` / `.` to step that one commit back and forward through history. Working tree changes are layered on top while the range ends at `HEAD`, and dropped once it ends at an earlier commit.

While filtering, a **Commits** section appears at the top of the file-list pane listing the branch's commits (newest first) so you can see what's in scope: in-scope commits are highlighted with a `●`, and excluded commits are dimmed with a `·`. At the full branch the section is hidden.

### File Review

Review any file with comments:

```sh
revise <file>
revise --output comments.md <file>
```

Opens the file in a read-only review mode — all lines shown as context, git-specific keys disabled. Add comments, then quit — comments are printed to stdout on exit. Use `--output <file>` to write comments to a file instead.

Source is syntax-highlighted by file type. Markdown gets bold headings, inline `**bold**`/`` `code` ``, and fenced code blocks highlighted by their declared language (e.g. ` ```go `).

Prose files (Markdown, plain text, reStructuredText, AsciiDoc, Org, Textile) open with soft wrap on. Press `W` to turn it off.

Comments are also output on exit in normal git diff mode.

### Reviewing on behalf of a caller

When a script or agent launches revise for someone else's review, two flags (both work in diff and file review mode, and must come before any file argument) give it more structure:

```sh
revise --brief pr-123.md --verdict --output review.md
```

- `--brief <file>` shows a markdown file in a panel above the review: what the change is, what decisions it makes, and what to look at. `b` collapses it to a one-line strip and expands it again. A long brief scrolls with the mouse wheel over the panel, and `B` opens the whole brief full-screen to read and scroll.
- `--verdict` makes `q` open a **Finish review** prompt: `a` approve, `r` request changes, `q` quit without a verdict, `Esc` keep reviewing. After approve or request changes you can type an optional review-level comment. `Ctrl+C` always quits right away with no verdict.

With `--verdict`, the output is always written (even with no comments), and its first line is always `verdict: approve`, `verdict: request-changes`, or `verdict: none`. A review-level comment, if any, comes next as a `# Review` block, then the usual comments:

```
verdict: approve

# Review

> Looks good once the flag is renamed.

# Code Review Comments
...
```

Comments are saved per repo and branch, so quitting and relaunching resumes the review. Approving or requesting changes clears them, so a finished review doesn't come back on the next run. Quitting with no verdict keeps them. Pass `--fresh` to start with no saved comments.

If the branch changed between runs, each saved comment follows its line's content. A comment whose line no longer exists is listed under `# Outdated Comments` at the end of the output, quoting the line it was written on.

### Subcommands

| Command | Description |
|---------|-------------|
| `revise <file>` | Review a file with comments |
| `revise setup-cache` | Enable git's `core.untrackedCache` for faster refreshes |
| `revise styles` | Show file status color matrix for all staging states |
| `revise update [--pre]` | Update to the latest version |

### Features

- **Diff review** -- split-pane file list and diff viewer with color-coded diffs
- **Inline comments** -- add comments on any diff line, export for AI feedback
- **Hunk staging** -- stage, unstage, or discard individual hunks or entire files
- **File status colors** -- status indicators change color based on staging state (dim=branch, yellow=unstaged, green=staged, cyan=partial)
- **Merge conflicts** -- files with unresolved rebase/merge conflicts show a red `U`, their conflict markers are highlighted, and the status bar counts them; stage the file (`S`) once resolved
- **Mouse support** -- click to select files, scroll to navigate
- **NO_COLOR** -- respects the [`NO_COLOR`](https://no-color.org) environment variable

## Key Bindings

Press `?` inside revise to see the help overlay.

### General

| Key | Action |
|-----|--------|
| `←` (`h`) | Focus file list |
| `→` (`l`) | Focus diff view |
| `n` / `N` | Next / prev file (or search match while searching) |
| `Tab` / `Shift+Tab` | Cycle diff mode |
| `<` / `>` | Move start of commit range back / forward (Branch mode) |
| `,` / `.` | Move end of commit range back / forward (Branch mode) |
| `f` | Toggle fullscreen diff |
| `Esc` | Back to file list |
| `b` | Toggle brief panel (`--brief`) |
| `B` | Read the full brief, scrollable (`--brief`) |
| `?` | Toggle help |
| `q` | Quit (with `--verdict`: finish review) |
| `Ctrl+C` | Quit immediately (no verdict) |

### File List

| Key | Action |
|-----|--------|
| `j` / `k`, `↑` / `↓` | Navigate files |
| `Enter` | Select file and focus diff |
| `s` | Stage file |
| `u` | Unstage file |
| `D` | Discard file |

### Diff View

| Key | Action |
|-----|--------|
| `j` / `k`, `↑` / `↓` | Move cursor |
| `}` / `{` (`]` / `[`) | Next / prev blank line |
| `/` | Search the diff (highlights matches) |
| `n` / `N` | Next / prev search match (while searching) |
| `+` / `-` | More / fewer context lines (by 3; by 1 below 3) |
| `0` | Reset context lines to the default |
| `w` | Toggle hide whitespace |
| `W` | Toggle soft line wrap |
| `g` / `G` | Top / bottom |
| `Fn+↓` / `Fn+↑` | Page down / up |
| `Enter` / `c` | Add/edit comment on line |
| `d` | Delete comment on line |
| `s` / `S` | Stage hunk / file |
| `u` / `U` | Unstage hunk / file |
| `D` | Discard hunk |

### Global

| Key | Action |
|-----|--------|
| `e` | Export comments to clipboard |
| `E` | Open current file at cursor line in `$VISUAL`/`$EDITOR` (fallback: `vi`) |
| `!` | Report issue on GitHub |

## Claude Code Plugin

revise ships a Claude Code plugin (in [`plugin/`](plugin/)) that adds a `/revise` skill: Claude opens revise for you to review, then reads your inline comments back and works through them.

```sh
/plugin marketplace add justincampbell/revise
/plugin install revise@revise
```

The plugin and the binary install separately — the skill assumes `revise` is already on your PATH. See [`plugin/README.md`](plugin/README.md) for details.

- `/revise` — review the current diff, then address the comments you leave.
- `/revise <file>` — review a single file (e.g. a plan), then address the comments.

## Inspiration

- [difit](https://github.com/yoshiko-pg/difit) -- browser-based local diff viewer with comment/copy-prompt features
- [gitui](https://github.com/extrawurst/gitui) -- fast terminal UI for git

## License

[MIT](LICENSE)
