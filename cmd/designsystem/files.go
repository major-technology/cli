package designsystem

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// The app's copy of its design system, code and docs.
	packageDir = "packages/design-system"
	// In the package; its id names the system the package is a version of. The app template's copy has none.
	designSystemJSON = "design-system.json"
	lockfile         = "pnpm-lock.yaml"
	// The builder caps the package at 50 MiB compressed.
	maxPackageArchiveBytes = 50 << 20
	// Far past what a package holds unpacked; a larger one isn't a package.
	maxPackageUnpackedBytes = 256 << 20
	nodeModules             = "node_modules"
)

// files maps slash-separated paths to their content.
type files map[string][]byte

func (f files) equal(other files) bool {
	if len(f) != len(other) {
		return false
	}
	for name, content := range f {
		otherContent, ok := other[name]
		if !ok || !bytes.Equal(content, otherContent) {
			return false
		}
	}
	return true
}

func (f files) sortedNames() []string {
	names := make([]string, 0, len(f))
	for name := range f {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func isSafePath(name string) bool {
	return name != "" && !strings.Contains(name, `\`) && path.Clean(name) == name && filepath.IsLocal(filepath.FromSlash(name))
}

func hasNodeModules(name string) bool {
	for _, segment := range strings.Split(name, "/") {
		if segment == nodeModules {
			return true
		}
	}
	return false
}

// readPackageArchive reads a version's package. It never holds node_modules: the app installs its dependencies
// itself, and a write there could follow a link out of the repo.
func readPackageArchive(data []byte) (files, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("read the design system package: %w", err)
	}
	out := files{}
	remaining := int64(maxPackageUnpackedBytes)
	for _, entry := range reader.File {
		if strings.HasSuffix(entry.Name, "/") {
			continue
		}
		if !isSafePath(entry.Name) || hasNodeModules(entry.Name) || !entry.Mode().IsRegular() {
			return nil, fmt.Errorf("the design system package has an unexpected entry %q", entry.Name)
		}
		in, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(io.LimitReader(in, remaining+1))
		_ = in.Close()
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(content))
		if remaining < 0 {
			return nil, fmt.Errorf("the design system package is over %d MiB unpacked", maxPackageUnpackedBytes>>20)
		}
		out[entry.Name] = content
	}
	return out, nil
}

// heldSystemID is the id of the system the repo's package is a version of; empty for the app template's copy.
func heldSystemID(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(packageDir), designSystemJSON))
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var system struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &system); err != nil {
		return "", fmt.Errorf("read %s/%s: %w", packageDir, designSystemJSON, err)
	}
	return system.ID, nil
}

// readTree reads the regular files under root/rel, without node_modules, as the builder packs the package.
func readTree(root, rel string) (files, error) {
	dir := filepath.Join(root, filepath.FromSlash(rel))
	out := files{}
	err := filepath.WalkDir(dir, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			if p == dir && os.IsNotExist(err) {
				return filepath.SkipDir
			}
			return err
		}
		if entry.IsDir() {
			if entry.Name() == nodeModules {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		name, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(name)] = content
		return nil
	})
	return out, err
}

// replaceTree makes root/rel hold exactly these files, keeping its node_modules.
func replaceTree(root, rel string, content files) error {
	dir := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(dir)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	case !info.IsDir():
		return fmt.Errorf("%s is not a directory", rel)
	default:
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.Name() == nodeModules {
				continue
			}
			if err := os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
				return err
			}
		}
	}
	for _, name := range content.sortedNames() {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, content[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// mergePackage merges the app's package (ours) with a new version (theirs), file by file, from the version the
// app was on (base). A file only one side changed takes that side; a text file both changed goes through
// git merge-file, which leaves conflict markers where the changes overlap. A binary file both changed, or one
// side changed and the other deleted, keeps the app's copy (or the only copy left) and counts as a conflict.
func mergePackage(base, ours, theirs files, oldLabel, newLabel string) (files, []string, error) {
	names := map[string]bool{}
	for _, set := range []files{base, ours, theirs} {
		for name := range set {
			names[name] = true
		}
	}
	merged := files{}
	var conflicts []string
	for name := range names {
		b, inBase := base[name]
		o, inOurs := ours[name]
		t, inTheirs := theirs[name]
		sameAs := func(x []byte, inX bool, y []byte, inY bool) bool { return inX == inY && bytes.Equal(x, y) }
		switch {
		case sameAs(o, inOurs, t, inTheirs) || sameAs(t, inTheirs, b, inBase):
			if inOurs {
				merged[name] = o
			}
		case sameAs(o, inOurs, b, inBase):
			if inTheirs {
				merged[name] = t
			}
		case inOurs && inTheirs && !isBinary(o) && !isBinary(t) && !isBinary(b):
			content, clean, err := mergeFile(b, o, t, oldLabel, newLabel)
			if err != nil {
				return nil, nil, fmt.Errorf("merge %s: %w", name, err)
			}
			merged[name] = content
			if !clean {
				conflicts = append(conflicts, name)
			}
		default:
			if inOurs {
				merged[name] = o
			} else {
				merged[name] = t
			}
			conflicts = append(conflicts, name)
		}
	}
	sort.Strings(conflicts)
	return merged, conflicts, nil
}

func isBinary(content []byte) bool {
	return bytes.IndexByte(content, 0) >= 0
}

// mergeFile runs git merge-file on one file; clean is false when it left conflict markers.
func mergeFile(base, ours, theirs []byte, oldLabel, newLabel string) ([]byte, bool, error) {
	dir, err := os.MkdirTemp("", "major-design-system-merge-")
	if err != nil {
		return nil, false, err
	}
	defer os.RemoveAll(dir)
	paths := make([]string, 3)
	for i, content := range [][]byte{ours, base, theirs} {
		paths[i] = filepath.Join(dir, fmt.Sprint(i))
		if err := os.WriteFile(paths[i], content, 0o600); err != nil {
			return nil, false, err
		}
	}
	cmd := exec.Command("git", "merge-file", "-p", "-L", "app", "-L", oldLabel, "-L", newLabel, paths[0], paths[1], paths[2])
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() > 0 && exitErr.ExitCode() <= 127 {
		return out, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("git merge-file: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, true, nil
}
