package security

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSecureJoin(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	baseDir := filepath.Join(wd, "testdata")

	tests := []struct {
		name     string
		userPath string
		wantErr  error
	}{
		{
			name:     "valid simple path",
			userPath: "config.json",
			wantErr:  nil,
		},
		{
			name:     "valid subdirectory",
			userPath: "subdir/file.txt",
			wantErr:  nil,
		},
		{
			name:     "valid dot path",
			userPath: ".",
			wantErr:  nil,
		},
		{
			name:     "traversal attempt",
			userPath: "../outside.txt",
			wantErr:  ErrPathTraversal,
		},
		{
			name:     "complex traversal attempt",
			userPath: "subdir/../../outside.txt",
			wantErr:  ErrPathTraversal,
		},
		{
			name:     "absolute path attempt",
			userPath: "/etc/passwd",
			wantErr:  nil, // Should be treated as relative to baseDir
		},
		{
			name:     "null byte attempt",
			userPath: "file.txt\x00",
			wantErr:  nil, // filepath.Join just appends it, OS might fail later but it doesn't traverse
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SecureJoin(baseDir, tt.userPath)
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("SecureJoin() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Errorf("SecureJoin() unexpected error = %v", err)
				return
			}

			// Verify the result is absolute and contains the baseDir
			if !filepath.IsAbs(got) {
				t.Errorf("SecureJoin() result is not absolute: %s", got)
			}

			rel, err := filepath.Rel(baseDir, got)
			if err != nil {
				t.Errorf("failed to get relative path: %v", err)
			}
			if filepath.IsAbs(rel) || (len(rel) >= 2 && rel[:2] == "..") {
				t.Errorf("SecureJoin() escaped baseDir: %s (rel: %s)", got, rel)
			}
		})
	}
}
