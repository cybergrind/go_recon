package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePidSessionFile(t *testing.T) {
	data := []byte(`{"pid":102861,"sessionId":"4efdb386-fa87-4e0e-aa83-5bff2f6f5e6a","cwd":"/home/kpi/proj","startedAt":1778314576439,"status":"idle"}`)
	got, err := parsePidSessionFile(data)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got.pid != 102861 {
		t.Errorf("pid = %d, want 102861", got.pid)
	}
	if got.sessionID != "4efdb386-fa87-4e0e-aa83-5bff2f6f5e6a" {
		t.Errorf("sessionID = %q", got.sessionID)
	}
	if got.startedAt != 1778314576439 {
		t.Errorf("startedAt = %d", got.startedAt)
	}
}

func TestParsePidSessionFile_Invalid(t *testing.T) {
	if _, err := parsePidSessionFile([]byte("not json")); err == nil {
		t.Fatal("expected error for invalid json")
	}
}

func TestParsePidSessionFile_MissingFields(t *testing.T) {
	if _, err := parsePidSessionFile([]byte(`{"pid":1}`)); err == nil {
		t.Fatal("expected error when sessionId missing")
	}
}

func TestReadPidSessionMap(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "111.json"),
		[]byte(`{"pid":111,"sessionId":"aaa","startedAt":1}`), 0o600))
	must(t, os.WriteFile(filepath.Join(dir, "222.json"),
		[]byte(`{"pid":222,"sessionId":"bbb","startedAt":2}`), 0o600))
	// invalid file should be skipped, not error
	must(t, os.WriteFile(filepath.Join(dir, "bad.json"), []byte("garbage"), 0o600))
	// non-json file ignored
	must(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte(""), 0o600))

	got := readPidSessionMap(dir)
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2: %#v", len(got), got)
	}
	if got[111].sessionID != "aaa" || got[222].sessionID != "bbb" {
		t.Fatalf("wrong map: %#v", got)
	}
}

func TestReadPidSessionMap_MissingDir(t *testing.T) {
	got := readPidSessionMap("/nonexistent/recon/test/path")
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %#v", got)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
