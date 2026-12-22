// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

// Package version holds the version of agent-team.
package version

// Version is the version of agent-team and of the core library. The build
// can replace it with -ldflags "-X .../internal/version.Version=...".
var Version = "0.1.0" //nolint:gochecknoglobals // set with -ldflags at build time
