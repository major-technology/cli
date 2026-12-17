package target

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/major-technology/cli/clients/git"
	clierrors "github.com/major-technology/cli/errors"
)

// PullRepo runs `git pull --no-rebase` in a repo workspace and returns the new
// HEAD. A conflict leaves git's markers in place and returns git's output.
func PullRepo(root string) (string, error) {
	if err := git.PullMerge(root); err != nil {
		return "", err
	}
	return git.HeadSHA()
}

// PushRepo commits a dirty tree with notes, then pushes HEAD to the current
// branch with an ordinary push, and returns HEAD. It never forces.
func PushRepo(notes string) (string, error) {
	branch, err := git.CurrentBranch()
	if err != nil {
		return "", err
	}
	dirty, err := git.HasUncommittedChanges()
	if err != nil {
		return "", err
	}
	if dirty {
		if strings.TrimSpace(notes) == "" {
			return "", fmt.Errorf("uncommitted changes: pass -m <message> to commit them")
		}
		if err := git.AddAll(); err != nil {
			return "", err
		}
		if err := git.Commit(notes); err != nil {
			return "", clierrors.WrapError("failed to commit changes", err)
		}
	}
	if err := git.PushHead(branch); err != nil {
		return "", fmt.Errorf("%w\nrun major pull, resolve conflicts, then major push", err)
	}
	return git.HeadSHA()
}

// RequirePushedHead returns HEAD when origin's default branch is at it: a
// publish ships what origin has, so it refuses local or missing commits.
func RequirePushedHead() (string, error) {
	branch, err := git.RequireDefaultBranch()
	if err != nil {
		return "", err
	}
	state, err := git.RemoteHeadState(branch)
	if err != nil {
		return "", err
	}
	switch state {
	case "unpushed":
		return "", fmt.Errorf("local HEAD is not on origin/%s; run major push first", branch)
	case "behind":
		return "", fmt.Errorf("origin/%s has commits you do not have; run major pull, then major publish", branch)
	}
	return git.HeadSHA()
}

// RunPackageScript runs a package.json script of the workspace with pnpm. Its
// output passes through and its exit code becomes the command's.
func RunPackageScript(ctx *TargetContext, script string) error {
	data, err := os.ReadFile(filepath.Join(ctx.Root, "package.json"))
	if err != nil {
		return fmt.Errorf("read package.json: %w", err)
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("parse package.json: %w", err)
	}
	if _, ok := pkg.Scripts[script]; !ok {
		return fmt.Errorf("package.json has no %s script", script)
	}
	run := exec.Command("pnpm", "run", script)
	run.Dir = ctx.Root
	return RunCheck(ctx, run, script)
}

// RunCheck runs a check of the workspace. Its output passes through, keeping stdout for the one JSON result when
// --json is set, and its failing exit code becomes the command's.
func RunCheck(ctx *TargetContext, check *exec.Cmd, name string) error {
	check.Stdout = ctx.Command.OutOrStdout()
	if jsonOut, _ := ctx.Command.Flags().GetBool("json"); jsonOut {
		check.Stdout = ctx.Command.ErrOrStderr()
	}
	check.Stderr = ctx.Command.ErrOrStderr()
	if err := check.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &clierrors.ExitCodeError{Code: exitErr.ExitCode(), Err: fmt.Errorf("%s failed with exit code %d", name, exitErr.ExitCode())}
		}
		return fmt.Errorf("run %s: %w", name, err)
	}
	return nil
}

// ShortSHA is a commit's first seven characters, as git prints it.
func ShortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
