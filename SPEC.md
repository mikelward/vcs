# VCS Tool Specification

## Overview

`vcs` is a unified command-line interface that abstracts over multiple version
control systems. It provides a single set of subcommands that translate to
the native commands of whichever VCS is active in the current directory.

## Design Goals

1. **Unified interface**: Same subcommand names across Git, Mercurial, Jujutsu, and Perforce.
2. **Speed**: Compiled Go binaries with minimal overhead. Uses `chg` over `hg`,
   `syscall.Exec` to avoid extra processes, and `.vcs_cache` to skip repeated detection.
3. **Portability**: Works in any shell (bash, fish, zsh, etc.) since these are
   standalone binaries, not shell functions.
4. **Cache compatibility**: Reads and writes `.vcs_cache` files in the same format
   as the original bash implementation, allowing gradual migration.

## Architecture

```
vcs (dispatcher)
 |
 +-- detects VCS via vcsdetect package
 +-- execs vcs-{git,hg,jj,p4} via syscall.Exec
      |
      +-- translates subcommand to native VCS commands
      +-- runs native VCS via os/exec
```

### Packages

| Package | Purpose |
|---------|---------|
| `vcsdetect` | VCS detection: walks directory tree, reads/writes `.vcs_cache`, detects backend and hosting |
| `runner` | Subprocess execution helpers: `Run`, `Exec`, `ExitCode`, `FindCommand` |
| `promptinfo` | Gathers VCS prompt fields (project, subdir, branch, status, behind) in one process |
| `promptline` | Assembles the full preprompt first line (hostname, shpool, dir/VCS, auth) in one process |
| `cmd/vcs` | Main dispatcher binary |
| `cmd/vcs-git` | Git subcommand translations |
| `cmd/vcs-hg` | Mercurial subcommand translations |
| `cmd/vcs-jj` | Jujutsu subcommand translations |
| `cmd/vcs-p4` | Perforce subcommand translations |

## VCS Detection

Detection proceeds as follows:

1. Check for `.vcs_cache` in the current directory. If found, read it.
2. Otherwise, walk up the directory tree looking for VCS markers:
   - `.jj` → jj (highest priority)
   - `.hg` → hg
   - `.git` → git
   - `.citc` or `.p4config` → p4
3. Detect backend (e.g. read `.jj/repo/store/type` for jj). In a secondary
   jj workspace (`jj workspace add`), `.jj/repo` is a file holding the path
   of the main workspace's repo directory, relative to `.jj`; detection
   follows it.
4. Detect hosting by parsing the git remote origin URL from `.git/config`.
5. Write `.vcs_cache` (best-effort, ignores write failures on read-only filesystems).

### Priority

When multiple VCS markers exist in the same directory, jj takes priority over
hg, which takes priority over git. This matches the common case of jj wrapping
a git repo (colocated mode).

### Cache Format

Two lines, no trailing whitespace:

```
<vcs> <backend> <hosting>
<rootdir>
```

- `<vcs>`: `git`, `hg`, `jj`, or `p4`
- `<backend>`: `git`, `piper`, etc. Use `-` if empty.
- `<hosting>`: `github`, `gitlab`, `bitbucket`, `sourcehut`, `gerrit`. Use `-` if empty.
- `<rootdir>`: Absolute path to repository root. May contain spaces.

Example:
```
jj git github
/home/user/my project
```

## Mercurial: chg Support

`vcs-hg` uses `chg` (the Mercurial command server client) when it is found on
`PATH`. This avoids the Python startup overhead on each invocation.

The `--hg-path=PATH` flag overrides auto-detection, allowing callers to cache
the result of the chg lookup:

```sh
HG=$(vcs-hg --help 2>&1 | ...)  # or: which chg || which hg
vcs --hg-path=$HG status
```

## Subcommand Translation

Each `vcs-*` binary implements a `dispatch` function mapping unified subcommand
names to native VCS commands. The mapping is a simple `switch` statement.

### Completeness requirement

**Every VCS backend must handle every command in the canonical list**
(`commands.go`). This is enforced by `TestAllCommandsHandled` in each backend's
test suite. When adding a new command, you must add it to `commands.go` and to
the `dispatch` function of every `vcs-*` binary. If a command doesn't apply to
a given VCS, the handler should either be a no-op (return nil) or return a
clear "not supported" error.

### Dry-run mode

The `-n`, `--dry-run`, and `--simulate` flags (accepted by `vcs` and each
`vcs-*` binary before the subcommand) print the underlying VCS command to
stderr instead of executing it. Dry-run is propagated from `vcs` to the
per-VCS binary via the `VCS_DRY_RUN` environment variable, which the
`runner` package honors.

