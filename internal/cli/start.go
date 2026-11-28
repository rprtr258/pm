package cli

import (
	"fmt"

	"github.com/rprtr258/fun"
	"github.com/spf13/cobra"

	"github.com/rprtr258/pm/internal/core"
)

var _cmdStart = func() *cobra.Command {
	const filter = filterStopped
	var names, ids, tags []string
	var config string
	cmd := &cobra.Command{
		Use:               "start [name|tag|id]...",
		Short:             "start already added process(es)",
		ValidArgsFunction: completeArgGenericSelector(filter),
		RunE: func(cmd *cobra.Command, args []string) error {
			config := fun.IF(cmd.Flags().Lookup("config").Changed, &config, nil)

			filterFunc, err := buildFilterFunc(args, names, tags, ids, config, config != nil)
			if err != nil {
				return err
			}

			procs := listProcs(dbb).
				Filter(func(ps core.ProcStat) bool { return filterFunc(ps.Proc) }).
				Slice()
			if len(procs) == 0 {
				fmt.Println("nothing to start")
				return nil
			}

			procIDs := fun.Map[core.PMID](
				func(proc core.ProcStat) core.PMID {
					return proc.ID
				}, procs...)
			if err := implStart(dbb, procIDs...); err != nil {
				return err
			}

			printProcs(procs...)

			return nil
		},
	}
	addFlagGenerics(cmd, filter, &names, &tags, &ids)
	addFlagConfig(cmd, &config)
	return cmd
}()
