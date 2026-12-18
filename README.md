<h1 align="center">jjr</h1>

<p align="center">
  Review a <a href="https://jj-vcs.github.io/jj/">jj</a> change hunk by hunk
  and split the hunks or lines you select into their own commits, with messages
  drafted by AI.
</p>

<p align="center">
  <a href="https://github.com/madalinpopa/jjreview/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/madalinpopa/jjreview/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/madalinpopa/jjreview/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/madalinpopa/jjreview?include_prereleases&sort=semver"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/madalinpopa/jjreview"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/demo/review-light.gif">
    <img alt="jjr review tab demo" src="docs/demo/review.gif" width="880">
  </picture>
</p>

## Features

`jjr` is a terminal UI for jj built around reviewing a change before you
commit it.

- **Review hunk by hunk**: a file tree beside a unified diff, with folding,
  removed lines on demand, a full-file view and search across files.
- **Split by selection**: pick single lines, line ranges, hunks or whole files
  and commit them with `jj split`, so `jj undo` still applies.
- **AI commit messages**: optional drafts from Anthropic, OpenAI, Gemini, or
  your Claude, ChatGPT or Copilot subscription through the Claude Code, Codex or
  GitHub Copilot CLI, always editable before committing.
- **Long lines**: scroll the diff sideways, or press `w` to zoom it to the full
  width.
- **Log tab**: browse every revision, review any of them, squash, abandon,
  fetch and push.
- **Bookmarks tab**: create, rename, move and delete bookmarks and see how they
  track their remotes.
- **Operations tab**: browse `jj op log` and restore, undo or abandon
  operations.
- **Workspaces**: press `W` to pick another workspace of the repository and
  review its working copy, log, bookmarks and operations.
- **Command notifications**: a corner notification shows each jj command while
  it runs and its result when it finishes.

The interface may change before v1.

## Installation

Homebrew (macOS and Linux):

```sh
brew install --cask madalinpopa/tap/jjr
```

Go 1.27.4 or newer:

```sh
go install github.com/madalinpopa/jjreview/cmd/jjr@latest
```

