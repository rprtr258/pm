package cli

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rprtr258/pm/internal/core"
)

func TestBuildFilterFunc(t *testing.T) {
	t.Parallel()

	procs := []core.Proc{
		{ID: "aa11", Name: "one", Tags: []string{"t1"}},
		{ID: "bb22", Name: "two", Tags: []string{"t2"}},
	}

	for name, tt := range map[string]struct {
		args    []string
		names   []string
		tags    []string
		ids     []string
		config  *string
		withAll bool
		want    []bool // expected match per proc
		wantErr bool
	}{
		"no filters and no all matches nothing": {
			want: []bool{false, false},
		},
		"withAll matches everything": {
			withAll: true,
			want:    []bool{true, true},
		},
		"generic matches name and tag": {
			args:    []string{"one", "t2"},
			withAll: true,
			want:    []bool{true, true},
		},
		"id prefix filter": {
			ids:     []string{"bb"},
			withAll: true,
			want:    []bool{false, true},
		},
		"nil config is a plain filter": {
			names:   []string{"one"},
			withAll: true,
			want:    []bool{true, false},
		},
		"bad config file errors": {
			config:  new("/nonexistent-governance/config.yaml"),
			withAll: true,
			wantErr: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f, err := buildFilterFunc(tt.args, tt.names, tt.tags, tt.ids, tt.config, tt.withAll)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			for i, proc := range procs {
				require.Equal(t, tt.want[i], f(proc), "proc %d (%s)", i, proc.Name)
			}
		})
	}
}
