// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package corelib embeds the core library of agent-team.
package corelib //nolint:revive // the import name corelib is part of the interface

import "embed"

// FS holds the files of the core library: library.yaml, personas, teams,
// fragments, protocols, capabilities, the task file templates and the patches
// of its sources. The tools of the core come from the sources that library.yaml
// declares; FS holds no third-party code. FS is read-only and safe for
// concurrent use.
//
//go:embed library.yaml personas teams fragments protocols capabilities task-templates patches
var FS embed.FS
