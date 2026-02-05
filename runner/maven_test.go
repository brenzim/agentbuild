package runner

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewMavenRunner_UsesWrapper(t *testing.T) {
	// Create temp directory with mvnw
	tmpDir := t.TempDir()
	wrapperPath := filepath.Join(tmpDir, "mvnw")
	if err := os.WriteFile(wrapperPath, []byte("#!/bin/sh\necho test"), 0755); err != nil {
		t.Fatal(err)
	}

	r := NewMavenRunner(tmpDir)

	// Should use the absolute path to wrapper
	absWrapper, _ := filepath.Abs(wrapperPath)
	if r.mvnCmd != absWrapper {
		t.Errorf("expected wrapper path %s, got %s", absWrapper, r.mvnCmd)
	}
	if r.useBat {
		t.Error("useBat should be false for Unix wrapper")
	}
}

func TestNewMavenRunner_FallbackToMvn(t *testing.T) {
	// Create temp directory without wrapper
	tmpDir := t.TempDir()

	r := NewMavenRunner(tmpDir)

	if r.mvnCmd != "mvn" {
		t.Errorf("expected 'mvn', got %s", r.mvnCmd)
	}
}

func TestNewMavenRunner_WindowsWrapper(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only test")
	}

	// Create temp directory with mvnw.cmd
	tmpDir := t.TempDir()
	wrapperPath := filepath.Join(tmpDir, "mvnw.cmd")
	if err := os.WriteFile(wrapperPath, []byte("@echo off"), 0755); err != nil {
		t.Fatal(err)
	}

	r := NewMavenRunner(tmpDir)

	absWrapper, _ := filepath.Abs(wrapperPath)
	if r.mvnCmd != absWrapper {
		t.Errorf("expected wrapper path %s, got %s", absWrapper, r.mvnCmd)
	}
	if !r.useBat {
		t.Error("useBat should be true for .cmd wrapper")
	}
}

func TestMavenRunner_Run_MavenNotFound(t *testing.T) {
	// Create temp directory without wrapper
	tmpDir := t.TempDir()

	// Temporarily modify PATH to not include mvn
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", tmpDir) // Set to empty dir with no mvn
	defer os.Setenv("PATH", oldPath)

	r := NewMavenRunner(tmpDir)
	_, err := r.Run(Compile, nil)

	if err == nil {
		t.Error("expected error when maven not found")
	}
	if err.Error() != "maven not found in PATH" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestMavenRunner_Run_UnknownCommand(t *testing.T) {
	// Create temp directory with wrapper to avoid mvn not found error
	tmpDir := t.TempDir()
	wrapperPath := filepath.Join(tmpDir, "mvnw")
	if err := os.WriteFile(wrapperPath, []byte("#!/bin/sh\nexit 0"), 0755); err != nil {
		t.Fatal(err)
	}

	r := NewMavenRunner(tmpDir)
	_, err := r.Run(Command("invalid"), nil)

	if err == nil {
		t.Error("expected error for unknown command")
	}
}

func TestMavenRunner_Run_NotExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix-only test")
	}

	// Create temp directory with non-executable mvnw
	tmpDir := t.TempDir()
	wrapperPath := filepath.Join(tmpDir, "mvnw")
	if err := os.WriteFile(wrapperPath, []byte("#!/bin/sh\necho test"), 0644); err != nil { // 0644 = not executable
		t.Fatal(err)
	}

	r := NewMavenRunner(tmpDir)
	_, err := r.Run(Compile, nil)

	if err == nil {
		t.Error("expected error for non-executable wrapper")
	}
	if err != nil && !strings.Contains(err.Error(), "not executable") {
		t.Errorf("expected 'not executable' in error, got: %v", err)
	}
}

func TestNewMavenRunner_WindowsFallbackToMvn(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only test")
	}

	// Create temp directory with only mvnw (shell script, no .cmd/.bat)
	tmpDir := t.TempDir()
	wrapperPath := filepath.Join(tmpDir, "mvnw")
	if err := os.WriteFile(wrapperPath, []byte("#!/bin/sh\necho test"), 0755); err != nil {
		t.Fatal(err)
	}

	r := NewMavenRunner(tmpDir)

	// Should fall back to mvn since shell script won't work on Windows
	if r.mvnCmd != "mvn" {
		t.Errorf("expected fallback to 'mvn' on Windows with only shell wrapper, got %s", r.mvnCmd)
	}
}

// Integration test - only runs if Maven is available
func TestMavenRunner_Run_Integration(t *testing.T) {
	// Skip if no Maven project available
	// This test would need a real Maven project to work
	t.Skip("Integration test - requires real Maven project")
}