Prebuilt archives for Linux and macOS (amd64, arm64) are attached to each
[release](https://github.com/madalinpopa/jjreview/releases).

`jjr` requires jj 0.47 or newer in `PATH`. Commit message generation is off by
default (`provider = "none"`), so you write the message yourself. To turn it on,
set `provider = "anthropic"` and provide an Anthropic API key (in the config
file, in `ANTHROPIC_API_KEY`, or through `ant auth login`), set
`provider = "openai"` with an OpenAI API key, set `provider = "gemini"` with a
Gemini API key, or use a signed-in CLI with your subscription:
`provider = "claude"` for [Claude Code](https://code.claude.com),
`provider = "codex"` for [Codex](https://github.com/openai/codex) or
`provider = "copilot"` for the
[GitHub Copilot CLI](https://github.com/github/copilot-cli).

## Quick start

```sh
jjr
```

1. Move to a hunk and press `space` to select it, press `s` on a changed line to
   select only that line, or press `space` on a file in the file pane to select
   the whole file.
2. Press `c`. The commit dialog lists the selection and, when a provider is
   configured, drafts a message.
3. Write or edit the message and press `ctrl+s` to commit.

Repeat until the change contains only what you want to keep for later.

## Usage

```text
jjr [-r <revision>] [-R <path>] [revision]
```

| Flag | Description |
|------|-------------|
| `-r`, `--revision <revset>` | Revision to review; defaults to `@`. May also be given as the only argument |
| `-R <path>` | Path to the jj repository; defaults to the current directory |
| `--version` | Print the version and exit |

The revision is any jj revset that resolves to exactly one commit.

### Examples

```sh
jjr              # review the working-copy change (@)
jjr @-           # review another revision, as with jj
jjr -r xyz       # the same, with -r / --revision
jjr -R ~/src/app # review a repository elsewhere
```

### Keys

| Key | Action |
|-----|--------|
| `1` / `2` / `3` / `4` | Show the review tab / the log tab / the bookmarks tab / the operations tab |
| `tab` | Switch between the file pane and the diff pane |
| `j` / `k` | Next / previous file in the file pane, next / previous line in the diff pane |
| `ctrl+d` / `ctrl+u` (`pgdown` / `pgup`) | Scroll the diff half a page down / up, from either pane |
| `ctrl+e` / `ctrl+y` | Scroll the diff a line down / up, from either pane; the cursor stays put until it reaches the edge |
| `g` / `G` (`home` / `end`) | First / last file in the file pane, first / last line in the diff pane |
| `]` / `[` | Next hunk / start of the current or previous hunk |
| `J` / `K` | Next / previous file from either pane |
| `h` / `l` | Scroll the diff left / right by 8 columns; a new file starts at the first column again |
| `w` | Zoom the diff pane to the full width and hide the file pane, or zoom back out; `tab` also zooms out and focuses the file pane |
| `@` | Review the working copy; when it is already under review, reload it and the other tabs, keeping the selection |
| `/` | Search the diff; `enter` jumps to the first match from the cursor on, `esc` cancels |
| `n` / `N` | Next / previous match; past the last match of a file they move on to the next file with one and wrap around at the ends |
| `esc` | Clear the search; while a line range is open it cancels the range instead |
| `s` | Select the changed line under the cursor |
| `v` | Start a line range at the cursor: move to extend it, `s` or `space` selects its changed lines (or unselects them when all are selected), `esc` or `v` cancels |
| `V` | Start a copy range at the cursor: move to extend it, `y` copies its lines to the clipboard (OSC 52), `esc` or `V` cancels; works on read-only revisions too |
| `space` | Select the hunk under the cursor (in the file pane: the whole file); on a hunk selected in part it selects the rest, then unselects it |
| `S` | Select every open hunk in the file; on a file selected in part it selects the rest, then unselects it |
| `z` / `enter` | Fold or unfold the hunk under the cursor |
| `Z` | Fold or unfold every hunk in the file |
| `d` | Show or hide the removed lines of the hunk under the cursor |
| `D` | Show or hide the removed lines of every hunk in the file |
| `c` | Commit the selection |
| `e` | Edit the current file in `$VISUAL` / `$EDITOR` (default `vi`); working copy only |
| `f` | Switch between changes only and the full file |
| `W` | Switch to another workspace and review its working copy |
| `x` | Dismiss the notification of a finished command |
| `?` | Show all keys |
| `q` | Quit |

jjr remembers the selection, the current file, the cursor and the folds of every
change you reviewed until you quit, so you can switch to another revision or
workspace and come back. `q` drops the selections, so it asks you to press the
key again first; `ctrl+c` quits immediately. Abandoning or squashing a change
drops its selection and warns first.

Log tab:

The log tab shows every revision (`::`) with its graph, so nothing is elided. A
bar marks the revision under review. Searching keeps only the revisions whose
change or commit ID starts with the query or whose full description, body
included, contains it, ignoring case.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/demo/log-light.gif">
    <img alt="jjr log tab demo" src="docs/demo/log.gif" width="880">
  </picture>
</p>

| Key | Action |
|-----|--------|
| `j` / `k` | Next / previous revision |
| `ctrl+d` / `ctrl+u` (`pgdown` / `pgup`) | Scroll half a page down / up, through long file lists too |
| `g` / `G` (`home` / `end`) | First / last revision |
| `enter` | Review the revision under the cursor; on the revision already under review it just switches to the review |
| `l` / `h` | Show / hide the files changed by the revision |
| `space` | Select / unselect the revision under the cursor |
| `s` | Squash the selected revisions, or the one under the cursor, into another revision (`jj squash`); pick the destination with `j` / `k`, `y` confirms, `esc` cancels |
| `a` | Abandon the revision under the cursor (`jj abandon`); `y` confirms |
| `f` | Fetch from the remote (`jj git fetch`) |
| `P` | Push the bookmarks of the revision under the cursor, or the change when it has none (`jj git push`); `y` confirms |
| `b` | Create a bookmark on the revision under the cursor, or move an existing one to it (`jj bookmark move`); `y` allows a backwards or sideways move |
| `/` | Search by change ID, commit ID or description; `enter` keeps the filter |
| `esc` | Clear the search, or the selection |
| `W` | Switch to another workspace and review its working copy |
| `x` | Dismiss the notification of a finished command |
| `?` | Show all keys |
| `q` | Quit |

Fetch and push use jj's default remote and run without a terminal, so a remote
that needs a password must get it from a credential helper or `ssh-agent`.

Bookmarks tab:

The bookmarks tab lists the local bookmarks with the change ID, commit ID and
subject of their target. A bar marks the bookmark on the revision under review.
Each tracked remote shows `✓` when it is in sync, or how many commits the local
bookmark is ahead (`↑`) or behind (`↓`); a count jj could only bound is shown as
a minimum, such as `↑10+`. Conflicted bookmarks are marked too.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/demo/bookmarks-light.gif">
    <img alt="jjr bookmarks tab demo" src="docs/demo/bookmarks.gif" width="880">
  </picture>
</p>

| Key | Action |
|-----|--------|
| `j` / `k` | Next / previous bookmark |
| `ctrl+d` / `ctrl+u` (`pgdown` / `pgup`) | Scroll half a page down / up |
| `g` / `G` (`home` / `end`) | First / last bookmark |
| `enter` | Review the target revision of the bookmark; on the revision already under review it just switches to the review |
| `n` | Create a bookmark; the target defaults to the commit under review (`commit_id("…")`) |
| `e` | Rename the bookmark or move it to another revision; a conflicted bookmark has to be resolved with `jj bookmark set` first |
| `d` | Delete the bookmark: a box shows it and its target, `y` deletes it and any other key cancels |
| `W` | Switch to another workspace and review its working copy |
| `x` | Dismiss the notification of a finished command |
| `?` | Show all keys |
| `q` | Quit |

Bookmark dialog:

| Key | Action |
|-----|--------|
| `tab` / `shift+tab` | Switch between the name and the target revision |
| `enter` / `ctrl+s` | Save the bookmark |
| `esc` | Cancel |

`jjr` does not move a bookmark backwards or sideways right away; the dialog
shows the move and asks you to press `enter` again to confirm it.

Operations tab:

The operations tab lists the latest 500 operations of `jj op log`, newest
first, with the operation ID, description and age. `l` shows the command that
ran the operation under it, one row per line, when jj recorded one. A bar and an `@` mark the
current operation; snapshots and the root operation are dimmed.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/demo/operations-light.gif">
    <img alt="jjr operations tab demo" src="docs/demo/operations.gif" width="880">
  </picture>
</p>

| Key | Action |
|-----|--------|
| `j` / `k` | Next / previous operation |
| `ctrl+d` / `ctrl+u` (`pgdown` / `pgup`) | Scroll half a page down / up |
| `g` / `G` (`home` / `end`) | Newest / oldest operation |
| `l` / `h` | Show / hide the command of the operation |
| `r` | Restore the repo to its state after the operation (`jj op restore`); `y` confirms |
| `u` | Undo the operation by applying its inverse (`jj op revert`); `y` confirms |
| `a` | Abandon the operation from the history (`jj op abandon`); the repo is unchanged; `y` confirms |
| `W` | Switch to another workspace and review its working copy |
| `x` | Dismiss the notification of a finished command |
| `?` | Show all keys |
| `q` | Quit |

Commit dialog:

| Key | Action |
|-----|--------|
| `ctrl+enter` / `ctrl+s` | Commit with the message |
| `ctrl+r` | Generate a new message (only when a provider is configured) |
| `esc` | Cancel |

Workspace list:

| Key | Action |
|-----|--------|
| `j` / `k` | Next / previous workspace |
| `enter` | Switch to the workspace |
| `esc` / `q` / `W` | Close the list |

The top bar names the workspace (`name@`) when the repository has more than
one.

### How committing works

Committing runs `jj split`: the selected hunks and lines stay in the reviewed
change with the new message, and the rest moves to a new child change that
keeps the original description. jjr then loads the rest, so the screen shows
only what is left to commit, on the same file and line where possible. Use
`jj undo` to revert a commit made by mistake.

Committing only some lines of a hunk leaves the others for a later commit. An
added line you leave out is not in the commit; a removed line you leave out is
still in it. A rename or a mode change goes into the first commit that takes any
line of the file.

While you review the working copy, jjr watches the directories that hold
tracked files and reloads the diff a moment after a file changes, keeping the
current file, the cursor and the selection. New files in those directories show
up too; ignored directories, `.jj` and `.git` are not watched. An open line
range, search or commit dialog delays the reload until it closes.

jjr also watches for jj operations made outside it, such as `jj new`,
`jj describe` or `jj git fetch` in another terminal, and refreshes the log, the
bookmarks, the operations and the reviewed change. The log cursor stays on the
selected change, or moves to a nearby one when that change is gone. When `@`
moved to another change, the review stays on the same change, reloads it if it
was rewritten, and asks you to press `@`. If the reviewed change is gone, the
review is marked out of date and cannot be committed. If jjr cannot
watch the operations, it shows a warning and checks for new ones whenever the
terminal gains focus.

A reload keeps a line selected only when it is certain to be the same line: new
and modified lines start unselected, and so does a selected line that can no
longer be told apart from a copy of it. The status bar reports how many selected
lines changed and were unselected. When the parent revision changed the file
too, only hunks that stayed identical keep their selection.

## Configuration

The config file is `$XDG_CONFIG_HOME/jjr/config.toml`, or
`~/.config/jjr/config.toml` when `XDG_CONFIG_HOME` is not set. Every setting is
optional; a missing file means the defaults below. Keep the file private
(`chmod 600`) if it holds an API key.

```toml
provider = "none"             # "anthropic", "openai", "gemini", "claude", "codex" or "copilot" to generate messages

[providers.anthropic]
api_key = ""                  # falls back to ANTHROPIC_API_KEY / ant auth login
model = "claude-haiku-5-5"

[providers.openai]
api_key = ""                  # falls back to OPENAI_API_KEY
model = "gpt-6-luna"

[providers.gemini]
api_key = ""                  # falls back to GOOGLE_API_KEY / GEMINI_API_KEY
model = "gemini-3.5-flash-lite"

[providers.claude]
model = "haiku"

[providers.codex]
model = ""                    # empty uses the Codex default

[providers.copilot]
model = "auto"

[theme]
mode = "auto"

[theme.base]
page = "none"
text = "none"
card = "none"
border = "bright-black"
title = "none"
header = "bright-black"
strong = "none"
muted = "bright-black"
faint = "bright-black"
dim = "bright-black"
selection = "blue"
on_selection = "black"
cursor_bg = "bright-black"

[theme.diff]
added = "green"
added_bg = "none"
removed = "red"
removed_bg = "none"
hunk = "cyan"
hunk_bg = "bright-black"
hunk_bar = "cyan"
folded_bar = "bright-black"
stats = "bright-black"

[theme.files]
dir_name = "bright-black"
picked = "blue"

[theme.bar]
chip = "none"
chip_text = "blue"
key = "yellow"
status = "magenta"
badge_idle = "none"
badge_idle_fg = "bright-black"
badge_selected = "none"

[theme.modal]
border = "bright-black"
input = "none"

[theme.syntax]
type = "cyan"
keyword = "magenta"
function = "blue"
string = "green"
literal = "yellow"
comment = "bright-black"
```

A colour is `none` (terminal default), an ANSI name such as `red` or
`bright-blue`, a number from 0 to 255, `#rgb` or `#rrggbb`. ANSI names and 0-15
follow the terminal theme. Unknown keys and invalid colours stop `jjr` with an
error.

When `base.cursor_bg` or `diff.hunk_bg` is unset, `jjr` may derive it from the
terminal's background colour.

### Light and dark profiles

Colours under `[theme.<section>]` apply to both profiles;
`[theme.light.<section>]` and `[theme.dark.<section>]` override them for one
profile:

```toml
[theme]
mode = "auto"

[theme.diff]
added = "green"

[theme.light.base]
cursor_bg = "#e8e4df"

[theme.dark.syntax]
comment = "#6e6a86"
```

`mode = "light"` or `"dark"` always uses that profile. With `auto` (the
default), `jjr` follows the terminal's background colour and switches when it
changes. Terminals that don't report their background get the dark profile.

### Anthropic

With `provider = "anthropic"`, `jjr` uses the API key from the config file, or
`ANTHROPIC_API_KEY` or `ant auth login` when it is empty. The default model is
`claude-haiku-5-5`; low effort is requested only for that model. Requests time
out after two minutes.

### Claude Code

With `provider = "claude"`, `jjr` runs the `claude` CLI from `PATH`, or the one
in `CLAUDE_CLI_PATH`. Sign in once by running `claude`. `ANTHROPIC_API_KEY` and
`ANTHROPIC_AUTH_TOKEN` are not passed to the CLI, so it uses the account it is
signed in with. The default model is `haiku` with low effort. Requests run in safe mode
without tools, MCP servers, hooks or `CLAUDE.md`, and time out after two minutes.

### Codex

With `provider = "codex"`, `jjr` runs the `codex` CLI from `PATH`, or the one in
`CODEX_CLI_PATH`. Sign in once with `codex login`. `CODEX_API_KEY` and
`OPENAI_API_KEY` are not passed to the CLI, so it uses the account it is signed
in with. Requests use low reasoning effort and a read-only sandbox without
shell, web search, apps, plugins, hooks or `~/.codex/config.toml`, and time out
after two minutes. An empty model uses the Codex default; with a ChatGPT login,
only models available to that plan work.

### GitHub Copilot

With `provider = "copilot"`, `jjr` uses the `copilot` CLI from `PATH`, or the
one in `COPILOT_CLI_PATH`. Sign in once by running `copilot`. If the CLI is
missing or too old, the message box shows the error. Requests run without tools,
MCP servers or custom instructions, time out after two minutes, and count
against your Copilot plan.

### OpenAI

With `provider = "openai"`, `jjr` uses the API key from the config file, or
`OPENAI_API_KEY` when it is empty. The default model is `gpt-6-luna`; low
reasoning effort is requested only for that model. Requests time out after two
minutes. Set `OPENAI_BASE_URL` to use a different endpoint.

### Gemini

With `provider = "gemini"`, `jjr` uses the API key from the config file, or
`GOOGLE_API_KEY`, then `GEMINI_API_KEY`, when it is empty. It always uses the
Gemini API, not Vertex AI. The default model is `gemini-3.5-flash-lite`; low
thinking is requested only for that model. If both `GOOGLE_API_KEY` and
`GEMINI_API_KEY` are set, the Gemini SDK prints a warning at startup and uses
`GOOGLE_API_KEY`. Server and connection errors are retried up to two times, and
requests time out after two minutes.
Set `GOOGLE_GEMINI_BASE_URL` to use a different endpoint.

### Data sent to the model

Only the selected hunks and lines are sent, formatted as a unified diff,
together with the commit message instructions. Nothing is sent when you write
the message yourself without credentials.

## Development

Requires Go 1.27.4+, jj 0.47+, [Task](https://taskfile.dev), and
[golangci-lint](https://golangci-lint.run). The demo GIFs are recorded with
[VHS](https://github.com/charmbracelet/vhs).

| Command | Description |
|---------|-------------|
| `task build` | Build `bin/jjr` |
| `task test` | Run the tests with the race detector |
| `task lint` | Lint and verify `go.mod` and `go.sum` are tidy |
| `task format` | Format the code |
| `task check` | Test, format, then lint |
| `docs/demo.sh` | Record a dark and a light demo GIF of each tab in a throwaway repository with the Rosé Pine themes |

| Package | Responsibility |
|---------|----------------|
| [`cmd/jjr`](cmd/jjr) | Entry point; flags, config loading, and the `jjr apply-split` subcommand |
| [`internal/jj`](internal/jj) | jj operations through the `jj` binary |
| [`internal/diff`](internal/diff) | Parsing `jj diff --git` output, applying selected hunks, formatting diffs |
| [`internal/splittool`](internal/splittool) | The `jjr apply-split` diff editor used by `jj split` |
| [`internal/config`](internal/config) | Loading the TOML config file |
| [`internal/theme`](internal/theme) | Colours and colour parsing |
| [`internal/prompt`](internal/prompt) | Commit message system prompt and prompt construction |
| [`internal/llm`](internal/llm) | Commit message `Provider` interface and the Anthropic, OpenAI, Gemini, Claude Code, Codex and Copilot implementations |
| [`internal/tui`](internal/tui) | The Bubble Tea interface |

## Contributing

1. Open an issue for significant changes before starting work.
2. Create a branch from `main`.
3. Write commits in the
   [Conventional Commits](https://www.conventionalcommits.org/) format.
4. Run `task check` before pushing.
5. Open a pull request with a clear description of the change and its
   motivation.

## License

[MIT](LICENSE)