Dry-run only suppresses commands dispatched through `runner.Run` /
`runner.Exec`. Auxiliary reads (via `exec.Command(...).Output()` used to
capture state like the current branch) still run, because the output of the
final command depends on them. A small number of handlers mutate files
directly (e.g. `ignore` appends to `.gitignore`); those are not currently
suppressed by dry-run.

### Listing commands

All binaries (`vcs`, `vcs-git`, `vcs-hg`, `vcs-jj`, `vcs-p4`) support
`--list-commands`, which prints one command per line. This is intended for shell
integration, e.g.:

```sh
for cmd in $(vcs --list-commands); do
    eval "$cmd() { vcs $cmd \"\$@\"; }"
done
```

### Special behaviors

Some subcommands have non-trivial translation logic:

- **`commit`/`amend` (git)**: If no file arguments are given, `--all` is added
  automatically (commit all tracked changes). Flags like `-m`, `-C`, `-c`, `-F`,
  `-t` that take a value are handled correctly.
- **`review`/`upload` (git, jj)**: Pushes, then creates a GitHub PR via `gh` CLI
  if available. Supports `-r`/`--reviewer` flags.
- **`status` (jj)**: Only shows status for undescribed commits (jj's equivalent
  of uncommitted changes).
- **`fastforward`/`pull`/`push` (jj)**: Behavior varies based on backend (git vs piper).
- **`workspace`/`worktree` (git, jj, hg)**: Coequal aliases for managing linked
  working copies. With no arguments, lists workspaces (`list`). `add` normalizes
  `-r`/`--revision` and positional `<path> [rev]` across git (`git worktree add`),
  jj (`jj workspace add`), and hg (`hg --config extensions.share= share`).
  `remove` (alias `rm`) matches `git worktree remove`: in jj it resolves either a
  workspace name or path, refuses to remove the main workspace or a workspace with
  uncommitted changes unless `-f`/`--force` is given, runs `jj workspace forget`,
  and deletes the workspace directory. Other sub-actions pass through to the
  native command (`git worktree`, `jj workspace`, or `hg unshare`).

### No-ops

Some commands are intentional no-ops for certain VCS:

- `addremove` in jj (files are auto-tracked)
- `branch` in jj (no concept of current bookmark)
- `evolve` in jj (automatic descendant rebasing)
- `commitforce` in jj (no hooks to bypass)

### Unsupported

Some commands return an error for certain VCS:

- `evolve` in git (no automatic obsolescence)
- `histedit` in jj (use squash/split/edit instead)
- `review` in hg (not implemented)
- `workspace`/`worktree` in p4, and `list`/`remove` in hg (no central share registry)

## Dispatcher (vcs)

The `vcs` binary:

1. Parses `--vcs`, `--hg-path`, and `--list-commands` flags.
2. Handles special subcommands (`detect`, `rootdir`, `backend`, `hosting`,
   `prompt-info`, `prompt-line`, `clearcache`, `--list-commands`).
3. For all other subcommands, detects VCS and uses `syscall.Exec` to replace
   itself with the appropriate `vcs-*` binary. This means no extra process
   remains running.

### Prompt subcommands

`prompt-info` and `prompt-line` collapse several shell forks per prompt into
a single `vcs` invocation. `prompt-info` renders just the VCS fields
(project, subdir, branch, status, behind) via a format string.
`prompt-line` wraps `prompt-info` and adds the hostname, shpool session tag,
and auth (`ssh-add -L`) warning, producing the entire first line of the
preprompt. The shell caller just prepends `\r` and appends a trailing space
and newline.

Policy (what counts as a "production" host, what the short hostname looks
like) stays in the shell: `prompt-line` takes `--hostname` and `--production`
as inputs so the binary never has to know.

The `behind` field (rendered as `pull`) is backend-aware. For git-backed
repos (git, hg, and jj on a git backend) it means the fetched upstream is
ahead of the checkout, falling back to a stale-FETCH_HEAD signal when no
upstream is configured. For fast-moving non-git backends (e.g. a jj
piper workspace, where trunk advances constantly and a ref
comparison would always read "behind"), it instead means the last
pull/sync operation — read from `jj op log` — is older than the staleness
threshold, so the prompt nags about a drifting checkout rather than on
every prompt.

When a status probe fails (`git status`, `hg summary` or `hg status`, the
`jj log`, `jj diff` or `jj op log` calls), `prompt-info` and `prompt-line`
print which one and its own error to stderr, and render the line without
`status` or `behind` rather than as a clean, up-to-date checkout.
`prompt-info` still exits 0.

