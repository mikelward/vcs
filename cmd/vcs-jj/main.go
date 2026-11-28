// vcs-jj translates unified VCS subcommands into Jujutsu commands.
//
// Usage: vcs-jj <subcommand> [args...]
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mikelward/vcs/runner"
	"github.com/mikelward/vcs/vcsdetect"
	"github.com/mikelward/vcs/version"
)

func main() {
	args := os.Args[1:]
	// Consume leading dry-run flags before the subcommand.
	for len(args) > 0 && isDryRunFlag(args[0]) {
		runner.DryRun = true
		args = args[1:]
	}
	if len(args) > 0 && args[0] == "--list-commands" {
		listCommands()
		return
	}
	if len(args) > 0 && (args[0] == "--version" || args[0] == "-V") {
		fmt.Println(version.String("vcs-jj"))
		return
	}
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: vcs-jj [-n|--dry-run] <subcommand> [args...]")
		os.Exit(1)
	}
	subcmd := args[0]
	subArgs := args[1:]

	if subcmd == "version" {
		fmt.Println(version.Multiline("vcs-jj"))
		return
	}

	err := dispatch(subcmd, subArgs)
	runner.PrintError("vcs-jj", err)
	os.Exit(runner.ExitCode(err))
}

func isDryRunFlag(a string) bool {
	return a == "-n" || a == "--dry-run" || a == "--simulate"
}

// jj runs jj with --no-pager prepended. jj pages nearly every command on a
// TTY by default, which is annoying for the short-output commands vcs-jj
// usually runs. Callers that truly need a pager should invoke runner.Run
// directly.
func jj(args ...string) error {
	return runner.Run("jj", append([]string{"--no-pager"}, args...)...)
}

func capture(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func backend() string {
	dir, _ := os.Getwd()
	info, err := vcsdetect.Detect(dir)
	if err != nil {
		return ""
	}
	return info.Backend
}

func hosting() string {
	dir, _ := os.Getwd()
	info, err := vcsdetect.Detect(dir)
	if err != nil {
		return ""
	}
	return info.Hosting
}

func dispatch(subcmd string, args []string) error {
	switch subcmd {
	case "absorb":
		return jj(append([]string{"absorb"}, args...)...)
	case "add":
		return jj(append([]string{"file", "track"}, args...)...)
	case "addremove":
		// jj auto-tracks all files; nothing to do.
		return nil
	case "amend":
		return jj(append([]string{"squash"}, args...)...)
	case "annotate":
		return jj(append([]string{"file", "annotate"}, args...)...)
	case "at_tip":
		return jjAtTip()
	case "base":
		return jjBase(args)
	case "blame":
		return jj(append([]string{"file", "blame"}, args...)...)
	case "branch":
		// no current bookmark in jj
		return nil
	case "branches":
		return jj("bookmark", "list")
	case "change", "describe", "recommit":
		return jj(append([]string{"describe"}, args...)...)
	case "changed":
		return jj(append([]string{"diff", "--summary"}, args...)...)
	case "changelog":
		return jj(append([]string{"log", "--template=builtin_log_oneline"}, args...)...)
	case "changes", "diffs":
		return jj(append([]string{"diff"}, args...)...)
	case "checkout", "goto":
		return jj(append([]string{"new"}, args...)...)
	case "commit":
		return jj(append([]string{"commit"}, args...)...)
	case "commitforce":
		return jj(append([]string{"commit"}, args...)...)
	case "copy":
		return runner.Run("cp", args...)
	case "count":
		return jjCount()
	case "diffedit":
		return jj(append([]string{"diffedit"}, args...)...)
	case "diffstat":
		return jj(append([]string{"diff", "--stat"}, args...)...)
	case "drop":
		return jj(append([]string{"abandon"}, args...)...)
	case "evolve":
		fmt.Fprintln(os.Stderr, "jj automatically rebases descendants; nothing to do")
		return nil
	case "fastforward":
		return jjFastforward(args)
	case "fetchtime":
		return jjFetchtime()
	case "fix":
		return jj(append([]string{"fix"}, args...)...)
	case "graft":
		return jj(append([]string{"duplicate"}, args...)...)
	case "graph":
		return jjGraph(args)
	case "histedit":
		return fmt.Errorf("no interactive histedit in jj; use: jj squash, jj split, jj edit")
	case "ignore":
		return jjIgnore(args)
	case "incoming", "unpulled":
		return jj(append([]string{"op", "log"}, args...)...)
	case "lint":
		return jj(append([]string{"fix"}, args...)...)
	case "map":
		return jjMap(args)
	case "mergetool", "resolve":
		return jj(append([]string{"resolve"}, args...)...)
	case "move", "rename", "mv":
		return jjRename(args)
	case "next":
		return jj(append([]string{"next"}, args...)...)
	case "outgoing", "unpushed":
		return jjOutgoing(args)
	case "pending":
		return jj(append([]string{"log", "-r", "mutable() ~ empty()"}, args...)...)
	case "pick":
		return jj(append([]string{"duplicate"}, args...)...)
	case "precommit":
		return jj(append([]string{"fix"}, args...)...)
	case "presubmit":
		return jjPresubmit(args)
	case "prev":
		return jj(append([]string{"prev"}, args...)...)
	case "pull":
		return jjPull(args)
	case "push":
		return jjPush(args)
	case "rebase":
		return jj(append([]string{"rebase"}, args...)...)
	case "remove", "rm":
		return jjRemove(args)
	case "restore":
		return jj(append([]string{"restore"}, args...)...)
	case "revert":
		return jjRevert(args)
	case "review", "upload", "uploadchain":
		return jjReview(args)
	case "reword":
		return jjReword(args)
	case "rootdir":
		return jj("workspace", "root")
	case "show":
		return jj(append([]string{"show"}, args...)...)
	case "split":
		return jj(append([]string{"split"}, args...)...)
	case "squash":
		return jj(append([]string{"squash"}, args...)...)
	case "status":
		return jjStatus(args)
	case "submit":
		return jjPush(args)
	case "submitforce":
		return jjPush(args)
	case "track":
		return jj(append([]string{"file", "track"}, args...)...)
	case "unamend":
		return jj(append([]string{"undo"}, args...)...)
	case "uncommit":
		return jj(append([]string{"squash", "--from", "@-", "--into", "@"}, args...)...)
	case "undo":
		return jj(append([]string{"undo"}, args...)...)
	case "unknown":
		return jj(append([]string{"file", "list", "--untracked"}, args...)...)
	case "unmerged":
		return jjUnmerged(args)
	case "untrack":
		return jj(append([]string{"file", "untrack"}, args...)...)
	case "workspace", "worktree":
		return jjWorkspace(args)
	default:
		return fmt.Errorf("unknown jj subcommand: %s", subcmd)
	}
}

func jjAtTip() error {
	out, err := capture("jj", "--no-pager", "log", "--no-graph", "-r", `children(@) | (children(@-) ~ @)`, "--template", `"x"`)
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("not at tip")
	}
	return nil
}

