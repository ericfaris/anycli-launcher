# anycli-launcher

Keep your projects in one folder and use an AI CLI (Claude Code, Codex, Kiro,
aider, goose, amp) as your pair programmer? Run `ac`, press a number, and you
are in that project with your AI CLI running.

v4 is a single Go binary plus a few lines of shell integration. It works the
same in bash, zsh, fish and PowerShell on Linux, macOS and Windows. No bash 4,
no GNU/BSD tool differences. (v3, the bash version, lives on the `v3` branch.)

```
  ╭────────────────────────────────────╮
  │  anycli-launcher           v4.0.0  │
  │  claude                  auto: wt  │
  ╰────────────────────────────────────╯

 ▸  1  ● terminal
    2  ● projects (root)
    3  ● .claude (config)
    4  alpha  main* ↑2
    5  ML
    6  work/api

    c config   n new   x<N> remove   ? help   q quit

  ›
```

## Install

Pick one way to install the `ac` binary:

| How | Command | Update |
|---|---|---|
| Homebrew (macOS, Linux) | `brew install --cask ericfaris/tap/anycli-launcher` | `brew upgrade anycli-launcher` |
| scoop (Windows) | `scoop bucket add ericfaris https://github.com/ericfaris/scoop-bucket`<br>`scoop install anycli-launcher` | `scoop update anycli-launcher` |
| Script (Linux, macOS) | `curl -fsSL https://github.com/ericfaris/anycli-launcher/releases/latest/download/install.sh \| sh` | run it again |
| Script (Windows) | `irm https://github.com/ericfaris/anycli-launcher/releases/latest/download/install.ps1 \| iex` | run it again |
| Go 1.26+ | `go install github.com/ericfaris/anycli-launcher/v4/cmd/ac@latest` | run it again |

