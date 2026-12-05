package steamguard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMaFilesInFolderListsOnlyMaFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.maFile", "a.MAFILE", "manifest.json", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.maFile"), 0o700); err != nil {
		t.Fatal(err)
	}

	got, err := maFilesInFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "a.MAFILE"), filepath.Join(dir, "b.maFile")}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMaFilesInFolderIgnoresRelativeOrEmpty(t *testing.T) {
	for _, dir := range []string{"", "relative/maFiles"} {
		got, err := maFilesInFolder(dir)
		if err != nil || len(got) != 0 {
			t.Fatalf("%q: got %v, %v", dir, got, err)
		}
	}
}
