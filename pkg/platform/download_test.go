package platform

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// TestExtractZip verifies normal extraction preserves nested paths + content.
func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "ok.zip")
	writeZip(t, zipPath, map[string]string{
		"bin/run.sh": "#!/bin/sh\necho hi\n",
		"readme.txt": "hello",
	})

	out := filepath.Join(dir, "out")
	if err := Extract(zipPath, out); err != nil {
		t.Fatalf("Extract: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(out, "bin", "run.sh"))
	if err != nil {
		t.Fatalf("read extracted file: %v", err)
	}
	if string(got) != "#!/bin/sh\necho hi\n" {
		t.Fatalf("content mismatch: %q", got)
	}
}

// TestExtractRejectsZipSlip ensures a traversal entry can't escape destDir —
// the sandbox guarantee for server provisioning.
func TestExtractRejectsZipSlip(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "evil.zip")
	writeZip(t, zipPath, map[string]string{
		"../escaped.txt": "pwned",
	})

	if err := Extract(zipPath, filepath.Join(dir, "out")); err == nil {
		t.Fatal("expected zip-slip entry to be rejected, got nil error")
	}
	if _, err := os.Stat(filepath.Join(dir, "escaped.txt")); err == nil {
		t.Fatal("zip-slip wrote a file outside the destination directory")
	}
}

func TestExeName(t *testing.T) {
	got := ExeName("java")
	if Current() == Windows && got != "java.exe" {
		t.Fatalf("ExeName on Windows = %q, want java.exe", got)
	}
	if Current() != Windows && got != "java" {
		t.Fatalf("ExeName on Unix = %q, want java", got)
	}
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}
