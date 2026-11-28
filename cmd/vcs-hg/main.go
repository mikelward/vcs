// vcs-hg translates unified VCS subcommands into Mercurial commands.
//
// Usage: vcs-hg [--hg-path=PATH] <subcommand> [args...]
//
// By default, uses "chg" if available on PATH, falling back to "hg".
// Use --hg-path to override (useful for callers that cache the lookup).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/mikelward/vcs/runner"
	"github.com/mikelward/vcs/version"
)

// hgCmd is the resolved path to hg or chg.
var hgCmd string

func main() {
	args := os.Args[1:]

	// Parse leading flags before the subcommand. --hg-path and the
	// dry-run flags may appear in any order.
	hgPathSet := false
	for len(args) > 0 {
		a := args[0]
		switch {
		case a == "-n" || a == "--dry-run" || a == "--simulate":
			runner.DryRun = true
			args = args[1:]
		case strings.HasPrefix(a, "--hg-path="):
			hgCmd = strings.TrimPrefix(a, "--hg-path=")
			hgPathSet = true
			args = args[1:]
		case a == "--hg-path" && len(args) > 1:
			hgCmd = args[1]
			hgPathSet = true
			args = args[2:]
		default:
			goto doneFlags
		}
	}
doneFlags:

	if len(args) > 0 && args[0] == "--list-commands" {
		listCommands()
		return
	}
	if len(args) > 0 && (args[0] == "--version" || args[0] == "-V") {
		fmt.Println(version.String("vcs-hg"))
		return
	}
	if len(args) > 0 && args[0] == "version" {
		fmt.Println(version.Multiline("vcs-hg"))
		return
	}

	if !hgPathSet {
		hgCmd = findHg()
	}

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: vcs-hg [--hg-path=PATH] [-n|--dry-run] <subcommand> [args...]")
		os.Exit(1)
	}
	subcmd := args[0]
	args = args[1:]

	err := dispatch(subcmd, args)
	runner.PrintError("vcs-hg", err)
	os.Exit(runner.ExitCode(err))
}

// findHg returns "chg" if available, otherwise "hg".
// Prints a warning to stderr if chg is not found, since it is
// significantly faster than plain hg.
func findHg() string {
	if p := runner.FindCommand("chg"); p != "" {
		return p
	}
	fmt.Fprintln(os.Stderr, "vcs-hg: warning: chg not found, falling back to hg (expect slower performance)")
	return "hg"
}

// hg runs hg/chg with "--pager never" prepended. hg pages most read-output
// commands on a TTY by default, which is intrusive for the short outputs
// vcs-hg usually produces. Callers that need a pager should invoke
// runner.Run directly.
func hg(args ...string) error {
	return runner.Run(hgCmd, append([]string{"--pager", "never"}, args...)...)
}

