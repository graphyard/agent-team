// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package taskclean

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/graphyard/agent-team/internal/version"
)

var (
	recordName = regexp.MustCompile(`^cleanup-(\d+)\.txt$`)
	// recordLine has the six forms of a line of a record.
	recordLine = regexp.MustCompile(`^(?:run \S+ agent-team .+` +
		`|file [0-9a-f]{64} \d+ ` + quoted +
		`|worktree ` + quoted + ` commit ` + commitForm + ` repository ` + quoted +
		`|rebuilt ` + quoted +
		`|branch ` + quoted + ` commit ` + commitForm + ` repository ` + quoted + ` (?:landed|kept)` +
		`|result done \S+)$`)
)

const (
	quoted     = `"(?:[^"\\]|\\.)*"`
	commitForm = `[0-9a-f]{40,64}`
)

// readRecords reads each record of the archive into p.
func (c *cleanup) readRecords(p *plan) error {
	list, err := fs.ReadDir(c.archive.dir.FS(), ".")
	if err != nil {
		return fmt.Errorf("read %s: %w", quote(c.archive.path), cause(err))
	}
	for _, item := range list {
		if !recordName.MatchString(item.Name()) {
			continue
		}
		p.records++
		if !item.Type().IsRegular() {
			p.refusef(ruleArchiveFile, noArchiveFile, c.archive.abs(item.Name()))
			continue
		}
		data, err := c.archive.dir.ReadFile(item.Name())
		if err != nil {
			return fmt.Errorf("read %s: %w", quote(c.archive.abs(item.Name())), cause(err))
		}
		// What follows the last line end is empty, or a line that a stop cut.
		lines := strings.Split(string(data), "\n")
		for i, line := range lines[:len(lines)-1] {
			if !recordLine.MatchString(line) {
				p.refusef(ruleArchiveFile, "%s:%d: cannot read %s", item.Name(), i+1, line)
			}
		}
	}
	return nil
}

// recordText returns the record of a run that does the plan p.
func recordText(p *plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "run %s agent-team %s\n", now(), version.Version)
	p.root.walk(func(e *entry) {
		if !e.isDir() {
			fmt.Fprintf(&b, "file %s %d %q\n", e.sum, e.info.Size(), e.path)
		}
	})
	return b.String()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// writeRecord writes the record of this run with the first free number, and
// returns its name.
func (c *cleanup) writeRecord(p *plan) (string, error) {
	err := c.before(stepRecord, c.archive.path)
	if err != nil {
		return "", err
	}
	err = c.writePart(writable, func(w io.Writer) error {
		_, writeErr := io.WriteString(c.hooks.Writer(stepRecord, w), recordText(p))
		return writeErr //nolint:wrapcheck // writePart names the path
	})
	for n := 1; err == nil; n++ {
		name := "cleanup-" + strconv.Itoa(n) + ".txt"
		err = c.linkPart(name)
		if !errors.Is(err, fs.ErrExist) {
			return name, err
		}
		err = nil
	}
	return "", err
}

// writeResult adds the last line to the record name.
func (c *cleanup) writeResult(name string) error {
	path := c.archive.abs(name)
	err := c.before(stepResult, path)
	if err != nil {
		return err
	}
	record, err := c.archive.dir.OpenFile(name, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return fmt.Errorf("write %s: %w", quote(path), cause(err))
	}
	_, err = io.WriteString(c.hooks.Writer(stepResult, record), "result done "+now()+"\n")
	if err == nil {
		err = c.hooks.Sync(record)
	}
	err = errors.Join(err, record.Close())
	if err != nil {
		return fmt.Errorf("write %s: %w", quote(path), err)
	}
	return c.before(stepDone, path)
}
