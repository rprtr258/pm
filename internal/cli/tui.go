package cli

import (
	"fmt"

	"github.com/rprtr258/fun"
	"github.com/spf13/cobra"

	"github.com/rprtr258/pm/internal/core"
)

var _cmdTUI = func() *cobra.Command {
	const filter = filterAll
	var names, ids, tags []string
	var config string
	cmd := &cobra.Command{
		Use:               "tui [name|tag|id]...",
		Short:             "open TUI dashboard process(es)",
		ValidArgsFunction: completeArgGenericSelector(filter),
		RunE: func(cmd *cobra.Command, args []string) error {
			config := fun.IF(cmd.Flags().Lookup("config").Changed, &config, nil)

			filterFunc, err := buildFilterFunc(args, names, tags, ids, config, true)
			if err != nil {
				return err
			}

			procs := listProcs(dbb).
				Filter(func(ps core.ProcStat) bool {
					return filterFunc(ps.Proc)
				}).
				Slice()
			if len(procs) == 0 {
				fmt.Println("no procs")
				return nil
			}

			ctx := cmd.Context()
			mergedLogsCh := mergeLogs(ctx, fun.Map[<-chan core.LogLine](func(proc core.ProcStat) <-chan core.LogLine {
				return implLogs(ctx, proc)
			}, procs...))

			procIDs := fun.Map[core.PMID](func(proc core.ProcStat) core.PMID { return proc.ID }, procs...)
			return tui(ctx, dbb, cfg, mergedLogsCh, procIDs...)
		},
	}
	addFlagGenerics(cmd, filter, &names, &tags, &ids)
	addFlagConfig(cmd, &config)
	return cmd
}()
