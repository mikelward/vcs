# vcs

A unified command-line interface for multiple version control systems.
Compiled Go binaries that provide a consistent set of subcommands across
Git, Mercurial, Jujutsu, and Perforce.

Originally a set of bash shell functions; reimplemented in Go for speed
and portability (works in bash, fish, zsh, or any shell).

## Supported VCS

| VCS | Binary | Notes |
|-----|--------|-------|
| [Git](https://git-scm.com/) | `vcs-git` | |
| [Mercurial](https://www.mercurial-scm.org/) | `vcs-hg` | Uses `chg` when available for faster startup |
| [Jujutsu](https://github.com/jj-vcs/jj) | `vcs-jj` | Supports both git and piper backends |
| [Perforce](https://help.perforce.com/) | `vcs-p4` | Translation backend for p4/g4 |

## Usage

```
vcs <subcommand> [args...]
```

The `vcs` command auto-detects the VCS for the current directory (caching
the result in `.vcs_cache`) and dispatches to the appropriate `vcs-*` binary.

```
vcs status
vcs commit -m "fix bug"
vcs graph
vcs diff foo.go
```

You can also call the per-VCS binaries directly:

```
vcs-git status
vcs-hg --hg-path=/usr/bin/chg log
```

### Flags

| Flag | Description |
|------|-------------|
| `--vcs=NAME` | Skip auto-detection; use the given VCS (`git`, `hg`, `jj`, `p4`). |
| `--hg-path=PATH` | Path to `hg` or `chg` binary (passed through to `vcs-hg`). Useful for callers that cache the lookup. |
| `-n`, `--dry-run`, `--simulate` | Print the underlying VCS command to stderr instead of running it. Must appear before the subcommand. Can also be toggled via the `VCS_DRY_RUN` environment variable. |
| `--list-commands` | Print all supported subcommand names, one per line. Useful for shell integration (see below). |
| `--version`, `-V` | Print the version, git commit, and build date on one line and exit. |

Example:

```
$ vcs -n commit -m "fix bug"
+ git commit -m 'fix bug' --all
```

### Special subcommands

| Subcommand | Description |
|------------|-------------|
| `detect` | Print the detected VCS name. |
| `rootdir` | Print the repository root directory. |
| `backend` | Print the VCS backend (e.g. `git` for jj-on-git). |
| `hosting` | Print the hosting platform (e.g. `github`). |
| `prompt-info` | Print all prompt info (project, subdir, branch, status, behind) in one invocation. See `--format`, `--color`. |
| `prompt-line` | Print the full preprompt first line (hostname, shpool tag, directory/VCS info, auth warning) in one invocation. See `--hostname`, `--production`, `--shpool`, `--color`, `--no-ssh`. |
| `auto-fetch` | Spawn a detached background fetch (`git fetch` / `hg pull` / `jj git fetch`, or `jj piper pull` on a non-git backend) when the repo is stale: older than `--max-age` (default `1h`) by the fetch marker's mtime, or — for non-git jj backends with no marker file — by the last sync recorded in `jj op log`. Silent on no-op paths; intended to be called from shell prompt hooks after a `cd`. Use `--verbose` to print the action taken (`not-in-repo` / `fresh` / `fetched` / `unsupported`). |
| `clearcache` | Remove `.vcs_cache` files under the current directory. |
| `version` | Print the version, git commit, and build date on separate lines. |

## Commands

All subcommands work across all supported VCS, translating to the native
equivalent. Some commands are no-ops where the concept doesn't apply
(e.g. `addremove` in jj, which auto-tracks files).

### Everyday commands

| Command | Description | Git | Hg | Jj | P4 |
|---------|-------------|-----|----|----|----|
| `status` | Show working copy status | `git status --short` | `hg status` | `jj diff --summary` (if undescribed) | `p4 status` |
| `commit` | Record changes | `git commit` | `hg commit` | `jj commit` | `p4 submit` |
| `amend` | Amend the current commit | `git commit --amend` | `hg amend` | `jj squash` | `p4 change` |
| `diff` / `diffs` | Show changes | `git diff` | `hg diff` | `jj diff` | `p4 diff` |
| `diffstat` | Show change statistics | `git diff --stat` | `hg diff --stat` | `jj diff --stat` | `p4 diff` |
| `add` | Track files | `git add --intent-to-add` | `hg add` | `jj file track` | `p4 add` |
| `addremove` | Track new, remove missing | `git add --all` | `hg addremove` | (no-op, auto-tracked) | `p4 reconcile` |
| `graph` | Show commit graph | `git log --graph` | `hg log --graph` | `jj log` | `p4 changes` |
| `changelog` | One-line log | `git log --oneline` | `hg log --template` | `jj log --template` | `p4 changes` |
| `show` | Show a commit | `git show` | `hg export` | `jj show` | `p4 describe` |
| `count` | Count commits reachable from HEAD | `git rev-list --count HEAD` | `hg log -r ancestors(.)+.` | `jj log -r ancestors(@)\|@` | `p4 changes` |

### Navigation

| Command | Description | Git | Hg | Jj | P4 |
|---------|-------------|-----|----|----|----|
| `checkout` / `goto` | Switch to revision | `git checkout` | `hg checkout` / `hg update` | `jj new` | `p4 sync` |
| `next` | Move to child commit | children search | `hg update -r min(children(.))` | `jj next` | (not supported) |
| `prev` | Move to parent commit | `git checkout HEAD~` | `hg update -r .^` | `jj prev` | (not supported) |
| `branch` | Print current branch | `git rev-parse --abbrev-ref` | `hg branch` | (no-op) | (not supported) |
| `branches` | List branches | `git branch` | `hg branches` | `jj bookmark list` | (not supported) |
| `base` | Show current commit summary | `git log -1 --oneline` | `hg log -r .` | `jj log -r @\|@-` | `p4 describe` |
| `map` | Show outgoing or graph | outgoing if at tip, else graph | same | same | `p4 opened` + `p4 changes` |
| `workspace` / `worktree` | Manage linked working copies (`list`, `add`, `remove`) | `git worktree` | `hg share` (`add`, `unshare`) | `jj workspace` (`remove` forgets + deletes dir) | (not supported) |

### History editing

| Command | Description | Git | Hg | Jj | P4 |
|---------|-------------|-----|----|----|----|
| `reword` | Edit commit message only | `git commit --amend --allow-empty` | `hg commit --amend -e` | `jj describe` | `p4 change` |
| `describe` | Edit commit message | `git commit --amend --only` | `hg commit --amend` | `jj describe` | `p4 change` |
| `squash` | Squash commits | `git merge --squash` | `hg fold` | `jj squash` | (not supported) |
| `split` | Split a commit | `git rebase -i` | `hg split` | `jj split` | (not supported) |
| `drop` | Remove a commit | `git rebase --onto` | `hg prune` | `jj abandon` | (not supported) |
| `graft` / `pick` | Copy a commit | `git cherry-pick` | `hg graft` | `jj duplicate` | `p4 integrate` |
| `rebase` | Rebase commits | `git rebase` | `hg rebase` | `jj rebase` | (not supported) |
| `histedit` / `diffedit` | Interactive history edit | `git rebase -i` | `hg histedit` | `jj diffedit` | (not supported) |
| `undo` | Undo last operation | `git reset --mixed HEAD~` | `hg undo` | `jj undo` | (not supported) |
| `unamend` | Undo last amend | `git reset --mixed HEAD@{1}` | `hg unamend` | `jj undo` | (not supported) |
| `uncommit` | Undo commit, keep changes | `git reset --soft HEAD~` | `hg uncommit` | `jj squash --from @-` | (not supported) |

### File operations

| Command | Description | Git | Hg | Jj | P4 |
|---------|-------------|-----|----|----|----|
| `copy` | Copy file (VCS-aware) | `cp` + `git add` | `hg copy` | `cp` | `p4 integrate` / `cp` + `p4 add` |
| `move` / `rename` / `mv` | Rename file | `git mv` | `hg rename` | `mv` | `p4 move` |
| `remove` / `rm` | Remove file | `git rm` | `hg remove` | `rm` + `jj file untrack` | `p4 delete` |
| `restore` | Restore file to committed state | `git checkout --` | `hg revert` | `jj restore` | `p4 revert` |
| `revert` | Revert all changes | `git reset --hard` | `hg revert` | `jj restore` | `p4 revert` |
| `ignore` | Add to ignore file | append to `.gitignore` | append to `.hgignore` | append to `.gitignore` | append to `.p4ignore` |
| `track` | Track file | `git add --intent-to-add` | `hg add` | `jj file track` | `p4 add` |
| `untrack` | Stop tracking file | `git rm --cached` | `hg forget` | `jj file untrack` | `p4 revert -k` |

### Remote operations

| Command | Description | Git | Hg | Jj | P4 |
|---------|-------------|-----|----|----|----|
| `pull` | Fetch and update | `git pull --rebase --log` | `hg pull --update --rebase` | `jj git fetch` / `jj sync` | `p4 sync` |
| `push` | Push changes | `git push` | `hg push` | `jj git push` / `jj upload` | `p4 submit` |
| `fastforward` | Fast-forward only | `git pull --ff-only` | `hg sync --tool=internal:fail` | `jj git fetch` | (not supported) |
| `incoming` / `unpulled` | Show what would be pulled | `git log HEAD..@{upstream}` | `hg incoming` | `jj op log` | `p4 sync -n` |
| `outgoing` / `unpushed` | Show what would be pushed | `git log HEAD --not --remotes` | `hg log -r draft()` | `jj log -r mutable()` | `p4 opened` |
| `unmerged` | List branches not merged to main | `git branch -v --no-merged origin/main` | `hg log -r "bookmark() and draft()"` | `jj log -r "bookmarks() & mutable()"` | `p4 opened` |
| `pending` | Show uncommitted/unpushed | outgoing or status | `hg status` | `jj log -r mutable()` | `p4 changes -s pending` |
| `review` / `upload` | Push and create PR | `git push` + `gh pr create` | (not supported) | `jj git push` + `gh pr create` | `p4 change` |
| `submit` | Push to remote | `git push` | `hg submit` | `jj git push` / `jj submit` | `p4 submit` |

### Inspection

| Command | Description |
|---------|-------------|
| `annotate` / `blame` | Show line-by-line authorship |
| `changed` | List changed files |
| `at_tip` | Check if working copy is at branch tip |
| `fetchtime` | Unix timestamp of last fetch |
| `unknown` | List untracked files |

### Other

| Command | Description |
|---------|-------------|
| `absorb` | Absorb changes into relevant commits |
| `commitforce` | Commit bypassing hooks |
| `evolve` | Evolve obsolete commits (hg only) |
| `fix` / `lint` | Run code formatters/linters |
| `precommit` | Run pre-commit hook |
| `presubmit` | Run pre-push hook |
| `recommit` | Amend commit |
| `submitforce` | Push bypassing hooks |
| `uploadchain` | Upload chain of commits |

## Cache

VCS detection results are cached in `.vcs_cache` in the current directory.
Format (2 lines):

```
<vcs> <backend> <hosting>
<rootdir>
```

Fields use `-` as a sentinel for empty values. Example:

```
git git github
/home/user/myrepo
```

Use `vcs clearcache` to remove cache files.

## Building

Requires Go 1.21 or later.

```
make          # build all binaries
make test     # run tests
make install  # install to PREFIX/bin
make clean    # remove built binaries
```

`make` uses real file targets, so re-running it is free when sources haven't
changed. This makes it safe to run from a login script.

Binaries are built with `-trimpath`, so they don't contain the directory
they were built in, and one commit and Go version always produce the same
binary. To check an installed copy, build that commit and compare:
`cmp ~/.local/bin/vcs vcs`.

## Installing

For non-root users, `make install` defaults to `~/.local/bin`:

```
make install
```

For root, it defaults to `/usr/local/bin`. Override with:

```
make install PREFIX=/opt/vcs
```

Ensure `PREFIX/bin` is on your `PATH` (most distros include `~/.local/bin`
by default).

## Portable version

For machines that can't run the Go binaries, `portable/` has the same
command set with no build step:

- `portable/vcs` is a POSIX sh script that handles what a prompt runs
  (`detect`, `rootdir`, `backend`, `hosting`, `prompt-info`, `unmerged`,
  `clearcache`, `--list-commands`) as fast as the Go `vcs`.
- `portable/vcs-py` is a Python 3 script, standard library only, that
  implements every subcommand. The sh script hands everything else to it.

```
make install-portable
```

It installs both into `PREFIX/bin` (the same default as `make install`),
replacing the Go `vcs` and removing `vcs-git`, `vcs-hg`, `vcs-jj` and
`vcs-p4`. Neither file is a compiled binary, so a Mac whose Santa is in
Lockdown mode runs them: Santa checks the binary that runs, which for these is
the system's `/bin/sh` or `python3`.

Measured `prompt-info` times, one call each (20-run mean on a Linux
container):

| Repository | Go | sh | Python |
|------------|----|----|--------|
| git | 5 ms | 5 ms | 55 ms |
| jj (git backend) | 23 ms | 19 ms | 75 ms |
| hg (with `chg`) | 41 ms | 37 ms | 77 ms |

Where it differs from the Go version:

| | Go | Portable |
|---|---|---|
| `auto-fetch` | Fetches in the background | The same, and logs each fetch to `~/.local/state/vcs/auto-fetch.log` |
| `prompt-info` `pull` | The upstream is ahead | The upstream is ahead, or the last fetch is over 4 hours old |
| `pull` on a non-git jj backend (piper) | The last sync in `jj op log` is over 4 hours old | `.jj/vcs-synced` is over 4 hours old; `vcs pull`, `vcs fastforward` and auto-fetch update it, a sync run another way does not, and a missing one is dated once from `jj op log` |

## Shell integration

Since these are standalone binaries, they work in any shell. Use
`--list-commands` to generate wrappers for all commands automatically:

**bash/zsh:**
```sh
for cmd in $(vcs --list-commands); do
    eval "$cmd() { vcs $cmd \"\$@\"; }"
done
```

Or pick specific short aliases:
```sh
alias st='vcs status'
alias ci='vcs commit'
alias di='vcs diffs'
alias gr='vcs graph'
```

**fish:**
```fish
for cmd in (vcs --list-commands)
    alias $cmd "vcs $cmd"
end
```
