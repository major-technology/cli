// Package designsystem puts an app's design system in its repo: the package the app builds with, code and docs, in
// packages/design-system/. It comes from one published version of the system, and the app's pin on the server
// records which.
package designsystem

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/major-technology/cli/clients/api"
	gitclient "github.com/major-technology/cli/clients/git"
	"github.com/major-technology/cli/clients/sandbox"
	"github.com/major-technology/cli/clients/transfer"
	"github.com/major-technology/cli/errors"
	"github.com/major-technology/cli/singletons"
	"github.com/major-technology/cli/utils"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "design-system",
	Short: "Put the app's design system in its repo, or move it to a newer version",
	Args:  utils.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

var addCmd = &cobra.Command{
	Use:   "add [designSystemId]",
	Short: "Put a design system in the app: its package and the lockfile, in one commit",
	Long: `Replaces packages/design-system/ with the design system's package, runs pnpm install, records
the version on the app, commits, and restarts the sandbox's preview so the dev server picks up
the package's dependencies.

With an id, moves the app to that design system at its latest version: the package is
replaced whole, so edits to the old one are dropped. Without one, puts in the version the
app is pinned to, which is how a new app gets its design system; a repo that already
holds that system is left as it is.

An app from before design systems gets the package as a pnpm workspace package that its UI
depends on: frontend/ in a Vite-Hono app, the repo root in a Next.js app. Wiring the UI to the
package is left to the app's code.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		designSystemID := ""
		if len(args) == 1 {
			designSystemID = args[0]
		}
		isAdded, err := runAdd(cmd, "", designSystemID)
		if err != nil || !isAdded {
			return err
		}
		return restartPreview(cmd)
	},
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Move the app to the latest version of its design system",
	Long: `Brings packages/design-system/ to the latest version of the app's design system, runs pnpm
install, records the version on the app, commits, and restarts the sandbox's preview so the dev
server picks up the new version's dependencies.

A package the app hasn't changed since its version is replaced. Otherwise each file the app
changed is merged with the new version; overlapping changes are left with conflict markers,
uncommitted, for you to resolve and commit.`,
	Args: utils.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		isUpdated, err := runUpdate(cmd)
		if err != nil || !isUpdated {
			return err
		}
		return restartPreview(cmd)
	},
}

func init() {
	Cmd.AddCommand(addCmd)
	Cmd.AddCommand(updateCmd)
}

// app is the checkout a command runs in.
type app struct {
	root          string
	applicationID string
}

func locateApp(dir string) (*app, error) {
	info, err := utils.GetApplicationInfo(dir)
	if err != nil {
		return nil, errors.WrapError("failed to identify application", err)
	}
	root, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	return &app{root: root, applicationID: info.ApplicationID}, nil
}

// runAdd puts the design system in the app at dir and reports whether it wrote the package.
func runAdd(cmd *cobra.Command, dir, designSystemID string) (bool, error) {
	a, err := locateApp(dir)
	if err != nil {
		return false, err
	}
	client := singletons.GetAPIClient()

	var designSystem *api.DesignSystem
	var version int
	if designSystemID != "" {
		designSystem, err = client.GetDesignSystem(a.applicationID, designSystemID)
		if err != nil {
			return false, errors.WrapError("failed to get the design system", err)
		}
		if designSystem.LatestVersion == nil {
			return false, fmt.Errorf("the %s design system has no published version yet", designSystem.Name)
		}
		version = *designSystem.LatestVersion
	} else {
		pin, err := client.GetApplicationDesignSystem(a.applicationID)
		if err != nil {
			return false, errors.WrapError("failed to get the app's design system", err)
		}
		if pin == nil {
			cmd.Println("This app isn't on a design system. Run major design-system add <designSystemId> to put one in it.")
			return false, nil
		}
		held, err := heldSystemID(a.root)
		if err != nil {
			return false, err
		}
		if held == pin.DesignSystem.ID {
			cmd.Printf("The app's repo already holds the %s design system.\n", pin.DesignSystem.Name)
			return false, nil
		}
		designSystem, version = &pin.DesignSystem, pin.Version
	}

	pkg, err := downloadPackage(a.applicationID, designSystem.ID, version)
	if err != nil {
		return false, err
	}
	wired, err := wireWorkspace(a.root)
	if err != nil {
		return false, err
	}
	if err := replaceTree(a.root, packageDir, pkg); err != nil {
		return false, errors.WrapError("failed to write the design system package", err)
	}
	if err := finish(cmd, a, designSystem, version, fmt.Sprintf("Add the %s design system v%d", designSystem.Name, version), wired...); err != nil {
		return false, err
	}
	cmd.Printf("Added the %s design system v%d.\n", designSystem.Name, version)
	if len(wired) > 0 {
		cmd.Println("This app is from before design systems: its UI isn't wired to the package yet (the design-system-migration skill says how).")
	}
	return true, nil
}

// runUpdate moves the app to its system's latest version and reports whether it wrote the package.
func runUpdate(cmd *cobra.Command) (bool, error) {
	a, err := locateApp("")
	if err != nil {
		return false, err
	}
	client := singletons.GetAPIClient()
	pin, err := client.GetApplicationDesignSystem(a.applicationID)
	if err != nil {
		return false, errors.WrapError("failed to get the app's design system", err)
	}
	if pin == nil {
		return false, fmt.Errorf("this app isn't on a design system. Run major design-system add <designSystemId> to put one in it")
	}
	held, err := heldSystemID(a.root)
	if err != nil {
		return false, err
	}
	if held != pin.DesignSystem.ID {
		return false, fmt.Errorf("the %s design system isn't in this repo yet. Run major design-system add first", pin.DesignSystem.Name)
	}
	designSystem := &pin.DesignSystem
	if designSystem.LatestVersion == nil || *designSystem.LatestVersion <= pin.Version {
		cmd.Printf("The app is on the latest version of the %s design system, v%d.\n", designSystem.Name, pin.Version)
		return false, nil
	}
	version := *designSystem.LatestVersion

	base, err := downloadPackage(a.applicationID, designSystem.ID, pin.Version)
	if err != nil {
		return false, err
	}
	next, err := downloadPackage(a.applicationID, designSystem.ID, version)
	if err != nil {
		return false, err
	}
	current, err := readTree(a.root, packageDir)
	if err != nil {
		return false, errors.WrapError("failed to read the design system package", err)
	}
	merged, conflicts := next, []string(nil)
	if !current.equal(base) && !current.equal(next) {
		merged, conflicts, err = mergePackage(base, current, next, fmt.Sprintf("v%d", pin.Version), fmt.Sprintf("v%d", version))
		if err != nil {
			return false, err
		}
	}
	if err := replaceTree(a.root, packageDir, merged); err != nil {
		return false, errors.WrapError("failed to write the design system package", err)
	}

	message := fmt.Sprintf("Update the %s design system to v%d", designSystem.Name, version)
	if len(conflicts) > 0 {
		// The version is recorded now, since the working tree holds it; the commit that resolves the
		// conflicts is left to whoever resolves them.
		if err := install(cmd, a); err != nil {
			return false, err
		}
		if _, err := client.SetApplicationDesignSystem(a.applicationID, designSystem.ID, version); err != nil {
			return false, errors.WrapError("failed to record the design system version on the app", err)
		}
		cmd.Printf("Merged the %s design system v%d into the app's package with conflicts in:\n", designSystem.Name, version)
		for _, name := range conflicts {
			cmd.Printf("  %s/%s\n", packageDir, name)
		}
		cmd.Printf("Resolve them, run pnpm install, then commit with: git add %s %s && git commit -m %q\n", packageDir, lockfile, message)
		return true, nil
	}
	if err := finish(cmd, a, designSystem, version, message); err != nil {
		return false, err
	}
	cmd.Printf("Updated the %s design system to v%d.\n", designSystem.Name, version)
	return true, nil
}

func downloadPackage(applicationID, designSystemID string, version int) (files, error) {
	downloadURL, err := singletons.GetAPIClient().GetDesignSystemPackageURL(applicationID, designSystemID, version)
	if err != nil {
		return nil, errors.WrapError(fmt.Sprintf("failed to get design system v%d", version), err)
	}
	data, err := transfer.DownloadUpTo(downloadURL, maxPackageArchiveBytes)
	if err != nil {
		return nil, errors.WrapError(fmt.Sprintf("failed to download design system v%d", version), err)
	}
	return readPackageArchive(data)
}

// install installs the package's dependencies, which updates the lockfile.
func install(cmd *cobra.Command, a *app) error {
	// The lockfile has to change with the package's dependencies, which CI's default --frozen-lockfile refuses.
	pnpm := exec.Command("pnpm", "install", "--no-frozen-lockfile")
	pnpm.Dir = a.root
	pnpm.Stdout = cmd.ErrOrStderr()
	pnpm.Stderr = cmd.ErrOrStderr()
	if err := pnpm.Run(); err != nil {
		return errors.WrapError("pnpm install failed", err)
	}
	return nil
}

// finish installs, records the version on the app, and commits the package, the lockfile and the other files the
// command changed.
func finish(cmd *cobra.Command, a *app, designSystem *api.DesignSystem, version int, message string, changed ...string) error {
	if err := install(cmd, a); err != nil {
		return err
	}
	if _, err := singletons.GetAPIClient().SetApplicationDesignSystem(a.applicationID, designSystem.ID, version); err != nil {
		return errors.WrapError("failed to record the design system version on the app", err)
	}

	paths := append([]string{packageDir}, changed...)
	if _, err := os.Stat(filepath.Join(a.root, lockfile)); err == nil {
		paths = append(paths, lockfile)
	}
	if _, err := git(a.root, append([]string{"add", "--"}, paths...)...); err != nil {
		return err
	}
	if _, err := git(a.root, append([]string{"diff", "--cached", "--quiet", "--"}, paths...)...); err == nil {
		return nil
	}
	if _, err := git(a.root, append([]string{"commit", "--quiet", "-m", message, "--"}, paths...)...); err != nil {
		return err
	}
	return nil
}

func git(dir string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = dir
	out, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// AddPinned puts the app's design system in a fresh clone at dir and pushes the commit, unless the app is on
// none or the repo already holds it.
func AddPinned(cmd *cobra.Command, dir string) error {
	head, err := git(dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if _, err := runAdd(cmd, dir, ""); err != nil {
		return err
	}
	if after, err := git(dir, "rev-parse", "HEAD"); err != nil || after == head {
		return err
	}
	return gitclient.PushDir(dir)
}

// restartPreview restarts the sandbox's preview dev server, which resolves the package's dependencies only when it
// starts. Outside a sandbox it says so instead.
func restartPreview(cmd *cobra.Command) error {
	if os.Getenv(sandbox.ToolsURLEnv) == "" {
		cmd.Println("Restart the app's dev server: it picks up the package's dependencies only when it starts.")
		return nil
	}
	if _, err := sandbox.CallTool("restart_preview", map[string]any{}); err != nil {
		return errors.WrapError("the design system is in, but the preview didn't restart", err)
	}
	cmd.Println("Restarted the preview.")
	return nil
}
