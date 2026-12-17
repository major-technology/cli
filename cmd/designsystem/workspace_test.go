package designsystem

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const oldWorkspace = `packages:
  - frontend
  - backend
  - shared
onlyBuiltDependencies:
  - esbuild

# Required by ` + "`pnpm deploy`" + ` (pnpm 10), which packages backend/ for deployment.
injectWorkspacePackages: true
`

const oldFrontend = `{
	"name": "frontend",
	"dependencies": {
		"@tanstack/react-router": "^1.170.46",
		"react": "^19.2.0"
	}
}
`

const oldNextPackage = `{
  "name": "basic-template",
  "dependencies": {
    "next": "16.4.6",
    "react": "19.2.8"
  }
}
`

func TestWireWorkspace(t *testing.T) {
	wiredWorkspace := strings.Replace(oldWorkspace, "  - shared\n", "  - shared\n  - packages/*\n", 1)
	wiredNextPackage := strings.Replace(oldNextPackage, "    \"next\"", "    \"@major/design-system\": \"workspace:*\",\n    \"next\"", 1)
	wiredFrontend := strings.Replace(oldFrontend, "\t\t\"@tanstack", "\t\t\"@major/design-system\": \"workspace:*\",\n\t\t\"@tanstack", 1)
	tests := []struct {
		name        string
		repo        map[string]string
		want        map[string]string
		wantChanged []string
		wantErr     string
	}{
		{
			name:        "an app from before design systems gets the workspace package and the dependency",
			repo:        map[string]string{workspaceFile: oldWorkspace, frontendPackageJSON: oldFrontend},
			want:        map[string]string{workspaceFile: wiredWorkspace, frontendPackageJSON: wiredFrontend},
			wantChanged: []string{workspaceFile, frontendPackageJSON},
		},
		{
			name: "a wired app is left as it is",
			repo: map[string]string{workspaceFile: wiredWorkspace, frontendPackageJSON: wiredFrontend},
			want: map[string]string{workspaceFile: wiredWorkspace, frontendPackageJSON: wiredFrontend},
		},
		{
			name:        "a Next.js app from before design systems becomes a workspace whose root depends on the package",
			repo:        map[string]string{rootPackageJSON: oldNextPackage},
			want:        map[string]string{workspaceFile: "packages:\n  - packages/*\n", rootPackageJSON: wiredNextPackage},
			wantChanged: []string{workspaceFile, rootPackageJSON},
		},
		{
			name:        "a Next.js app whose workspace file holds only pnpm's settings gets the packages list",
			repo:        map[string]string{workspaceFile: "onlyBuiltDependencies:\n  - sharp\n", rootPackageJSON: oldNextPackage},
			want:        map[string]string{workspaceFile: "packages:\n  - packages/*\nonlyBuiltDependencies:\n  - sharp\n", rootPackageJSON: wiredNextPackage},
			wantChanged: []string{workspaceFile, rootPackageJSON},
		},
		{
			name:    "a repo that is neither a Vite-Hono nor a Next.js app is refused",
			repo:    map[string]string{workspaceFile: oldWorkspace, rootPackageJSON: `{"dependencies":{"vite":"7.0.0"}}`},
			wantErr: "this repo is neither",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for rel, content := range tt.repo {
				target := filepath.Join(root, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			changed, err := wireWorkspace(root)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want one saying %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(changed, tt.wantChanged) {
				t.Fatalf("changed = %v, want %v", changed, tt.wantChanged)
			}
			for rel, want := range tt.want {
				got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != want {
					t.Fatalf("%s =\n%s\nwant\n%s", rel, got, want)
				}
			}
		})
	}
}
