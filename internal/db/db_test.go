package db_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/rprtr258/fun"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"

	"github.com/rprtr258/pm/internal/core"
	"github.com/rprtr258/pm/internal/db"
)

func newTestDB(t *testing.T) db.Handle {
	t.Helper()
	return db.New(afero.NewMemMapFs())
}

func use[T any](v T, err error) func(t *testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		require.NoError(t, err)
		return v
	}
}

func TestAddProc_Roundtrip(t *testing.T) {
	t.Parallel()

	h := newTestDB(t)

	id := use(h.AddProc(core.RunConfig{
		Name:        "app",
		Tags:        []string{"a", "b"},
		Command:     "echo",
		Args:        []string{"hello"},
		Cwd:         "/tmp",
		Env:         map[string]string{"K": "V"},
		Watch:       fun.Valid(regexp.MustCompile(".*.log")),
		Startup:     true,
		KillTimeout: 7 * time.Second,
		DependsOn:   []string{"db"},
		MaxRestarts: 3,
		Cron:        fun.Valid("* * * * *"),
	}, "/logs"))(t)

	proc, ok := h.GetProc(id)
	require.True(t, ok)
	require.Equal(t, core.Proc{
		ID:          id,
		Name:        "app",
		Tags:        []string{"a", "b", "all"},
		Command:     "echo",
		Args:        []string{"hello"},
		Cwd:         "/tmp",
		Env:         map[string]string{"K": "V"},
		Watch:       fun.Valid(".*.log"),
		Startup:     true,
		KillTimeout: 7 * time.Second,
		DependsOn:   []string{"db"},
		MaxRestarts: uint(3),
		Cron:        fun.Valid("* * * * *"),
		StdoutFile:  fmt.Sprintf("/logs/%s.stdout", id),
		StderrFile:  fmt.Sprintf("/logs/%s.stderr", id),
	}, proc)
}

func TestAddProc_DefaultLogPaths(t *testing.T) {
	t.Parallel()

	h := newTestDB(t)

	id := use(h.AddProc(core.RunConfig{
		Name:    "app",
		Command: "echo",
	}, "/logs"))(t)

	proc, ok := h.GetProc(id)
	require.True(t, ok)
	require.Equal(t, "/logs/"+id.String()+".stdout", proc.StdoutFile)
	require.Equal(t, "/logs/"+id.String()+".stderr", proc.StderrFile)
}

func TestUpdateProc_Roundtrip(t *testing.T) {
	t.Parallel()

	h := newTestDB(t)

	id := use(h.AddProc(core.RunConfig{
		Name:    "app",
		Command: "echo",
	}, "/logs"))(t)

	proc, ok := h.GetProc(id)
	require.True(t, ok)
	proc.Name = "renamed"
	proc.Tags = []string{"x"}
	proc.Watch = fun.Valid("*.log")
	proc.Cron = fun.Valid("* * * * *")
	proc.MaxRestarts = 9
	proc.KillTimeout = 2 * time.Second
	proc.StdoutFile = "/custom.stdout"
	proc.StderrFile = "/custom.stderr"
	require.NoError(t, h.UpdateProc(proc))

	updated, ok := h.GetProc(id)
	require.True(t, ok)
	require.Equal(t, proc, updated)
}

func TestList_FiltersAndErrors(t *testing.T) {
	t.Parallel()

	h := newTestDB(t)

	id1 := use(h.AddProc(core.RunConfig{
		Name:    "one",
		Command: "echo",
		Tags:    []string{"t"},
	}, "/logs"))(t)
	id2 := use(h.AddProc(core.RunConfig{
		Name:    "two",
		Command: "echo",
		Tags:    []string{"u"},
	}, "/logs"))(t)

	require.Len(t, use(h.List(core.WithIDs(id1, id2)))(t), 2)

	procs := use(h.List(core.WithTags("t")))(t)
	require.Len(t, procs, 1)
	require.Contains(t, procs, id1)

	// Pin the API contract: without WithAllIfNoFilters, an empty filter set
	// matches nothing (all CLI commands pass WithAllIfNoFilters explicitly).
	require.Empty(t, use(h.List())(t))
	require.Len(t, use(h.List(core.WithAllIfNoFilters))(t), 2)
}

func TestDelete(t *testing.T) {
	t.Parallel()

	h := newTestDB(t)

	id := use(h.AddProc(core.RunConfig{
		Name:    "app",
		Command: "echo",
	}, "/logs"))(t)

	deleted := use(h.Delete(id))(t)
	require.Equal(t, "app", deleted.Name)

	_, ok := h.GetProc(id)
	require.False(t, ok)
}
