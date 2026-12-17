package app

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/major-technology/cli/clients/api"
	"github.com/major-technology/cli/clients/git"
	"github.com/major-technology/cli/cmd/target"
	clierrors "github.com/major-technology/cli/errors"
	"github.com/spf13/pflag"
)

// appTarget serves `major pull|push|validate|publish` for an app workspace:
// git for the files and the existing deploy code for publish. It never forces.
type appTarget struct{}

func init() {
	target.Register("app", appTarget{})
}

type appGitResult struct {
	ApplicationID string `json:"applicationId"`
	Commit        string `json:"commit"`
	action        string
}

func (r appGitResult) String() string {
	return fmt.Sprintf("%s %s.", r.action, target.ShortSHA(r.Commit))
}

type appValidateResult struct {
	Valid bool `json:"valid"`
	// Warnings come from the ontology.jsonc of an ontology's app.
	Warnings []json.RawMessage `json:"warnings,omitempty"`
	ontology bool
}

func (r appValidateResult) String() string {
	lines := []string{"Lint passed."}
	if r.ontology {
		lines = append(lines, ontologyDefinitionPath+" is valid.")
	}
	for _, warning := range r.Warnings {
		lines = append(lines, "Warning: "+target.FormatWarning(warning))
	}
	return strings.Join(lines, "\n")
}

// ontologyDefinitionPath is the definition at the root of an ontology's app,
// which validate checks against the ontology's published version.
const ontologyDefinitionPath = "ontology.jsonc"

type appPublishResult struct {
	VersionID   string `json:"versionId"`
	VersionHash string `json:"versionHash"`
	Status      string `json:"status"`
	AppURL      string `json:"appUrl,omitempty"`
}

func (r appPublishResult) String() string {
	if r.AppURL == "" {
		return fmt.Sprintf("Deployed %s.", target.ShortSHA(r.VersionHash))
	}
	return fmt.Sprintf("Deployed %s: %s", target.ShortSHA(r.VersionHash), r.AppURL)
}

func (appTarget) AddFlags(action string, flags *pflag.FlagSet) {
	if action == "publish" {
		flags.String("slug", "", "URL slug for the first deploy of an app (ignored once the app has one)")
	}
}

func (appTarget) PublishPrompt() string {
	branch, err := git.RemoteDefaultBranch()
	if err != nil {
		return "Deploy the latest commit on the default branch?"
	}
	return fmt.Sprintf("Deploy the latest commit on %s?", branch)
}

// Pull runs `git pull --no-rebase`. A conflict leaves git's markers in place
// and returns git's output.
func (appTarget) Pull(ctx *target.TargetContext) (any, error) {
	head, err := target.PullRepo(ctx.Root)
	if err != nil {
		return nil, err
	}
	return appGitResult{ApplicationID: ctx.Config.Target.ApplicationID, Commit: head, action: "Pulled"}, nil
}

// Push commits a dirty tree with -m, then pushes HEAD to the current branch
// with an ordinary push.
func (appTarget) Push(ctx *target.TargetContext) (any, error) {
	head, err := target.PushRepo(ctx.Notes)
	if err != nil {
		return nil, err
	}
	return appGitResult{ApplicationID: ctx.Config.Target.ApplicationID, Commit: head, action: "Pushed"}, nil
}

// Validate runs the app's lint script. Lint's output passes through and its
// exit code becomes the command's. An app with an ontology.jsonc is an
// ontology's: the server then checks that file as a publish would.
func (appTarget) Validate(ctx *target.TargetContext) (any, error) {
	if err := target.RunPackageScript(ctx, "lint"); err != nil {
		return nil, err
	}
	definition, err := os.ReadFile(filepath.Join(ctx.Root, ontologyDefinitionPath))
	if stderrors.Is(err, os.ErrNotExist) {
		return appValidateResult{Valid: true}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ontologyDefinitionPath, err)
	}
	files := []api.AgentFile{{Path: ontologyDefinitionPath, Content: string(definition)}}
	result, err := ctx.API.ValidateOntology(ctx.Config.Target.ApplicationID, files)
	if err != nil {
		return nil, err
	}
	if err := target.InvalidError("ontology", result); err != nil {
		return nil, err
	}
	return appValidateResult{Valid: true, Warnings: result.Warnings, ontology: true}, nil
}

// Publish deploys the pushed default branch, the body of `major app deploy`
// after its push step, and waits for the result.
func (appTarget) Publish(ctx *target.TargetContext) (any, error) {
	head, err := target.RequirePushedHead()
	if err != nil {
		return nil, err
	}
	applicationID, organizationID, slug, err := getApplicationAndOrgIDFromDir(ctx.Root)
	if err != nil {
		return nil, clierrors.WrapError("failed to get application ID", err)
	}
	flagSlug, _ := ctx.Command.Flags().GetString("slug")
	slug, err = resolveDeploySlug(slug, flagSlug, func() (string, error) {
		return "", fmt.Errorf("this app has never been deployed; run major publish --slug <slug> to choose its URL")
	})
	if err != nil {
		return nil, err
	}
	resp, statusHint, err := createPushedVersion(applicationID, slug, head)
	if err != nil {
		return nil, err
	}
	logf := func(format string, args ...any) { fmt.Fprintf(ctx.Command.ErrOrStderr(), format, args...) }
	status, deploymentError, appURL, err := pollDeploymentStatusSimple(logf, applicationID, organizationID, resp.VersionID)
	if err != nil {
		return nil, fmt.Errorf("failed to track deployment status: %w. Inspect with: %s", err, statusHint)
	}
	if status != "DEPLOYED" {
		return nil, deploymentFailedError(status, deploymentError)
	}
	return appPublishResult{VersionID: resp.VersionID, VersionHash: resp.VersionHash, Status: status, AppURL: appURL}, nil
}
