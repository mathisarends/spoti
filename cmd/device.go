package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

var deviceCmd = groupCommand("device", "List Spotify Connect devices and move playback between them", "devices")

var deviceListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List online devices (the active one is marked with *)",
	Args:    cobra.NoArgs,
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
			printf(cmd, "No devices found. Open Spotify on a phone, computer, or speaker.\n")
			return nil
		}
		for _, d := range devices {
			marker := " "
			if d.IsActive {
				marker = "*"
			}
			printf(cmd, "%s %s  %-10s %s  vol=%d%%\n", marker, d.ID, d.Type, d.Name, d.VolumePercent)
		}
		return nil
	},
}

var deviceTransferCmd = &cobra.Command{
	Use:     "transfer <name|id...>",
	Aliases: []string{"set", "switch", "use"},
	Short:   "Move playback to another device",
	Long: `Move playback to another device.

The device is matched by ID, exact name, or a unique part of its name
(case-insensitive). Playback starts on the new device unless --no-play is set.`,
	Example: `  spoti device transfer kitchen
  spoti device transfer "Living Room TV" --no-play`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		ctx := cmd.Context()
		devices, err := client.Devices(ctx)
		if err != nil {
			return err
		}
		device, err := matchDevice(devices, strings.Join(args, " "))
		if err != nil {
			return err
		}
		noPlay, _ := cmd.Flags().GetBool("no-play")
		if err := client.TransferPlayback(ctx, device.ID, !noPlay); err != nil {
			return err
		}
		return writeResult(cmd, "Playback transferred to "+device.Name+".", map[string]any{"device": device})
	},
}

func init() {
	deviceTransferCmd.Flags().Bool("no-play", false, "transfer without starting playback")
	deviceCmd.AddCommand(deviceListCmd, deviceTransferCmd)
	rootCmd.AddCommand(deviceCmd)
}