func jjBase(args []string) error {
	tmpl := `if(self.contained_in("@"), if(description.first_line(), "@ " ++ change_id.shortest() ++ " " ++ description.first_line() ++ "\n"), "* " ++ change_id.shortest() ++ " " ++ description.first_line() ++ "\n")`
	return jj(append([]string{"log", "--no-graph", "-r", "@|@-", "--template", tmpl}, args...)...)
}

func jjMap(args []string) error {
	if err := jjAtTip(); err == nil {
		return jjOutgoing(args)
	}
	return jjGraph(nil)
}

func jjOutgoing(args []string) error {
	return jj(append([]string{"log", "--no-graph", "-r", "mutable() ~ empty() ~ ancestors(remote_bookmarks())", "--template", `change_id.shortest() ++ " " ++ description.first_line() ++ "\n"`}, args...)...)
}

func jjUnmerged(args []string) error {
	// Show bookmarks at mutable (not-yet-merged) commits.
	revset := "bookmarks() & mutable() ~ empty()"
	tmpl := `bookmarks.join(", ") ++ "\t" ++ change_id.shortest() ++ " " ++ description.first_line() ++ "\n"`
	return jj(append([]string{"log", "--no-graph", "-r", revset, "--template", tmpl}, args...)...)
}

func jjGraph(args []string) error {
	tmpl := `change_id.shortest() ++ " " ++ if(description, description.first_line(), "(no description set)") ++ if(bookmarks, " [" ++ bookmarks.join(", ") ++ "]", "") ++ "\n"`
	if len(args) == 0 {
		// Include parents of the mutable roots so fork points (usually
		// immutable or empty, and thus filtered out) are visible. Without
		// them, sibling branches can render as disconnected sticks.
		revset := "(mutable() ~ empty() ~ ancestors(remote_bookmarks())) | roots(mutable() ~ empty() ~ ancestors(remote_bookmarks()))-"
		return jj("log", "--template", tmpl, "-r", revset)
	}
	return jj(append([]string{"log", "--template", tmpl}, args...)...)
}

