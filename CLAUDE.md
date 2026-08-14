# revise

A terminal UI for reviewing local git changes and sending feedback to Claude Code.

## Project Overview

`revise` is a Go TUI application built with [Bubbletea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss). It provides a split-pane interface for reviewing git diffs: a file list on the left and a diff viewer on the right.

## Tech Stack

- **Language**: Go
- **TUI framework**: `github.com/charmbracelet/bubbletea` (Elm architecture)
- **Styling**: `github.com/charmbracelet/lipgloss`
- **Mouse support**: `tea.WithMouseCellMotion()` enabled in main

## Maintaining This File

Keep CLAUDE.md current as the project evolves. Update it when:
- A key decision is made or reversed (diff strategy, UI layout, styling rules)
- A new pattern or convention is established (testing approach, helper APIs)
- A bug is fixed that reveals a non-obvious constraint (e.g. bubbletea Esc → `"esc"`, `parseFilePath` noprefix handling)
- New files or packages are added to the architecture

Do not add speculative or aspirational content — only document what is true now. Planned features belong in GitHub issues, not here.

## Workflow

Work is tracked in GitHub issues. When asked, pick up issues one at a time (or in small related groups). Every change goes through a PR:

1. Create a feature branch from `main`
2. Implement the change with tests
3. Run `make install` so the user can manually test
4. Open the PR (draft if not ready for review)
5. When asked to merge, wait for CI to pass first
6. After merge, pull main and rebase any remaining branches

When adding or changing user-facing features, check whether these need updating:
- **`keys.go`** — keyboard binding definitions (single source of truth for help + CLI)
- **Help overlay** — generated from `keys.go`, but verify grouping/descriptions
- **CLAUDE.md** — architecture map, key decisions
- **README.md** — if the feature is user-facing or changes install/usage
- **CHANGELOG.md** — add an entry for the change

## Development Approach

Follow TDD for all logic changes: write a failing test first, then implement. This applies to:
- Git operations (`internal/git/`)
- Model/input routing logic (`internal/ui/model.go`)
- Scroll and navigation behavior
- String utilities (`padRight`, `truncate`, `parseFilePath`, etc.)
- Key handling

UI rendering is excluded from TDD — Lipgloss layout, visual styling, and the help overlay appearance require a terminal to verify and should be tested manually.

### Testing git operations

Git functions shell out via `exec.Command` — do not replace with go-git. Tests use a `TestRepo` helper (defined in `internal/git/testhelper_test.go`) that creates real git repos in `t.TempDir()`.

Key rules:
- `NewTestRepo` sets the default branch to `main` via `git symbolic-ref` (portable across all git versions) and configures local `user.email`/`user.name` so commits work without global git config
- Call `r.Chdir()` at the start of each test — git functions use the process working directory implicitly
- Do **not** use `t.Parallel()` in tests that call `Chdir()` — `os.Chdir` is process-global
- Without a remote, `DefaultBranch()` falls back to `"main"` — name the default branch `main` in test repos and this works automatically
- For `DefaultBranch()` detection tests specifically, create a bare repo and add it as `origin`

`TestRepo` API:
```go
NewTestRepo(t)               // git init + config
r.WriteFile(path, content)   // write file to working tree
r.RemoveFile(path)           // delete file
r.Add(paths...)              // git add
r.Commit(message)            // git commit
r.CheckoutNewBranch(branch)  // git checkout -b
r.Chdir()                    // os.Chdir to repo, restored in t.Cleanup
r.StagedDiffRaw()            // git diff --cached
r.UnstagedDiffRaw()          // git diff
r.StatusPorcelain()          // git status --porcelain
```

## Formatting

- ALWAYS format Go code you write with `goimports`. If `goimports` is not available, use `gofmt`.
- Run `make lint` to check for lint issues before committing.

## Build & Run

```sh
make           # lint + test (default)
make build     # build revise + revise@VERSION
make install   # install revise + revise@VERSION to GOBIN
make test      # go test ./...
make lint      # go.mod tidy check + golangci-lint
make clean     # remove binaries
```

