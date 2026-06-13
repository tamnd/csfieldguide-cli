package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) chaptersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "chapters",
		Short: "List all CS Field Guide chapters",
		Long: `List every chapter from the CS Field Guide chapter index.

Each record includes the chapter number, title, topic slug, and full URL.
Use --output to change the format.

Examples:
  csfg chapters
  csfg chapters --limit 5
  csfg chapters --output json
  csfg chapters --output url`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(0)
			a.progressf("fetching chapter list...")
			chapters, err := a.client.Chapters(cmd.Context(), n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(chapters, len(chapters))
		},
	}
}
