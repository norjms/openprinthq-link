// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func want(t *testing.T, dir, name, text string) {
	t.Helper()
	if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != text {
		t.Fatalf("%s: %q, %v; want %q", name, b, err, text)
	}
}

func TestMoveSettings(t *testing.T) {
	from, to := filepath.Join(t.TempDir(), "old"), filepath.Join(t.TempDir(), "new")
	if err := moveSettings(from, to); err != nil { // a first install
		t.Fatal(err)
	}
	if _, err := os.Stat(to); err == nil {
		t.Fatal("a folder was made for nothing")
	}
	write(t, from, map[string]string{"config.ini": "old", "site.json": "pairing", "site.key": "key"})
	write(t, to, map[string]string{"config.ini": "new address"})
	if err := moveSettings(from, to); err != nil {
		t.Fatal(err)
	}
	want(t, to, "config.ini", "new address")
	want(t, to, "site.json", "pairing")
	want(t, to, "site.key", "key")
	want(t, from, "site.key", "key") // the installer removes it

	write(t, from, map[string]string{"site.key": "another"})
	if err := moveSettings(from, to); err != nil {
		t.Fatal(err)
	}
	want(t, to, "site.key", "key")
}

func TestMoveSettingsWithoutAKey(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write(t, from, map[string]string{"link-site.log": "log"})
	if err := moveSettings(from, to); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(to, "site.key")); err == nil {
		t.Fatal("a key came from nowhere")
	}
}