func jjFastforward(args []string) error {
	if backend() == "git" {
		return jj(append([]string{"git", "fetch"}, args...)...)
	}
	return jj("piper", "pull")
}

func jjFetchtime() error {
	root, err := capture("jj", "workspace", "root")
	if err != nil {
		return err
	}
	// JJGitDir handles colocated workspaces, where `jj git fetch` writes
	// .git/FETCH_HEAD rather than .jj/repo/store/git/FETCH_HEAD.
	fetchHead := filepath.Join(vcsdetect.JJGitDir(root), "FETCH_HEAD")
	fi, err := os.Stat(fetchHead)
	if err != nil {
		return err
	}
	fmt.Println(fi.ModTime().Unix())
	return nil
}

func jjIgnore(args []string) error {
	root, err := capture("jj", "workspace", "root")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(root+"/.gitignore", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, a := range args {
		fmt.Fprintln(f, a)
	}
	return nil
}

func jjPresubmit(args []string) error {
	if backend() == "git" {
		return fmt.Errorf("no presubmit for git-backed repos; run tests locally")
	}
	return jj(append([]string{"piper", "presubmit"}, args...)...)
}

func jjPull(args []string) error {
	if backend() == "git" {
		return jj(append([]string{"git", "fetch"}, args...)...)
	}
	return jj(append([]string{"sync"}, args...)...)
}

func jjPush(args []string) error {
	if backend() == "git" {
		return jj(append([]string{"git", "push"}, args...)...)
	}
	return jj(append([]string{"upload"}, args...)...)
}

func jjRemove(args []string) error {
	if err := runner.Run("rm", args...); err != nil {
		return err
	}
	return jj(append([]string{"file", "untrack"}, args...)...)
}

func jjRename(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: rename <source> <dest>")
	}
	return runner.Run("mv", args[0], args[1])
}

// jjRevert dispatches the "revert" subcommand. With no args, it undoes
// working-copy changes (like "git reset --hard"). If any flag is present
// (e.g. -r to pick a revision), it passes through to "jj revert", which
// creates a revert commit. Otherwise all args are treated as file paths
// and passed to "jj restore".
func jjRevert(args []string) error {
	if len(args) == 0 {
		return jj("restore")
	}
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			return jj(append([]string{"revert"}, args...)...)
		}
	}
	return jj(append([]string{"restore"}, args...)...)
}

func jjReview(args []string) error {
	var reviewFlags []string
	var pushFlags []string

	i := 0
	for i < len(args) {
		switch args[i] {
		case "-r", "-m", "--reviewer":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a reviewer argument", args[i])
			}
			reviewFlags = append(reviewFlags, "-r", args[i+1])
			i += 2
			continue
		default:
			if strings.HasPrefix(args[i], "--reviewer=") {
				reviewFlags = append(reviewFlags, "-r", strings.TrimPrefix(args[i], "--reviewer="))
			} else {
				pushFlags = append(pushFlags, args[i])
			}
		}
		i++
	}

	if backend() == "git" {
		pushArgs := append([]string{"git", "push"}, pushFlags...)
		if err := jj(pushArgs...); err != nil {
			return err
		}
		if hosting() == "github" && runner.FindCommand("gh") != "" {
			// Get current bookmark for --head flag. `jj bookmark list` appends
			// `*` (diverged from tracked remote) or `?` (conflicted) before `:`.
			bookmark, _ := capture("jj", "bookmark", "list", "-r", "@")
			var head string
			if bookmark != "" {
				parts := strings.SplitN(bookmark, ":", 2)
				head = strings.TrimRight(strings.TrimSpace(parts[0]), "*?")
			}

			// In a non-colocated jj repo there is no top-level .git, so gh
			// needs GIT_DIR pointed at the backing git store to find the remote.
			if os.Getenv("GIT_DIR") == "" {
				if dir, err := os.Getwd(); err == nil {
					if info, err := vcsdetect.Detect(dir); err == nil && info.RootDir != "" {
						if _, err := os.Stat(filepath.Join(info.RootDir, ".git")); err != nil {
							gitDir := vcsdetect.JJGitDir(info.RootDir)
							if fi, err := os.Stat(gitDir); err == nil && fi.IsDir() {
								oldVal, hadOld := os.LookupEnv("GIT_DIR")
								os.Setenv("GIT_DIR", gitDir)
								defer func() {
									if hadOld {
										os.Setenv("GIT_DIR", oldVal)
									} else {
										os.Unsetenv("GIT_DIR")
									}
								}()
							}
						}
					}
				}
			}

			// Check if PR exists.
			ghViewArgs := []string{"pr", "view", "--json", "url", "-q", ".url"}
			if head != "" {
				ghViewArgs = []string{"pr", "view", head, "--json", "url", "-q", ".url"}
			}
			if err := runner.Run("gh", ghViewArgs...); err != nil {
				// Create PR.
				createArgs := []string{"pr", "create", "--fill"}
				if head != "" {
					createArgs = append(createArgs, "--head", head)
				}
				if len(reviewFlags) == 0 {
					createArgs = append(createArgs, "--draft")
				} else {
					createArgs = append(createArgs, reviewFlags...)
				}
				return runner.Run("gh", createArgs...)
			}
		}
		return nil
	}
	return jj(append([]string{"upload"}, pushFlags...)...)
}

