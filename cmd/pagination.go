package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

func addPageFlags(cmd *cobra.Command, defaultLimit, maximum int) {
	cmd.Flags().Int("limit", defaultLimit, fmt.Sprintf("maximum results per page (1-%d)", maximum))
	cmd.Flags().Int("offset", 0, "zero-based result offset")
}

func pageValues(cmd *cobra.Command, maximum int) (int, int, error) {
	limit, err := limitValue(cmd, maximum)
	if err != nil {
		return 0, 0, err
	}
	offset, _ := cmd.Flags().GetInt("offset")
	if offset < 0 {
		return 0, 0, usageErrorf("invalid offset %d: must be non-negative", offset)
	}
	return limit, offset, nil
}

func limitValue(cmd *cobra.Command, maximum int) (int, error) {
	limit, _ := cmd.Flags().GetInt("limit")
	if limit < 1 || limit > maximum {
		return 0, usageErrorf("invalid limit %d: must be from 1 to %d", limit, maximum)
	}
	return limit, nil
}
