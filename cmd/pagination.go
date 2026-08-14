package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func addPageFlags(cmd *cobra.Command, defaultLimit int) {
	cmd.Flags().Int("limit", defaultLimit, "maximum results per page (1-50)")
	cmd.Flags().Int("offset", 0, "zero-based result offset")
}

func pageValues(cmd *cobra.Command) (int, int, error) {
	limit, err := limitValue(cmd)
	if err != nil {
		return 0, 0, err
	}
	offset, _ := cmd.Flags().GetInt("offset")
	if offset < 0 {
		return 0, 0, fmt.Errorf("invalid offset %d: must be non-negative", offset)
	}
	return limit, offset, nil
}

func limitValue(cmd *cobra.Command) (int, error) {
	limit, _ := cmd.Flags().GetInt("limit")
	if limit < 1 || limit > 50 {
		return 0, fmt.Errorf("invalid limit %d: must be from 1 to 50", limit)
	}
	return limit, nil
}
