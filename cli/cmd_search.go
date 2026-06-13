package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search CS Field Guide chapters by title or topic",
		Long: `Search CS Field Guide chapters whose title or topic contains <query>
(case-insensitive substring match).

Examples:
  csfg search algorithm
  csfg search "data representation"
  csfg search coding --output json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(0)
			q := args[0]
			a.progressf("searching for %q...", q)
			hits, err := a.client.Search(cmd.Context(), q, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(hits, len(hits))
		},
	}
}
