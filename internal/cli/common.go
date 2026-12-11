package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/rprtr258/fun"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/rprtr258/pm/internal/config"
	"github.com/rprtr258/pm/internal/core"
	"github.com/rprtr258/pm/internal/db"
	"github.com/rprtr258/pm/internal/errors"
)

var (
	dbb, cfg = func() (db.Handle, core.Config) {
		db, config, errNewApp := config.New()
		if errNewApp != nil {
			log.Panic().Err(errNewApp).Msg("new app")
		}
		return db, config
	}()
	seq = listProcs(dbb)
)

func printProcs(procs ...core.ProcStat) {
	for _, proc := range procs {
		fmt.Println(proc.Name)
	}
}

func addFlagConfig(cmd *cobra.Command, config *string) {
	cmd.Flags().StringVarP(config, "config", "f", "", "config file to use")
}

// buildFilterFunc composes the shared proc-selection filter used by start,
// stop, restart and delete: generic name/id/tag selectors, optionally
// intersected with the names of procs loaded from a --config file.
func buildFilterFunc(
	args, names, tags, ids []string,
	config *string,
	withAllIfNoFilters bool,
) (func(core.Proc) bool, error) {
	opts := []core.FilterOption{
		core.WithGeneric(args...),
		core.WithIDs(ids...),
		core.WithNames(names...),
		core.WithTags(tags...),
	}
	if withAllIfNoFilters {
		opts = append(opts, core.WithAllIfNoFilters)
	}
	genericFilter := core.FilterFunc(opts...)
	if config == nil {
		return genericFilter, nil
	}

	configs, errLoadConfigs := core.LoadConfigs(*config)
	if errLoadConfigs != nil {
		return nil, errors.Wrapf(errLoadConfigs, "load configs: %s", *config)
	}

	procNames := fun.Map[string](func(cfg core.RunConfig) string {
		return cfg.Name
	}, configs...)

	return func(proc core.Proc) bool {
		return fun.Contains(proc.Name, procNames...) && genericFilter(proc)
	}, nil
}

func addFlagStrings(
	cmd *cobra.Command,
	dest *[]string,
	long string,
	description string,
	completeFunc func(string) ([]string, cobra.ShellCompDirective),
) {
	cmd.Flags().StringSliceVar(dest, long, nil, description)
	registerFlagCompletionFunc(cmd, long, completeFunc)
}

func completeFlagName(filter filterType) func(prefix string) ([]string, cobra.ShellCompDirective) {
	return func(prefix string) ([]string, cobra.ShellCompDirective) {
		return slices.Collect(func(yield func(string) bool) {
			for proc := range seq.FilterRunning(filter).Seq {
				if strings.HasPrefix(proc.Name, prefix) && !yield(fmt.Sprintf("%s\tproc: %s", proc.Name, proc.Status.String())) {
					break
				}
			}
		}), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeFlagTag(filter filterType) func(prefix string) ([]string, cobra.ShellCompDirective) {
	return func(prefix string) ([]string, cobra.ShellCompDirective) {
		return slices.Collect(func(yield func(string) bool) {
			for tag := range seq.FilterRunning(filter).Tags() {
				if strings.HasPrefix(tag, prefix) && !yield(tag) {
					break
				}
			}
		}), cobra.ShellCompDirectiveNoFileComp
	}
}

func completeFlagIDs(filter filterType) func(prefix string) ([]string, cobra.ShellCompDirective) {
	return func(prefix string) ([]string, cobra.ShellCompDirective) {
		return slices.Collect(func(yield func(string) bool) {
			for proc := range seq.FilterRunning(filter).Seq {
				if strings.HasPrefix(string(proc.ID), prefix) && !yield(fmt.Sprintf("%s\tname: %s", proc.ID.String(), proc.Name)) {
					break
				}
			}
		}), cobra.ShellCompDirectiveNoFileComp
	}
}

func addFlagGenerics(
	cmd *cobra.Command,
	filter filterType,
	names, tags, ids *[]string,
) {
	addFlagStrings(cmd, names, "name", "name(s) of process(es)", completeFlagName(filter))
	addFlagStrings(cmd, tags, "tag", "tag(s) of process(es)", completeFlagTag(filter))
	addFlagStrings(cmd, ids, "id", "id(s) of process(es) to list", completeFlagIDs(filter))
}

func addFlagInteractive(cmd *cobra.Command, dest *bool) {
	cmd.Flags().BoolVarP(dest, "interactive", "i", false, "prompt before taking action")
}

func confirmProc(ps core.ProcStat, action string) bool {
	var result bool
	if err := huh.NewConfirm().
		Title(fmt.Sprintf(
			"Do you really want to %s process %q id=%s ? ",
			action, ps.Name, ps.ID.String(),
		)).
		Inline(true).
		Value(&result).
		WithTheme(theme()).
		Run(); err != nil {
		log.Panic().Msg(err.Error())
	}
	return result
}
