package designsystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	workspaceFile = "pnpm-workspace.yaml"
	// A Vite-Hono app's UI is this package; a Next.js app's is the repo root.
	frontendPackageJSON = "frontend/package.json"
	rootPackageJSON     = "package.json"
	packageName         = "@major/design-system"
	// pnpm-workspace.yaml's entry for it, as the templates have it.
	packagesGlob = "packages/*"
)

var dependenciesLine = regexp.MustCompile(`^\s*"dependencies"\s*:\s*\{\s*$`)

// wireWorkspace makes packages/design-system a workspace package the app's UI depends on, as the templates have it.
// An app from before design systems has neither, and a Next.js app from before them has no workspace file; the
// templates' checkouts are left as they are. It returns the files it changed, which go into the commit with the package.
func wireWorkspace(root string) ([]string, error) {
	uiPackageJSON, ui, err := readUIPackage(root)
	if err != nil {
		return nil, err
	}

	var changed []string
	workspacePath := filepath.Join(root, workspaceFile)
	workspace, err := os.ReadFile(workspacePath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	wiredWorkspace, err := addWorkspacePackage(string(workspace))
	if err != nil {
		return nil, err
	}
	if wiredWorkspace != string(workspace) {
		if err := os.WriteFile(workspacePath, []byte(wiredWorkspace), 0o644); err != nil {
			return nil, err
		}
		changed = append(changed, workspaceFile)
	}

	wiredUI, err := addDependency(uiPackageJSON, string(ui))
	if err != nil {
		return nil, err
	}
	if wiredUI != string(ui) {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(uiPackageJSON)), []byte(wiredUI), 0o644); err != nil {
			return nil, err
		}
		changed = append(changed, uiPackageJSON)
	}
	return changed, nil
}

// readUIPackage returns the package.json of the app's UI: frontend/'s in a Vite-Hono app, the root's in a Next.js app.
func readUIPackage(root string) (string, []byte, error) {
	frontend, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(frontendPackageJSON)))
	if err == nil || !os.IsNotExist(err) {
		return frontendPackageJSON, frontend, err
	}
	rootPackage, err := os.ReadFile(filepath.Join(root, rootPackageJSON))
	if err != nil && !os.IsNotExist(err) {
		return "", nil, err
	}
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err == nil && json.Unmarshal(rootPackage, &pkg) == nil && pkg.Dependencies["next"] != "" {
		return rootPackageJSON, rootPackage, nil
	}
	return "", nil, fmt.Errorf("design systems work in Vite-Hono apps, whose UI is %s, and in Next.js apps, whose %s depends on next; this repo is neither", frontendPackageJSON, rootPackageJSON)
}

// addWorkspacePackage adds packages/* to the block list under pnpm-workspace.yaml's packages key, unless an entry
// already covers packages/design-system. A Next.js app from before design systems has no such key: no workspace file,
// or one with pnpm's settings only (pnpm approve-builds writes it), so the list goes first. Every other byte stays.
func addWorkspacePackage(workspace string) (string, error) {
	lines := strings.Split(workspace, "\n")
	key := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "packages:") {
			key = i
			break
		}
	}
	if key < 0 {
		return "packages:\n  - " + packagesGlob + "\n" + workspace, nil
	}
	last, indent := -1, ""
	for i := key + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(trimmed, "- ") {
			break
		}
		entry := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")), `"'`)
		if covered, _ := path.Match(entry, packageDir); covered {
			return workspace, nil
		}
		last, indent = i, lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))]
	}
	if last < 0 {
		return "", fmt.Errorf("%s has no packages list to add %s to", workspaceFile, packagesGlob)
	}
	wired := append([]string{}, lines[:last+1]...)
	wired = append(wired, indent+"- "+packagesGlob)
	return strings.Join(append(wired, lines[last+1:]...), "\n"), nil
}

// addDependency adds "@major/design-system": "workspace:*" first in the dependencies of file, the UI's package.json,
// unless it is there. Every other byte stays.
func addDependency(file, content string) (string, error) {
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal([]byte(content), &pkg); err != nil {
		return "", fmt.Errorf("read %s: %w", file, err)
	}
	if _, ok := pkg.Dependencies[packageName]; ok {
		return content, nil
	}

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if !dependenciesLine.MatchString(line) || i+1 == len(lines) || strings.HasPrefix(strings.TrimSpace(lines[i+1]), "}") {
			continue
		}
		next := lines[i+1]
		indent := next[:len(next)-len(strings.TrimLeft(next, " \t"))]
		wired := append([]string{}, lines[:i+1]...)
		wired = append(wired, fmt.Sprintf(`%s"%s": "workspace:*",`, indent, packageName))
		return strings.Join(append(wired, lines[i+1:]...), "\n"), nil
	}
	return "", fmt.Errorf("%s has no dependencies to add %s to", file, packageName)
}
