// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package corelib embeds the core library of agent-team.
package corelib //nolint:revive // the import name corelib is part of the interface

import "embed"

// FS holds the files of the core library: library.yaml, personas, teams,
// fragments and capabilities. It is read-only and safe for concurrent use.
//
//go:embed library.yaml personas teams fragments capabilities
var FS embed.FS
