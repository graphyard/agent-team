// Copyright 2026 David Waltermire
// SPDX-License-Identifier: Apache-2.0

package gitcache

import (
	"slices"
	"testing"
)

func TestChildEnv(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"empty", nil, nil},
		{
			"plain variables pass",
			[]string{"HOME=/h", "SSH_AUTH_SOCK=/s", "https_proxy=p"},
			[]string{"HOME=/h", "SSH_AUTH_SOCK=/s", "https_proxy=p"},
		},
		{"repository variables dropped", []string{
			"GIT_DIR=/v/.git", "GIT_WORK_TREE=/v", "GIT_INDEX_FILE=/v/i", "GIT_OBJECT_DIRECTORY=/o",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES=/a", "GIT_COMMON_DIR=/c", "GIT_NAMESPACE=n",
			"GIT_CEILING_DIRECTORIES=/", "GIT_DISCOVERY_ACROSS_FILESYSTEM=1", "GIT_TEMPLATE_DIR=/t",
		}, nil},
		{"config variables dropped", []string{
			"GIT_CONFIG=/c", "GIT_CONFIG_GLOBAL=/g", "GIT_CONFIG_SYSTEM=/s", "GIT_CONFIG_NOSYSTEM=1",
			"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.worktree", "GIT_CONFIG_VALUE_0=/v",
			"GIT_CONFIG_PARAMETERS='core.bare'='true'",
		}, nil},
		{"own settings replaced", []string{"GIT_ALLOW_PROTOCOL=ext", "GIT_TERMINAL_PROMPT=1"}, nil},
		{"auth and transport kept", []string{
			"GIT_SSH=/s", "GIT_SSH_COMMAND=ssh -i k", "GIT_SSH_VARIANT=ssh", "GIT_ASKPASS=/a",
			"GIT_SSL_CAINFO=/ca", "GIT_PROXY_COMMAND=/p", "GIT_HTTP_USER_AGENT=u",
		}, []string{
			"GIT_SSH=/s", "GIT_SSH_COMMAND=ssh -i k", "GIT_SSH_VARIANT=ssh", "GIT_ASKPASS=/a",
			"GIT_SSL_CAINFO=/ca", "GIT_PROXY_COMMAND=/p", "GIT_HTTP_USER_AGENT=u",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want := append(slices.Clone(tt.want), "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL="+allowedProtocols)
			if got := childEnv(tt.in); !slices.Equal(got, want) {
				t.Errorf("childEnv(%q)\n got %q\nwant %q", tt.in, got, want)
			}
		})
	}
}