func capture(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

// dispatch translates a unified VCS subcommand into one or more hg commands.
//
// Note: {onelinesummary} is a template keyword built in to hg that produces
// a one-line summary of a changeset. Users can override its output by
// setting the command-template.oneline-summary config (note the hyphen:
// oneline-summary, not onelinesummary).
func dispatch(subcmd string, args []string) error {
	switch subcmd {
	case "absorb":
		return hg(append([]string{"--config", "extensions.absorb=", "absorb", "--apply-changes"}, args...)...)
	case "add":
		return hg(append([]string{"add"}, args...)...)
	case "addremove":
		return hg(append([]string{"addremove"}, args...)...)
	case "amend":
		return hg(append([]string{"amend"}, args...)...)
	case "annotate":
		return hg(append([]string{"annotate"}, args...)...)
	case "at_tip":
		return hgAtTip()
	case "base":
		return hg(append([]string{"log", "-r", ".", "--template", "{onelinesummary}\\n"}, args...)...)
	case "blame":
		return hg(append([]string{"blame"}, args...)...)
	case "branch":
		return hg("branch")
	case "branches":
		return hg(append([]string{"branches"}, args...)...)
	case "change", "describe":
		return hgChange(args)
	case "changed":
		return hgChanged(args)
	case "changelog":
		return hg(append([]string{"log", "--template", "{onelinesummary}\\n"}, args...)...)
	case "changes":
		return hg(append([]string{"diff"}, args...)...)
	case "checkout", "goto":
		if subcmd == "goto" {
			return hg(append([]string{"update"}, args...)...)
		}
		return hg(append([]string{"checkout"}, args...)...)
	case "commit":
		return hg(append([]string{"commit"}, args...)...)
	case "commitforce":
		return hg(append([]string{"--config", "hooks.precommit=", "--config", "hooks.pre-commit=", "commit"}, args...)...)
	case "copy":
		return hg(append([]string{"copy"}, args...)...)
	case "count":
		return hgCount()
	case "diffedit":
		return hg(append([]string{"histedit"}, args...)...)
	case "diffs":
		return hg(append([]string{"diff"}, args...)...)
	case "diffstat":
		return hg(append([]string{"diff", "--stat"}, args...)...)
	case "drop":
		return hg(append([]string{"prune"}, args...)...)
	case "evolve":
		return hg(append([]string{"evolve"}, args...)...)
	case "fastforward":
		return hgFastforward()
	case "fetchtime":
		return hgFetchtime()
	case "fix":
		return hg(append([]string{"fix"}, args...)...)
	case "graft":
		return hg(append([]string{"graft"}, args...)...)
	case "graph":
		return hgGraph(args)
	case "histedit":
		return hg("histedit")
	case "ignore":
		return hgIgnore(args)
	case "incoming", "unpulled":
		return hg(append([]string{"incoming", "--template", "{onelinesummary}\\n"}, args...)...)
	case "lint":
		return hg(append([]string{"lint"}, args...)...)
	case "map":
		return hgMap(args)
	case "mergetool", "resolve":
		return hg(append([]string{"resolve"}, args...)...)
	case "move", "rename", "mv":
		return hg(append([]string{"rename"}, args...)...)
	case "next":
		return hg(append([]string{"update", "-r", "min(children(.))"}, args...)...)
	case "outgoing", "unpushed":
		return hgOutgoing(args)
	case "pending":
		return hg(append([]string{"status"}, args...)...)
	case "pick":
		return hg(append([]string{"graft"}, args...)...)
	case "precommit":
		return hg(append([]string{"precommit"}, args...)...)
	case "presubmit":
		return hg(append([]string{"presubmit"}, args...)...)
	case "prev":
		return hg(append([]string{"update", "-r", ".^"}, args...)...)
	case "pull":
		return hgPull(args)
	case "push":
		return hg(append([]string{"push"}, args...)...)
	case "rebase":
		return hg(append([]string{"rebase"}, args...)...)
	case "recommit":
		return hg(append([]string{"commit", "--amend"}, args...)...)
	case "remove", "rm":
		return hg(append([]string{"remove"}, args...)...)
	case "restore":
		return hg(append([]string{"revert"}, args...)...)
	case "revert":
		return hgRevert(args)
	case "review":
		return fmt.Errorf("hg review not supported")
	case "reword":
		return hgReword(args)
	case "rootdir":
		return hg("root")
	case "show":
		return hg(append([]string{"export"}, args...)...)
	case "split":
		return hg(append([]string{"split"}, args...)...)
	case "squash":
		return hg(append([]string{"fold"}, args...)...)
	case "status":
		return hg(append([]string{"status"}, args...)...)
	case "submit":
		return hg(append([]string{"submit"}, args...)...)
	case "submitforce":
		return hg(append([]string{"--config", "hooks.preoutgoing=", "--config", "hooks.pre-push=", "submit"}, args...)...)
	case "track":
		return hg(append([]string{"add"}, args...)...)
	case "unamend":
		return hg(append([]string{"unamend"}, args...)...)
	case "uncommit":
		return hg(append([]string{"--config", "extensions.uncommit=", "uncommit"}, args...)...)
	case "undo":
		return hg(append([]string{"undo"}, args...)...)
	case "unknown":
		return hg("status", "--unknown", "--deleted")
	case "unmerged":
		return hgUnmerged(args)
	case "untrack":
		return hg(append([]string{"forget"}, args...)...)
	case "upload":
		if len(args) == 0 {
			return hg("push", "-r", ".")
		}
		return hg(append([]string{"push"}, args...)...)
	case "uploadchain":
		return hg(append([]string{"uploadchain"}, args...)...)
	case "workspace", "worktree":
		return hgWorkspace(args)
	default:
		return fmt.Errorf("unknown hg subcommand: %s", subcmd)
	}
}

func hgAtTip() error {
	out, err := capture(hgCmd, "--pager", "never", "log", "-r", ". and last(heads(branch(.)))", "--template", "x")
	if err != nil {
		return err
	}
	if out == "" {
		return fmt.Errorf("not at tip")
	}
	return nil
}

func hgMap(args []string) error {
	if err := hgAtTip(); err == nil {
		return hgOutgoing(args)
	}
	return hgGraph(nil)
}

func hgOutgoing(args []string) error {
	return hg(append([]string{"--quiet", "log", "-r", "draft() and not obsolete()", "--template", "{onelinesummary}\\n"}, args...)...)
}

func hgUnmerged(args []string) error {
	// Show bookmarks pointing at draft (not-yet-published) commits.
	return hg(append([]string{"log", "-r", "bookmark() and draft() and not obsolete()", "--template", "{bookmarks}\t{node|short} {desc|firstline}\n"}, args...)...)
}

func hgChange(args []string) error {
	if len(args) == 0 {
		return hg("commit", "--amend", "-e")
	}
	return hg(append([]string{"commit", "--amend"}, args...)...)
}

func hgChanged(args []string) error {
	if len(args) == 0 {
		return hg("status", "--no-status")
	}
	return hg(append([]string{"log", "--template", "{files}\\n"}, args...)...)
}

// hgRevert dispatches the "revert" subcommand. hg revert with no args
// refuses with "use --all"; translate that to hg revert --all so bare
// revert undoes all working-copy changes, matching vcs-git behavior.
func hgRevert(args []string) error {
	if len(args) == 0 {
		return hg("revert", "--all")
	}
	return hg(append([]string{"revert"}, args...)...)
}

// hgReword edits the commit message only. With no args it opens the
// editor; a bare first argument is taken as the new message (hg would
// otherwise treat it as a filespec and amend just that file), and flag
// arguments pass through unchanged. Every path excludes all files:
// hg commit --amend otherwise folds the working-copy changes reported
// by hg status into the amended changeset, breaking the message-only
// contract.
func hgReword(args []string) error {
	base := []string{"commit", "--amend", "--exclude", "re:.*"}
	if len(args) == 0 {
		return hg(append(base, "-e")...)
	}
	if !strings.HasPrefix(args[0], "-") {
		return hg(append(append(base, "-m"), args...)...)
	}
	return hg(append(base, args...)...)
}

// hgPull translates the unified "pull" subcommand to "hg pull --update
// --rebase". "hg pull --rebase" does not accept -d/--dest, so when the
// user's hg config sets commands.rebase.requiredest or
// commands.update.requiredest the internal rebase or the fallback update
// (used when there is nothing to rebase) would abort with "you must
// specify a destination"; override both configs for this invocation.
func hgPull(args []string) error {
	base := []string{"pull", "--update", "--rebase"}
	if hgConfigBool("commands.update.requiredest") {
		base = append([]string{"--config", "commands.update.requiredest=no"}, base...)
	}
	if hgConfigBool("commands.rebase.requiredest") {
		base = append([]string{"--config", "commands.rebase.requiredest=no"}, base...)
	}
	return hg(append(base, args...)...)
}

// hgConfigBool reports whether the named hg config key is set to a
// true-ish value in the user's configuration.
func hgConfigBool(key string) bool {
	out, err := capture(hgCmd, "config", key)
	if err != nil {
		return false
	}
	switch strings.TrimSpace(strings.ToLower(out)) {
	case "true", "yes", "on", "1":
		return true
	}
	return false
}

func hgFastforward() error {
	if err := hg("sync", "--tool=internal:fail"); err != nil {
		_ = hg("rebase", "--abort")
		return err
	}
	return nil
}

func hgFetchtime() error {
	root, err := capture(hgCmd, "root")
	if err != nil {
		return err
	}
	changelog := root + "/.hg/store/00changelog.i"
	fi, err := os.Stat(changelog)
	if err != nil {
		return err
	}
	fmt.Println(fi.ModTime().Unix())
	return nil
}

func hgGraph(args []string) error {
	if len(args) == 0 {
		// Include parents of the draft roots so fork points (usually public)
		// are visible. Without them, hg's graph renderer draws sibling drafts
		// as if one were the parent of the other.
		revset := "(draft() and not obsolete()) or parents(roots(draft() and not obsolete()))"
		return hg("log", "--graph", "--template", "oneline", "-r", revset)
	}
	return hg(append([]string{"log", "--graph", "--template", "oneline"}, args...)...)
}

func hgCount() error {
	out, err := capture(hgCmd, "--pager", "never", "log", "-r", "ancestors(.)+.", "--template", "x")
	if err != nil {
		return err
	}
	fmt.Println(len(out))
	return nil
}

func hgIgnore(args []string) error {
	root, err := capture(hgCmd, "root")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(root+"/.hgignore", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, a := range args {
		fmt.Fprintln(f, a)
	}
	return nil
}

func hgWorkspace(args []string) error {
	if len(args) == 0 || args[0] == "list" {
		return fmt.Errorf("workspace list not supported in Mercurial")
	}
	switch args[0] {
	case "add":
		return hgWorkspaceAdd(args[1:])
	case "remove", "rm":
		return fmt.Errorf("workspace remove not supported in Mercurial (delete the shared directory directly)")
	case "unshare":
		return hg(append([]string{"--config", "extensions.share=", "unshare"}, args[1:]...)...)
	default:
		return fmt.Errorf("unsupported hg workspace subcommand: %s", args[0])
	}
}

func hgWorkspaceAdd(args []string) error {
	var flags []string
	var pos []string
	var rev string
	hasNoUpdate := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		switch {
		case a == "-r" || a == "--revision":
			if i+1 >= len(args) {
				return fmt.Errorf("workspace add: %s requires an argument", a)
			}
			rev = args[i+1]
			i++
		case strings.HasPrefix(a, "--revision="):
			rev = strings.TrimPrefix(a, "--revision=")
		case strings.HasPrefix(a, "-r="):
			rev = strings.TrimPrefix(a, "-r=")
		case a == "-U" || a == "--noupdate":
			hasNoUpdate = true
			flags = append(flags, a)
		case strings.HasPrefix(a, "-"):
			flags = append(flags, a)
		default:
			pos = append(pos, a)
		}
	}
	var dest string
	switch {
	case len(pos) == 0:
		return fmt.Errorf("workspace add requires a destination path")
	case len(pos) == 1:
		dest = pos[0]
	case len(pos) == 2 && rev == "":
		dest = pos[0]
		rev = pos[1]
	default:
		return fmt.Errorf("workspace add: unexpected extra arguments")
	}
	root, err := capture(hgCmd, "root")
	if err != nil {
		return err
	}
	resolvedRev := rev
	if rev != "" {
		resolvedRev, err = capture(hgCmd, "--pager", "never", "id", "-i", "--debug", "-r", rev)
		if err != nil {
			return fmt.Errorf("workspace add: cannot resolve revision %q: %w", rev, err)
		}
	}
	shareArgs := []string{"--config", "extensions.share=", "share"}
	shareArgs = append(shareArgs, flags...)
	if resolvedRev != "" && !hasNoUpdate {
		shareArgs = append(shareArgs, "-U")
	}
	shareArgs = append(shareArgs, root, dest)
	if err := hg(shareArgs...); err != nil {
		return err
	}
	if resolvedRev != "" && !hasNoUpdate {
		return hg("-R", dest, "update", resolvedRev)
	}
	return nil
}
