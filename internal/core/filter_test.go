package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFilterFunc(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		opts  []FilterOption
		proc  Proc
		match bool
	}{
		"generic matches name": {
			opts:  []FilterOption{WithGeneric("app", "1a2b")},
			proc:  Proc{Name: "app"},
			match: true,
		},
		"generic matches id prefix": {
			opts:  []FilterOption{WithGeneric("app", "1a2b")},
			proc:  Proc{ID: "1a2b0"},
			match: true,
		},
		"generic matches tag": {
			opts:  []FilterOption{WithGeneric("app", "1a2b")},
			proc:  Proc{Tags: []string{"app"}},
			match: true,
		},
		"generic does not match other name": {
			opts:  []FilterOption{WithGeneric("app", "1a2b")},
			proc:  Proc{Name: "other"},
			match: false,
		},
		"generic with non-hex id arg does not match id": {
			opts:  []FilterOption{WithGeneric("app", "1a2b")},
			proc:  Proc{ID: "zzzz"},
			match: false,
		},
		"generic arg longer than 16 hex chars is a name, not an id prefix": {
			opts: []FilterOption{WithGeneric("0123456789abcdef0123456789abcdef")},
			proc: Proc{ID: PMID("0123456789abcdef0123456789abcdef")},
			// name is empty, so the arg only matches as a name/tag
			match: false,
		},
		"no filters without AllIfNoFilters": {
			opts:  []FilterOption{WithIDs("abc")},
			proc:  Proc{Name: "anything"},
			match: false,
		},
		"no filters with AllIfNoFilters": {
			opts:  []FilterOption{WithAllIfNoFilters},
			proc:  Proc{Name: "anything"},
			match: true,
		},
		"union matches name": {
			opts:  []FilterOption{WithNames("one"), WithTags("t"), WithIDs("ff")},
			proc:  Proc{Name: "one"},
			match: true,
		},
		"union matches tag": {
			opts:  []FilterOption{WithNames("one"), WithTags("t"), WithIDs("ff")},
			proc:  Proc{Name: "x", Tags: []string{"t"}},
			match: true,
		},
		"union matches id prefix": {
			opts:  []FilterOption{WithNames("one"), WithTags("t"), WithIDs("ff")},
			proc:  Proc{Name: "x", ID: "ff00"},
			match: true,
		},
		"union does not match when nothing hits": {
			opts:  []FilterOption{WithNames("one"), WithTags("t"), WithIDs("ff")},
			proc:  Proc{Name: "x"},
			match: false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := FilterFunc(tt.opts...)
			require.Equal(t, tt.match, f(tt.proc))
		})
	}
}

func TestFilterProcMap(t *testing.T) {
	t.Parallel()

	procs := map[PMID]Proc{
		"aa": {ID: "aa", Name: "one"},
		"bb": {ID: "bb", Name: "two"},
	}

	for name, tt := range map[string]struct {
		opts []FilterOption
		want []PMID
	}{
		"matches by name": {
			opts: []FilterOption{WithNames("one")},
			want: []PMID{"aa"},
		},
		"no match yields empty slice": {
			opts: []FilterOption{WithNames("missing")},
			want: []PMID{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, FilterProcMap(procs, tt.opts...))
		})
	}
}
