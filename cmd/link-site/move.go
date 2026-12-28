// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"errors"
	"os"
	"path/filepath"
)

// moveSettings copies the settings folder of a version that kept it under another name: the settings file, the
// pairing and the key. A folder that already has a key is left alone, and so is every file that is already there
// (the installer may have written a new hub address). The key goes last, so a copy that was cut short is done again.
func moveSettings(from, to string) error {
	if _, err := os.Stat(filepath.Join(to, "site.key")); err == nil {
		return nil
	}
	if _, err := os.Stat(filepath.Join(from, "site.key")); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if err := os.MkdirAll(to, 0o700); err != nil {
		return err
	}
	for _, name := range []string{"config.ini", "site.json", "site.key"} {
		b, err := os.ReadFile(filepath.Join(from, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		path := filepath.Join(to, name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := os.WriteFile(path+".new", b, 0o600); err != nil {
			return err
		}
		if err := os.Rename(path+".new", path); err != nil {
			return err
		}
	}
	return nil
}
