package designsystem

import (
	"fmt"
	"os/exec"

	gitclient "github.com/major-technology/cli/clients/git"
	"github.com/major-technology/cli/cmd/target"
	"github.com/major-technology/cli/singletons"
)

// designSystemTarget serves `major pull|push|validate|publish` in a design system's package repo: git for the files,
// the package's checks for validate, and the system's publish for publish. It never forces.
type designSystemTarget struct{}

func init() {
	target.Register("design_system", designSystemTarget{})
}

type designSystemGitResult struct {
	DesignSystemID string `json:"designSystemId"`
	Commit         string `json:"commit"`
	action         string
}

func (r designSystemGitResult) String() string {
	return fmt.Sprintf("%s %s.", r.action, target.ShortSHA(r.Commit))
}

// formatCheckCommand is the showcase's check of the package's format, which only a design system's sandbox image has.
const formatCheckCommand = "major-design-system-validate"

type designSystemValidateResult struct {
	Valid bool `json:"valid"`
	// FormatChecked is false outside a design system's sandbox, where only the types are checked.
	FormatChecked bool `json:"formatChecked"`
}

func (r designSystemValidateResult) String() string {
	if !r.FormatChecked {
		return "Types pass. The format is checked only in the design system's sandbox and when it's published."
	}
	return "Types and format pass."
}

type designSystemPublishResult struct {
	DesignSystemID string `json:"designSystemId"`
	Commit         string `json:"commit"`
}

func (r designSystemPublishResult) String() string {
	return fmt.Sprintf("Publishing %s: the new version reaches apps once its build finishes.", target.ShortSHA(r.Commit))
}

func (designSystemTarget) PublishPrompt() string {
	branch, err := gitclient.RemoteDefaultBranch()
	if err != nil {
		return "Publish the latest commit on the default branch as the design system's next version?"
	}
	return fmt.Sprintf("Publish the latest commit on %s as the design system's next version?", branch)
}

// Pull runs `git pull --no-rebase`. A conflict leaves git's markers in place and returns git's output.
func (designSystemTarget) Pull(ctx *target.TargetContext) (any, error) {
	head, err := target.PullRepo(ctx.Root)
	if err != nil {
		return nil, err
	}
	return designSystemGitResult{DesignSystemID: ctx.Config.Target.DesignSystemID, Commit: head, action: "Pulled"}, nil
}

// Push commits a dirty tree with -m, then pushes HEAD to the current branch with an ordinary push.
func (designSystemTarget) Push(ctx *target.TargetContext) (any, error) {
	head, err := target.PushRepo(ctx.Notes)
	if err != nil {
		return nil, err
	}
	return designSystemGitResult{DesignSystemID: ctx.Config.Target.DesignSystemID, Commit: head, action: "Pushed"}, nil
}

// Validate type-checks the package, then checks its format where the sandbox provides that check. Their output passes
// through and a failing exit code becomes the command's.
func (designSystemTarget) Validate(ctx *target.TargetContext) (any, error) {
	if err := target.RunPackageScript(ctx, "typecheck"); err != nil {
		return nil, err
	}
	if _, err := exec.LookPath(formatCheckCommand); err != nil {
		return designSystemValidateResult{Valid: true}, nil
	}
	if err := target.RunCheck(ctx, exec.Command(formatCheckCommand, ctx.Root), "the format check"); err != nil {
		return nil, err
	}
	return designSystemValidateResult{Valid: true, FormatChecked: true}, nil
}

// Publish publishes the pushed default branch; the version's build runs on the server.
func (designSystemTarget) Publish(ctx *target.TargetContext) (any, error) {
	head, err := target.RequirePushedHead()
	if err != nil {
		return nil, err
	}
	designSystemID := ctx.Config.Target.DesignSystemID
	if err := singletons.GetAPIClient().PublishDesignSystem(designSystemID); err != nil {
		return nil, err
	}
	return designSystemPublishResult{DesignSystemID: designSystemID, Commit: head}, nil
}
