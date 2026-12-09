package cmd

import (
	"testing"

	"github.com/git-hulk/clime/internal/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterPluginsByTags(t *testing.T) {
	plugins := []plugin.Plugin{
		{Name: "untagged"},
		{Name: "core", Tags: []string{"default"}},
		{Name: "devops-tool", Tags: []string{"devops"}},      // single tag
		{Name: "email", Tags: []string{"devops", "default"}}, // multi tag
		{Name: "infra", Tags: []string{"infra"}},             // single tag
	}

	tests := []struct {
		name     string
		tags     []string
		wantName []string
	}{
		{
			name:     "init without flags selects default plugins",
			tags:     initTags,
			wantName: []string{"core", "email"},
		},
		{
			name:     "empty tags select no plugins",
			tags:     []string{},
			wantName: nil,
		},
		{
			name:     "single matching tag",
			tags:     []string{"devops"},
			wantName: []string{"devops-tool", "email"},
		},
		{
			name:     "multiple tags OR matching",
			tags:     []string{"devops", "infra"},
			wantName: []string{"devops-tool", "email", "infra"},
		},
		{
			name:     "no matching tag selects no plugins",
			tags:     []string{"nonexistent"},
			wantName: nil,
		},
		{
			name:     "whitespace in tags is trimmed",
			tags:     []string{" devops "},
			wantName: []string{"devops-tool", "email"},
		},
		{
			name:     "empty string tag is ignored",
			tags:     []string{""},
			wantName: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := plugin.FilterByTags(plugins, tt.tags)
			require.Len(t, got, len(tt.wantName))
			for i, p := range got {
				assert.Equal(t, tt.wantName[i], p.Name)
			}
		})
	}
}
