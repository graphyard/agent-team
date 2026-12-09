// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Command modcheck fails if the golangci-lint version that the tools go.mod
// requires differs from the version in .custom-gcl.yml.
//
// Usage:
//
//	modcheck -tools-mod <tools go.mod> -custom-gcl <.custom-gcl.yml>
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/mod/modfile"
)

const (
	exitUsage        = 2
	golangciLintPath = "github.com/golangci/golangci-lint/v2"
	customGclVersion = "version:"
	usage            = "usage: modcheck -tools-mod <tools go.mod> -custom-gcl <.custom-gcl.yml>"
)

var (
	errLintVersion  = errors.New("golangci-lint version mismatch; bump .custom-gcl.yml with the tools module")
	errNoLintModule = errors.New("tools go.mod does not require " + golangciLintPath)
	errNoVersion    = errors.New("no version line")
)

func main() {
	toolsMod := flag.String("tools-mod", "", "tools go.mod that requires golangci-lint")
	customGcl := flag.String("custom-gcl", "", ".custom-gcl.yml to compare with the tools go.mod")
	flag.Parse()

	if flag.NArg() != 0 || *toolsMod == "" || *customGcl == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(exitUsage)
	}

	err := checkLintVersion(*toolsMod, *customGcl)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// checkLintVersion returns an error if the golangci-lint version that
// toolsGoMod requires differs from the top-level version in customGclPath.
func checkLintVersion(toolsGoMod, customGclPath string) error {
	file, err := parseGoMod(toolsGoMod)
	if err != nil {
		return err
	}

	var required string

	for _, req := range file.Require {
		if req.Mod.Path == golangciLintPath {
			required = req.Mod.Version
		}
	}

	if required == "" {
		return fmt.Errorf("%w: %s", errNoLintModule, toolsGoMod)
	}

	declared, err := customGclVersionOf(customGclPath)
	if err != nil {
		return err
	}

	if declared != required {
		return fmt.Errorf("%w: %s requires %s, %s declares %s",
			errLintVersion, toolsGoMod, required, customGclPath, declared)
	}

	return nil
}

// customGclVersionOf returns the value of the top-level version key of a
// .custom-gcl.yml file. The file is flat YAML, so a line scan is enough.
func customGclVersionOf(name string) (string, error) {
	data, err := os.ReadFile(name) //nolint:gosec // Reading the file named on the command line is the purpose.
	if err != nil {
		return "", fmt.Errorf("read custom-gcl config: %w", err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		value, ok := strings.CutPrefix(scanner.Text(), customGclVersion)
		if ok {
			return strings.Trim(strings.TrimSpace(value), `"'`), nil
		}
	}

	return "", fmt.Errorf("%w in %s", errNoVersion, name)
}

func parseGoMod(goModPath string) (*modfile.File, error) {
	data, err := os.ReadFile(goModPath) //nolint:gosec // Reading the go.mod named on the command line is the purpose.
	if err != nil {
		return nil, fmt.Errorf("read go.mod: %w", err)
	}

	file, err := modfile.Parse(goModPath, data, nil)
	if err != nil {
		return nil, fmt.Errorf("parse go.mod: %w", err)
	}

	return file, nil
}
