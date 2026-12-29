// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// maxPause is the largest pause file in bytes. A real one has about 300.
const maxPause = 64 * kib

// Reasons why a file stays. The path of the file stands before each one.
var (
	errNotRegular = errors.New("is no regular file")
	errLarge      = errors.New("is larger than 64 KiB")
	errNoPause    = errors.New(`is no pause of the plugin: it has no JSON object with a number in "at"`)
)

// Lift removes the pause of the model calls of the plugin from its state folder
// home, and reports whether it removed one. The plugin writes a pause only for a
// missing login, and it cuts the reason in the file, so Lift goes by the form of
// the file and not by the reason. With no pause file it returns false and no
// error. It returns an error that names the file for one that stays: a link, a
// file of another form, or one that it cannot remove. It follows no link out of
// home. An empty home has no pause. Safe for concurrent use.
func Lift(home string) (bool, error) {
	if home == "" {
		return false, nil
	}
	rel := filepath.Join("hosts", "claude", "sidecall.json")
	err := removePause(home, rel)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		if path, ok := errors.AsType[*fs.PathError](err); ok {
			return false, fmt.Errorf("%s: %w", filepath.Join(home, rel), path.Err)
		}
		return false, fmt.Errorf("%s %w", filepath.Join(home, rel), err)
	}
	return true, nil
}

// removePause removes the pause file rel of the folder home.
func removePause(home, rel string) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err //nolint:wrapcheck // Lift names the file.
	}
	defer root.Close() //nolint:errcheck // Nothing was written.
	info, err := root.Lstat(rel)
	if err != nil {
		return err //nolint:wrapcheck // Lift names the file.
	}
	if !info.Mode().IsRegular() {
		return errNotRegular
	}
	if info.Size() > maxPause {
		return errLarge
	}
	data, err := root.ReadFile(rel)
	if err != nil {
		return err //nolint:wrapcheck // Lift names the file.
	}
	var pause map[string]any
	err = json.Unmarshal(data, &pause)
	if _, ok := pause["at"].(float64); err != nil || !ok {
		return errNoPause
	}
	return root.Remove(rel) //nolint:wrapcheck // Lift names the file.
}
