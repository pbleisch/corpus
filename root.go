package corpus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Dir is where a corpus lives in the repository it describes, unless a caller
// says otherwise. Every corpus that uses this layout keeps it under docs/.
const Dir = "docs"

// ErrNoRepository is returned when no directory holding .git is found in a
// directory or any of its parents.
var ErrNoRepository = errors.New("no git repository here or in any parent directory")

// FindRoot resolves the corpus for a directory: the docs/ directory of the
// nearest enclosing git repository. It also returns the repository root, which
// is the workspace a file reference is relative to (kept decision 0030).
//
// .git may be a directory or, in a linked worktree or a submodule, a file;
// both mark a repository root.
func FindRoot(start string) (root, workspace string, err error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", ErrNoRepository
		}
		dir = parent
	}
	root = filepath.Join(dir, Dir)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", "", fmt.Errorf("the repository at %s has no %s/ directory", dir, Dir)
	}
	return root, dir, nil
}

// Workspace returns the workspace for a corpus root a caller named: the
// nearest directory at or above it that holds .git, or the root itself when
// none does.
func Workspace(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	for dir := abs; ; {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return abs, nil
		}
		dir = parent
	}
}