Or download an archive from [Releases](https://github.com/ericfaris/anycli-launcher/releases)
(`anycli-launcher_<os>_<arch>.tar.gz`, `.zip` on Windows) and put `ac` on your PATH.

The install scripts check the archive's SHA-256 against the release's
`checksums.txt` and refuse to install on a mismatch. `install.sh` installs to
`~/.local/bin` (`--dir` or `$AC_INSTALL_DIR` to change it, `--version v4.0.0`
to pin a release). `install.ps1` installs to
`%LOCALAPPDATA%\Programs\anycli-launcher`. Both print the line to add for
your shell and only edit your rc file, `$PROFILE` or PATH if you pass
`--setup` (`-Setup` on Windows):

```sh
curl -fsSL https://github.com/ericfaris/anycli-launcher/releases/latest/download/install.sh | sh -s -- --setup
```

`checksums.txt` is signed with Sigstore (keyless, from the release workflow).
To verify it yourself, download `checksums.txt` and `checksums.txt.sigstore.json`
from the release and run:

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/ericfaris/anycli-launcher/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
sha256sum --ignore-missing -c checksums.txt
```

There is no self-update. `ac --version` and `ac doctor` show the version and,
without any network call, the update command for the way you installed it.

Then add the shell integration. It defines an `ac` function so the binary can
change your shell's directory:

| Shell | Add to | Line |
|---|---|---|
| bash | `~/.bashrc` | `eval "$(ac init bash)"` |
| zsh | `~/.zshrc` | `eval "$(ac init zsh)"` |
| fish | `~/.config/fish/config.fish` | `ac init fish \| source` |
| PowerShell | `$PROFILE` | `Invoke-Expression (& (Get-Command ac -CommandType Application \| Select-Object -First 1).Source init pwsh \| Out-String)` |

PowerShell resolves the binary with `Get-Command -CommandType Application`
because Windows PowerShell has a built-in `ac` alias (Add-Content) and macOS
has `/usr/sbin/ac`.

How it works: the `ac` function runs the binary with `--cd-file <tmp>`. When
you pick a project, the binary writes its path to that file, runs your CLI
there, and the function `cd`s your shell to it when the CLI exits. Without the
integration, `ac` still launches the CLI in the right folder, but your shell
stays where it was.

`ac doctor` tells you whether the integration is active.

## First run

Run `ac`. With no config yet, three questions set you up:

1. **Where do your projects live?** It offers common roots that exist and have
   subfolders (`~/projects`, `~/code`, `~/dev`, `~/repos`, `~/src`,
   `~/workspace`). `~/projects` is recommended. On a fresh machine, Enter
   creates `~/projects`.
2. **Which AI CLI?** It lists the supported CLIs it finds on your PATH, or lets
   you type any command.
3. **Default flags?** Optional flags for every launch.

Then the menu opens. Run `ac setup` any time to revisit these with your
current values pre-filled. Enter keeps a value, and `-` clears the flags.
Per-project settings are never touched. With input piped (scripts, CI), the
wizard does not run.

**Coming from v3?** On first run, `ac` imports `~/.config/anycli-launcher/config.yaml`
(or the older flat `config`) into `config.toml` and leaves the v3 file in place.
You can also run `ac migrate [file] [--force]` yourself. It prints what it
dropped: tracked apps, show_sessions, and Windows Terminal theme names.

## Usage

| Command | What it does |
|---|---|
| `ac` | Open the menu |
| `ac <name>` | Launch in the matching project (see [Name matching](#name-matching)) |
| `ac <name> -r` / `--resume`, `ac resume <name>` | Resume the most recent session |
| `ac <name> --resume-picker`, `ac pick <name>` | Open the CLI's own session picker |
| `ac --backend <b> <name>` | Launch through backend `b` this once: `here`, `tab`, `tmux`, `zellij`, `auto` (see [Backends](#backends)) |
| `ac <name> --task "..."` [`--base <ref>`], `ac task <name> "..."` | Start a task session: a new git worktree on branch `ac/<slug>`, the CLI launched there with the task as its prompt (see [Task sessions](#task-sessions)) |
| `ac running`, `ac ls-tasks` | List task sessions: branch, age, status, git state, backend |
| `ac finish <task> [--delete-branch]` | Remove a task's worktree (asks first; keeps the branch unless told) |
| `ac prune` | Forget task sessions whose worktree folder is gone |
| `ac list` | List projects (`name` or `name<TAB>label`) |
| `ac new [name]` | Create a folder in the root, `git init` it, optionally set alias/color/title/prompt, then cd there |
| `ac remove <name>` | Delete a project folder (see below). Needs the exact name or label. |
| `ac config` | Change settings in-app (`e` opens `config.toml` in `$VISUAL` / `$EDITOR`) |
| `ac setup` | Re-run guided setup |
| `ac doctor` | Health check. Exits non-zero when a required check fails. |
| `ac migrate` | Import a v3 config |
| `ac init <shell>` | Print the shell integration |

A project named `help`, `version`, `list`, `config`, `doctor`, `setup`, `resume`,
`pick`, `task`, `running`, `ls-tasks`, `finish` or `prune` wins over the
subcommand, as in v3. `init`, `new`, `remove` and `migrate` are always
subcommands.

### Name matching

`ac <name>` tries, in order: exact, case-insensitive exact, prefix, substring,
then fuzzy (the letters in order, so `ac acl` finds `anycli-launcher`). The
first tier with a match wins. When that tier has several matches, the one
you launch most (frecency, below) wins. If they tie, `ac` lists them and
exits 1. Exact and case-insensitive exact matches always win outright, so
history never hijacks a real name. `ac remove` still needs an exact name.

### Frecency

Every launch is recorded in
`~/.local/state/anycli-launcher/frecency.json` (or
`$XDG_STATE_HOME/anycli-launcher/`; `$AC_FRECENCY_FILE` overrides the file).
Scoring is zoxide's: each launch adds 1 to a folder's rank, weighted x4 if the
last launch was within the hour, x2 within the day, x0.5 within the week,
x0.25 after that. When the ranks add up past 1000, they are all scaled down
and the faded ones dropped, so the file stays small (at most 500 folders). A
missing or corrupt file is treated as empty and never blocks a launch;
`ac doctor` reports it. Delete the file to reset your history.

Frecency ranks `ac <partial>` and the menu filter. With
`sort_order = "recent"` (or `"frecent"`), it sorts the menu too, with ties in
name order. `ac list` is always in name order.

### Menu keys

| Key | Action |
|---|---|
| `1` | cd to the projects root (no CLI) |
| `2` | cd to the root and launch the CLI |
| `3` (when it exists) | the CLI's config folder (`~/.claude`, `~/.kiro`, ...): cd + launch |
| `N` | open entry N. Selects as soon as no longer number could match (`4` in a 9-entry menu); otherwise press Enter (`1` then Enter in a 12-entry menu). |
| `r<N>` / `p<N>` | resume / pick a session for project N |
| `x<N>` | remove project N |
| ↑ ↓ / `j` `k`, Enter | move and open |
| `n` | new project |
| `c` | settings |
| `w` | task sessions (the running view, below) |
| `/` | filter by name |
| any other letter | start the filter with that letter |
| `?` | key help |
| `q`, Esc, Ctrl-C | quit |

### Filtering

Type part of a name to filter the menu. Matching is fuzzy and ignores case
(`mlp` finds `ml-project`). The matched letters are highlighted, and results
are ranked by match quality, then frecency. Enter opens the top match, ↑ ↓
(or Tab, Ctrl-N/P) move, Backspace edits, and Esc clears the filter.

To keep the number keys and single-letter commands working, a letter starts
the filter only when it isn't a menu key at an empty prompt:

- `n`, `c`, `q` and `?` keep their meaning, and `j`/`k` still move the cursor.
- `r`, `p` and `x` still wait for a number (`r4`). If a letter follows
  instead, both letters become the filter (`ru` filters for `rust`).
- To filter for a name that starts with `n`, `c`, `q`, `j` or `k`, press `/`
  first (`/kiro`).
- `w` opens the running view, but if the very next key is a letter that
  isn't a running-view key, both letters become the filter, so `web` still
  filters. Only `wj`, `wk`, `wf`, `wr`, `wq`, `ww` and `w<digit>` need `/`
  (`/wf`). `W` (capital) starts the filter as before.
- Once the filter is open, every key you type is text, digits and command
  letters included, until Esc or until you backspace it empty.

### Removing a project

`ac remove <name>` or `x<N>` in the menu:

- Refuses anything that is not a folder strictly inside a configured root.
  That includes `/`, your home folder, a root itself, and a folder that contains
  a root. A project that is a symlink is unlinked; its target is never deleted.
- Asks before deleting. The default is **no**. If the repo has uncommitted
  changes or commits on no remote, you must type the project name to confirm.
- If `origin` is on GitHub, it offers to delete that repo too, via `gh`. If you
  say yes, `gh` must be installed and authenticated **before** anything is
  deleted; otherwise the whole removal is cancelled. Non-GitHub remotes are
  left alone.
- Drops the project's entry from `config.toml`.

### Task sessions

Run an agent on a task in its own checkout, so it can't trample your working
copy and several can run at once:

```sh
ac api --task "Fix the login redirect loop"        # or: ac task api "..."
ac api --task "Try the new parser" --base feature  # start from another ref
```

1. `ac` creates a git worktree on a new branch `ac/<slug>` (from the task:
   `ac/fix-the-login-redirect-loop`; `-2`, `-3`, ... when a branch, folder or
   task by that name exists), starting at the project's `HEAD` or `--base`.
2. It lives in `worktree_dir`, by default `<projects_dir>/.ac-worktrees/<project>/<slug>`.
   Discovery never lists it as a project, even if you point `worktree_dir` at
   a visible folder inside a root. `worktree_dir` may not be (or contain) a
   project root.
3. The CLI starts in the worktree through the usual [backend](#backends), with
   the task as its initial prompt. Each session is recorded in
   `tasks.json` next to the frecency history (`$AC_TASKS_FILE` overrides).

The project must be a git repository with at least one commit. Git always gets
its arguments directly (never through a shell), the branch and folder come
from the slug (lowercase letters, digits and `-`), and `--base` must name a
commit and can't start with `-`. A task can't start with `-` either, since the
CLI would read it as an option.

`ac running` (or `w` in the menu) shows every task:

```
TASK           BRANCH        AGE  STATUS    GIT                    BACKEND
api/fix-login  ac/fix-login  2h   running   dirty ↑2 (2 unpushed)  tmux api_fix-login-1a2b
web/add-tests  ac/add-tests  3d   finished  clean                  here
```

Status is never a guess:

| Status | Meaning |
|---|---|
| `running` | the tmux/zellij session exists, or the recorded pid is alive (on Linux also checked to be inside the worktree, so a reused pid doesn't count) |
| `idle` | tmux only: the session exists but printed nothing for 10 minutes |
| `finished` | the session is gone, or the process exited |
| `unknown` | can't tell: tmux/zellij not installed, or no pid was recorded |

Here and tab launches record the CLI's pid (a tab's trampoline writes it just
before it execs the CLI).

In the running view: ↑ ↓ / `j` `k` move, `<N>` or Enter opens a task
(attaches to its tmux/zellij session when it is alive, else cds into the
worktree), `f` finishes it, `r` refreshes, Esc or `w` goes back, `q` quits.

`ac finish <task>` (the id, branch, or slug; `f` in the view):

- Refuses anything that isn't a real folder inside `worktree_dir` (checked
  both as written and with symlinks resolved; a worktree path that is itself a
  symlink is refused) and that git doesn't list as a worktree of the task's
  repository. It removes it with `git worktree remove`, never a recursive
  delete.
- Shows the branch, status and git state. With uncommitted changes, commits
  on no remote, an unreadable git state, or the CLI still running, you must
  type the branch name to confirm. Otherwise it asks y/N (default no).
- Keeps the branch (`--delete-branch` deletes it; only `ac/...` branches) and
  prints how to merge it: `git -C <repo> merge ac/<slug>`, or push it for a
  review.
- If the worktree folder is already gone, it just forgets the task.

`ac prune` forgets every task whose worktree folder is gone (and runs `git
worktree prune` in its repo). Branches are kept. `ac doctor` reports the
worktree dir, whether git supports worktrees (2.17+), and the registry.

### Discord sessions (Patchbay)

If you run the Patchbay daemon (formerly discord-bridge), the session it keeps
per project shows under that project:

```
  4  alpha  main*
       └ discord alpha  #general  running
```

Arrow keys move onto a session row and Enter resumes it
(`claude --resume <id>`) in that project, with your usual backend and
default flags. Typing a number still picks the project. `ac session` lists
them all and `ac session <name>` attaches by name (the project's name; the projects root's session is
listed under `projects (root)`) or id.
While you're attached the daemon holds new Discord messages for that session
and runs them when you exit.

The list comes from `~/.local/state/patchbay/sessions.json` (falling back to
the older `~/.local/state/discord-bridge/sessions.json` if that is all there is;
`$AC_BRIDGE_STATE` overrides). The file is optional: without it the menu is
unchanged. Only CLIs that can resume a specific session (claude) can attach.

## Configuration

`~/.config/anycli-launcher/config.toml` (or `$XDG_CONFIG_HOME/anycli-launcher/`;
`$AC_CONFIG` overrides the path, `$AC_PROJECTS_DIR` overrides `projects_dir`).

```toml
projects_dir = "~/projects"
extra_dirs = ["~/work"]        # more roots, listed after projects_dir
scan_depth = 1                 # 2: non-git folders with subfolders are groups (work/api)
cli = "claude"
cli_launch = ""                # subcommand override, e.g. "chat" for kiro-cli
cli_config_dir = ""            # override the CLI's config folder shortcut
default_flags = "--model opus"
show_git_status = true         # branch, * when dirty, ↑ahead ↓behind
theme = "default"              # default | mono | dusk
sort_order = "name"            # name | recent (frecency, alias "frecent")
backend = "auto"               # auto | here | tab | tmux | zellij (see Backends)
terminal = ""                  # force the tab terminal: wt | iterm | terminal-app |
                               #   kitty | wezterm | gnome-terminal ("" = detect)
worktree_dir = ""              # task worktrees ("" = <projects_dir>/.ac-worktrees)

[projects.my-app]
alias = "App"                  # menu label
flags = "--agent reviewer"     # added to default_flags; "none" = no flags at all
title = "My App"               # tab/window title
color = "#00cc66"              # tab color (Windows Terminal, iTerm2)
prompt = "pick up where we left off"
cli = "codex"                  # use a different CLI for this project
backend = "tmux"               # this project's backend
```

Flags are split like a shell would split them (quotes and backslashes), but
nothing is evaluated. `flags = ""` means "defaults only".

### Per-project `.ac.toml`

A project can carry its own `.ac.toml` with the same keys as a
`[projects.<name>]` table. Your `config.toml` entry overrides it field by
field. Because it usually comes from a cloned repo, `cli` there must be a plain
command name, not a path, and `backend` must be one of the fixed names above
(a repo can ask for tmux, never for a command). `terminal` is global only.

### Backends

| Backend | What happens | Your shell afterwards |
|---|---|---|
| `here` | Runs the CLI in this terminal (phase 1-2 behavior) | cd'd to the project |
| `tab` | Opens a new tab in your terminal and runs the CLI there | stays where it was |
| `tmux` | One session per project: created, or re-attached if it exists | cd'd to the project (when not already inside tmux) |
| `zellij` | Same idea with zellij | cd'd to the project |
| `auto` (default) | `tab` when the project sets a `color` or `title` (v3's behavior), else `here` | |

Precedence: `--backend`, then the project's `backend` (`config.toml` over
`.ac.toml`), then the global `backend`, then `auto`. When a backend can't run
(no supported terminal, tmux not installed), `ac` launches here instead. It
says so unless the backend came from `auto`. The menu header shows the active
backend (`auto: wt` means "tabs go to Windows Terminal"). `ac doctor` lists
what it detected.

**Tabs.** The terminal is detected from the variables it sets:
`WEZTERM_PANE`, `KITTY_WINDOW_ID`, `TERM_PROGRAM` (iTerm2, Terminal.app),
`WT_SESSION`, `GNOME_TERMINAL_SCREEN`. On WSL and Windows, Windows Terminal is
used when `wt.exe` exists, as in v3.

| Terminal | Command | Title | Color |
|---|---|---|---|
| Windows Terminal (WSL) | `wt.exe -w 0 new-tab --title T --tabColor C wsl.exe -d $WSL_DISTRO_NAME --cd <dir> --exec ac __tab-exec <spec>` | yes | yes |
| Windows Terminal (Windows, Git Bash) | `wt.exe -w 0 new-tab ... -d <dir> -- ac.exe __tab-exec <spec>` | yes | yes |
| iTerm2 | `osascript`: new tab, `write text "exec ac __tab-exec <spec>"` | yes | yes (iTerm2 escape) |
| Terminal.app | `osascript`: `do script` (a new window: tabs need Accessibility) | yes | no |
| kitty | `kitty @ launch --type=tab --cwd <dir> --tab-title T ...` (needs `allow_remote_control`) | yes | no |
| WezTerm | `wezterm cli spawn --cwd <dir> -- ...` | yes | no |
| GNOME Terminal | `gnome-terminal --tab --working-directory=<dir> -- ...` | yes | no |

In every case the new tab runs `ac __tab-exec <spec>`: `ac` itself, reading a
private temp file with the directory, the CLI's argv, the title and the color.
It deletes the file, cds, sets the title, discards stray terminal replies
(the `2c/3434` junk v3 also drained), and execs the CLI. The CLI path is
resolved before the tab opens, so a shell alias with the CLI's name doesn't
matter. On Unix, tabs except iTerm2/Terminal.app first pass through `bash -l`,
so the CLI sees your login environment (PATH, nvm, API keys), as in v3.
Project names, prompts and flags travel only in that file, never through a
shell, wt.exe's `;` parsing, the WSL interop layer or AppleScript.

**tmux.** The session is named after the project (`work/api` becomes
`work_api-<hash>`; only letters, digits, `_` and `-` are kept). A new session
runs the CLI. If the session exists, a fresh launch opens another window in
it, and `--resume`/`r<N>` just re-attaches. Inside tmux, `ac` switches the
client instead of nesting. Titles become window names. tmux has no tab color.

**zellij.** Same model, through a generated layout. Inside zellij the CLI
opens as a new tab in the current session. The zellij flags are not yet
verified against a real zellij (`ac doctor` says so).

### CLI profiles

| CLI | Resume | Picker | Prompt | Verified |
|---|---|---|---|---|
| claude | `--continue` | `--resume` | positional | `claude --help` (2.1.332) |
| kiro-cli | `chat --resume` | `chat --resume-picker` | positional | from v3 |
| codex | `resume --last` | `resume` | positional | not yet |
| goose | `session --resume` | none | none | not yet |
| aider | none | none | none (its positional args are files) | not yet |
| amp | none | none | none | not yet |

Any other command works too. It gets the prompt as a positional argument and
no resume support. `ac doctor` warns when a profile is unverified.

## Development

```sh
go test ./...                            # unit + golden + shim e2e (skips missing shells)
go test ./internal/tui -update           # regenerate TUI golden files
AC_REQUIRE_SHELLS=bash,zsh go test -run TestShimE2E ./cmd/ac
```

No local Go? Use Docker:
`docker run --rm -v "$PWD":/src -w /src -e GOFLAGS=-buildvcs=false golang:1.27.4 go test ./...`

CI (`.github/workflows/go.yml`) runs `go test` on Linux, macOS and Windows, and
the shim smoke test in bash and zsh (Linux, plus macOS's bash 3.2) and pwsh
(Windows). `TestTmuxIntegration` drives a real tmux on a private socket when
tmux is installed, and `TestTabBackendE2E` runs a whole tab launch through a
fake terminal. `TestTaskE2E` runs a task session through the real binary and
real git, and `TestTmuxLiveness` checks task status against a real tmux.
The `release-check` job runs shellcheck on `install.sh`, `goreleaser check`,
a snapshot build of every archive, and installs from that snapshot with
`install.sh`. `internal/release` tests both install scripts against a fake
release served locally (no network).

Releases: push a `v*` tag and `.github/workflows/release.yml` tests on Linux and
Windows, then runs goreleaser (archives, `checksums.txt` + cosign signature,
SBOMs, Homebrew cask, scoop manifest). **The macOS test run is currently turned
off in the release workflow** (GitHub's macOS runners queue for minutes and once
hung for 40+ minutes). macOS is still tested on every PR and push to `main`, and
the macOS archives and Homebrew cask are still built and published (goreleaser
cross-compiles them on Linux); they just aren't tested a second time on the tag.
To turn it back on, add `macos-latest` to the `test` matrix in `release.yml`.
Release jobs have timeouts (15 min test, 20 min release) so a hung runner fails
fast and can be re-run. Local dry run:
`goreleaser release --snapshot --clean --skip=sign,sbom` (output in `dist/`).

Tests never touch your real history or task registry: the app tests pass
`Env.FrecencyPath` (the registry sits next to it), and the e2e tests set
`AC_FRECENCY_FILE`.

## License

MIT