The `branch` field is read straight from the git `HEAD` file rather than by
running git. Repositories using a non-default ref backend (`reftable`) are the
exception: there `HEAD` is only a placeholder pointing at the deliberately
unusable `refs/heads/.invalid`, kept so that tools looking for a `HEAD` file
still recognize the directory as a repository. Those repos cost one
`git symbolic-ref` fork to read the real branch, plus a second `git rev-parse`
fork on the one ambiguous answer: `symbolic-ref --quiet` reports both a
detached `HEAD` and an unreadable ref store as exit 1, and only `rev-parse`
separates the branch-less checkout from the broken repository.

## Portable version

`portable/vcs` (POSIX sh) and `portable/vcs-py` (Python 3, standard library
only) reimplement `vcs` for machines that can't run the Go binaries.

The sh script parses the leading flags (`--vcs`, `--hg-path`, `-n`) and
handles `--list-commands`, `detect`, `rootdir`, `backend`, `hosting`,
`prompt-info`, `unmerged`, `clearcache` and `auto-fetch` itself. Anything
else, and the rare forms of those (a `detect` path, `rootdir` arguments, a
`--vcs` forced outside a repository, a working directory outside the cached
root), it `exec`s `vcs-py` with the arguments as given. `vcs-py` is found
beside the script, or at `$VCS_PY`. `vcs-py` implements every subcommand
itself, including `prompt-line`, and translates each to the same native
command as the Go backends; the tests compare every subcommand's dry-run
output with the Go binaries.

Detection reads and writes the same `.vcs_cache`. On a cache hit the sh
script starts no processes.

`prompt-info` differs from the Go version on purpose:

- Git branch and `FETCH_HEAD` are found by reading `.git`, including the
  `gitdir:` file of a linked worktree, whose `HEAD` and `FETCH_HEAD` live in
  the worktree's own git directory. Only a reftable repository runs `git` for
  the branch.
- `behind` (`pull`) is also true when the fetch marker (`FETCH_HEAD`, or hg's
  `00changelog.i`) is over 4 hours old, whether or not an upstream is
  configured, so the reminder still comes when auto-fetch can't run (the
  shell hooks skip it without an SSH identity). A missing marker is not
  stale.
- jj on a git backend takes one `jj log -r '@ | remote_bookmarks()'` whose
  template prints `@*` for an undescribed working copy with changes and
  `upstream` or `behind` for each remote bookmark, instead of up to three jj
  processes.
- jj on any other backend (e.g. piper) reads the mtime of `.jj/vcs-synced`,
  which `vcs pull`, `vcs fastforward` and auto-fetch's `jj piper pull` update
  after a successful sync. The prompt runs no jj for `behind`. A sync run
  another way leaves the reminder showing until one of those runs. When the marker is missing, as in a
  workspace `vcs pull` hasn't synced yet, the prompt runs `jj op log
  --ignore-working-copy` once and dates the marker from the last operation
  whose description mentions a fetch, sync, pull or import (2000 if none
  does, so the reminder shows). If jj fails, its error is shown with what
  failed, no marker is made, and the next prompt asks again.

`auto-fetch` keeps the Go version's behavior, split so that the prompt pays
only a check. The sh script finds the checkout's fetch marker (git's
`FETCH_HEAD` in the worktree's own git directory, hg's `00changelog.i`, the
backing git directory's `FETCH_HEAD` for jj on git, `.jj/vcs-synced` for jj
on another backend) and, if it is missing or older than `--max-age` (`find
-mmin`), starts `vcs-py auto-fetch` in the background and returns. `vcs-py`
checks again, takes the git fetch lock without waiting (another fetch holding
it means nothing to do), and starts the fetch in a new session with no
terminal, no credential prompts and `ssh -o BatchMode=yes` unless an SSH
command is already set. Each fetch's start, output and exit status go to
`~/.local/state/vcs/auto-fetch.log` (`$XDG_STATE_HOME`), which starts over
past 1 MB; a piper sync that succeeds also updates `.jj/vcs-synced`. A
`--max-age` that isn't a whole number of hours, minutes or seconds, and
`--dry-run`, go straight to `vcs-py`. Because the sh script hands over before
the lock is checked, its `--verbose` says `fetched` when a running fetch made
one unnecessary.

## Hosting Detection

Hosting platform is detected by parsing the git remote `origin` URL from
`.git/config` (or `.jj/repo/store/git/config` for jj). String matching is used:

| URL contains | Hosting |
|-------------|---------|
| `github.com` | `github` |
| `gitlab.com` or `gitlab.` | `gitlab` |
| `bitbucket.org` | `bitbucket` |
| `sr.ht` | `sourcehut` |
| `googlesource.com` | `gerrit` |

This avoids running `git remote get-url origin` as a subprocess.

## Exit Codes

- `0`: Success
- Non-zero: Mirrors the exit code of the underlying VCS command.
- If the VCS command cannot be found or executed, exit code `1`.
