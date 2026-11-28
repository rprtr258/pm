package core

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/rprtr258/fun"
	"github.com/stretchr/testify/require"
)

// TOML entries use the same snake_case contract keys as the other formats;
// depends_on was previously ignored in TOML configs (ADR-0005).
func TestLoadConfigs_TOMLDependsOn(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	filename := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(filename, []byte(`
[app]
command = "echo"
depends_on = ["db"]
`), 0o600))

	configs, err := LoadConfigs(filename)
	require.NoError(t, err)
	require.Equal(t, []RunConfig{{
		Name:      "app",
		Command:   "echo",
		Args:      []string{},
		Cwd:       dir,
		DependsOn: []string{"db"},
		Watch:     fun.Invalid[*regexp.Regexp](),
		Cron:      fun.Invalid[string](),
	}}, configs)
}
