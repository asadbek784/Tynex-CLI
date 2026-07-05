package security

import (
	"errors"
	"path/filepath"
	"strings"
)

// ErrPathTraversal is returned when a path traversal attempt is detected.
var ErrPathTraversal = errors.New("security: path traversal detected")

// SecureJoin joins a base directory with a user-provided path and ensures
// the resulting path is within the base directory.
// It returns an absolute path on success.
func SecureJoin(baseDir, userPath string) (string, error) {
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}

	// Join the paths. filepath.Join calls Clean on the result.
	// We treat userPath as relative even if it looks absolute to prevent escaping to root.
	joined := filepath.Join(absBase, filepath.FromSlash(userPath))

	// Ensure the resulting path is still within the base directory.
	rel, err := filepath.Rel(absBase, joined)
	if err != nil {
		return "", err
	}

	// If the relative path starts with ".." or is just "..", it escaped the base directory.
	if strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
		return "", ErrPathTraversal
	}

	return joined, nil
}
