package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func (a *App) articleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "article <id>",
		Short: "Get full article details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return codeError(exitUsage, fmt.Errorf("invalid article id %q: %w", args[0], err))
			}
			a.progressf("fetching article %d...", id)
			detail, err := a.client.GetArticle(cmd.Context(), id)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(detail)
		},
	}
}
