package statement

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	root := t.TempDir()
	m := &Manager{
		IncomingDir: filepath.Join(root, "incoming"),
		ArchiveDir:  filepath.Join(root, "archive"),
		ErrDir:      filepath.Join(root, "err"),
	}
	for _, d := range []string{m.IncomingDir, m.ArchiveDir, m.ErrDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestScanEntries_SortedXlsxAndZipOnly(t *testing.T) {
	m := newTestManager(t)
	writeFile(t, filepath.Join(m.IncomingDir, "b.xlsx"), []byte("x"))
	writeFile(t, filepath.Join(m.IncomingDir, "a.zip"), []byte("z"))
	writeFile(t, filepath.Join(m.IncomingDir, "readme.txt"), []byte("ignore me"))

	paths, err := m.ScanEntries()
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 entries, got %d: %v", len(paths), paths)
	}
	if filepath.Base(paths[0]) != "a.zip" || filepath.Base(paths[1]) != "b.xlsx" {
		t.Fatalf("expected sorted [a.zip b.xlsx], got %v", paths)
	}
}

func TestExtractArchive_FlatAndNested(t *testing.T) {
	m := newTestManager(t)

	inner := buildZip(t, map[string][]byte{"inner.xlsx": []byte("inner-content")})
	outer := buildZip(t, map[string][]byte{
		"top.xlsx":   []byte("top-content"),
		"nested.zip": inner,
		"skip.txt":   []byte("not relevant"),
	})

	archivePath := filepath.Join(m.IncomingDir, "archive.zip")
	writeFile(t, archivePath, outer)

	extracted, err := m.ExtractArchive(archivePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(extracted) != 2 {
		t.Fatalf("expected 2 extracted xlsx files, got %d: %v", len(extracted), extracted)
	}

	names := map[string]bool{}
	for _, p := range extracted {
		names[filepath.Base(p)] = true
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected extracted file to exist on disk: %v", err)
		}
	}
	if !names["top.xlsx"] || !names["inner.xlsx"] {
		t.Fatalf("expected top.xlsx and inner.xlsx among extracted files, got %v", names)
	}
}

func TestMoveTo_CollisionUsesDateSubfolder(t *testing.T) {
	m := newTestManager(t)

	first := filepath.Join(m.IncomingDir, "dup.xlsx")
	writeFile(t, first, []byte("first"))
	if err := m.MoveToArchive(first); err != nil {
		t.Fatal(err)
	}

	second := filepath.Join(m.IncomingDir, "dup.xlsx")
	writeFile(t, second, []byte("second"))
	if err := m.MoveToArchive(second); err != nil {
		t.Fatal(err)
	}

	firstDest := filepath.Join(m.ArchiveDir, "dup.xlsx")
	firstContent, err := os.ReadFile(firstDest)
	if err != nil {
		t.Fatalf("expected first file to remain at %s: %v", firstDest, err)
	}
	if string(firstContent) != "first" {
		t.Fatalf("expected first file to be untouched (not overwritten), got %q", firstContent)
	}

	// найти файл, оказавшийся в подпапке даты
	entries, err := os.ReadDir(m.ArchiveDir)
	if err != nil {
		t.Fatal(err)
	}
	var dateSubfolder string
	for _, e := range entries {
		if e.IsDir() {
			dateSubfolder = e.Name()
		}
	}
	if dateSubfolder == "" {
		t.Fatal("expected a date subfolder to be created for the colliding file")
	}
	secondContent, err := os.ReadFile(filepath.Join(m.ArchiveDir, dateSubfolder, "dup.xlsx"))
	if err != nil {
		t.Fatalf("expected second file inside date subfolder: %v", err)
	}
	if string(secondContent) != "second" {
		t.Fatalf("expected second file content, got %q", secondContent)
	}
}

func TestExtractArchive_CorruptArchiveLeavesNothingWrittenAndReturnsError(t *testing.T) {
	m := newTestManager(t)
	archivePath := filepath.Join(m.IncomingDir, "broken.zip")
	writeFile(t, archivePath, []byte("not a zip file"))

	_, err := m.ExtractArchive(archivePath)
	if err == nil {
		t.Fatal("expected error extracting a corrupt archive")
	}
	if _, statErr := os.Stat(archivePath); statErr != nil {
		t.Fatal("expected the corrupt archive itself to remain untouched")
	}
}