`make build` and `make install` produce two binaries: `revise` (for normal use) and `revise@VERSION` (e.g. `revise@v0.2.0` on a tag, `revise@v0.2.0-gb18a73d` on a dev build). The versioned copy lets you keep and compare specific builds side-by-side.

## Architecture

```
main.go                        # entry point, flag parsing, program setup
internal/
  git/
    types.go                   # Diff, FileDiff, Hunk, Line types
    diff.go                    # GetDiff, branch detection, merge-base logic, git commands
    merge.go                   # diff composition: mergeFileDiffs, tagHunks, composeBranch/WorkingTree
    compose_strategy.go        # Branch-mode overlap collapse: composeOverlap, line-range intersection
    compose_strategy_test.go   # interval + overlap-collapse integration tests
    apply.go                   # stage/unstage/discard hunks via git apply
    parse.go                   # unified diff parser
    format.go                  # plain-text diff formatter (revise diff subcommand)
    untracked.go               # untracked file detection
    merge_test.go              # mergeFileDiffs/compose unit tests
    merge_bench_test.go        # merge performance benchmarks
    parse_test.go              # parser unit tests
    apply_test.go              # stage/unstage/discard integration tests
    format_test.go             # formatter tests
    diff_integration_test.go   # GetDiff/StagedDiff/etc integration tests (real git repos)
    testhelper_test.go         # TestRepo helper for integration tests
  refresh/
    policy.go                  # adaptive cadence policy (NextDelay, Debounce); pure logic
    policy_test.go             # table-driven unit tests
  fswatch/
    watcher.go                 # fsnotify wrapper: watches tracked dirs + git dir, coalesces bursts
    watcher_test.go            # integration tests using real git tempdirs
  comments/
    store.go                   # JSON persistence for comments (Save/Load/StorePath)
    store_test.go              # persistence unit tests
  devwatch/
    devwatch.go                # poll a binary for changes, fire callback on replacement (--dev flag)
    devwatch_test.go           # watcher unit tests
  editor/
    editor.go                  # build $VISUAL/$EDITOR command with file+line args (E key)
    editor_test.go             # unit tests for editor command construction
  update/
    update.go                  # self-update via go-selfupdate (CheckForUpdate, ApplyUpdate)
    update_test.go             # integration tests (skipped in short mode)
  ui/
    model.go                   # root Bubbletea model, layout, input routing
    filelist.go                # left panel: file list
    diffview.go                # right panel: diff renderer + scroll
    keys.go                    # keyboard binding definitions (single source of truth)
    styles.go                  # all Lipgloss styles, NO_COLOR support
    theme.go                   # color palettes + chroma style entries per theme
    syntax.go                  # chroma syntax highlighting, indent guides, Markdown fences
    syntax_test.go             # highlight, fence detection, indent guide tests
    comment.go                 # comment types, serialization for persistence
    comment_test.go            # comment encode/decode tests
    anchor.go                  # content anchors for persisted comments; re-anchor / outdated on load
    anchor_test.go             # reanchor, capture, round-trip, outdated export tests
    review.go                  # --brief panel and --verdict prompt / export header
    review_test.go             # brief layout, verdict key flow, export format tests
    help.go                    # help overlay
    textbox.go                 # soft-wrapping free-text input (comment + review boxes), asTyped burst guard
    textbox_test.go            # wrap/grow, newline flattening, multi-rune burst tests
    model_test.go              # model key routing tests
    filelist_test.go           # navigation and truncate tests
    diffview_test.go           # scroll logic and gutter format tests
    border_snapshot_test.go    # golden tests for pane border composition
    help_test.go               # help overlay, padRight, pluralize tests
    styles_demo.go             # --styles-demo output for visual testing
.claude-plugin/
  marketplace.json             # marketplace manifest at repo root (so `/plugin marketplace add justincampbell/revise` finds it); plugin source ./plugin
plugin/                        # the Claude Code plugin itself
  skills/revise/SKILL.md       # /revise skill instructions
  CLAUDE.md                    # plugin-level instructions (loaded when enabled)
  README.md                    # plugin install/usage docs
```

## Key Decisions