// jjReword edits the commit message only. With no args it opens the
// editor; a bare first argument is taken as the new message, and flag
// arguments (e.g. a user-supplied -m) pass through unchanged instead of
// being mangled into "describe -m -m msg".
func jjReword(args []string) error {
	if len(args) == 0 {
		return jj("describe")
	}
	if strings.HasPrefix(args[0], "-") {
		return jj(append([]string{"describe"}, args...)...)
	}
	return jj(append([]string{"describe", "-m"}, args...)...)
}

func jjCount() error {
	// Count from @- (the working copy's parents), not @: jj's
	// working-copy commit isn't part of the recorded history yet, and
	// colocated repos keep git HEAD at @-, so this matches
	// `git rev-list --count HEAD` on the same history. The virtual
	// root() commit is excluded for the same reason.
	out, err := capture("jj", "--no-pager", "log", "--no-graph", "-r", "ancestors(@-) ~ root()", "-T", `"x"`)
	if err != nil {
		return err
	}
	fmt.Println(len(out))
	return nil
}

func jjStatus(args []string) error {
	desc, err := capture("jj", "log", "--no-graph", "-r", "@", "-T", "description")
	if err != nil {
		return err
	}
	if desc == "" {
		return jj(append([]string{"diff", "--summary"}, args...)...)
	}
	return nil
}

func jjWorkspace(args []string) error {
	if len(args) == 0 {
		return jj("workspace", "list")
	}
	switch args[0] {
	case "list":
		return jj(append([]string{"workspace", "list"}, args[1:]...)...)
	case "add":
		return jjWorkspaceAdd(args[1:])
	case "remove", "rm":
		return jjWorkspaceRemove(args[1:])
	default:
		return jj(append([]string{"workspace"}, args...)...)
	}
}

