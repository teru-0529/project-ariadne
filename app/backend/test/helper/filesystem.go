package helper

import (
	"os"
	"path/filepath"
	"testing"
)

// SECTION: TestFileSystem

// TYPE:
type TestFileSystem struct {
	t        *testing.T
	rootPath string
}

// FUNCTION: Constructor
func NewTestFileSystem(t *testing.T) *TestFileSystem {
	t.Helper()

	return &TestFileSystem{
		t:        t,
		rootPath: t.TempDir(),
	}
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddRootDir(name string) *TestFileSystem {
	fs.t.Helper()

	if err := os.MkdirAll(filepath.Join(fs.rootPath, name), 0700); err != nil {
		fs.t.Fatalf("failed to create directory: %v", err)
	}

	return fs
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddRootFile(name string) *TestFileSystem {
	fs.t.Helper()

	if err := os.WriteFile(filepath.Join(fs.rootPath, name), []byte{}, 0600); err != nil {
		fs.t.Fatalf("failed to create file: %v", err)
	}

	return fs
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddUserDir(name string) *TestFileSystem {
	fs.t.Helper()

	fs.AddRootDir("user")

	if err := os.MkdirAll(filepath.Join(fs.rootPath, "user", name), 0700); err != nil {
		fs.t.Fatalf("failed to create directory: %v", err)
	}

	return fs
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddWorkspaceDir(name string) *TestFileSystem {
	fs.t.Helper()

	fs.AddRootDir("workspace")

	if err := os.MkdirAll(filepath.Join(fs.rootPath, "workspace", name), 0700); err != nil {
		fs.t.Fatalf("failed to create directory: %v", err)
	}

	return fs
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddConfigure(content string) *TestFileSystem {
	fs.t.Helper()

	fs.AddRootDir("user")

	if err := os.WriteFile(filepath.Join(fs.rootPath, "user", "configure.yaml"), []byte(content), 0600); err != nil {
		fs.t.Fatalf("failed to create file: %v", err)
	}

	return fs
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddAriadne(content string) *TestFileSystem {
	fs.t.Helper()

	fs.AddRootDir("workspace")

	if err := os.WriteFile(filepath.Join(fs.rootPath, "workspace", "ariadne.yaml"), []byte(content), 0600); err != nil {
		fs.t.Fatalf("failed to create file: %v", err)
	}

	return fs
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddCorrectConfigure() *TestFileSystem {
	fs.t.Helper()

	return fs.AddConfigure("workspacePath: '" + filepath.Join(fs.rootPath, "workspace") + "'\n")
}

// FUNCTION: Public Method
func (fs *TestFileSystem) AddDefaultAriadne() *TestFileSystem {
	fs.t.Helper()

	return fs.AddAriadne(`
title: ARIADNE
schemaVersion: 0
elements: {}
services: []
`)
}

// FUNCTION: Getter
func (fs *TestFileSystem) RootPath() string {
	return fs.rootPath
}
