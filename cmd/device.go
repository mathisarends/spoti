package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deviceCmd = &cobra.Command{
	Use:   "device",
	Short: "List and manage Spotify Connect devices",
}

var deviceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available devices",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		devices, err := client.Devices(cmd.Context())
		if err != nil {
			return err
		}
		if written, err := writeJSON(cmd, devices); written || err != nil {
			return err
		}
		if len(devices) == 0 {
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No devices found.")
			return nil
		}
		for _, d := range devices {
			active := ""
			if d.IsActive {
				active = " (active)"
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s  %-10s %s  vol=%d%%%s\n", d.ID, d.Type, d.Name, d.VolumePercent, active)
		}
		return nil
	},
}

var deviceTransferCmd = &cobra.Command{
	Use:   "transfer <device-id>",
	Short: "Transfer playback to another device",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		noPlay, _ := cmd.Flags().GetBool("no-play")
		if err := client.TransferPlayback(cmd.Context(), args[0], !noPlay); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Playback transferred to %s.\n", args[0])
		return nil
	},
}

func init() {
	deviceTransferCmd.Flags().Bool("no-play", false, "transfer without starting playback")
	deviceCmd.AddCommand(deviceListCmd, deviceTransferCmd)
	rootCmd.AddCommand(deviceCmd)
}