### Claude Code Plugin (`plugin/`)

revise ships its own Claude Code plugin so `/revise` is distributed from the same repo as the binary (the binary and plugin install separately — the skill assumes `revise` is already on PATH). The `/revise` skill launches revise with `--output <tmpfile>`, waits for the user to quit, then reads the comments back and works through them — the automated version of the manual "review in revise, paste the `# Code Review Comments` output into Claude" loop.

- In tmux it opens revise in a `display-popup -E` (near-fullscreen, 90%×90%), which **blocks until the popup closes** — so the launching call returns exactly when the user quits revise. Outside tmux it asks the user to run revise themselves.
- `--output` must precede the positional file arg (`revise --output <out> <file>`); Go's `flag` package stops parsing at the first positional, so the reverse order silently drops the flag.
- `/revise` reviews the current diff; `/revise <file>` reviews a single file. The export format the skill parses (`## <file>`, `<n>: \`code\``, `> comment`, file-level bare `> comment`, `> [flagged]`) is produced by `formatExport` in `internal/ui/comment.go`.



### Diff Strategy

Four modes: ModeBranch (broadest), ModeStaged, ModeStagedOnly, ModeUnstaged (narrowest). Tab/Shift+Tab cycles.

- Default mode: ModeBranch on feature branches (broadest), ModeStaged on default branch
- Default branch is auto-detected via `origin/main`, `origin/master`, then `git symbolic-ref refs/remotes/origin/HEAD`
- Working tree changes for the same path replace branch diff entries (latest state wins)
- `IsOnDefaultBranch()` checks if merge-base == HEAD; re-evaluated on every diff refresh so Branch mode appears dynamically after `git checkout -b`
- Per-mode git functions: `BranchDiff()`, `WorkingTreeDiff()`, `StagedOnlyDiff()`, `UnstagedOnlyDiff()`
- Untracked files are merged into "Unstaged" — no separate untracked mode

#### Branch-mode commit range (`<` / `>` start, `,` / `.` end)

Branch mode can be narrowed from "everything since the merge-base" to any contiguous range of the branch's commits. Two bounds:

- **Start** (`<` / `>`, `branchDepth`): cycles through `[full, end, end+1, …, total-2]` in newest-first index terms, so it never passes the end. With the end at HEAD this is `[full, last 1, …, last total-1]` ("last total" ≡ full, so it's skipped). `<` goes **back in time** (from full it jumps to a single commit at the end), `>` goes **forward in time** (from full it drops the oldest). Both wrap to full.
- **End** (`,` / `.`, `branchSkip` = newest commits excluded): `,` moves back in time, `.` forward toward HEAD; clamps (no wrap). When the range is a single commit, the start moves with it, so `,`/`.` step one commit through history — this is the "review one commit" flow (`<` then `,`…).
- Working tree changes are layered on top only while the end is HEAD (`branchSkip == 0`). With an earlier end, the working tree describes HEAD rather than that commit, so `branchDiff` skips it and tags every hunk `SourceBranch` — which also makes stage/unstage/discard refuse them.

- `git.BranchDiffRange(ctx, hideWS, depth, skip, overlap)` sets the `from` ref via `branchFromRef` (`depth <= 0` or `>= commitsAhead` → merge-base; otherwise `HEAD~depth`) and the `to` ref via `branchToRef` (`HEAD~skip`, or `HEAD` when skip is 0 or would leave the range empty). It only starts the working-tree diff when the range ends at HEAD. It also returns `CommitsAhead(mergeBase)`. `BranchDiff`/`BranchDiffOptions` are thin `depth=0, skip=0` wrappers over the shared `branchDiff` core.
- Model state: `branchDepth`, `branchSkip`, and `branchCommitList` (commits ahead of merge-base, newest first). `branchRange()`/`setBranchRange()` convert to/from newest-first indices `(end, start)` — `adjustBranchDepth`/`adjustBranchEnd` do their arithmetic there, and `setBranchRange` maps `start == total-1` back to `depth = 0`. `diffLoadedMsg` carries the list with an `isBranchLoad` flag (true only for `ModeBranch` loads) so non-Branch loads don't clobber the list or the selection. `setBranchCommits` clamps a now-invalid depth to 0, and resets both bounds if the skip no longer fits (e.g. after reset/squash).
- The knobs are no-ops when not in Branch mode or when fewer than 2 commits are ahead. The status bar shows the state via `branchDepthHint()` using `commitRangeLabel` (`all N commits  </> ,/. filter` at full; e.g. `commit 3 of 5  </> start  ,/. end` while filtering — commits are numbered oldest = 1). The `mergeBase == HEAD` case (default branch behind remote) has `commitsAhead == 0`, so the range never applies there.

##### Commit list in the file-list pane

While filtering (Branch mode, `branchDepth != 0 || branchSkip != 0`), a "Commits" section renders above the file list so you can see *which* commits are in scope. It's **hidden at the full branch**.

- `git.BranchCommits()` returns `[]git.CommitInfo{SHA, ShortSHA, Subject}` for `mergeBase..HEAD`, newest first (parsed from `git log --format=%H%x1f%h%x1f%s`, splitting on the ASCII unit separator so subjects can't break parsing). Loaded once at startup via `branchCommitsMsg` and refreshed on every Branch-mode diff load.
- `syncBranchCommits` pushes the list + `branchDepth` + `branchSkip` + the `showCommits` flag into `fileListModel`; it's called on load, on startup priming, and immediately on a range key (so the highlight moves before the reload completes).
- Rendering lives in `filelist.go` (`renderCommitsLines`/`renderCommitRow`, manual TDD per the UI-rendering rule, but the geometry — `effectiveDepth`/`commitRowsShown`/`commitsSectionHeight`/`viewHeight` — and `commitRangeLabel` are unit-tested). The section is a range header (`commitRangeLabel`, capitalized) + one row per commit (`●` in scope, `·` excluded/dim) + separator. `viewHeight()` subtracts `commitsSectionHeight()` so the file viewport and all scroll math shrink to make room. Rows are capped (`commitsMinFileRows` reserve) with a `… +N more` summary when a short pane can't show every commit; when the in-scope range doesn't fit from the top, the visible window starts at the range's end (`branchSkip`) so selected commits deep in history stay visible.

#### Branch-mode overlap collapse (`o`)

When a file is changed both in a commit and again in the working tree, plain stacking (`composeBranch` → `mergeFileDiffs`) appends a `[branch]` hunk and a `[staged]`/`[unstaged]` hunk for the same lines, exposing an intermediate state (the committed value shown as the working-tree hunk's base) that never exists on disk. Overlap collapse replaces those with a single net `[overlap]` hunk (`SourceOverlap`), diffed straight from the committed range's base ref to the working tree.

- `branchDiff(contextLines, hideWhitespace, depth, skip, overlap)` takes a runtime flag. `overlap == false` → `composeBranch` (stack, unchanged); `true` → `composeOverlap` (in `compose_strategy.go`). The remote-divergence case (`mergeBase == HEAD`) always stacks — there's no local commit layer to overlap — and a range ending before HEAD (`branchSkip > 0`) has no working-tree layer, so `overlap` is moot there. `BranchDiffRange` exposes the flag; `BranchDiff`/`BranchDiffOptions` stay stack-only (`false`) wrappers. `revise diff` passes `--overlap` through.
- **Per-file, not whole-diff.** `composeOverlap` collapses only files whose committed and working-tree edits touch **overlapping line ranges**; files that changed at disjoint lines keep their tagged stack (so provenance is preserved where it isn't misleading). Overlap is decided by interval intersection in **HEAD coordinates** — the committed range's new-side ranges (`newSideRanges`) vs `git diff HEAD`'s old-side ranges (`oldSideRanges`). Collapsed hunks come from `git diff <from>` (`from` = merge-base or `HEAD~depth`), re-tagged `SourceOverlap`.
- **Cost is conditional.** Only files present in *both* the committed diff and the working-tree diff can overlap; if that candidate set is empty, `composeOverlap` returns the plain stack with **zero** extra git calls. When non-empty, the two helper diffs (`git diff HEAD`, `git diff <from>`) are scoped to just the candidate paths (`-- <paths>`). This matters given many concurrent instances on shared worktrees.
- Model state: `mergeOverlap bool` (default **true**), toggled by `o` (git-only key, no-op in file review), threaded into the `ModeBranch` branch of `loadDiffWithOptions`. `main.go`'s initial branch paint passes `overlap=true` to match. The toggle sets a transient `statusMsg` ("Overlap collapse: on/off").
- **Rendering caveat:** collapsed hunks carry `SourceOverlap`, not `SourceBranch`/`SourceStaged`/`SourceUnstaged`, so per-hunk stage/unstage/discard on an `[overlap]` hunk isn't attributable to a single layer. The `[overlap]` tag matches the other source tags' italic styling but renders in its own accent color (`overlapFg`, a purple, via `hunkOverlapTagStyle`) to distinguish it from the dim source tags.

### UI Layout

- Fixed file list width: 30 chars (or `width/3` on narrow terminals < 80 cols)
- Panel height: terminal height minus 3 rows (status bar + mode slider)
- Fullscreen mode hides file list, expands diff to full width

### Styling

- Color-coded diff lines: green/dark-green-bg for additions, red/dark-red-bg for removals
- Bold gutter with line numbers (old/new), width 11
- Respects `NO_COLOR` env var — strips all colors when set
- Focused panel gets cyan border; unfocused gets dim border
- Help overlay uses yellow border to distinguish from panels
- Lipgloss v2 `Width(n)`/`Height(n)` are the total size, including padding **and borders** — content area is `n - border - padding`. Pre-wrapped text wider than that gets re-wrapped by lipgloss, so the box grows taller than computed (this hid the top of the `--brief` panel).
- `theme.go` resolves a `themeColors` palette per theme. The `auto`/`auto-daltonized` themes consult `isDark` (detected via `lipgloss.HasDarkBackground`): on a dark terminal they use ANSI named colors to adopt the terminal's palette, but on a light terminal those (notably white/yellow) are illegible, so `autoPalette`/`autoDaltonizedPalette` mirror the curated `github-light` palettes. Diff-line backgrounds are baked into syntax-highlight tokens, so a dark `addedBg`/`removedBg` on a light terminal makes the dark highlight text unreadable — this is why the palette must follow `isDark` (#198). `ThemeAutoDaltonized` therefore also appears in `chromaStyleEntries` (it only reaches there on a light terminal; dark selects the `native` chroma style first in `highlightLine`).

### Syntax Highlighting

`internal/ui/syntax.go` highlights each line via chroma (`highlightLine`), keyed by `lexerFor(filePath)`. Highlighting is **line-by-line** so it composes with per-line diff backgrounds and the per-line cache — the trade-off is that multi-line lexer state (block comments, raw strings) isn't tracked, which is acceptable and consistent for all languages. Per-theme token colors live in `theme.go` (`chromaStyleEntries`); the custom `chromaFormatter` bakes the diff background into every token so ANSI resets don't clear it mid-line.

Markdown gets two extras (#194):
- **Headings**: chroma only emits `GenericHeading`/`GenericSubheading` when the line ends in a newline, so `highlightLine` appends `\n` before tokenising (the formatter trims and skips the resulting empty token). The formatter force-bolds heading tokens so they stand out even under named chroma styles (e.g. "github") that don't bold them; custom themes also give headings a color in `theme.go`.
- **Fenced code blocks**: `buildLines` runs a per-hunk fence state machine (`codeFenceLang` detects ` ``` `/`~~~` open/close + info-string language). Lines inside a fence are highlighted with the declared language via the `langOverride` param threaded through `renderDiffLine` → `highlightLine` (`lexerByName`, case-insensitive, alias-aware). `langOverride` is part of the highlight cache key. Fence state resets per hunk since a diff's hidden gaps make cross-hunk tracking unreliable. Only active for Markdown files (`isMarkdownFile`).

### File Review Mode

`revise <file>` opens any file in a read-only review mode with full comment support. All lines are shown as context (no diff coloring). Starts fullscreen with diff view focused. Git-specific keys (stage/unstage/discard, mode cycling, context lines, whitespace toggle) are disabled — guarded by a single `fileReviewMode` check per key group in the Update handlers. The help overlay filters bindings via `FileReviewBindingGroups()` which uses the `GitOnly` flag on `Binding`.

Navigation note (applies to all modes, not just file review): `}`/`{` (`]`/`[`) jump to the next/previous blank line (Vim-style paragraph boundary) via `nextParagraph`/`prevParagraph`. There is no dedicated hunk-to-hunk navigation — in a diff the nearest blank line usually sits at the next change, so paragraph jumping doubles as change-to-change navigation and stays consistent across modes (#122). Blank lines are flagged at build time as `lineRef.isBlank`. (`hunkStarts`/`currentHunkIndex` remain, used by hunk stage/unstage/discard.)

Comments are output to stdout on exit (both in file review and git diff modes), enabling integration with Claude Code: Claude launches `revise`, user reviews and comments, comments print on close.

### Brief and Verdict (`--brief`, `--verdict`)

For callers (e.g. a planning session) that launch revise for someone else's review. Both apply to diff and file review mode via `reviewOptions.apply` in `main.go`.

- **Brief**: `WithBrief` stores the markdown lines; `renderBrief` draws a bordered panel (highlighted line by line as Markdown, word-wrapped, capped at `briefMaxLines` with a `… +N more lines` row) or, when collapsed with `b`, a one-row `▸ Brief: <title>` strip. `briefHeight()` is subtracted in `updateLayout` and from mouse click Y; a click inside the brief toggles it. The wheel over an expanded panel scrolls it (`briefScroll`; the panel height stays fixed). `B` opens the full-screen reader (`briefReading`, `briefReadScroll`). `View` returns `renderBriefReader` alone, and `updateBriefReader` is modal: j/k, PgUp/PgDn (also space/d/u), g/G, and the wheel scroll it; Esc/q/B close it; Ctrl+C quits with no verdict.
- **Verdict**: `WithVerdict` makes `q` open a centered prompt (`verdictPrompt`). `a`/`r` set the verdict and open `reviewInput` for an optional review-level comment; Enter quits, Esc goes back to the prompt and resets the verdict. `Ctrl+C` always quits with `none`. These modal states are checked first in `Update`'s key handling.
- **Output contract**: with `--verdict`, `ExportedComments` is never empty and its first line is exactly `verdict: <approve|request-changes|none>` (callers parse it with `head -1`), followed by an optional `# Review` block, then the unchanged `formatExport` output (and `# Outdated Comments`, if any). Without `--verdict` the output is byte-for-byte the same as before.

### Keyboard Bindings

All bindings are defined in `internal/ui/keys.go` (`allBindings`) and used to generate both the in-app help overlay (`?`) and the `--help` CLI output. This is the single source of truth — do not define bindings elsewhere. Each `Binding` has a `GitOnly` flag — when true, the binding is hidden in file review mode help and disabled in input handling.

Bubbletea maps the Escape key to the string `"esc"` (not `"escape"`) — use `case "esc":` in switch statements.

### Mouse Support

- Scroll wheel up/down: scrolls whichever panel the cursor is over (help overlay intercepts scroll when visible)
- Left click on file list: selects the file at that row (accounts for border + header offset)
- Panel detection uses X position relative to file list width

### Comment Persistence

Comments are persisted to `os.TempDir()/revise/<hash>.json` where hash = `sha256(repoRoot + ":" + branchName)[:16]`. Auto-saved on every add/edit/delete, loaded on startup. The `internal/comments/` package handles storage; `internal/ui/comment.go` handles serialization between the internal `commentKey` struct and string-keyed JSON.

Keys are line numbers, so a branch rewritten between runs used to restore comments onto unrelated lines. `internal/ui/anchor.go` fixes this:
- `saveComments` calls `captureAnchors`, which records each comment's and mark's trimmed line content.
- On load, `reanchor` checks it against `workingTreeSource`: the working-tree file for the new side (falling back to the diff if unreadable), and the diff's old lines for removed lines. If the same line still matches, nothing changes. If the content moved, the comment moves to the nearest free matching line. If the content is gone, the comment becomes an `outdatedComment` and is exported under `# Outdated Comments`; outdated marks are dropped.
- Anchors and outdated comments are stored under `anchor:` / `outdated:` prefixed keys in the same flat string map. They fail `decodeCommentKey`, so older builds skip them instead of failing to load.
- Comments without an anchor (written by older builds) and file-level comments are never moved.

`--fresh` deletes the store before startup. With `--verdict`, finishing a review (approve or request changes) deletes it on exit, while a `none` exit keeps it so an accidental quit can be resumed.

File-level comments use `lineNum: 0` in the `commentKey` struct (diff line numbers are always >= 1). They are displayed at the top of the diff view before hunks, and exported as "File comment: ..." in the export format.

### Auto-refresh

Three pieces, each with one job:

- **`internal/refresh/`** — pure cadence policy. `NextDelay(lastDuration)` clamps `multiplier × lastDuration` to `[Min, Max]` so cadence self-throttles when `git status` is slow (10-20 revise instances on worktrees of one repo cause I/O contention; see #129). `Debounce(lastStart, now)` returns the wait until the next refresh request can fire.
- **`internal/fswatch/`** — fsnotify wrapper. Watches the parent directories of tracked files (via `git ls-files`, so it's gitignore-correct without walking node_modules) plus the git directory itself (filtered to `index`/`HEAD`). Coalesces event bursts into a single emitted `Event`.
- **`internal/ui/model.go`** — wires them together. `requestRefresh()` is the single funnel for FocusMsg, fsEventMsg, and scheduled ticks. It bumps a `pollGen` counter on every request so any earlier in-flight `tea.Tick` becomes stale and is dropped (eliminates the "scheduled at +25s, focus at +24.9s" dead zone).

The fs watcher is attached via `Model.WithFSWatcher(w)`. If `fswatch.New` fails (network FS, FD limits) or `--no-watch` / `REVISE_NO_WATCH=1` is set, the model gets no watcher and auto-refresh runs on a timer only.

### Diff Parsing

- `parseFilePath` handles both standard (`diff --git a/foo b/foo`) and no-prefix (`diff --git foo foo`) formats — the latter occurs when `diff.noprefix=true` is set in the user's git config
- `padRight` and all column-width calculations use rune count (`len([]rune(s))`), not byte length, to handle multi-byte Unicode characters like arrow symbols correctly

### Incremental Search

`/` opens a search box (rendered in the status bar, not as an overlay) for incremental search in the diff view. Design (#72):

- **Scope**: the current file's diff only. `setFile` clears the search, so switching files resets it. Cross-file search was deliberately left out to keep `n`/`N` unambiguous.
- **Case-insensitive**, rune-safe matching via `matchRanges` (returns `[start,end)` rune-index ranges) and `lineContainsQuery`.
- **Highlighting happens at build time but preserves syntax colors**: `buildLines` passes `m.searchQuery` to `renderDiffLine`, which first renders the line normally (syntax highlight or base diff-line style), then calls `overlaySearchHighlight` to re-style *only the matched columns* with `searchMatchStyle`. The overlay slices the already-styled string by visual column (`clipCols` → `ansi.TruncateLeft`/`ansi.Truncate`, then `ansi.Strip` + restyle the matched slice), so the rest of the line keeps its colors. `matchColumnRanges` converts rune-index matches to visual columns (wide-rune-safe). `setSearch` calls `buildLines` on every keystroke; matches don't add/remove lines, so cursor indices stay stable.
- **Match list**: `searchMatches` holds navigable line indices containing the query; `searchIdx` is the current position (-1 when none). `computeSearchMatches` scans `lineRef.content` (plain source text, stored at build time).
- **Navigation**: `nextMatch`/`prevMatch` wrap. After moving, `ensureMatchVisible` scrolls horizontally (when wrap is off) so an off-screen match is brought into the viewport. `n`/`N` in `model.go` route to these when `searchQuery != ""`, otherwise to next/prev file (the default). While the search box is open, all keys (including `n`/`N`) feed the query.
- **Lifecycle**: `/` → `startSearch` (records `searchOrigin = cursor`, focuses the diff view). Typing → `setSearch` (incremental: rebuild, recompute, jump to first match at/after `searchOrigin`, wrapping). `Enter` commits (box closes, query/matches retained, status bar shows `current/total` + nav hint). `Esc` clears — both inside the box and after committing (a guard before the main key switch in `Update` intercepts `esc` when `searchQuery != ""`).

### Free-text Inputs

The comment box (`diffView.textInput`) and the `--verdict` review box (`reviewInput`) are `bubbles/textarea` models built by `newTextBox`. They stay single-line (the InsertNewline binding is disabled, and pasted newlines are flattened to spaces), soft-wrap, and grow with the text:

- Width and height are set in Update, never in View. Setting them on the View copy left the model unsized during Update, so text ran off-screen. `fitTextBox` runs after every keystroke, on open, and in `updateLayout`. The inline box height is dynamic (`inputBoxHeight()` = text rows + 2), and `scrollForCommentInput` runs again as the box grows.
- After growing, the textarea's viewport never scrolls back up, so `fitTextBox` re-sets the value (which goes to the top) and restores the cursor.
- The textarea styles are lipgloss **v1** (bubbles v1), so `textbox.go` imports it as `lipglossv1` alongside the package's lipgloss v2.
- Every input handler calls `asTyped(msg)` first. Fast typing or an unbracketed paste arrives as a single multi-rune `KeyRunes` message, so `msg.String()` can equal `"right"`/`"end"`/`"enter"` and match a binding. Marking the message as `Paste` makes `String()` bracket it, so it gets inserted as text.
- The search box stays a `textinput` (one status-bar row), with its `Width` set in `updateLayout` so it scrolls horizontally.

### Soft Line Wrap

`W` (or `Alt+Z`) toggles `diffViewModel.wrapEnabled`. The key design choice: `cursor` and `offset` stay **logical-line** indices into `lines[]` — wrap only changes how lines map to display rows. This keeps all navigation (hunks, marks, comments) working unchanged.

The display-row math lives in a few primitives in `diffview.go`:
- `displayRows(idx, avail, hOffset)` — the single source of truth for how a logical line renders: one row (truncated) when wrap is off, multiple word-wrapped rows when on. Continuation rows are indented by the gutter width (6) so content aligns; wrapping uses `ansi.Wrap` after splitting gutter from content so styling is preserved.
- `lineRows`/`rowSpan`/`lineAtRow` — derive row counts and map display-row offsets back to logical lines.
- `ensureCursorVisible`/`bottomOffset`/`lastVisibleLine` — replace the old inline `offset = cursor - viewHeight + 1` arithmetic everywhere (moveCursor, hunk jumps, rebuild, scroll clamp). When wrap is off they reduce to the original behavior, so existing tests still hold.

`clickToAbsIdx` and `scrollForCommentInput` go through the same primitives, so mouse clicks and the inline comment box stay correct with wrap on. Horizontal scroll is disabled (hOffset forced to 0) while wrapping.

### Scrollbar

When diff-view content overflows the viewport, a scrollbar thumb is drawn on the right border (suppressed when everything fits, so short files stay clean and existing border snapshots are unaffected). Design (#196):

- `overlayScrollbar` replaces the rightmost column (the `│` border char) of the thumb's track rows with a solid `█` block, after all border-title/footer decoration is done (those only touch the top/bottom lines, never the interior right border). A full block — rather than a heavy line like `┃`, which some fonts render indistinguishably from the `│` track — makes the thumb stand out. It's `Bold` and colored `colorCyan` when the pane is focused, else `colorScrollbarThumb` (`p.dim`, a mid gray brighter than the border).
- Geometry comes from `scrollMetrics()` (total display rows, rows above the viewport, viewport height). Row-based (not logical-line-based) math keeps it correct with soft wrap on. `scrollbarThumb` returns `(top, size, show)` with `size ≈ viewH²/totalRows` clamped to `[1, viewH-1]`; `top` is offset-based so the thumb tracks the viewport, not the cursor.


