package app

import (
	"path/filepath"
	"strings"

	"github.com/major-technology/cli/clients/git"
	"github.com/major-technology/cli/errors"
	"github.com/major-technology/cli/singletons"
	"github.com/major-technology/cli/utils"
	"github.com/spf13/cobra"
)

// themeDeprecation is cobra's deprecation note on every theme command: it hides them from help and prints the note
// when one runs.
const themeDeprecation = "design systems replace themes: run major design-system add <designSystemId>"

var themeCmd = &cobra.Command{
	Use:        "theme",
	Short:      "Read and apply the organization's brand themes",
	Deprecated: themeDeprecation,
	Args:       utils.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.Help()
		return nil
	},
}

var themeListCmd = &cobra.Command{
	Use:        "list",
	Short:      "List the organization's saved themes",
	Deprecated: themeDeprecation,
	RunE: func(cmd *cobra.Command, args []string) error {
		appInfo, err := utils.GetApplicationInfo("")
		if err != nil {
			return errors.WrapError("failed to identify application", err)
		}

		resp, err := singletons.GetAPIClient().ListThemes(appInfo.OrganizationID)
		if err != nil {
			return errors.WrapError("failed to list themes", err)
		}

		return utils.WriteJSON(cmd, resp)
	},
}

var themeGetCmd = &cobra.Command{
	Use:        "get",
	Short:      "Show the app's design system as guidance to follow before frontend work",
	Deprecated: themeDeprecation,
	RunE: func(cmd *cobra.Command, args []string) error {
		applicationID, err := getApplicationID()
		if err != nil {
			return err
		}

		resp, err := singletons.GetAPIClient().GetApplicationTheme(applicationID)
		if err != nil {
			return errors.WrapError("failed to get app theme", err)
		}

		if resp.Theme == nil || *resp.Theme == "" {
			cmd.Println("This app has no theme configured. Run 'major app theme list' to see the organization's themes, then 'major app theme apply <id>' to apply one.")
			return nil
		}

		cmd.Println(*resp.Theme)
		return nil
	},
}

var themeApplyCmd = &cobra.Command{
	Use:   "apply <themeId>",
	Short: "Apply one of the organization's themes to this app",
	Long: `Re-brands the app to one of the organization's saved themes.

Never hand-edit colors, fonts or logo markup, which bypasses the theme pipeline.

Pins the theme on the app, then writes the generated files into this checkout
where the app's framework builds them from: app/theme.css, lib/theme.ts and
components/ui/logo.tsx in a Next.js app; frontend/src/theme.css and
frontend/src/components/ui/logo.tsx in a Vite-Hono app. Runs anywhere the repo
is checked out, including a plain local clone.`,
	Deprecated: themeDeprecation,
	Args:       cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		applicationID, err := getApplicationID()
		if err != nil {
			return err
		}

		if err := singletons.GetAPIClient().ApplyApplicationTheme(applicationID, args[0]); err != nil {
			return errors.WrapError("failed to apply theme", err)
		}

		// Pinning only records the id. Writing the files is the CLI's job, which is what
		// makes this work outside a sandbox. Same generator app create and app start use.
		if err := generateThemeFiles(""); err != nil {
			return errors.WrapError("theme pinned but files were not written", err)
		}

		gitRoot, err := git.GetRepoRoot()
		if err != nil {
			return errors.WrapError("failed to get git repository root", err)
		}
		paths := themeFilesOf(gitRoot)
		written := []string{paths.css}
		if paths.themeModule != "" {
			written = append(written, paths.themeModule)
		}
		written = append(written, paths.logo)

		cmd.Printf("Applied theme %s and wrote %s\n", args[0], filepath.ToSlash(strings.Join(written, ", ")))
		return nil
	},
}

func init() {
	themeCmd.AddCommand(themeListCmd)
	themeCmd.AddCommand(themeGetCmd)
	themeCmd.AddCommand(themeApplyCmd)
}
