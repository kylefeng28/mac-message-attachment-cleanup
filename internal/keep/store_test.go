package keep

import (
	"os"
	"path/filepath"
	"testing"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	s, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPersistence(t *testing.T) {
	s := tempStore(t)
	const path = "/tmp/猫\nphoto.jpg"
	if s.Contains(path) {
		t.Fatal("new store contains path")
	}
	for _, p := range []string{path, "/tmp/b", path} {
		if err := s.Add(p); err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.paths) != 2 || !reopened.Contains(path) || !reopened.Contains("/tmp/b") {
		t.Fatal(reopened.paths)
	}
	for _, p := range []string{s.file, filepath.Dir(s.file)} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0077 != 0 {
			t.Errorf("%s has permissions %v", p, info.Mode())
		}
	}
}

func TestFailedSave(t *testing.T) {
	s := tempStore(t)
	if err := s.Add("old"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(s.file)
	s.file = filepath.Join(dir, "blocked")
	if err := os.Mkdir(s.file, 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("new"); err == nil {
		t.Fatal("save over directory succeeded")
	}
	if s.Contains("new") || !s.Contains("old") {
		t.Fatal(s.paths)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if match, _ := filepath.Match(".keep-*", entry.Name()); match {
			t.Fatal("temporary file left behind", entries)
		}
	}
}

func TestMalformedFile(t *testing.T) {
	s := tempStore(t)
	if err := os.WriteFile(s.file, []byte("["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(); err == nil {
		t.Fatal("accepted malformed file")
	}
}

func TestSeparateSessions(t *testing.T) {
	a := tempStore(t)
	b, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if err = a.Add("one"); err != nil {
		t.Fatal(err)
	}
	if err = b.Add("two"); err != nil {
		t.Fatal(err)
	}
	if !b.Contains("one") {
		t.Fatal("lost first session's keep")
	}
}
