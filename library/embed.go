// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package corelib embeds the core library of agent-team.
package corelib //nolint:revive // the import name corelib is part of the interface

import "embed"

// FS holds the files of the core library: library.yaml, personas, teams,
// fragments, capabilities and the plugin copies. The all: prefix keeps the
// files and folders of a plugin whose names start with "." or "_", such as
// .claude-plugin and __init__.py. plugins/SOURCES.md is not part of it. FS
// is read-only and safe for concurrent use.
//
//go:embed library.yaml personas teams fragments capabilities
//go:embed all:plugins/plain-english all:plugins/tokeneconomizer
var FS embed.FS