func jjWorkspaceAdd(args []string) error {
	var flags []string
	var pos []string
	hasRev := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		switch {
		case a == "-r" || a == "--revision":
			hasRev = true
			flags = append(flags, a)
			if i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
		case strings.HasPrefix(a, "-r=") || strings.HasPrefix(a, "--revision="):
			hasRev = true
			flags = append(flags, a)
		case a == "--name" || a == "-m" || a == "--message" || a == "--sparse-patterns" ||
			a == "-R" || a == "--repository" || a == "--at-operation" || a == "--at-op" ||
			a == "--color" || a == "--config" || a == "--config-file":
			flags = append(flags, a)
			if i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
		case strings.HasPrefix(a, "-"):
			flags = append(flags, a)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 2 && !hasRev {
		out := append([]string{"workspace", "add"}, flags...)
		out = append(out, "-r", pos[1], pos[0])
		return jj(out...)
	}
	return jj(append([]string{"workspace", "add"}, args...)...)
}

func jjCaptureWithStderr(args ...string) (string, string, error) {
	cmd := exec.Command("jj", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return strings.TrimRight(stdout.String(), "\n"), strings.TrimSpace(stderr.String()), err
}

// jjMissingWorkspacePath checks whether a `jj workspace root --name` error
// specifically reports a recorded workspace path that no longer exists on disk.
func jjMissingWorkspacePath(stderr string) bool {
	const marker = "Cannot resolve absolute workspace path: "
	for _, line := range strings.Split(stderr, "\n") {
		if idx := strings.Index(line, marker); idx >= 0 {
			p := strings.TrimSpace(line[idx+len(marker):])
			if p != "" {
				_, err := os.Stat(filepath.Clean(p))
				return os.IsNotExist(err)
			}
		}
	}
	return false
}

func jjResolveWorkspace(target string) (string, string, error) {
	root, rootErrOut, rootErr := jjCaptureWithStderr("--no-pager", "--ignore-working-copy", "workspace", "root", "--name", target)
	if rootErr == nil && root != "" {
		return target, root, nil
	}
	absTarget, absErr := filepath.Abs(target)
	canonTarget := absTarget
	if absErr == nil {
		if resolved, err := filepath.EvalSymlinks(absTarget); err == nil {
			canonTarget = resolved
		}
	}
	if out, err := capture("jj", "--no-pager", "--ignore-working-copy", "workspace", "list", "-T", `name ++ "\n"`); err == nil {
		names := strings.Split(out, "\n")
		for _, name := range names {
			if name == target && name != "" {
				// Workspace is registered in jj, but `workspace root --name` failed.
				// Only treat it as already deleted if the recorded path is verified
				// missing on disk; otherwise preserve the diagnostic (e.g. pre-0.38
				// workspaces without a recorded path).
				if jjMissingWorkspacePath(rootErrOut) {
					return name, "", nil
				}
				detail := rootErrOut
				if detail == "" && rootErr != nil {
					detail = rootErr.Error()
				}
				return "", "", fmt.Errorf("cannot resolve root for workspace %q: %s (run 'jj workspace forget %s' to unregister without deleting files)", name, detail, name)
			}
		}
		if absErr == nil {
			for _, name := range names {
				if name == "" {
					continue
				}
				root, err := capture("jj", "--no-pager", "--ignore-working-copy", "workspace", "root", "--name", name)
				if err != nil || root == "" {
					continue
				}
				canonRoot := root
				if resolved, err := filepath.EvalSymlinks(root); err == nil {
					canonRoot = resolved
				}
				if canonRoot == canonTarget {
					return name, root, nil
				}
			}
		}
	}
	return "", "", fmt.Errorf("workspace %q not found", target)
}

func jjWorkspaceRemove(args []string) error {
	force := false
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		switch a {
		case "-f", "--force":
			force = true
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("workspace remove: unknown flag %s", a)
			}
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return fmt.Errorf("workspace remove requires a workspace name or path")
	}
	if len(pos) > 1 {
		return fmt.Errorf("workspace remove: unexpected extra arguments")
	}
	wsName, wsRoot, err := jjResolveWorkspace(pos[0])
	if err != nil {
		return err
	}
	exists := false
	if wsRoot != "" {
		_, statErr := os.Stat(wsRoot)
		if statErr == nil {
			exists = true
		} else if !os.IsNotExist(statErr) {
			return statErr
		}
	}
	if exists {
		if fi, err := os.Stat(filepath.Join(wsRoot, ".jj", "repo")); err == nil && fi.IsDir() {
			return fmt.Errorf("cannot remove the main workspace %q", wsName)
		}
		if !force {
			diffOut, err := capture("jj", "--no-pager", "-R", wsRoot, "diff", "--summary")
			if err != nil {
				return fmt.Errorf("cannot check workspace %q for uncommitted changes (use --force to remove): %w", wsName, err)
			}
			if strings.TrimSpace(diffOut) != "" {
				return fmt.Errorf("workspace %q has uncommitted changes (use --force to remove)", wsName)
			}
			statusOut, err := capture("jj", "--no-pager", "--color=never", "-R", wsRoot, "status")
			if err != nil {
				return fmt.Errorf("cannot check workspace %q for untracked files (use --force to remove): %w", wsName, err)
			}
			if strings.Contains(statusOut, "Untracked paths:") {
				return fmt.Errorf("workspace %q has untracked files (use --force to remove)", wsName)
			}
		}
	}
	if err := jj("workspace", "forget", wsName); err != nil {
		return err
	}
	if exists {
		if wsRoot == "" || wsRoot == "/" {
			return fmt.Errorf("refusing to remove invalid workspace path %q", wsRoot)
		}
		if _, err := os.Stat(filepath.Join(wsRoot, ".jj")); err != nil {
			return fmt.Errorf("refusing to remove %q: missing .jj directory", wsRoot)
		}
		if runner.DryRun {
			return runner.Run("rm", "-rf", wsRoot)
		}
		return os.RemoveAll(wsRoot)
	}
	return nil
}
